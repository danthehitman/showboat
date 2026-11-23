# arkcolabs.com: existing hosting map

Status: verified by read-only AWS configuration discovery after SSO access was
restored. No hosting, DNS, policies, objects or application resources changed.
No S3 object contents, application secrets or credential values were inspected.
This records existing infrastructure, not a migration plan authorized for apply.

## Traffic paths today

```text
arkcolabs.com / www.arkcolabs.com
  -> Route 53 A aliases
  -> CloudFront E29RTBON404Z16 (d37t8ej7d9tymm.cloudfront.net)
  -> S3 bucket arkcolabs.com (private, us-east-1)

simple-api.arkcolabs.com
  -> Route 53 CNAME
  -> API Gateway custom domain
  -> HTTP API bf1j11jtfb, $default stage
  -> Lambda simple-api

shipshape-api.arkcolabs.com
  -> Route 53 A alias
  -> API Gateway custom domain
  -> HTTP API 9oai79w753, $default stage
  -> Shipshape Lambda (separately deployed)
```

The apex and `www` share one distribution. There is no separate `/api` cache
behavior or API origin on that distribution: all paths currently select S3.
The static site's browser API calls were not inspected, so this does not
establish which API URL its JavaScript uses.

## Static hosting details

- Zone: `Z01953992E2PAU3LLNOL5` (`arkcolabs.com`).
- Distribution: enabled; aliases `arkcolabs.com`, `www.arkcolabs.com`.
- Viewer HTTP redirects to HTTPS; minimum TLS policy `TLSv1.2_2021`.
- CloudFront certificate: issued in us-east-1,
  `arn:aws:acm:us-east-1:961720441535:certificate/af445fd1-5315-4d76-be31-7bd7a6077465`,
  covers `arkcolabs.com` and `*.arkcolabs.com`.
- One origin: `arkcolabs.com.s3.amazonaws.com`, no origin path, Origin Access
  Control `E245K5EB32RQ86`. Bucket public access is fully blocked and its policy
  status reports nonpublic. Bucket policy contents were not reviewed here.
- Default root object: `index.html`; GET/HEAD only; compression enabled.
- S3 versioning call returned no Status: versioning is not currently enabled.
  Do not assume overwriting existing objects has a versioned rollback copy.
- CloudFront legacy logging is disabled and `WebACLId` is empty. These fields
  alone do not establish the status of every possible logging/security service.
- No CloudFront Function or Lambda@Edge associations on the default behavior.

### Existing policies requiring deliberate review

**Static caching:** managed `CachingOptimized`
(`658327ea-f89d-4fab-a63d-7e88639e58f6`). Default TTL 86,400 seconds, minimum 1,
maximum 31,536,000. Cookies, query strings and ordinary headers are not cache-key
inputs. These settings must not be used for personalized/auth API responses.

**Origin forwarding:** managed `AllViewerExceptHostHeader`
(`b689b0a8-53d0-40ab-baf2-68738e2966ac`). Forwards all cookies, query strings and
viewer headers except Host to S3, even though they are absent from the cache key.
Static assets do not need browser credentials; remove unnecessary forwarding
when designing the new static behavior. HttpOnly prevents JavaScript reading a
cookie, not the browser sending it on matching static-asset requests.

**Error fallback:** distribution-level `403` and `404` custom errors serve
`/index.html` as HTTP `200`, with error caching minimum TTL 10 seconds. This is
consistent with SPA-style fallback, but can mask missing assets or backend errors
if retained when adding an API origin. Do not assume path-specific API cache
settings disable distribution-level custom error handling. Review/remove or
replace fallback intentionally and test real API error statuses and caching.

## API domains and ownership

Both regional API custom domains report AVAILABLE and TLS 1.2. They use a
*different* existing ACM certificate from CloudFront:
`arn:aws:acm:us-east-1:961720441535:certificate/dae061f5-9e57-4cd7-a056-c6576ff47456`.
Both map their empty base path to the corresponding API's `$default` stage.
Simple-api has `ANY /` and `ANY /{proxy+}` Lambda proxy routes; application
security is separate from gateway authorization (reported NONE).

The CloudFront distribution has a `Name=arkcolabs` tag; the static bucket has no
tag set. **Neither is managed by the current Showboat Terraform roots.** Tags
and API configuration do not prove whether another repository/stack owns them.
Locate their existing deployment/state configuration before choosing ownership.
The user subsequently chose reuse and Terraform ownership. An
[import-only adoption plan](showboat-hosting-adoption.md) is now prepared in a
separate Showboat root, not applied. Do not import or edit without explicit review.

## What migration would involve

DNS chooses the front door. CloudFront chooses the origin by request path.
The origin contains the deployed application/data. These are separate changes:
switching traffic does not require deleting the old application or moving data.

Intended direction, not configured today:

```text
arkcolabs.com
  /             -> Showboat static UI
  /api/…        -> explicitly routed browser API, caching disabled
```

A browser host-only cookie belongs to `arkcolabs.com`, not the backend's origin
hostname. CloudFront must forward the necessary cookie and CSRF/origin headers
to the API, support state-changing methods, preserve Set-Cookie, and never
publicly cache authenticated responses. API path forwarding/rewriting must match
the route contract; CloudFront does not automatically strip `/api`.
Do not forward the viewer Host blindly to API Gateway. Validate the public Origin
against explicit configuration, not an untrusted forwarded header. These are
review items, not selected policy implementations.

Two migration approaches to discuss:

1. **Reuse the existing distribution**, point static traffic to separately staged
   Showboat assets, add a backend origin/behaviors, and fix forwarding/fallback.
   DNS can stay unchanged. Requires an explicit ownership/management decision
   for an existing shared resource and a reviewed configuration rollback.
2. **Build a separate Showboat distribution/static origin**, verify first, then
   move aliases and DNS. Keeps the old distribution/assets for rollback, but the
   same hostname cannot simply be active on both distributions: alias transfer,
   certificates and DNS cutover need a coordinated procedure.

Do not overwrite the existing static bucket as the first experiment. Preserve
old assets/configuration, identify which APIs they use, and agree on a rollback
before replacing the main site. A separate asset origin or release location can
keep old and new files distinct; exact layout and deployment tooling remain open.

Moving simple-showcase to a subdomain later requires a destination, certificate
coverage, routing, API URL/auth/CORS review and possibly redirects. Do not assume
creating DNS alone makes a renamed application work. The simple-api endpoint and
its tables can remain untouched during a static-site cutover.

## Next discussion

Reuse was chosen; review the [hosting adoption](showboat-hosting-adoption.md)
first. Then design static release/rollback, browser API routes, caching/CSRF
policies and local development. Produce a resource-by-resource plan and cost explanation before
any import, distribution update, certificate/alias change or DNS write.
