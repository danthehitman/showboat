# Shipshape API

Go authentication foundation following `simple-api`'s layered architecture.
Requires Go 1.26. Uses AWS SDK for Go v2 for SES and DynamoDB; versions are pinned
in `go.mod`/`go.sum`. The local module name `shipshape` is not a public repository.

## Local browser sign-in

From the repository root, `make up` starts HTTPS UI, API and LocalStack together.
Open `https://localhost:18443`, accept the local-only self-signed certificate and
sign in as `dan@example.com`. Read the code at `http://127.0.0.1:4566/_aws/ses`.
No real email is sent. See the [UI guide](../../web/README.md) for refresh/logout and limitations.
Browser routes are separate from bearer routes and opt-in via
`SHIPSHAPE_BROWSER_ORIGIN`; current AWS configuration does not enable them.

## Recommended: local AWS emulation

From the repository root:

```sh
make up
make logs
make down
make functional-tests   # Separate project; auto-cleanup, safe alongside development
```

Compose starts SES/DynamoDB in pinned LocalStack, initializes the table and sender,
and starts the API with SDK adapters. No real AWS credentials, account, auth token,
or email delivery is needed. The inbox is an emulator, not an SMTP mailbox.

- API: `http://127.0.0.1:18080`
- LocalStack: `http://127.0.0.1:4566`
- Development user: `dan@example.com`; isolated FT identities are in compose.ft.yaml

Both ports are local-only. API sessions and pending OTPs survive **API** restarts.
The emulator is ephemeral; its state is lost when the emulator is restarted or
removed. Functional tests reset only their separate, unpublished-port project,
not the running development environment.

See [functional testing](../docs/functional-testing.md) for lifecycle, coverage,
restart phases, LocalStack version selection, and security details.

## Lightweight memory development

Without containers:

```sh
cd shipshape/api
SHIPSHAPE_DEV=true \
SHIPSHAPE_ADMIN_EMAILS=you@example.com \
go run ./cmd/server
```

This defaults to `127.0.0.1:8080`, memory storage, and **logged OTPs**, not SES.
State and the random OTP key disappear on restart. Never deploy this mode or
share its logs. No `.env` file is read automatically. `SHIPSHAPE_DEV=true` is
required in local modes; every runtime requires at least one valid permanent administrator
(`SHIPSHAPE_ADMIN_EMAILS`). Other accounts are `USER#<email>` items in the auth table; see
[user management](../docs/user-management.md).

## Try the Compose API

```sh
curl -i http://127.0.0.1:18080/api/me  # 401

curl -i -X POST http://127.0.0.1:18080/auth/otp \
  -H 'Content-Type: application/json' \
  -d '{"email":"dan@example.com"}'
```

Development OTP logs are disabled in the standard environment. The local-only
logging opt-in remains available internally; AWS mode rejects it.

Inspect the **local** SES inbox at `http://127.0.0.1:4566/_aws/ses`. Select the
latest message whose `Destination.ToAddresses` contains `dan@example.com`,
and copy the six-digit code from `Body.text_part`. The inbox contains credentials;
do not expose it or share its contents. With `jq`, capture the session token:

```sh
TOKEN=$(curl -fsS -X POST http://127.0.0.1:18080/auth/session \
  -H 'Content-Type: application/json' \
  -d '{"email":"dan@example.com","otp":"123456"}' | jq -er '.token')

curl -i http://127.0.0.1:18080/api/me -H "Authorization: Bearer $TOKEN"
curl -i -X DELETE http://127.0.0.1:18080/auth/session -H "Authorization: Bearer $TOKEN"
curl -i http://127.0.0.1:18080/api/me -H "Authorization: Bearer $TOKEN"  # 401
unset TOKEN
```

Sign-in returns `token`, `token_type` (`Bearer`), and `expires_at`. In Postman,
copy `token` into Authorization → Bearer Token. Never commit tokens, log them,
put them in URLs, or export them in shared collections. Shell-expanded headers
can be visible to local process-inspection tools; these examples are local-only.

For these bearer routes only Authorization authenticates; cookies/URL tokens are
ignored and no cookie is set. Separate browser routes use HttpOnly cookies with
Origin/custom-header CSRF checks. Neither transport grants cross-origin access. JSON must use application/json, contain no unknown
fields, and be at most 4 KiB. Responses have `Cache-Control: no-store`.

## Request logs and Postman correlation

Every request reaching the application handler receives a generated `X-Request-ID`
response header. Use that ID
to find completion and related handler-error logs:

```sh
make up
make logs
```

Logs include method, matched route pattern, status, body byte count, duration,
and request ID—never credentials, bodies, raw URLs, IPs, or arbitrary headers.
Successful health probes are debug-only. Enable them locally with
`SHIPSHAPE_LOG_LEVEL=debug make up`; default is info. Both HTTP and Lambda use
the same middleware. Error-returning handlers now share centralized mapping;
existing auth/validation response bodies and statuses are unchanged.
See [HTTP logging and error handling](../docs/http-observability.md).

## Routes and policy

| Method | Route | Result |
| --- | --- | --- |
| GET | `/healthz` | Public process readiness; 200 |
| POST | `/auth/otp` | Generic 202 for syntactically valid emails |
| POST | `/auth/session` | Email + OTP → bearer token JSON; 201 |
| GET | `/api/me` | Authenticated email; otherwise 401 |
| DELETE | `/auth/session` | Revoke presented session; 204 |

Codes expire after five minutes. Three sends per email are allowed in a rolling
five-minute window; a new code replaces the old code. Five wrong attempts
invalidate the current code. Sessions last 24 hours. New sign-in revokes the
previous session for that email. Raw tokens are returned only at sign-in; stores
hold SHA-256 token digests and keyed OTP digests. Tokens are opaque, not JWTs.

Auth-route IP limiting defaults to 30 requests/minute, bounded and process-local.
Compose explicitly uses 300 for the test runner's shared IP. The supported
`SHIPSHAPE_AUTH_REQUESTS_PER_MINUTE` range is 1–1000. Forwarded-IP headers are
not trusted; deployment requires an explicit proxy/edge-limit design.

## Runtime configuration

| Variable | Purpose |
| --- | --- |
| `SHIPSHAPE_DEV` | Required `true` for local modes; must be unset/false for aws |
| `SHIPSHAPE_LOG_LEVEL` | debug/info/warn/error; default info; successful health logs at debug |
| `SHIPSHAPE_DEV_LOG_OTP` | Opt in to logging successful local SES deliveries; default false, disabled in automated FT, forbidden true in aws |
| `SHIPSHAPE_ADMIN_EMAILS` | Permanent administrators (comma-separated, at least one). They need no user record, so they cannot be locked out by a table edit. Everyone else is a `USER#` item. |
| `SHIPSHAPE_BROWSER_ORIGIN` | Optional exact HTTPS origin (no trailing slash); enables cookie-only `/api/browser/…` routes with Origin/custom-header CSRF protection; default disabled |
| `SHIPSHAPE_LISTEN_ADDR` | Default `127.0.0.1:8080`; explicit container override `0.0.0.0:8080` |
| `SHIPSHAPE_AUTH_REQUESTS_PER_MINUTE` | Auth-route IP limit; default 30 |
| `SHIPSHAPE_BACKEND` | `memory` (default), `local-aws`, or explicit Lambda-only `aws` |
| `SHIPSHAPE_AWS_ENDPOINT` | Required in local-aws; HTTP port 4566 on localstack/localhost/127.0.0.1 only |
| `AWS_REGION` | Required for AWS adapters; Compose sets it and Lambda supplies it |
| `SHIPSHAPE_AUTH_TABLE` | Required existing table; Compose uses shipshape-ft-auth |
| `SHIPSHAPE_EMAIL_FROM` | Required verified sender; Compose uses shipshape@example.com |
| `SHIPSHAPE_OTP_KEY` | Stable 32-byte hex fixture key for local-aws only; forbidden in aws |
| `SHIPSHAPE_SES_IDENTITY` | aws: verified sender address or domain matching EMAIL_FROM |
| `SHIPSHAPE_OTP_KEY_PARAMETER` | aws: absolute SecureString parameter name; never the value |
| `AWS_IGNORE_CONFIGURED_ENDPOINT_URLS` | aws: must be true; endpoint overrides are forbidden |

Local AWS mode supplies static fake `test/test` credentials directly to the SDK
and never consults the normal AWS credential chain. Missing/remote endpoints,
missing keys, unavailable tables, and unverified senders fail startup; there is
no fallback to memory or real AWS. Compose's HMAC key is a public fixture, not a
secret suitable for deployment.

## Verify

```sh
# Repository root:
make format              # Format Go and web sources
make unit-tests          # JavaScript + race-enabled Go unit tests
make check               # Verify formatting, lint web, run unit tests, vet/build Go
make functional-tests    # Automatic isolated cleanup

# Optional coverage, from shipshape/api:
go test -race -coverpkg=./internal/... -coverprofile=coverage.out ./test/unit/...
```

Formatting and checks use [standalone Biome](../../web/README.md#verification) for web files.
All tests are under `test/unit/` or `test/functional/`, never beside production
code. Ordinary `go test ./...` excludes external tests via the functional tag.

## Thin Lambda verification

`cmd/lambda` shares the HTTP server's dependency composition and routes. Unit
tests cover API Gateway payload-v2 conversion. Independently run:

```sh
make lambda-build   # Build local Linux/amd64 AL2023/RIE image
make lambda-smoke   # Invoke packaged bootstrap; clean up afterward
```

These use AWS's bundled Runtime Interface Emulator directly—no SAM installation,
LocalStack Lambda service, cloud access, or Docker socket mount. The smoke uses
memory mode and does not duplicate the SES/DynamoDB suite. It does not validate
IAM or deployed API Gateway behavior, and the RIE image is not a deployment image.
See [local Lambda verification](../docs/lambda-local.md).

## AWS development deployment (bootstrap only)

Terraform roots under `shipshape/infra/terraform/` propose dedicated Shipshape
resources, reusing existing DNS/certificate/SES identity by reference. The cloud
backend loads a SecureString HMAC key and execution-role credentials, with no
local fallback. `make lambda-zip` packages the bootstrap without the RIE entrypoint.

```sh
make tf-check             # Mock-provider validation; no AWS resources created
make aws-bootstrap-plan   # Read-only plan for a private state bucket
make aws-preview          # Read-only empty-state app preview; not for updates
```

See [AWS deployment](../docs/aws-deployment.md) before any apply/secret creation.
The state bucket, application, OTP key and DNS record are deployed. On 2026-11-09
the operator confirmed real health, email OTP sign-in, `/api/me`, logout and
revoked-token rejection. LocalStack alone cannot validate cloud IAM/delivery;
this is not a blanket production-readiness claim. For routine updates use
`make aws-plan`, review, then explicitly approve `make aws-apply`; do not rerun
bootstrap/key creation or use the empty-state preview on this deployment.
See the [operations runbook](../docs/aws-operations.md) for diagnosis, recovery
and the accepted SES scope, and [architecture](../docs/architecture.md).
