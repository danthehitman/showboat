.DEFAULT_GOAL := help

COMPOSE := docker compose -f compose.ft.yaml
LAMBDA_COMPOSE := docker compose -f compose.lambda.yaml
TF := $(CURDIR)/scripts/terraform.sh
AWS_PROFILE ?= arkcolabs
export AWS_PROFILE
export TF_VAR_aws_profile = $(AWS_PROFILE)
TF_BOOT := shipshape/infra/terraform/bootstrap
TF_APP := shipshape/infra/terraform/shipshape
TF_SITE := shipshape/infra/terraform/showboat

.PHONY: help unit-tests ft-up functional-tests ft-logs ft-down ft-reset lambda-build lambda-smoke lambda-down lambda-zip tf-check aws-bootstrap-plan aws-bootstrap-apply aws-preview aws-init aws-plan aws-apply aws-create-otp-key showboat-init showboat-import-plan

help:
	@printf '%s\n' \
	  'make unit-tests        Run Go unit/in-process tests with the race detector' \
	  'make ft-up             Build/start the functional environment and wait for health' \
	  'make functional-tests  Reset FT data, test SES/DynamoDB and actual API restart' \
	  'make ft-logs           Follow functional-environment logs (may contain development OTPs)' \
	  'make ft-down           Stop/remove containers and network; preserve volumes' \
	  'make ft-reset          Stop/remove containers, network, and functional data volumes' \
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

unit-tests:
	cd shipshape/api && go test -race ./test/unit/...

ft-up:
	$(COMPOSE) up --build --detach --wait --wait-timeout 180 api

functional-tests:
	$(COMPOSE) build functional-tests
	$(COMPOSE) --profile tests down --volumes --remove-orphans
	$(COMPOSE) up --build --detach --wait --wait-timeout 180 api
	$(COMPOSE) run --rm --no-deps functional-tests
	$(COMPOSE) run --rm --no-deps -e SHIPSHAPE_FT_PHASE=prepare functional-tests -test.run='^TestRestartPrepare$$'
	$(COMPOSE) restart api
	$(COMPOSE) up --detach --wait --wait-timeout 60 api
	$(COMPOSE) run --rm --no-deps -e SHIPSHAPE_FT_PHASE=verify functional-tests -test.run='^TestRestartVerify$$'

ft-logs:
	$(COMPOSE) logs --follow api localstack

ft-down:
	$(COMPOSE) --profile tests down --remove-orphans

ft-reset:
	$(COMPOSE) --profile tests down --volumes --remove-orphans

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
