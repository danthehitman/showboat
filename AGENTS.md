<!-- prize-agent: adopt @ 8a5b24f -->
# Showboat

A magazine-style publishing app for Dan and his son. Each portfolio is an edition;
editions can share works. Showboat itself is portfolio work. The source is private.
Shipshape feature development is paused.

Stack: Go, vanilla HTML/CSS/JavaScript, Docker Compose, AWS/Terraform.

- `make help` and `make test` — verified in the adoption survey.
- `make up`, `make logs`, `make down` — local HTTPS development; see the [UI guide](web/README.md).
- `make functional-tests` — clean isolated suite; `make ft-up` and `make ft-down` support
  manual inspection. See the [FT workflow](shipshape/docs/functional-testing.md).
- `make lambda-smoke` — not run in the survey.
- `make tf-check` — equivalent offline format, validation, and mock-provider tests passed for all three roots.
- In `shipshape/api/`, `go vet ./...` and `go build ./...` passed.

Read [principles](docs/agent/principles.md) for project rules and before changing
auth or infrastructure. See the [plan](docs/agent/plan.md),
[architecture](docs/agent/architecture.md), [testing guide](docs/agent/testing.md),
and [stack guides](docs/agent/stacks/).
