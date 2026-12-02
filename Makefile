.DEFAULT_GOAL := help

COMPOSE := docker compose --project-name showboat-ft -f compose.ft.yaml
DEV_COMPOSE := docker compose --project-name showboat-dev -f compose.ft.yaml -f compose.dev.yaml
export LOCAL_UID := $(shell id -u)
export LOCAL_GID := $(shell id -g)
LAMBDA_COMPOSE := docker compose -f compose.lambda.yaml
TF := $(CURDIR)/scripts/terraform.sh
AWS_PROFILE ?= arkcolabs
export AWS_PROFILE
export TF_VAR_aws_profile = $(AWS_PROFILE)
TF_BOOT := shipshape/infra/terraform/bootstrap
TF_APP := shipshape/infra/terraform/shipshape
TF_SITE := shipshape/infra/terraform/showboat

.PHONY: help up down logs test functional-tests lambda-build lambda-smoke lambda-down lambda-zip tf-check aws-bootstrap-plan aws-bootstrap-apply aws-preview aws-init aws-plan aws-apply aws-create-otp-key showboat-init showboat-import-plan

help:
	@printf '%s\n' \
	  'Everyday development:' \
	  '  make up              Start HTTPS UI, API and LocalStack together' \
	  '  make down            Stop the development environment' \
	  '  make logs            Follow development logs' \
	  '  make test            Run JavaScript and Go unit tests' \
	  '' \
	  'Separate verification / deployment:' \
	  'make functional-tests  Isolated SES/DynamoDB/restart tests; clean up afterward' \
	  'make lambda-build      Build the local AL2023 Lambda/RIE image (linux/amd64)' \
	  'make lambda-smoke      Test the packaged Lambda runtime; clean up afterward' \
	  'make lambda-down       Remove only the local Lambda test environment' \
	  'make lambda-zip        Package the deployable bootstrap; no AWS login' \
	  'make tf-check          Validate Terraform and run mock-provider unit tests' \
	  'make aws-bootstrap-plan  Preview/save the new state-bucket plan; no apply' \
	  'make aws-preview       Read-only empty-state application preview before bootstrap' \
	  'make aws-plan          Save a deployment plan using the remote state backend' \
	  'make aws-apply         Confirm and apply the reviewed plan (AWS WRITE)' \
	  'make showboat-import-plan  Plan adoption of existing hosting; no import/apply' \
	  'See shipshape/docs/aws-deployment.md before any AWS writes'

up:
	./scripts/create-local-ui-cert.sh
	$(DEV_COMPOSE) up --build --detach --wait --wait-timeout 180 ui
	@printf '\nUI: https://localhost:18443\nLocal inbox: http://127.0.0.1:4566/_aws/ses\nSign in as dan@example.com; no real email is sent.\n'

down:
	$(DEV_COMPOSE) --profile tests down --remove-orphans

logs:
	$(DEV_COMPOSE) logs --follow ui api localstack

test:
	node --test web/test/unit/*.test.js
	cd shipshape/api && go test -race ./test/unit/...

functional-tests:
	@set -eu; \
	  trap 'status=$$?; $(COMPOSE) --profile tests down --volumes --remove-orphans; exit $$status' EXIT; \
	  $(COMPOSE) build functional-tests; \
	  $(COMPOSE) --profile tests down --volumes --remove-orphans; \
	  $(COMPOSE) up --build --detach --wait --wait-timeout 180 api; \
	  $(COMPOSE) run --rm --no-deps functional-tests; \
	  $(COMPOSE) run --rm --no-deps -e SHIPSHAPE_FT_PHASE=prepare functional-tests -test.run='^TestRestartPrepare$$'; \
	  $(COMPOSE) restart api; \
	  $(COMPOSE) up --detach --wait --wait-timeout 60 api; \
	  $(COMPOSE) run --rm --no-deps -e SHIPSHAPE_FT_PHASE=verify functional-tests -test.run='^TestRestartVerify$$'

lambda-build:
	$(LAMBDA_COMPOSE) build lambda

lambda-smoke:
	$(LAMBDA_COMPOSE) build lambda smoke
	@set -eu; \
	  trap 'status=$$?; if [ $$status -ne 0 ]; then $(LAMBDA_COMPOSE) logs --tail=80 lambda; fi; $(LAMBDA_COMPOSE) down --remove-orphans; exit $$status' EXIT; \
	  $(LAMBDA_COMPOSE) up --detach lambda; \
	  $(LAMBDA_COMPOSE) run --rm --no-deps smoke

lambda-down:
	$(LAMBDA_COMPOSE) down --remove-orphans

lambda-zip:
	./scripts/build-lambda-zip.sh

tf-check:
	$(TF) fmt -check -recursive shipshape/infra/terraform
	$(TF) -chdir=$(TF_BOOT) init -backend=false -input=false -lockfile=readonly
	$(TF) -chdir=$(TF_BOOT) validate
	$(TF) -chdir=$(TF_BOOT) test -test-directory=test/unit
	$(TF) -chdir=$(TF_APP) init -backend=false -input=false -lockfile=readonly
	$(TF) -chdir=$(TF_APP) validate
	$(TF) -chdir=$(TF_APP) test -test-directory=test/unit
	$(TF) -chdir=$(TF_SITE) init -backend=false -input=false -lockfile=readonly
	$(TF) -chdir=$(TF_SITE) validate
	$(TF) -chdir=$(TF_SITE) test -test-directory=test/unit

# State ownership changes are deliberately not exposed as an automatic apply.
showboat-init:
	$(TF) -chdir=$(TF_SITE) init -input=false -backend-config=backend.dev.hcl -lockfile=readonly

showboat-import-plan: showboat-init
	umask 077; $(TF) -chdir=$(TF_SITE) plan -input=false -out=hosting-import.tfplan

aws-bootstrap-plan:
	$(TF) -chdir=$(TF_BOOT) init -input=false -lockfile=readonly
	umask 077; $(TF) -chdir=$(TF_BOOT) plan -input=false -out=bootstrap.tfplan

aws-bootstrap-apply:
	@printf 'Apply the reviewed state-bucket plan? Type apply state: '; \
	  read -r answer; test "$$answer" = 'apply state'
	$(TF) -chdir=$(TF_BOOT) apply -input=false bootstrap.tfplan

aws-preview: lambda-zip
	./scripts/preview-aws-plan.sh

aws-create-otp-key:
	./scripts/create-aws-otp-key.sh

aws-init:
	$(TF) -chdir=$(TF_APP) init -input=false -backend-config=backend.dev.hcl -lockfile=readonly

aws-plan: lambda-zip aws-init
	umask 077; $(TF) -chdir=$(TF_APP) plan -input=false -out=reviewed.tfplan
	umask 077; sha256sum shipshape/api/bin/lambda/function.zip > shipshape/api/bin/lambda/reviewed.sha256

aws-apply:
	@printf 'Apply the reviewed Shipshape development plan? Type apply shipshape-dev: '; \
	  read -r answer; test "$$answer" = 'apply shipshape-dev'
	sha256sum --check shipshape/api/bin/lambda/reviewed.sha256
	@test "$$(aws ssm describe-parameters --profile $(AWS_PROFILE) --region us-east-1 --parameter-filters Key=Name,Option=Equals,Values=/showboat/shipshape/dev/otp-hmac-key --query 'Parameters[0].Type' --output text --no-cli-pager)" = SecureString || { echo 'Create the OTP SecureString explicitly before applying.'; exit 1; }
	$(TF) -chdir=$(TF_APP) apply -input=false reviewed.tfplan
