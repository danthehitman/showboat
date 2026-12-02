<!-- prize-agent: stacks/web.md @ 406cfed -->
# Web (vanilla)

Use plain HTML, CSS, and JavaScript ES modules, without a client framework or required bundler. Browser API calls are same-origin JSON. Follow the [architecture](../architecture.md) and [testing](../testing.md) guides.

## Choose how navigation works

- **Document-first:** Each URL returns its own HTML document. The browser handles navigation, history, and scrolling. Documents may be handwritten, generated at publish time, or rendered by the server on request from application data. Prefer this for publishing and other content that should be readable without JavaScript. Use ordinary links; add JavaScript where it improves an interaction, not to recreate document navigation. Unavailable documents return a real 404.
- **Client-routed (SPA):** The server returns a shell and browser code renders screens and owns in-app navigation. Choose it when users need to move among screens while preserving substantial in-progress UI state. Deep links and refresh must still work.
- One app can use both, with an explicit boundary: for example, public documents and a client-routed editor under a dedicated path. Choose per workflow; do not add two routers for the same pages. The shared accessibility and security rules apply to both.

## Layout
Keep assets and templates with their owning delivery code. A document-first UI doesn't need a client router, screen modules, or a client-side provider just to serve HTML. Example for a larger client-routed UI:
```
web/
  index.html            # app shell; loads /js/app.js as a module
  css/reset.css tokens.css base.css layout.css components/<name>.css
  js/app.js             # boot: provider, router, shell
  js/provider.js        # builds API clients (real or fake)
  js/lib/               # dom.js (el), router.js, store.js, http.js: generic, no app knowledge
  js/api/<resource>.js  # one client per backend resource
  js/views/<name>.js    # one screen per route: mount() -> unmount()
  js/components/<name>.js
  vendor/<lib>@<ver>/   # approved third-party only
  test/unit/            # node --test
```
- Native ES modules; absolute paths (`/js/...`); `.js` extensions; import map for vendor.
- Named exports only; no globals; one concept per module; `kebab-case.js`.
- Evergreen browsers, modern JS, no transpiling or polyfills.

## Rendering
- Native elements first: `<dialog>` + `showModal()`, `<details>`, native form validation. Controls stay hidden until their JS is ready.
- For document-first pages, render semantic HTML and attach behavior to existing markup. Templates must escape data in context; do not mark untrusted content as safe HTML. Server-rendered routes use application services, not repositories or SDKs directly from templates.
- For JS-rendered content, use text nodes (e.g. `el(tag, props, ...children)` in `lib/dom.js`). Never `innerHTML` with data; clear with `replaceChildren()`.

### Client-rendered screens
- Components: plain functions returning an element for static pieces (`card`, `table`); `{ element, update(data) }` factories for pieces updated in place. Data in, callbacks out; components never change state.
- Screens: `mount(container, deps)` returns `unmount()`. One `AbortController` per mount cancels fetches, listeners, and subscriptions.
- One-way flow: event → callback → `store.set()` → subscribers → `update()`. Stores (`get/set/subscribe`) only for shared or complex state; a store for cross-screen state is created in `app.js` and injected.
- Re-render by default; targeted updates for inputs, forms, and anything focused.
- Lazy-load screen modules with `import()`.

## Client-side routing
When a workflow needs client routing, use the History API in `lib/router.js`.
- Path patterns with params (`/things/:id`) → screens; unknown paths → in-app not-found view.
- Plain `<a href>`; one delegated handler intercepts same-origin clicks (skips modifier keys, `target`, `download`, `rel=external`). `navigate(path)` → `pushState`; `popstate` for back/forward.
- View state in the query string; filter/sort changes use `replaceState`.
- Per navigation: update `document.title`, move focus to the main heading, reset scroll on push, restore it on back.
- The router calls the current screen's `unmount()` before mounting the next.

## Data
- `lib/http.js`: JSON in and out; every call has a timeout (`AbortSignal.any([signal, AbortSignal.timeout(ms)])`); non-2xx throws `ApiError(status, code, message)` parsed from the backend error DTO.
- Where JS needs application data, keep API URLs out of views. For larger UIs, build `api/<resource>.js` clients once in `provider.js`; use a fake provider for demos and tests.
- Interactive screens handle loading, empty, error, and data. Independent sources fail independently.
- Live data: polling by default (tied to the screen lifecycle, paused while the tab is hidden, backoff on errors); SSE for server push; WebSocket only for two-way streams.

## CSS
- Plain modern CSS: nesting, custom properties, `@layer reset, tokens, base, layout, components, utilities;`, `:has()`, container queries. No preprocessor or CSS framework.
- Tokens (color, spacing, radius, font, shadow) in `tokens.css`; components use tokens only.
- One root class per component with nested selectors; no IDs for styling.
- Grid for the page and anything aligned in two directions (shell, card grids, forms); flex inside components; spacing via `gap`.
- Light and dark from the start (`prefers-color-scheme`, `[data-theme]`). Mobile-first.
- Accessibility: `:focus-visible` styles, `prefers-reduced-motion`, WCAG AA contrast.
- No inline `style=`; dynamic values via `style.setProperty("--x", v)`.

## Third-party libraries
- Only focused libraries for genuinely hard problems (charts, graph layout, maps, editors). Never UI, rendering, state, or CSS frameworks.
- Vendored ES module build in `vendor/<lib>@<ver>/`; source URL and SHA-256 recorded in `vendor/README.md`; `make vendor-verify`. Never a runtime CDN.
- Each library is a project Exception; wrapped in one module (`components/chart.js`).

## Serving
- Keep documents, assets, and browser APIs on the same origin. Route document requests to static files or the app's HTML handlers, and `/api/` to the API. No CORS. Do not forward credentials to static origins.
- Default static hosts: nginx (unprivileged, non-root, read-only rootfs) in Kubernetes/Compose; S3 (private, OAC) + CloudFront on AWS. The application can serve on-request documents itself; a separate frontend deployable is not required.
- Use an SPA shell fallback only for the client-routed URL space. Missing documents outside it, missing assets, and unknown API routes must keep their real status codes; never use global CloudFront custom error responses as an SPA fallback.
- Cache public HTML and assets according to their update strategy. Default to `no-cache` + ETag for unversioned static HTML, JS, and CSS; `/vendor/<lib>@<ver>/` is `immutable`, max-age one year. Private pages and auth responses are `no-store` and never shared-cached.
- Compression on; server version hidden.

## Security
- Headers: CSP `default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'; require-trusted-types-for 'script'`; `X-Content-Type-Options: nosniff`; `Referrer-Policy: strict-origin-when-cross-origin`; minimal `Permissions-Policy`; HSTS at the TLS edge.
- No inline scripts, inline styles, or `eval`.
- Auth: the backend handles login (OTP, OIDC, ...). Browsers get an opaque server-side session in `__Host-<app>_session` (`Secure; HttpOnly; Path=/; SameSite=Lax`), aligned with the server's expiry, revocable; logout clears it. No JWTs or refresh tokens. No token in JS storage, URLs, or markup.
- CSRF on every state-changing browser route, including sign-in and logout: exact `Origin` match plus a custom header (`X-<App>-Request: 1`), fail closed. SameSite and Fetch Metadata are additional layers.
- Bearer tokens only for non-browser clients, on separate routes; no cookie/bearer fallback.
- If JS owns account navigation, query the identity endpoint on load and update navigation. A 401 means signed out; a 403 means forbidden. Network or server errors show a recoverable error, never a logout.

## Tooling
- Biome (format + lint for JS, CSS, JSON) via its pinned container image.
- JSDoc on exports and component factories; `// @ts-check` in modules (editor only, no `tsc` gate).
- Unit: `node --test` for DOM-free modules (lib, stores, routing, API clients with a fake `fetch`). Node is a dev tool only; no npm dependencies.
- Functional: Playwright via its pinned container image against the compose stack; a few critical flows plus no CSP/Trusted Types violations.
- Make: `lint format unit-tests functional-tests ft-up ft-down check vendor-verify`. `check` verifies formatting and runs lint and unit tests. See the [testing guide](../testing.md) for the functional-test lifecycle.

## Approved dependencies
None at runtime. Dev, via pinned containers: Biome, Playwright. Node (dev tool, `node --test`).
