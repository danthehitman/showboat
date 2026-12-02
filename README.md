# Showboat

A public portfolio evolving into a digital magazine, with a private engineering
workbench for selected features and demonstrations. This source repository is
private; no employer repositories or code are involved.

The first magazine issue will be Dan's resume. A local vanilla HTML/CSS/JS
header/panel shell is available with `make up`; see [UI development](web/README.md).
The first planned functional UI feature is Shipshape's conversation-to-repository
workflow. See the [UI and Shipshape design](docs/showboat-ui-and-shipshape.md) for
agreed scope and decisions to resolve before implementation. The
[browser session and hosting direction](docs/browser-sessions-and-hosting.md)
covers refresh-persistent sign-in, public development and future site migration.
Existing public hosting is Terraform-managed with a verified no-change baseline;
see [hosting ownership](docs/showboat-hosting-adoption.md). The old public site
remains until a separately reviewed replacement deployment.

## Shipshape

An agent-assisted project bootstrapper, developed within this repository.

The first implemented slice is its Go authentication API: email OTP sign-in,
bearer-token sessions, SES/DynamoDB adapters tested in LocalStack, and a protected
identity endpoint. Agent orchestration, GitHub
operations and the Rust TUI are not implemented yet. The local browser supports
cookie-backed sign-in, refresh and logout via `make up`; those browser
routes and hosting changes have not been deployed.

- [Shipshape overview](shipshape/README.md)
- [Run the API](shipshape/api/README.md)
- [Container functional tests](shipshape/docs/functional-testing.md)
- [Request logging and error handling](shipshape/docs/http-observability.md)
- [Architecture and security boundaries](shipshape/docs/architecture.md)
- [Thin local Lambda verification](shipshape/docs/lambda-local.md)
- [AWS development deployment plan](shipshape/docs/aws-deployment.md)
- [AWS ownership inventory](shipshape/docs/aws-inventory.md)

## Local functional environment

Requires Docker Compose and Make. Run from this directory:

```sh
make up                # Start HTTPS UI, API and LocalStack
make down              # Stop development
make logs              # Follow development logs
make format            # Format Go and web sources
make unit-tests        # JavaScript + race-enabled Go unit tests
make check             # Verify formatting, lint web, run unit tests, vet/build Go
make ft-up             # Start the isolated test stack for manual inspection
make ft-down           # Remove the test stack and its fixtures
make functional-tests  # Isolated fixture reset/auth/restart suite; auto-cleanup
make lambda-smoke      # Separate packaged Lambda runtime smoke; auto-cleanup
```

`make format` and `make check` require [standalone Biome](web/README.md#verification).
The first container build downloads Go, Alpine, and a pinned LocalStack image. Functional
tests exercise SES email capture, DynamoDB state, concurrent OTP handling, and
session/pending-code persistence across API restarts. All AWS calls use explicit
local endpoints and fake credentials. The AWS development application and OTP
key are deployed; the operator has verified the real sign-in/session/logout flow.
See the deployment and operations guides for current status and cloud safeguards.

Read-only infrastructure checks:

```sh
make tf-check
make aws-plan             # Existing deployment: build ZIP and review remote-state plan
```

Read the deployment guide before any apply or secret-creation command.
