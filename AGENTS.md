# Showboat Agent Instructions

These conventions apply throughout this repository. Component-level `AGENTS.md`
files may add language-specific guidance. Do not silently replace these patterns
with a different architecture; discuss proposed deviations with the user first.
Session continuation: [handoff](docs/agent/handoff.md). Product and operational
docs retain their existing layout; no prize-agent adoption has been performed.

## Project boundaries

- Showboat is a public portfolio evolving into a digital magazine, with a private
  engineering workbench; this source repository is private.
- UI and Shipshape feature direction is recorded in
  `docs/showboat-ui-and-shipshape.md`. Start with vanilla HTML/CSS/JS and zero
  runtime libraries; discuss additions. Browser session direction is agreed in
  `docs/browser-sessions-and-hosting.md`: host-only HttpOnly cookie on separate
  browser routes, preserving existing bearer routes. Cookie routes and exact
  Origin + custom-header CSRF checks are implemented locally, not deployed.
  Hosting migration and GitHub authorization still need review.
- `arkcolabs.com` is intended as public Showboat development, with authenticated
  and authorized private workbench/admin operations. Development is not private
  or security-relaxed. Future production has separate data, secrets and sessions;
  replacing existing apex hosting requires read-only discovery and approved cutover.
- Shipshape, under `shipshape/`, is the agent-assisted project bootstrapper.
- Do not involve employer repositories, code, credentials, or confidential data.
- Keep components in this repository unless a repository split is explicitly agreed.
- Never copy secrets, `.env` files, source-repository Git metadata, or build
  artifacts when adapting another project.

## Architecture: Go and Python

Use the layered architecture established in `simple-api`. Preserve these
responsibilities in both Go and Python, adapting language-specific syntax and
source roots rather than inventing a different architecture.

```text
composition root → application, infrastructure, transport, core
transport        → core contracts and models
application      → core contracts, models, and errors
infrastructure   → core contracts, models, and errors
core             → no outer layers
```

- **Core** owns domain/application models, service and external dependency
  interfaces, and transport-independent application errors.
- **Application services** implement use cases and policies. They depend on
  interfaces, not concrete storage, email, HTTP, or SDK implementations.
- **Infrastructure** implements storage and external-system contracts.
- **Transport** handles routing, DTO validation, authentication transport, and
  error mapping. HTTP transport lives in `web/`; other transports follow the same
  dependency direction.
- **Composition roots** construct concrete dependencies and inject them.
- Do not organize backend code into vertical feature slices without agreement.
- Do not put business policy in routers, DTOs, external clients, or middleware.

### Canonical Go layout

The current implementation is in `shipshape/api/`:

```text
cmd/                         # Composition root: service providers + handler assembly
├── server/                  # HTTP server entrypoint
└── lambda/                  # Lambda Runtime API entrypoint
internal/
├── core/
│   ├── iface/               # Service, repository, and external-client contracts
│   ├── model/               # Core models, without JSON/database tags
│   └── error/               # Application errors; import as coreerror
├── application/
│   └── service/             # Use-case implementations
├── infrastructure/          # Concrete storage and external-system adapters
└── web/
    ├── server.go            # Router and middleware composition only
    ├── router/              # Route registration and handlers
    ├── dto/                 # Named request/response types and validation
    ├── error/               # Public-safe transport errors and HTTP mapping
    ├── middleware/          # Shared HTTP protections and request context
    ├── config/              # Validated runtime settings
    ├── lambda/              # Payload-v2 event/HTTP adapter
    └── utils/               # Focused HTTP helpers, not business logic
```

### Naming and contracts

- Go services: `<name>_service.go`, `<Name>Service`, `New<Name>Service`.
- Service tests: `<name>_service_test.go` under `test/unit/application/service/`,
  never alongside production code.
- Routers: `<name>_router.go`, `<Name>Router`, with explicit route registration.
- Core models: descriptive types in `<name>_model.go` files.
- Put interfaces in separate, discoverable files under `core/iface/`, such as
  `auth_service.go`, `auth_store.go`, and `email_sender.go`.
- Use interfaces at service and external dependency boundaries. Keep them focused;
  do not add an interface for every helper or concrete data type.
- Constructors accept dependencies explicitly. Do not introduce globals, service
  locators, unused dependencies, or speculative compatibility parameters.
- Go implementations declare compile-time interface conformance.
- Pass `context.Context` through Go request-driven service and adapter operations.
- Use Go initialisms consistently: `ID`, `HTTP`, `URL`, `OTP`, `JWT`.
- DTOs own transport tags and format validation. Keep them separate from core
  models; do not use anonymous request/response structs in handlers.
- Shared credential parsing and JSON helpers belong in `web/utils/`, not on an
  unrelated router. Keep utilities narrowly scoped.

### HTTP handlers and observability

- Routers register error-returning `middleware.AppHandler` functions through
  `middleware.ErrorHandler`. Return errors before writing success; centralize
  status mapping rather than repeating router-specific fail helpers.
- HTTP error types/mapping live in `web/error` (import as weberror). Application
  errors remain in core; never add HTTP status codes or SDK types to core.
- DecodeJSON returns public-safe errors, not responses. WriteJSON returns write/
  encoding errors. Do not append an error document after a response has started.
- RequestLogger wraps the whole guard/mux chain, including early rejections.
  Generate a fresh server request ID, return X-Request-ID, and propagate its
  logger through context for transport-error correlation. Never trust caller IDs.
- Log only method, trusted route pattern, status, accepted body bytes, duration,
  request ID and outcome. No raw URLs/queries/path values, bodies, arbitrary
  headers, credentials, email addresses, IPs, user agents, or raw error messages.
- Mark routes at registered AppHandler boundaries; unknown paths, automatic
  redirects, and pre-routing failures must not fall back to raw paths.
- Successful health checks are debug-only; SHIPSHAPE_LOG_LEVEL defaults to info.
  Preserve optional writer interfaces and accurate status/byte capture. Do not
  silently add panic recovery, CORS, gzip, or routing normalization with logging.
- Development OTP warnings are an explicit exception: memory's log sender and
  local-aws's SHIPSHAPE_DEV_LOG_OTP opt-in. AWS must reject that opt-in.
  See `shipshape/docs/http-observability.md` for scope and tests.

### Browser UI and local preview

- UI lives in `web/`, with Node built-in unit tests in `web/test/unit/`;
  `make test` runs JS and Go unit tests without npm install. No runtime libraries
  or bundler yet. Everyday lifecycle is `make up`, `down`, `logs`; do not add
  targets for every UI/backend combination.
- `make up` starts the showboat-dev Compose project: local TLS static/proxy
  entrypoint, API and LocalStack with fake credentials. The proxy has a fixed
  Compose API upstream and no AWS clients. Ignored local certificates; no trust
  changes, insecure cookies or real AWS calls. Do not deploy this dev server.
- Never read OTPs from logs in automated tests; use injected senders in unit
  tests or LocalStack SES inspection in functional/browser checks. Terminal OTP
  viewing is a manual-only local-development convenience.
- Render user/model content as text, not HTML. Keep session/network failures
  distinct from confirmed logout and clear private state on confirmed invalidity.

### Python

Use the same `core/{iface,model,error}`, `application/service`, infrastructure,
and transport responsibilities inside the Python package. Do not copy Go's
`cmd/` or `internal/` mechanics merely to imitate its filesystem.

- Use snake_case module names, including `auth_service.py` for an auth service.
- Express core contracts with typed `typing.Protocol` interfaces where appropriate;
  use an ABC when runtime inheritance/enforcement is deliberately needed.
- Keep framework request/response models and SDK-specific types out of core.
- Wire concrete adapters at the entrypoint/composition root, not inside services.

### Rust

No Rust layout or trait convention is established yet. Preserve the architectural
intent, but do not mechanically reproduce Go packages, add traits for every type,
or choose an elaborate workspace. Propose a small idiomatic layout and explain
its tradeoffs with the user before establishing the Rust conventions.

## Security invariants

- Agents propose actions; trusted code independently authorizes and executes them.
- Authentication establishes identity, not administrator or GitHub permissions.
- Who may sign in: `SHIPSHAPE_ADMIN_EMAILS` are permanent break-glass administrators
  (never looked up, so a bad user-record edit or membership-lookup failure does
  not remove their eligibility); every other
  account needs a `USER#<email>` item, edited outside Terraform. Never add a
  recipient allowlist to Terraform/IAM, and never manage user items in Terraform
  (drift). A user-store error must fail closed for users but never block
  administrators' membership checks; removing a user must revoke their session
  on the next request. The safeguard does not bypass the shared auth store:
  administrators still need DynamoDB for OTP/session operations.
  Only accounts that pass the check may create OTP state. See
  `shipshape/docs/user-management.md`.
- Future GitHub actions must check user access, destination, allowed operations,
  and approval of the exact content. Changed plans invalidate approval.
- Do not introduce arbitrary shell execution or execution of generated code
  without an explicitly agreed isolation and permission design.
- Current deployed API authentication is **opaque bearer sessions**. Existing
  bearer routes return the token at sign-in and authenticate through Authorization;
  never add cookie fallback there or accept credentials from URLs. Local browser
  routes are cookie-only and opt-in via SHIPSHAPE_BROWSER_ORIGIN; they reject
  Authorization headers. Preserve host-only Secure/HttpOnly/SameSite cookies,
  exact Origin + X-Showboat-Request CSRF checks, no token JSON, no CORS and no-store.
  Cloud configuration has not enabled browser routes. See
  `docs/browser-sessions-and-hosting.md` before deployment.
- JWTs, MCP/service credentials, CORS and cross-site SSO require separate decisions.
  No auth tokens in browser JavaScript storage. User sessions are not automatically
  agent/service credentials. Revisit per-email session replacement before sharing
  the running auth service across sites.
- Preserve token digests, keyed OTP digests, atomic OTP consumption, expiration,
  revocation, attempt limits, rate limits, strict JSON, and no-store responses.
- Never log credentials. Explicit development OTP warnings are the sole current
  exception: memory delivery and opt-in local-aws delivery logging. Neither may
  be used in AWS deployment; the aws backend rejects SHIPSHAPE_DEV_LOG_OTP=true.
- The current server defaults to loopback and requires explicit development opt-in.
  Container functional tests explicitly bind the container interface, publish only
  on host loopback, and use a dedicated Compose network. Keep this isolated setup
  distinct from deployment. The operator deployed the AWS dev application and
  created its SSM key on 2026-11-09. Real-AWS health, OTP delivery, sign-in,
  `/api/me`, logout and revoked-token rejection passed. Do not infer every
  local test has been verified live, or claim blanket production readiness.
  The deployed SES identity wildcard is an accepted account/regional scope,
  not proven minimum privilege; see `shipshape/docs/aws-operations.md`.
  Do not create/update AWS resources without explicit plan review and approval.

### Local AWS integration

- `SHIPSHAPE_BACKEND=memory` uses local memory and logged OTPs; `local-aws`
  requires a validated local endpoint, region, existing auth table, verified SES
  sender, and stable 32-byte OTP HMAC key. These local modes still require dev
  opt-in; they must never use default AWS credentials/endpoints.
- Local SDK clients use explicit endpoints and static fake credentials, not the
  default AWS credential/profile chain. Never fall back to real AWS or memory
  when emulator configuration or readiness fails.
- SDK-specific types and persistence tags stay in infrastructure. Core owns
  `AuthStore` and `EmailSender` contracts, not AWS client types.
- DynamoDB OTP transitions use strongly consistent reads and version-conditional
  writes with bounded retries. Callbacks can be reapplied: reset any captured
  result each time, and never perform side effects inside a transition.
- Session replacement is transactional. Revocation must not delete a newer
  session when presented an older token. TTL is cleanup, not expiry enforcement.
- Compose's HMAC key is a public local fixture, not a production secret. Preserve
  its stability across API restarts; real deployment requires managed key rotation.
- LocalStack is pinned by version and digest to the tokenless community edition.
  Calendar-versioned images (2026.x, `latest`) require an auth token and an
  account, so never bump to them silently; follow "LocalStack version" in
  `shipshape/docs/functional-testing.md`. Never commit a token. Its inbox is
  credential-bearing and local-only.

### AWS deployment and cost discipline

- Terraform is the agreed deployment tool, under `shipshape/infra/terraform/`.
  Its nested AGENTS.md adds infrastructure rules; read it before changes there.
- Target personal account 961720441535, profile arkcolabs, us-east-1. Use existing
  arkcolabs.com zone/certificate/SES identity by reference, not ownership import.
- `aws` backend is explicitly separate from local emulation: requires Lambda,
  disables SDK endpoint overrides/dev mode, uses execution-role credentials, and
  loads a SecureString OTP key at startup. No memory/local fallback on failure.
- Raw secret values must not enter Terraform resources/data sources, state,
  plans, source, Lambda environment variables, or logs. Terraform knows only the
  parameter name; key creation is explicit and must not overwrite existing keys.
- New resources need Project/Environment/ManagedBy/Owner tags and a documented
  cost impact. Prefer on-demand services, existing DNS/certificates, short logs,
  no NAT/provisioned concurrency/new CMK unless justified. Alerts are not caps.
- Plan, bootstrap, apply, secret creation, DNS changes, state migration and
  destruction are distinct operations. Never apply automatically while testing.
  Read-only empty-state previews are initial design aids, not update/deploy plans.
- See `shipshape/docs/aws-deployment.md` and `aws-inventory.md` for approved target
  choices, ownership, guardrails, write operations, and deployment status;
  `shipshape/docs/aws-operations.md` covers routine releases and recovery.

### Service providers (dependency composition)

Dependencies are wired by hand with constructor injection; there is no DI
container, reflection, or service locator, and none should be added.

- A `ServiceProvider` builds the application services for **one environment**:
  `MemoryServiceProvider`, `LocalAWSServiceProvider`, `AWSServiceProvider`, each in
  `cmd/<name>_service_provider.go` with a `New<Name>ServiceProvider` constructor
  and compile-time interface conformance. Providers expose services through
  `Get<Name>Service()` getters.
- **Never branch on the backend inside a provider.** Wire dependencies in
  straight-line code. A new environment is a new provider, not a new `if`.
- `NewServiceProvider` holds the **only** backend switch. It returns an explicit
  `nil` on error (never a typed-nil provider) and never falls back to another
  backend: an unready dependency is a startup error.
- Shared helpers (`cmd/aws_adapters.go`) receive already-built clients, never
  `config.Config`, so they cannot branch on the environment. Endpoint, credential,
  and key decisions belong to the provider that builds the client.
- `ComposeHandler` selects a provider and builds the handler. `BuildHandler` is
  pure: service interfaces in, `http.Handler` out, no context/I/O/errors, so tests
  inject fakes without a provider.
- Backend names are `config.Backend*` constants. Keep one `Backend` selector; do
  not add per-dependency backend flags, which would allow unsafe mixed
  environments (for example real SES with an emulated table).
- Unit-test providers against a fake endpoint. **Never** construct `AWSServiceProvider`
  in a unit test: it uses the default credential chain and could reach a real
  account. Its safety rests on `config.Load` validation and a deployed smoke test.

### Lambda boundary

- HTTP and Lambda entrypoints share `cmd.ComposeHandler`; do not duplicate service
  construction or business routes in the Lambda entrypoint.
- Lambda transport supports HTTP API payload-v2 events, including Function
  URL-shaped events. Preserve RawPath; do not depend on a `{proxy+}` parameter
  or silently enable v1/ALB support without event/route tests.
- Keep event conversion tests in `test/unit/web/lambda/`. Keep the thin runtime
  smoke in `test/functional/lambda/`, selected by `functional && lambda_local`.
- `make lambda-smoke` invokes the Linux/amd64 bootstrap through AWS's bundled
  RIE in a pinned AL2023 image. It cleans up its separate Compose project;
  it must not reset the existing FT environment or require a Docker socket.
- The RIE image/entrypoint is local-only, not a production deployment artifact.
  `make lambda-zip` packages its shared bootstrap build stage for AWS without RIE.
  Memory mode is only a smoke-test backend, not shared Lambda session storage.
- See `shipshape/docs/lambda-local.md` for the exact scope and limitations. Do
  not equate emulator success with IAM, real API Gateway, or cloud validation.

## Test organization

Each component keeps tests separate from production code under `test/unit/`
and `test/functional/` (singular `test`). Unit subfolders mirror the relevant
production areas without duplicating the `internal/` prefix. This preference
also applies to Python; discuss Rust-specific constraints before choosing its
layout.

For the Go API:

```text
test/
├── unit/
│   ├── application/service/ # Service policy and state-transition tests
│   ├── cmd/                 # Service provider selection, wiring, no-fallback
│   └── web/                 # In-process HTTP tests; config/, dto/, utils/ below
└── functional/              # Black-box tests against the running API
```

- Go tests use external packages such as `service_test` and import production
  packages. Do not expose private state or add test-only accessors to relocate
  tests; inject real dependencies such as the clock explicitly instead.
- In-process handler/component tests belong in `test/unit/`; tests requiring a
  running external environment belong in `test/functional/`.
- `make test` runs JavaScript and Go unit suites; `make functional-tests` runs
  the isolated HTTP/SES/DynamoDB suite; `make lambda-smoke` checks the runtime.
- Plain `go test ./...` still discovers unit tests. For cross-package coverage,
  use `-coverpkg=./internal/...` rather than relying on default package coverage.

## Verification and maintenance

- Preserve existing behavior during structural refactors unless changes are agreed.
- Add/update tests for changed behavior. Test security failure paths and concurrent
  state transitions, not just successful flows.
- For Go changes, run from `shipshape/api/`:

  ```sh
  gofmt -w <changed Go files>
  go test -race ./...
  go vet ./...
  go build ./...
  ```

- Local functional tests use Go's `testing` package, Docker Compose, and root
  Make targets: `up`, `down`, `logs`, `test`, and isolated `functional-tests`.
  See `shipshape/docs/functional-testing.md`. Keep external tests behind the
  `functional` build tag, require an explicit test URL, and disable test caching.
  Tests must not read OTPs from application logs or add credential backdoor routes.
  `functional-tests` resets the entire FT environment/data before running, then
  executes separate prepare/restart/verify phases to prove persistent auth state.
  API/runner containers are non-root; LocalStack uses its vendor defaults. Do not
  mount a Docker socket or host credentials. Emulator state is ephemeral across
  emulator restarts; only API-restart persistence is currently claimed.
  Functional tests use private-network showboat-ft containers, with no published
  ports and automatic cleanup (including fixture volumes) on success/failure.
  They must not reset the separate showboat-dev environment. Clean up any other
  agent-started environments unless the user explicitly asks to keep them.
- Establish Python and Rust verification commands when those components exist;
  do not claim unconfigured checks have run.
- Run `git diff --check`. Clean up any servers or other processes started for tests.
- Keep READMEs and `shipshape/docs/architecture.md` aligned with actual behavior.
- Report changes, verification results, and remaining limitations concisely.
