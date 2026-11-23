# Browser sessions and Showboat hosting direction

Status: agreed direction, **not implemented**. The deployed API still uses
bearer authentication. This document does not authorize infrastructure changes.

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
  session, not a new session or an automatic extension of expiry. Exact cookie
  name and browser route contracts remain to be specified.
- Explicit CSRF protection on state-changing browser routes, including sign-in
  and logout. SameSite is defense-in-depth, not the only control. Choose the
  mechanism and test missing/invalid protections before implementation.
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

Read-only discovery succeeded after restoring the correct SSO identity. See the
[verified hosting map](arkcolabs-hosting-map.md) for current DNS, CloudFront/S3,
API domains, forwarding/cache settings and migration choices. No AWS resources
were changed; existing infrastructure ownership still requires review before
choosing a migration.

## Before coding

Resolve the browser route/cookie/CSRF contract, local HTTPS or development-only
cookie handling, actual serving topology and caching controls. Auth responses
must not be publicly cached; a shared CDN must not cache personalized API
responses or forward credentials to the static origin. Follow with implementation
and explicit bearer-versus-cookie, CSRF, expiry/revocation and cache-safety tests.
