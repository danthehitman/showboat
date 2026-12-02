# Browser sessions and Showboat hosting direction

Status: browser routes and local HTTPS UI implemented and verified locally.
The deployed API still uses bearer authentication; no browser routes or hosting
changes have been deployed. This document does not authorize infrastructure changes.

## Public development environment

Showboat will become the main public site at `https://arkcolabs.com`, replacing
its current simple-showcase presentation. Magazine content and the site shell
are public; workbench/admin operations require authentication and explicit
capability/operation authorization. Sign-in alone does not grant admin rights.

Development describes the environment's role and evolving features, not a
private network or relaxed security. Operate it with production discipline:
HTTPS, reviewed deployments, safe logging, recovery procedures and appropriate
security controls. Future production may use `arkcodesign.com` or `arkco.design`
with separate configuration, sessions, data and secrets. Domain selection is
not final. Shared source does not imply shared credentials or resources.

## Session decision

Refresh must preserve sign-in. Use the existing opaque server-side session
model with **two explicit transports**:

| Client | Credential transport |
| --- | --- |
| Browser UI | HttpOnly session cookie |
| curl, Postman, CLI | Existing explicit Authorization bearer token |

The intended browser interface uses separate browser authentication routes.
Those routes accept only their intended credential type; existing bearer
routes must not silently start accepting cookies. No cookie/header precedence
or fallback is needed. Browser session creation sets a cookie without returning
the token in JSON. Both interfaces retain server-side expiry, replacement and
revocation semantics; no JWT or refresh-token system is implied.

For the browser cookie:

- `Secure`, `HttpOnly`, host-only (no `Domain` attribute), `Path=/` and
  `SameSite=Lax`.
- Lifetime aligned with server session expiry; refresh restores the existing
  session, not a new session or an automatic extension of expiry. The cookie
  name is `__Host-showboat_session`; browser routes are specified below.
- Explicit CSRF protection on state-changing browser routes, including sign-in
  and logout: exact configured `Origin` plus `X-Showboat-Request: 1`. Cross-origin
  scripts require a successful preflight to send this non-simple header; the API
  grants no CORS permission. Missing, duplicate or mismatched headers fail closed.
  SameSite and Fetch Metadata checks are additional defenses, not the only control.
- Logout revokes server state and clears the cookie with matching scope.
- No auth token in JavaScript storage, URLs or rendered markup. HttpOnly limits
  credential reading, not XSS-driven authenticated actions; safe rendering and
  a deliberate content security policy remain important.

On refresh, query the browser identity/capability endpoint and rebuild navigation.
Expired/revoked sessions clear private UI state; network/server failures should
show a recoverable failure rather than being mistaken for confirmed logout.
Closing a panel preserves the active draft. **Authentication persistence does
not decide draft persistence**: reload/device recovery, retention and privacy
for drafts/conversations remain separate product decisions.

## Multiple sites later

Potential future sites include `arkcolabs.com`, `arkco.design`,
`arkcodesign.com`, `hitmalabs.com` and `danthehitman.com`. They need not share a
running authentication system even if common code is reused.

Each site should own a host-only browser session. Do not use parent-domain
cookies or cross-site bearer-token sharing to approximate SSO. Separate domains
cannot share one cookie. If SSO becomes a requirement, evaluate a standard
redirect/code-exchange protocol and central identity service separately.

The current service replaces the previous session **per email**, not per site.
Before a second application shares the same session store/service, explicitly
choose application-scoped or multiple-session semantics so signing into one
does not unexpectedly sign out another. Do not introduce that schema change now.

## Same-origin direction and migration

Intended browser-facing layout (not current routing):

```text
https://arkcolabs.com/       -> Showboat public UI
https://arkcolabs.com/api/…  -> browser-facing backend
```

Static UI and backend may use different infrastructure behind one HTTPS origin.
The existing `shipshape-api.arkcolabs.com` bearer interface can remain available.
Origin routing, browser paths and deployment topology require review; no CORS,
proxy or API path rewriting is configured by this document.

Before choosing hosting or switching traffic:

1. Map existing DNS, certificates, CloudFront origins/behaviors, static storage,
   API mappings and ownership. Inspect configuration without reading private
   bucket contents or credential values.
2. Explain which resources would be reused/created/changed, costs and rollback.
   Prepare and verify Showboat before the traffic switch.
3. Review and approve the cutover independently of application deployment. Keep
   the old deployment intact initially; changing traffic does not delete its
   application or data.
4. Decide separately whether to retire simple-showcase/simple-api or move them
   to a subdomain. A move may involve certificates, hostname/path routing,
   API URLs, cookies/CORS and redirects—not merely a DNS edit.

See the [hosting map](arkcolabs-hosting-map.md) for DNS, CloudFront/S3, API domains
and forwarding/cache settings. The existing hosting is now managed in a separate
Showboat Terraform state with no infrastructure changes and a verified no-change
baseline. Reuse is chosen; actual routing/asset changes still require a separate
reviewed plan. See [hosting ownership](showboat-hosting-adoption.md).

## Implemented local contract

Browser routes are opt-in through `SHIPSHAPE_BROWSER_ORIGIN`, an exact HTTPS
origin without a path, credentials, query, fragment or explicit default port.
Unset means disabled. The existing Lambda configuration does not set it yet.

| Route | Result |
| --- | --- |
| `POST /api/browser/otp` | Generic 202; shares OTP issuance rules |
| `POST /api/browser/session` | Secure cookie + expiry metadata; never token JSON |
| `GET /api/browser/me` | Cookie-only identity; clears invalid cookie on 401 |
| `DELETE /api/browser/session` | Revoke and clear cookie on success |

Browser routes reject Authorization headers rather than choosing a credential
precedence. Bearer routes continue ignoring cookies. Dependency failures do not
clear a potentially valid cookie. All responses have `Cache-Control: no-store`.
Browser routes do not advertise a Bearer challenge on 401.

`make up` starts the standard showboat-dev Compose environment: static HTTPS
UI/proxy at `https://localhost:18443`, API and LocalStack. The local proxy serves
only the UI directory and forwards to the fixed Compose API; it has no AWS SDK
clients. Certificates are ignored and self-signed; no insecure-cookie exception
or trust-store installation. Codes are in the local SES inbox, not real email.
`make down`, `logs` and `test` complete the everyday workflow. Destructive tests
use a separate private-network project. See [UI usage](../web/README.md).

## Before cloud deployment

Review actual serving topology, forwarding, paths, caching and CSRF policies;
local success does not validate CloudFront/API Gateway behavior. Auth responses
must not be publicly cached and credentials must not reach the static origin.
Tests for bearer-versus-cookie isolation, CSRF, expiry/revocation and local browser
refresh/logout pass; live CDN behavior requires a separately approved plan and
post-deployment checks.
