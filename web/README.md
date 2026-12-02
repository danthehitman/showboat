# Showboat browser UI

Vanilla HTML/CSS/JS, no runtime libraries or bundler. Supports OTP sign-in,
refresh-persistent HttpOnly sessions, Account and logout. GitHub capabilities
are not implemented. Browser routes/UI have not been deployed to AWS.

## One development environment

From the repository root:

```sh
make up       # HTTPS UI + API + LocalStack, detached and health-checked
make logs     # Follow development logs
make unit-tests  # JavaScript + race-enabled Go unit tests
make down     # Stop the development environment
```

Startup requires Docker Compose, Make and OpenSSL. `make unit-tests` additionally uses
Node 22+ and Go 1.26+; no npm install is needed. The browser environment does not
require host Go: Compose builds the API/proxy. Frontend files are read-only bind
mounted; edit and refresh. Rerun `make up` after Go changes to rebuild the API.

Open **https://localhost:18443**. Startup creates a private, ignored self-signed
certificate/key in `.local/ui/`, without installing a CA or changing trust stores.
Accept its warning for **localhost only**. Use localhost consistently, not the IP.
The 30-day certificate is reused; if expired, stop and remove only the two
`localhost*.pem` files there, then rerun `make up`.

1. Sign in as **`dan@example.com`** (also configured: `danthehitman@gmail.com`).
2. Find the code in the local inbox: **http://127.0.0.1:4566/_aws/ses**.
   It is a JSON mailbox, not a real delivery; do not share codes or tokens.
3. Enter the code; Account displays your email and Log out.
4. Refresh: still signed in. Log out and refresh: signed out.

Local ports are fixed, not dynamically assigned:

| Host endpoint | Purpose | Container port |
| --- | --- | --- |
| `https://localhost:18443` | UI and same-origin browser API | 8443 |
| `http://127.0.0.1:18080` | Direct API for curl/Postman | 8080 |
| `http://127.0.0.1:4566` | LocalStack services/inbox | 4566 |

All published ports bind only to loopback. A conflict fails startup rather than
choosing a fallback port. Changing the browser port also requires changing its
configured Origin; use localhost consistently for cookie scope. Functional tests
publish no ports. No real AWS credentials, mail or resources are used. Development OTP logs are off by default;
the SES inbox is the source for codes.

The `showboat-dev` Compose project uses local-aws adapters, stable fixture HMAC
key and fake credentials. API restarts preserve sessions/OTPs while LocalStack
keeps running. **LocalStack restarts or `make down` lose emulator data**; no
emulator disk persistence is configured. A leftover browser cookie is rejected
and cleared when its session is gone. Browser/bearer logins still replace the
previous session per email.

`make functional-tests` is separate: it uses private-network `showboat-ft`
containers with no published ports, resets only its own fixtures, verifies actual
API-restart persistence, and cleans itself up on success/failure. It can run
alongside development without resetting your development session/inbox.
Use `make up` for daily browser work. `make ft-up` and `make ft-down` are for
manual inspection of the isolated [test stack](../shipshape/docs/functional-testing.md)
only; `make functional-tests` refuses to reset that stack while it exists.

## Browser contract

- `POST /api/browser/otp`: generic 202.
- `POST /api/browser/session`: Secure cookie + expiry JSON, never token JSON.
- `GET /api/browser/me`: cookie-only identity; no sliding expiry.
- `DELETE /api/browser/session`: revoke and clear cookie.

Writes require exact Origin plus `X-Showboat-Request: 1`. No CORS access.
Browser routes reject Authorization; bearer routes ignore cookies. Responses
are no-store. Cookie: `__Host-showboat_session`, Secure, HttpOnly, SameSite=Lax,
Path=/, no Domain, server-aligned expiry. No token in JS/browser storage.
Network errors offer retry, not assumed logout; failed logout warns that the
session may still be active. Confirmed logout/invalidity clears private UI state.
Closing a panel preserves form state; draft persistence on refresh is separate.

## Layout and code

- Grid: page rows `auto 1fr`, panel rows `auto minmax(0, 1fr) auto`.
- Flexbox: header/actions with gap and wrapping. Ordinary flow for editorial text.
- Native modal dialog: inert background, Escape, deliberate focus/return;
  `display: grid` only on `[open]`. Only panel body scrolls.
- Fluid capped panel width; no breakpoint, drag-resizing or animation system.
- Small provisional neutral CSS token set; palette/style guide still to discuss.

`main.js` wires `panel.js` and `auth.js`; `api.js` owns fetch options.
Render user/model data with textContent, not HTML injection. Native dialog support
is required for sign-in; public content remains readable without JavaScript.
The TLS proxy in `cmd/ui-dev` is local Compose tooling, not a production server;
it forwards only to the Compose API, serves only `web/`, and has no AWS clients.

## Verification

For `make format` and `make check`, put the standalone `biome` binary on `PATH`.
Download the asset for your OS and CPU from the [Biome release matching
`BIOME_VERSION` in the Makefile](https://github.com/biomejs/biome/releases), then
rename it `biome` and make it executable. Make checks the version and never
downloads it. No Docker or npm install is needed.
`make format` formats Go and the JS, CSS, and JSON files in `web/`. `make check`
verifies formatting, runs Biome's recommended lints, and runs the unit tests,
`go vet`, and `go build`, without editing source files.

`make unit-tests` covers JS request/state behavior and Go transport/security behavior without Biome.
`make functional-tests` covers SES/DynamoDB, isolation, logout and restart behavior;
`make lambda-smoke` separately covers Lambda packaging. Tests are outside production
files. A one-off real Firefox HTTPS check also passed full OTP/refresh/logout,
HttpOnly/Secure/SameSite, CSRF rejection and bearer isolation, using emulator inbox
codes, not application logs. It is not a committed cross-browser test harness.
Safari/Chromium and assistive-technology checks remain open.

See [product design](../docs/showboat-ui-and-shipshape.md) and
[session/hosting direction](../docs/browser-sessions-and-hosting.md).
