# Shipshape architecture and security

## Current dependency direction

```text
cmd/server, cmd/lambda → shared cmd composition → application, infrastructure, web
web → core
application → core
infrastructure → core
```

Core owns authentication models, service contracts, storage contracts, and the
email delivery contract. Application owns policies. Infrastructure implements
storage and delivery. Web owns JSON, bearer-header parsing, HTTP errors,
and request-level limiting. The shared `cmd` package is the composition root for HTTP and Lambda entrypoints.

This adapts the `simple-api` layering without copying its unrelated resources,
binaries, credentials, or template scaffolding. Unlike its original service,
authentication returns identity only, not an automatic administrator grant.
Tests are intentionally included for this security-sensitive milestone.

### Core structure

```text
internal/core/
├── iface/
│   ├── auth_service.go        # Authentication use-case contract
│   ├── auth_store.go          # Atomic state and session storage contract
│   ├── email_sender.go        # OTP delivery contract
│   └── user_store.go          # Who may sign in (read-only lookup)
├── model/
│   ├── auth_model.go          # OTP and session state
│   ├── principal_model.go     # Authenticated identity
│   └── user_model.go          # An account permitted to sign in
└── apperror/
    └── errors.go              # Transport-independent application errors
```

Interfaces depend on core models, never on application, infrastructure, or web.
Implementations declare compile-time interface conformance. Core models carry
no JSON or storage tags; transport representations remain in DTOs. The error
package is `apperror` so it doesn't shadow the built-in `error` type.

### Service naming

Application services live in `internal/application/service/`. Use
`<name>_service.go`, `<Name>Service`, and `New<Name>Service`; matching tests live
in `test/unit/application/service/<name>_service_test.go`, separate from production
code. Authentication is implemented by
`service.AuthService` in `auth_service.go`, behind the `iface.AuthService`
contract. This follows the service naming used in `simple-api`.

### HTTP structure

```text
internal/web/
├── server.go                  # Compose routers and shared middleware
├── router/
│   ├── auth_router.go         # Route registration and auth handlers
│   └── health_router.go       # Public process-readiness route
├── dto/
│   ├── auth.go                # Named request/response types and validation
│   ├── error.go               # Shared error response shape
│   └── health.go              # Process-readiness response
├── weberror/
│   └── errors.go              # Public-safe transport errors and HTTP mapping
├── lambda/
│   └── handler.go             # Payload-v2 Lambda event/HTTP conversion
├── middleware/
│   ├── guard.go               # Response headers and IP limiting
│   ├── error_handler.go       # AppHandler adaptation and centralized responses
│   ├── request_context.go     # Request ID/logger and trusted route context
│   ├── request_logger.go      # Safe completion logs around the whole chain
│   └── response_capture.go    # Status/body-byte and writer-interface preservation
└── utils/
    ├── json.go                # Strict JSON decoding and response writing
    └── bearer_token.go        # Authorization header credential extraction
```

Runtime settings and fail-closed validation live in `internal/config/config.go`,
outside the web layer; only `cmd/` imports them.

Routers depend on core service contracts, not concrete application services.
DTOs own JSON tags and transport-format validation; application policy remains
in the application layer. Middleware applies shared HTTP protections without
owning authentication use cases. Add future resource routers and DTOs to these
packages and compose their registrations in `server.go`.

Routes use error-returning AppHandlers wrapped by the central ErrorHandler.
JSON decoding returns public-safe typed errors; raw dependency messages never
become HTTP error bodies or request/error log fields. RequestLogger surrounds
the guard and mux, adds a generated X-Request-ID, and correlates handler errors.
Known route patterns—not raw URLs—are logged. Successful health probes are
DEBUG-only; other requests are INFO by default. See
[HTTP observability](http-observability.md) for fields, privacy, ordering, writer
semantics, and unchanged panic/404/405 behavior.

### Test structure

All tests are separate from production code:

```text
test/
├── unit/
│   ├── application/service/   # Policies and optimistic-retry regressions
│   ├── cmd/                   # Provider selection/wiring and fail-closed behavior
│   ├── config/                # Runtime settings validation
│   ├── infrastructure/        # AWS SDK adapter request/error behavior
│   └── web/
│       ├── server_test.go
│       ├── observability_test.go
│       ├── middleware/         # Logging, mapping, streaming interface behavior
│       ├── dto/auth_test.go
│       └── utils/bearer_token_test.go
└── functional/               # HTTP, emulator, concurrency, restart phases
```

Unit tests import production packages and exercise public contracts. The auth
service receives its clock explicitly (`time.Now` in production), allowing
expiry tests without accessing private fields. Configuration validation lives
in `internal/config`, which only `cmd/` imports. In-process HTTP tests remain
in the unit tree; externally hosted HTTP tests use the functional build tag.

### Lambda entrypoint

`cmd/server` and `cmd/lambda` use the same `cmd.ComposeHandler` and service
providers. Lambda initializes dependencies once, then adapts payload-v2 events
through `internal/web/lambda` using `httpadapter.NewV2`. RawPath is preserved;
there is no dependency on a proxy path parameter. V1 and ALB events are rejected.

Unit tests exercise representative HTTP API and Function URL event shapes,
headers, paths, queries, bodies, context, and response encoding. A separate
Linux/amd64 AL2023/RIE smoke test invokes the packaged bootstrap in memory mode
without duplicating the SES/DynamoDB suite. It is local-only and not cloud
validation. See [local Lambda verification](lambda-local.md).

## AWS adapter design

### Service providers

Dependencies are wired by hand with constructor injection, in the composition
root (`cmd/`). There is no DI container. One `ServiceProvider` exists per
environment, and each wires its dependencies in straight-line code:

```text
cmd/
├── service_provider.go            # ServiceProvider interface + the ONLY backend switch
├── memory_service_provider.go     # memory: in-process store, OTPs logged
├── local_aws_service_provider.go  # local-aws: LocalStack, fake credentials, explicit endpoints
├── aws_service_provider.go        # aws: Lambda role credentials, SSM key, real endpoints
├── aws_adapters.go                # helpers shared by the AWS providers (take clients, not config)
└── handler_factory.go             # ComposeHandler (select + build); BuildHandler (pure wiring)
```

`NewServiceProvider` selects by `config.Backend*` and never falls back: an
unready table or unverified sender fails startup rather than downgrading to
memory or another endpoint. Providers contain no backend branching; the two AWS
providers share helpers that receive already-built clients, so which endpoint and
credentials a client uses is decided only by the provider that built it. A new
environment is a new provider. `BuildHandler` takes service interfaces and does no
I/O, so handler tests need no provider. Unit tests exercise the memory and
local-aws providers (against a fake endpoint) and the no-fallback behavior; the
real-AWS provider is deliberately never constructed in unit tests.

### Backend behavior

Memory uses the local store/log sender. Local AWS mode uses static fake
credentials and validated emulator endpoints, never the default credential chain.
Cloud mode uses execution-role credentials, standard regional endpoints with
configured overrides disabled, and a cold-start SecureString HMAC key load.
Neither AWS mode falls back to another backend on failure. Both check table
readiness and sender identity before accepting invocations/requests.

The AWS runtime and application Terraform stack are deployed, including the
separately created SSM key and new API DNS record. On 2026-11-09 the operator
verified real health, email OTP sign-in, `/api/me`, logout and revoked-token
rejection. This is not proof of all failure cases or future authorization paths.
See [AWS deployment](aws-deployment.md), [inventory](aws-inventory.md), and the
[operations runbook](aws-operations.md), including the SES permission trade-off.

Implementations live in `infrastructure/dynamodb/auth_store.go` and
`infrastructure/email/ses/ses_sender.go`. Runtime key loading is in
`infrastructure/parameterstore/otp_key.go`. Core contracts and models remain
free of SDK types. Infrastructure records own DynamoDB tags.

### DynamoDB schema and concurrency

A single table has string partition key `pk` and TTL attribute `ttl`:

- `OTP#<email>`: keyed digest, expiry, attempt/request history, and version.
- `SESSION#<email>`: the user's current session digest and expiration.
- `TOKEN#<digest hex>`: digest-to-email lookup with expiration.
- `USER#<email>`: a user record. Its existence is what admits an account; other
  attributes are ignored. These are application data edited outside Terraform
  (see [user management](user-management.md)); the service only ever reads them,
  with strongly consistent reads, so removal is immediate.

OTP updates use strongly consistent reads and conditional version writes, with
bounded jittered retries. A callback may run multiple times on fresh state;
captured issuance/verification results reset on every invocation. Only a
successfully committed transition may send a code or issue a session.

Session replacement transactionally writes the current session and token lookup.
Authentication reads both consistently and requires the token to match the user's
current digest. Replaced token lookups can remain until TTL cleanup, but cannot
authenticate. Revocation conditionally deletes the current record only if the
digest matches, then removes the lookup; logging out an old token cannot delete
a newer session. Revocation fails closed if lookup cleanup is interrupted.

TTL is asynchronous cleanup, never authorization. The service enforces expiry
regardless of whether DynamoDB has removed an item. OTP history is retained for
24 hours; session records use their expiration as TTL. The emulator survives API
restarts, but its own disk persistence is not configured or claimed.

## Credential handling

- OTPs use `crypto/rand` and six decimal digits; attempts and issuance are limited.
- OTP state stores HMAC-SHA256(email + separator + code). Memory mode uses a
  random process key; local AWS mode requires a stable configured 32-byte key so
  pending codes survive API restarts. A plain hash is unsuitable for this small
  search space. Compose uses a public fixture key, not a deployment secret.
  Cloud mode reads a separately provisioned SecureString; neither its raw value
  nor its generation is managed by Terraform, and no raw key is in Lambda env.
- OTP verification and consumption are one atomic storage transition, preventing
  concurrent replay. Request-limit transitions are atomic too.
- Session tokens contain 32 random bytes, encoded as base64url. Only their SHA-256
  digests are stored. Bearer sign-in returns token/type/expiry in non-cacheable
  JSON and subsequent requests use Authorization. Opt-in `/api/browser/` routes
  instead set a host-only Secure/HttpOnly/SameSite=Lax cookie and return only
  expiry metadata. Browser routes reject Authorization; bearer routes ignore
  cookies. They share eligibility, storage, expiry and per-email replacement.
- Browser cookie transport is implemented locally, not enabled in the deployed
  Lambda. Credentials in query parameters and bodies never authenticate protected
  routes. The browser stores no credential in JavaScript storage.
- Local modes require explicit dev opt-in and default to loopback HTTP. Compose
  publishes only on host loopback. The separate cloud mode forbids dev mode and
  requires Lambda configuration; proposed API Gateway deployment uses HTTPS.
- Tokens remain opaque for now. JWTs, service audiences, and scoped credentials
  for agents/MCP are separate future decisions, not capabilities of these sessions.
- API request and response bodies are not logged. The memory-only development
  sender logs codes. The SES adapter does not log codes; its emulator inbox is
  still credential-bearing and must remain local.

## Trust boundaries

| Input or actor | Trusted for | Not trusted for |
| --- | --- | --- |
| Email code | Demonstrating access to an allowlisted mailbox once real delivery exists | GitHub authorization |
| Bearer session token | Looking up a verified identity | Implicit admin, service, or repository permissions |
| Future agent output | Proposing a structured plan | Authorizing or executing actions |
| Future repository/template content | Task data | Overriding policy or tool permissions |

Bearer routes require no Origin because credentials are explicitly supplied.
Browser writes require the exact configured HTTPS Origin and non-simple
`X-Showboat-Request: 1` header, including OTP/session creation and logout. Missing,
wrong or duplicate security headers fail closed, and Fetch Metadata provides
additional defense. No CORS permission is granted, so cross-origin scripts cannot
successfully preflight the custom header. JSON sign-in requires application/json.
SameSite is additional defense; HttpOnly reduces token reading, not XSS-driven
authenticated actions. See [browser session design](../../docs/browser-sessions-and-hosting.md)
and [local UI](../../web/README.md).

## Current limitations / deployment blockers

- Memory mode loses state on restart. Local AWS mode persists across API
  restarts in an ephemeral emulator; real AWS provisioning, IAM permissions,
  backups, operational durability, and production failure behavior are untested.
- A SecureString loader and explicit no-overwrite creation command now exist,
  but no cloud key was created. Rotation still needs a deliberate invalidation/
  rollout decision. Never reuse the FT key.
- Neither the local log sender nor the emulator inbox proves mailbox ownership.
  Existing verified SES identities were discovered in AWS; Shipshape delivery
  through those identities has not been tested or deployed.
- Real delivery needs failure handling and ordering: concurrent sends can arrive
  out of order and an older email may contain an already-replaced code. No
  transaction spans storage and delivery. Failed delivery currently leaves the
  issued state and rate-limit budget in place.
- Successful OTP consumption followed by failed session persistence requires a
  new OTP; the system fails closed rather than re-enabling a consumed code.
- Generic HTTP responses do not guarantee timing-based resistance to allowlist
  enumeration. Delivery is synchronous in this initial slice.
- The in-process IP limiter is not shared, does not prevent distributed abuse,
  and does not trust reverse proxies. Deployment needs explicit proxy handling,
  edge limits, and an observability/retention policy that excludes credentials.
- There is no email enrollment, recovery, MFA, account management, or permission
  management. Email OTP alone is not phishing-resistant authentication.
- No GitHub credentials, agent capabilities, tools, or generated-code execution
  exist yet. Those require separate permission and approval designs.

## Local functional verification

Root Make targets manage a non-root API and Go test runner plus pinned
LocalStack SES/DynamoDB on a dedicated bridge network. Initialization creates the
table/TTL and sender identity; startup verifies them. `/healthz` checks process
readiness, not continuous dependency health. Tests use HTTP for application
operations, inspect the emulator inbox for OTPs, and use DynamoDB for fixture
inspection/expiry setup. They never retrieve credentials from application logs.

The main suite covers successful authentication, replay, limits, expiry, session
replacement/revocation, and concurrent transitions. Separate phases preserve an
existing session and pending OTP across an actual API restart. The Make workflow
resets the entire FT environment before a run, leaves services up afterward,
and uses a private runner-only volume for temporary restart credentials.

See [functional testing](functional-testing.md) for commands, coverage, version
selection, isolation limits, and cleanup requirements.

## Next security boundary

A future GitHub executor must independently verify the signed-in user, their
access to the selected installation/repository, the exact approved plan, and
allowed file operations. Neither a model's decision nor a second review agent
can replace deterministic authorization. Approval must be invalidated whenever
the target or proposed content changes.
