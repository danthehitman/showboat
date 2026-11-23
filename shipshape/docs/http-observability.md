# HTTP request logging and error handling

The HTTP server and Lambda share the same instrumented handler. No AWS resource
changes or deployment are required for local logging.

## View requests while using Postman/curl

From the repository root:

```sh
make ft-up
docker compose -f compose.ft.yaml logs --follow api
```

Send a request from Postman or another terminal:

```sh
curl -i http://127.0.0.1:18080/api/me
```

The unauthenticated request returns 401, with a server-generated `X-Request-ID`.
Find that ID in the API log. Normal local logs look like:

```text
level=INFO msg="http request" request_id=... method=GET route=/api/me status=401 bytes=36 dur_ms=0.1 outcome=completed
```

The server uses text logs; Lambda uses JSON. Fields are the same. Caller-supplied
request IDs are ignored and never echoed/logged; use the ID in the response.
This ID is for correlation, not authentication, and is distinct from AWS's own
API Gateway/Lambda invocation IDs. Failures before the application handler runs
(e.g. malformed HTTP, gateway throttling, Lambda initialization errors) cannot
receive this app ID; use the transport/runtime's diagnostics for those.
Distributed tracing is not added here.

`SHIPSHAPE_LOG_LEVEL` accepts debug, info (default), warn, or error. Successful
GET/HEAD health checks are debug-only to avoid logging a probe every few seconds:

```sh
SHIPSHAPE_LOG_LEVEL=debug make ft-up
docker compose -f compose.ft.yaml logs --follow api
```

This recreates the API with the selected environment setting, not the database.
Return to normal logging with `SHIPSHAPE_LOG_LEVEL=info make ft-up`.
Direct Go execution and local Lambda Compose accept the same setting. Real
Lambda also has platform log-level filtering; enabling cloud debug requires a
reviewed configuration change there as well. Startup logs are not HTTP requests
and do not carry request IDs.

## Fields and redaction

One completion record includes method, trusted matched route pattern, final
status, body bytes accepted by the writer, duration in milliseconds, request ID,
and outcome. Byte counts are not network/encoded-wire traffic measurements.

- No request/response bodies, arbitrary headers, tokens, cookies, email addresses,
  raw URLs/query strings, path parameter values, IP addresses, or user agents.
- Methods outside the standard HTTP method set are logged as OTHER.
- Routes are recorded only at registered AppHandler boundaries. Unknown paths,
  mux-generated redirects/405s, and guard failures before routing use
  `<unmatched>`, rather than untrusted raw path data.
- 5xx completions log at error level; normal requests/expected rejections at info.
  Successful health probes log at debug; health failures remain visible.
- Internal transport/dependency failures log their Go error type, never raw error
  text, with the same request ID. When present in the wrapped SDK error, logs also
  include `aws_service`, `aws_operation`, `aws_error_code`, and `aws_request_id`.
  These identify the failing call without logging its message, payload or URL.
  Empty, oversized (over 256 bytes), or malformed identifiers are omitted.
  Network errors may lack an AWS code or request ID. These fields appear only
  in logs, never HTTP responses. OTP delivery/store failures still return the
  generic 202 while emitting a correlated failure record.

Development OTP logging is a separate, explicit exception and not a request-log
feature: the memory sender always logs codes, and local-aws logs successfully
delivered codes only when `SHIPSHAPE_DEV_LOG_OTP=true` (on by default in FT
Compose). The aws backend rejects that flag. LocalStack's
inbox/logs and runtime-level diagnostics have separate sensitivity considerations.

## Error-returning handlers

```go
func (router *ExampleRouter) handle(w http.ResponseWriter, r *http.Request) error {
    // Decode/validate; return public-safe transport errors or application errors.
    // Return dependency errors without writing a response.
    return utils.WriteJSON(w, http.StatusOK, responseDTO)
}

mux.Handle("GET /example", middleware.ErrorHandler(logger, router.handle))
```

- `middleware.AppHandler` returns an error; `ErrorHandler` writes its mapped
  response once. Routers no longer duplicate generic error mapping/logging.
- `web/error` owns transport error types and maps application errors. Known
  errors preserve 400/401/415/429 responses; unknown failures get generic 500.
- Public messages must be fixed, safe text. Never wrap SDK/parser text into a
  public BadRequestError. Wrapped errors retain their classification.
- `utils.DecodeJSON` returns errors instead of writing responses. It hides raw
  decoder details, including caller-controlled unknown field names.
- `utils.WriteJSON` returns encoding/write errors. If a response has already
  started or been hijacked, the error handler logs the failure but does not try
  to change the status or append a second JSON document.
- ServeMux-generated 404/405/redirect responses retain their existing net/http
  behavior; this refactor does not turn them into new JSON response contracts.

## Middleware order and writer behavior

```text
RequestLogger → Guard/ErrorHandler → ServeMux → route ErrorHandler → AppHandler
```

Instrumentation is outside the guard, so rate-limited and other early failures
receive IDs and completion logs. Correlation stays in request context, not globals.
The small pinned httpsnoop utility preserves standard optional response-writer
interfaces (flush, hijack, push, reader-from, close notifications), with Unwrap
support for ResponseController. No body buffering/compression is introduced.
Informational responses do not replace the final status; duplicate final headers
are ignored. An empty successful AppHandler gets an explicit 200.

Panics are **not** recovered or converted by this change. A deferred request log
records an aborted outcome without the panic value; status 0 means no final
status was observed. Runtime/server panic diagnostics remain their own concern.
A hijacked connection has an outcome of hijacked; status 0 means its HTTP status
was not observed. `completed` means the handler returned, not business success.
Preserving writer interfaces does not add streaming support to buffered Lambda
proxy responses.

## Verification

Unit/in-process tests live under `test/unit/web/middleware/`, `web/config/`, and
`web/observability_test.go`. They cover mapping/correlation/redaction, unknown
paths/redirects, partial and failed writes, informational/duplicate headers,
optional interfaces, reader-from accounting, debug health, concurrent IDs,
hijacked connections, and safe panic propagation.
The functional HTTP suite and Lambda adapter/runtime tests also require the
request ID header. No deployed AWS behavior is claimed by these local checks.
