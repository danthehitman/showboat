.DEFAULT_GOAL := help

BIOME_VERSION := 2.6.9

FT_COMPOSE := docker compose --project-name showboat-ft -f compose.ft.yaml
FT_START := $(FT_COMPOSE) up --build --detach --wait --wait-timeout 180 api
FT_REMOVE := $(FT_COMPOSE) --profile tests down --volumes --remove-orphans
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

.PHONY: help up down logs require-biome format unit-tests check ft-up ft-down functional-tests lambda-build lambda-smoke lambda-down lambda-zip tf-check aws-bootstrap-plan aws-bootstrap-apply aws-preview aws-init aws-plan aws-apply aws-create-otp-key showboat-init showboat-import-plan

help:
	@printf '%s\n' \
	  'Everyday development:' \
	  '  make up              Start HTTPS UI, API and LocalStack together' \
	  '  make down            Stop the development environment' \
	  '  make logs            Follow development logs' \
	  '  make format          Format Go and web sources (Biome $(BIOME_VERSION))' \
	  '  make unit-tests      Run JavaScript and race-enabled Go unit tests' \
	  '  make check           Verify formatting, lint web, run unit tests, vet/build Go' \
	  '' \
	  'Functional testing (separate from development):' \
	  '  make ft-up           Start the isolated test stack for manual inspection' \
	  '  make ft-down         Remove the test stack and its fixtures' \
	  '  make functional-tests  Run isolated tests and clean up; requires test stack down' \
	  '' \
	  'Separate verification / deployment:' \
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

require-biome:
	@if ! version=$$(biome --version 2>/dev/null) || [ "$$version" != 'Version: $(BIOME_VERSION)' ]; then \
	  printf 'Install standalone Biome $(BIOME_VERSION) on PATH (see web/README.md). Found: %s\n' "$${version:-not installed}" >&2; \
	  exit 1; \
	fi

format: require-biome
	cd shipshape/api && gofmt -w .
	biome format --write web

unit-tests:
	node --test web/test/unit/*.test.js
	cd shipshape/api && go test -race ./test/unit/...

check: require-biome
	@set -eu; cd shipshape/api; \
	  unformatted=$$(gofmt -l .); \
	  if [ -n "$$unformatted" ]; then \
	    printf 'Run make format. Unformatted Go files in shipshape/api:\n%s\n' "$$unformatted" >&2; \
	    exit 1; \
	  fi
	biome check --error-on-warnings web
	$(MAKE) unit-tests
	cd shipshape/api && go vet ./...
	cd shipshape/api && go build ./...

ft-up:
	$(FT_START)

ft-down:
	$(FT_REMOVE)

functional-tests:
	@set -eu; \
	  containers=$$($(FT_COMPOSE) --profile tests ps --all --quiet); \
	  if [ -n "$$containers" ]; then \
	    printf '%s\n' 'The showboat-ft test stack already exists. Run make ft-down before make functional-tests.' >&2; \
	    exit 1; \
	  fi; \
	  export SHIPSHAPE_DEV_LOG_OTP=false; \
	  $(FT_COMPOSE) build functional-tests; \
	  trap 'status=$$?; $(FT_REMOVE) || { [ "$$status" -ne 0 ] || status=1; }; exit "$$status"' EXIT; \
	  $(FT_REMOVE); \
	  $(FT_START); \
	  $(FT_COMPOSE) run --rm --no-deps functional-tests; \
	  $(FT_COMPOSE) run --rm --no-deps -e SHIPSHAPE_FT_PHASE=prepare functional-tests -test.run='^TestRestartPrepare$$'; \
	  $(FT_COMPOSE) restart api; \
	  $(FT_COMPOSE) up --detach --wait --wait-timeout 60 api; \
	  $(FT_COMPOSE) run --rm --no-deps -e SHIPSHAPE_FT_PHASE=verify functional-tests -test.run='^TestRestartVerify$$'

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
