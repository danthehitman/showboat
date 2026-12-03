<!-- prize-agent: adopt @ 8a5b24f -->
# Showboat

A magazine-style publishing app for Dan and his son. Each portfolio is an edition;
editions can share works. Showboat itself is portfolio work. The source is private.
Shipshape feature development is paused.

Stack: Go, vanilla HTML/CSS/JavaScript, Docker Compose, AWS/Terraform.

- `make help` lists targets. `make format` formats Go and web files. `make check`
  verifies formatting, lints web files, runs `make unit-tests`, and vets and builds Go.
  Formatting and checks use [standalone Biome](web/README.md#verification), not Docker.
- `make up`, `make logs`, `make down` — local HTTPS development; see the [UI guide](web/README.md).
- `make functional-tests` — clean isolated suite; `make ft-up` and `make ft-down` support
  manual inspection. See the [FT workflow](shipshape/docs/functional-testing.md).
- `make lambda-smoke` — build and invoke the packaged Lambda locally through RIE; cleans up afterward.
- `make tf-check` — offline Terraform format, validation, and mock-provider tests for all three roots; no AWS writes.

Read [principles](docs/agent/principles.md) for project rules and before changing
auth or infrastructure. See the [plan](docs/agent/plan.md),
[architecture](docs/agent/architecture.md), [testing guide](docs/agent/testing.md),
and [stack guides](docs/agent/stacks/).
