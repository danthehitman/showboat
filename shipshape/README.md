# Shipshape

An agent-assisted project bootstrapper within the private Showboat repository.

## Intended workflow

Describe a project → constrained plan → file preview → explicit approval →
bootstrap pull request in an authorized sandbox repository.

Agents propose changes; trusted application code validates, authorizes, and
executes them. Authentication alone must never grant GitHub permissions.

## Current milestone

Implemented in [`api/`](api/README.md):

- Email OTP authentication for permanent administrators (configuration) and users (DynamoDB records edited outside Terraform; see [user management](docs/user-management.md)).
- Single-use codes, expiry, request limits, and attempt limits.
- Opaque bearer-token sessions, logout, and a protected `GET /api/me` endpoint.
- Memory and DynamoDB auth stores with atomic OTP transitions and session replacement.
- AWS SDK SES sender, exercised locally against pinned LocalStack.
- Application and HTTP tests, including concurrent OTP consumption.
- Container-based Go functional tests for full sign-in, replay, limits, expiry,
  concurrent verification/issuance, and persistence across actual API restarts.
- Public process readiness at `GET /healthz`.
- Safe request logs, generated correlation IDs, and centralized HTTP error handling.
- A shared-handler Lambda entrypoint, payload-v2 event tests, and a separate
  AL2023/RIE packaged-runtime smoke test (`make lambda-smoke`).

See [local functional testing](docs/functional-testing.md) for commands and
coverage. **The dedicated AWS development stack and OTP key are deployed.**
On 2026-11-09 the operator verified real health, email OTP sign-in, `/api/me`,
logout and revoked-token rejection. See [AWS deployment](docs/aws-deployment.md)
before cloud writes and the [operations runbook](docs/aws-operations.md) for
releases, recovery and the accepted SES permission scope. This is a working
personal development deployment, not a blanket production-readiness claim.

## Next milestones

1. Deterministic template rendering and constrained project-plan validation.
2. Python/Google ADK integration that proposes plans through that contract.
3. Approval bound to exact destination and content, followed by scoped GitHub execution.
4. Browser client, then purposeful MCP, A2A, and Rust TUI integrations.
5. Before broader exposure: review deployment-specific abuse controls, recovery
   exercises, and failure/authorization behavior for each new capability.

No agent, MCP, A2A, GitHub access, or code execution is implemented yet.
