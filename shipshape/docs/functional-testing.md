# Local functional testing

## Tools and commands

Requires Docker Engine, Docker Compose v2+ (`up --wait` support), and GNU Make.
Host Go is needed for unit tests, not the container functional suite. Docker
Buildx is recommended; a legacy builder may work with a Compose warning.

From the repository root:

```sh
make up                # HTTPS UI + API + LocalStack development
make logs              # Follow development logs
make down              # Stop development
make unit-tests        # JavaScript + race-enabled Go unit tests
make ft-up             # Start only the functional-test API and emulator; no tests
make ft-down           # Remove the test stack and its fixtures
make functional-tests  # Start clean, run isolated tests, and clean up
```

Development (`showboat-dev`) publishes only loopback endpoints: UI
`https://localhost:18443`, API `http://127.0.0.1:18080`, inbox
`http://127.0.0.1:4566/_aws/ses`. See [UI development](../../web/README.md).

Functional tests (`showboat-ft`) publish **no ports**. The runner uses
`http://api:8080` and `http://localstack:4566` inside its own network. They can
run alongside development without port conflicts or deleting its data.

## Request logging

Use `make logs` while testing the development environment in Postman. Responses
include X-Request-ID for correlation. Successful health probes are debug-only;
use `SHIPSHAPE_LOG_LEVEL=debug make up` to include them. Other requests log at info.
No raw URLs, bodies, credentials, IPs, or user agents are recorded by this
middleware. See [HTTP observability](http-observability.md) for error handling,
log fields, privacy boundaries, and the development OTP logging exception.

## Environment lifecycle

Compose waits for LocalStack's ready hook to complete successfully before
starting the API. The hook idempotently creates `shipshape-ft-auth` (string
partition key `pk`, on-demand billing), enables TTL on `ttl`, and verifies the
fixture sender `shipshape@example.com`. The API checks the table and sender
identity before opening its listener. `/healthz` is process readiness, not a
continuous dependency-health check.

`make ft-up` leaves the test stack running for manual inspection on its own
network. For example, check the API from inside the stack:

```sh
docker compose -f compose.ft.yaml exec -T api wget -qO- http://127.0.0.1:8080/healthz
```

Use `make ft-down` when done; it removes the stack and discards its fixtures.
Do not run test-stack lifecycle commands concurrently.

`make functional-tests` refuses to run if the test project has any containers,
including stopped ones. It neither builds nor cleans up in that case; use
`make ft-down` to remove them when you are done. Otherwise it builds the runner,
clears leftover fixtures, and starts the same stack from clean state. It runs
HTTP tests, creates a private restart fixture, restarts the API, and verifies
persisted sessions and a pending OTP.

Tests use `-test.count=1`, bounded HTTP/polling timeouts, and separate fixture
emails. An EXIT trap removes FT containers, network and fixture volume on success
or failure. Make preserves test failures; it does not stop the development project.

LocalStack state is **ephemeral**: it survives an API restart, not removal or
restart of the emulator. No paid snapshot/persistence feature is enabled. The
named `ft-state` volume holds only the restart test's short-lived token/code
fixture, readable by UID 10001 with directory mode 0700 and file mode 0600.
Successful verification deletes it; the Make EXIT trap also removes its volume
on failure. The API and emulator never mount this volume.

## LocalStack version

Pinned to `localstack/localstack:4.12.0` and its image digest: the **community
edition**, which needs no LocalStack account or auth token. SES, DynamoDB, and
`GET /_aws/ses` message inspection work with it. It is a deliberate local-only
dependency, not a recommendation to deploy an old image publicly.

### What we verified (November 2026)

| Image | Without an auth token |
| --- | --- |
| `2026.10.6` / `latest` (calendar-versioned releases) | **Exits with code 55**, "License activation failed" |
| `4.14.0` (last semantic-versioned release) | Runs as the community edition. SES inbox returned HTTP 200 after a send with `EAGER_SERVICE_LOADING=1`. Our full suite has **not** been run on it. |
| `4.12.0` (current pin) | Runs; the full suite passes |

Starting with the end-of-March 2026 release LocalStack ships one image,
"LocalStack for AWS", whose auth token is mandatory. The **LocalStack web app
(Resource Browser) requires that licensed instance**, so it cannot connect to any
community image ("Could not connect to a licensed LocalStack instance").

### If we ever move to the current image

Decide these first; none is a drop-in bump:

- **Account and token.** The free **Hobby** plan is for non-commercial use and
  includes SES v1 and DynamoDB (what we use), but not SES v2 or IAM enforcement.
  Whether our use fits its terms is the owner's call. The token is a secret: pass
  it from the shell environment, never commit it, and have Compose fail clearly
  when it is unset.
- **Online at startup.** License activation contacts LocalStack's servers every
  start, so `make functional-tests` would fail offline.
- **Automation.** The docs steer primarily automated or shared use (such as CI) to
  sales under a fair-use policy; revisit before adding CI.
- **Re-verify everything:** the init hook, readiness check, `SERVICES`,
  `/_aws/ses`, and the full functional suite. Pin the new image by digest.

### Without the web app

Browse the inbox at `http://127.0.0.1:4566/_aws/ses` and use `awslocal` or the
AWS CLI with `--endpoint-url` for tables (see [user management](user-management.md)).
A bump to `4.14.0` is the only no-token upgrade verified to boot; it would still
need the full suite run before adopting.

References: https://docs.localstack.cloud/aws/licensing/ and
https://docs.localstack.cloud/aws/getting-started/auth-token/

## Isolation and credentials

- Dedicated `showboat-ft` project and bridge network. This is not an egress
  sandbox; containers can make external connections.
- FT publishes no host ports. The API binds its container interface for the
  test runner, while direct execution defaults to loopback. Only development
  publishes API and emulator ports, and only on `127.0.0.1`.
- API and runner are non-root with read-only root filesystems, dropped
  capabilities, and no-new-privileges. Only the runner's fixture volume is writable.
- LocalStack uses its vendor runtime defaults and a read-only ready-hook mount.
  No Docker socket, AWS profile, host credentials, or host source tree is mounted.
- The `local-aws` runtime requires explicit local HTTP endpoints, region, table,
  sender, and a stable OTP key. The AWS SDK gets hard-coded fake `test/test`
  credentials and explicit endpoints, never the default AWS credential chain.
- Compose's stable OTP key is a **public local fixture**, not a deployment secret.
  A real deployment needs managed secrets and a key rotation policy.
- Functional tests retrieve OTPs only through the emulator's developer API, never
  by scraping API logs or via a credential backdoor endpoint. Separately, FT Compose
  enables `SHIPSHAPE_DEV_LOG_OTP` for manual inspection; that log line is a
  convenience, not a test dependency. Both the local inbox and these logs
  contain credentials: do not expose them or publish
  them as test artifacts.
- FT auth-route IP limiting is explicitly 300 requests/minute so the suite can
  share one runner IP. Direct execution defaults to 30; neither disables limiting.

## Coverage

Tests live in `shipshape/api/test/functional/`, behind the `functional` build tag.
They use HTTP for application operations and the emulator for fixture inspection
and expiry setup. They do not import application internals.

The suite covers:

- Health, bearer challenges, forged credentials, cookie/query-token rejection
  on bearer routes.
- Opt-in browser routes: SES OTP delivery, cookie-only sign-in/identity/logout,
  secure cookie attributes, no token JSON, transport isolation and CSRF rejection.
  These Go emulator tests explicitly supply Cookie headers over HTTP; they do
  not claim to test browser cookie storage. See the [local HTTPS UI](../../web/README.md)
  for real browser evaluation.
- Content type, malformed/oversized JSON, unknown fields, and multiple objects.
- Generic OTP responses, SES-delivered sign-in, identity, replay rejection, logout.
- Session replacement and old-token rejection.
- Data-driven users: an account with no `USER#` record gets no code, a record
  admits it, and deleting the record revokes its session on the next request.
- Persisted credential digests, OTP request/attempt limits, and persisted expiry.
- Concurrent OTP consumption (one winner) and concurrent issuance (three sends).
- An actual API restart preserving an existing session and pending OTP, followed
  by replacement and logout after restart.

Expiry tests update only emulator fixture timestamps instead of sleeping five
minutes. Unit tests also cover exact time boundaries with an injected clock,
conditional-write retry behavior, configuration guards, and SDK request behavior.
Emulation does not prove AWS IAM, SES sandbox/domain verification/delivery,
production throttling, or every DynamoDB failure mode.

## Running tests

Use `make functional-tests` for the complete workflow, including restart phases.
Do not point destructive tests at the running development environment. The
isolated runner uses internal URLs and removes itself afterward. Use `make ft-up`
and `make ft-down` only to inspect the test environment, not for everyday development.

The restart tests skip during the main suite; Make invokes them explicitly with
`SHIPSHAPE_FT_PHASE=prepare` and `verify` around the restart. Both phases execute
and must pass in `make functional-tests`. Missing API/emulator URLs fail rather
than silently skipping ordinary functional tests. Never target shared or real
AWS environments. Repeated direct runs can exhaust persistent fixture budgets.

## Separate Lambda boundary checks

`make unit-tests` also exercises representative Lambda payload-v2 events.
`make lambda-smoke` independently checks the packaged bootstrap through AWS's
AL2023 Runtime Interface Emulator, in memory mode. It does not replace or extend
this full HTTP/SES/DynamoDB suite, require SAM, or enable LocalStack's Lambda
service. See [local Lambda verification](lambda-local.md).

## CI cleanup

`make functional-tests` cleans its project and volumes with an EXIT trap while
preserving failure status. A killed process or daemon failure may still need
cleanup with `make ft-down`. Use dedicated workspaces/daemons or
distinct project names for parallel jobs; no FT host ports are needed. Do not upload raw inbox contents, token fixtures, or
credential-containing diagnostics.
