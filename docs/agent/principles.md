# Showboat principles

- Build against real editions. Developers define layouts and views at the magazine,
  content-type, or work level. Editors compose spreads, preview, and deliberately
  publish. Use one app with stable public links and access-controlled editing;
  private drafts stay private. Keep the browser UI vanilla with no runtime libraries.
- Keep storage replaceable. Start with JSON in Git behind a core repository interface.
  Add write operations when the editor needs them. Swapping adapters must not change
  application services or handlers. Keep editorial data separate from auth records.
- Keep the source private and components together unless a split is agreed. No employer
  repos, material, or credentials. Do not copy secrets, `.env` files, Git metadata, or
  build artifacts when adapting other projects.
- Identity is not permission to edit, publish, administer, or operate on GitHub.
  Agents propose; trusted code authorizes and executes. Future GitHub operations must
  verify the user, destination, and permitted operations, and bind approval to exact
  content. Changes invalidate approval. Do not introduce arbitrary shell or generated
  code execution without an agreed isolation and permission design.

## Constraints

### Shipshape auth and local development

- Preserve opaque bearer and opt-in browser routes as separate transports. No credential
  fallback, URL credentials, token JSON on browser routes, JavaScript token storage, or
  CORS. Browser routes use host-only Secure/HttpOnly/SameSite cookies, exact Origin plus
  the custom CSRF header on writes, and no-store responses. Distinguish failed session
  checks from confirmed logout. See [browser sessions](../browser-sessions-and-hosting.md).
- Preserve OTP eligibility before creating state, atomic consumption, keyed OTP digests,
  session token digests, expiry, revocation, limits, and strict JSON. Permanent configured
  admins bypass membership lookup, not the shared auth store. Other accounts require
  a `USER#` record edited outside Terraform. Lookup failures fail closed; removing a
  user revokes their access on the next request. No recipient allowlist in Terraform/IAM.
  See [user management](../../shipshape/docs/user-management.md).
- Require explicit opt-in for local modes; direct execution binds loopback by default.
  Use explicit emulator endpoints, fake credentials, and a stable fixture key for local
  AWS. Never fall back on readiness failures or construct the real AWS provider in unit
  tests. Keep the LocalStack inbox local. Keep LocalStack pinned by version and digest
  to the tokenless community image. Don't bump to calendar-versioned images or `latest`;
  follow [LocalStack version](../../shipshape/docs/functional-testing.md#localstack-version)
  before changing the pin. Never commit a LocalStack token. Do not deploy the Go preview
  server or relax cookie security. See [functional testing](../../shipshape/docs/functional-testing.md).
- HTTP and Lambda entrypoints share `cmd.ComposeHandler`; don't duplicate service wiring
  or routes. Lambda accepts API Gateway HTTP API payload-v2 events, including Function
  URL events, and preserves RawPath. Don't enable v1 or ALB events without event and
  route tests. The RIE image and `make lambda-smoke` are local checks, not deployment
  artifacts or evidence that cloud IAM and API Gateway work.
- Never log credentials except for the explicit local-only exception below. Use server-generated
  request IDs and trusted route patterns; omit raw URLs, request values, personal data,
  and raw dependency errors. See [HTTP observability](../../shipshape/docs/http-observability.md).
- Follow [Shipshape's architecture conventions](../../shipshape/docs/architecture.md#current-dependency-direction)
  for HTTP handlers, composition, and store semantics. Use `make format` for Go and web
  formatting, and `make check` for formatting, web lints, unit tests, and Go vet/build.

### AWS and hosting

- Target only personal account `961720441535` in `us-east-1`, using the `arkcolabs`
  profile. Every Terraform root pins this account and region; never point Showboat at
  another account. Cloud mode requires Lambda and role credentials, disables
  developer mode and SDK endpoint overrides, and never falls back to a local backend.
  Read the OTP key from a separately created SSM SecureString; no raw values in Terraform,
  Lambda environment variables, or logs. Key creation must not silently overwrite an
  existing key. Keep shared DNS, certificates, and SES references separate from state
  ownership; preserve encryption, versioning, locking, and deletion guards.
- Review and explicitly approve AWS writes, including apply, import, state changes, DNS,
  deletion, and key rotation. Do not apply during testing. Prefer on-demand services,
  bounded logging and concurrency, and reuse; document cost impact and tag new resources
  with Project/Environment/ManagedBy/Owner. Alerts are not caps.
- `arkcolabs.com` is public development, not a private or relaxed-security environment.
  The old site remains until a separately reviewed cutover. Future production needs its
  own configuration, sessions, data, and secrets. Read [hosting ownership](../showboat-hosting-adoption.md),
  [AWS deployment](../../shipshape/docs/aws-deployment.md), and [operations](../../shipshape/docs/aws-operations.md)
  before infrastructure work. Treat reported cloud checks as narrower than production validation.

## Exceptions

### Go dependencies

- Approved Go dependencies: AWS SDK v2 for DynamoDB, SES, and SSM;
  `aws-lambda-go` for the Lambda runtime; `aws-lambda-go-api-proxy` for adapting
  HTTP API payload-v2 events to `net/http`; `httpsnoop` for capturing HTTP responses
  while preserving optional `ResponseWriter` interfaces. New dependencies still need approval.

### Tools and images

Approved for local development, testing, builds, and infrastructure; none are browser
runtime dependencies. Version changes or additions need approval.

- Terraform `1.17.1`, downloaded and checksum-verified by `scripts/terraform.sh`, and
  the HashiCorp AWS provider `~> 6.0`, locked by each root's `.terraform.lock.hcl`.
- Container images: `golang:1.26-alpine` and `alpine:3.23` for builds and runtime;
  digest-pinned `localstack/localstack:4.12.0` for local AWS emulation; digest-pinned
  `public.ecr.aws/lambda/provided:al2023` with RIE for the local Lambda smoke test.
- Node `22+` as a dev-only test runner. `web/package.json` declares no npm dependencies,
  and no npm install is needed.

### Local logging

- OTP warnings are permitted only for the local memory sender and explicit manual
  opt-in with local AWS. Everyday Compose development and automated functional runs
  disable local AWS logging; cloud mode rejects the opt-in. Automated tests never
  read codes from logs; use injected senders or the local SES inbox.

### Web and existing hosting

- Showboat uses deliberately designed palettes, not automatic light/dark variants.
  Maintain accessible contrast and visible focus in the chosen design.
- Approved dev tool: pinned standalone Biome on `PATH`, not the container image,
  so `make check` stays Docker-free. No browser runtime dependency.
- Defer Playwright until a real edition is available. Test critical browser
  behavior (direct links, session refresh, and logout), not styling or DOM structure.
- Local HTTPS uses the fixed Go preview proxy rather than nginx. Keep it local-only;
  forward edition requests to the app rather than implementing rendering in the proxy.
- Keep the old site's CloudFront cache, forwarding, and error fallback until a
  separately reviewed cutover. Showboat must preserve edition `404`s, keep
  authenticated responses out of shared caches, and never forward credentials
  to the static origin.
