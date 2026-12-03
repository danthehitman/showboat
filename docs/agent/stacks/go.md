<!-- prize-agent: stacks/go.md @ 0e7f08d -->
# Go

Applies the [architecture](../architecture.md) and [testing](../testing.md) guides to Go.

## Toolchain and layout

- Use Go modules. Declare the minimum supported Go version in `go.mod`, commit `go.sum`, and pin the exact build toolchain version in CI/container tooling. Choose the version per project, not in this guide.
- Organize by layer and type of thing, not by domain; use Go idioms within that structure. Entrypoints and providers live in `cmd/`; everything else under `internal/`:

  ```text
  cmd/                          entrypoints (cmd/<name>/main.go) and providers
  internal/
    config/                     settings; loaded and validated by cmd/ only
    core/
      model/                    domain types; no transport, database, or SDK tags
      iface/                    service and dependency interfaces
      apperror/                 application errors
    application/service/        service implementations
    infrastructure/<backend>/   adapters (dynamodb, memory, ses, ...)
    web/
      router/                   route registration and handlers, per resource
      dto/                      JSON request and response types
      middleware/               cross-cutting HTTP concerns
      weberror/                 HTTP error types and mapping
      utils/                    small stateless HTTP helpers only
  ```

- Name error packages `apperror` and `weberror` so they don't shadow Go's built-in `error`. Keep `web/utils` free of business logic and state.
- Name files by resource and role: `auth_service.go`, `user_model.go`, `email_sender.go`, `user_store.go`. Persistence interfaces are `<Resource>Store`.
- Define narrow interfaces at service and external dependency boundaries, centralized in `core/iface` rather than in consumer packages. Implementations declare compile-time interface conformance.

## Composition

- Use explicit `New…` constructors that return concrete pointers and accept interfaces for service and external dependencies. Wire constructors by hand in environment-specific providers under `cmd/`; select the provider at the composition root. No DI framework or global service registry.
- `cmd/` loads and validates settings from `internal/config` at startup and passes plain values to constructors. Other packages never read config. Missing dependencies fail startup rather than triggering a fallback.
- Default to `net/http`, `encoding/json`, and `log/slog`. Database drivers, SDKs, and other third-party modules require project approval.
- Pass `context.Context` through request-driven services and adapters.

## HTTP

- Each resource has a router in `web/router/<resource>_router.go` that registers routes on `http.ServeMux` with method patterns (`"POST /auth/session"`) and receives only the services it uses.
- Handlers return `error`; middleware maps it to a `weberror` status and response. Routers translate between `dto` types and core models.

## Errors and logging

- Define shared application errors in `core/apperror`: sentinel errors for simple conditions, typed errors when callers need structured details. Wrap errors with `%w` when preserving their identity; inspect them with `errors.Is`/`errors.As`. Map application errors to public responses only at the delivery boundary; never expose raw dependency errors.
- Pass `*slog.Logger` into constructors; don't use `slog.Default()`. The composition root chooses JSON output when deployed and text locally. Request-logging middleware records server-generated request IDs and route patterns, not raw URLs. Never log credentials, personal data, or raw dependency errors.

## Approved when needed

These are pre-approved when a project needs the listed role; adding one doesn't need separate approval or an exception entry. They aren't default dependencies, so add them only when the role exists.

- AWS SDK for Go v2 for AWS service clients; import only the modules the app needs.
- `github.com/aws/aws-lambda-go` for a Go Lambda entrypoint.
- `github.com/awslabs/aws-lambda-go-api-proxy` when adapting API Gateway HTTP API payload-v2 events to an existing `net/http` handler.
- `github.com/felixge/httpsnoop` when wrapping an HTTP response for instrumentation must preserve optional `http.ResponseWriter` interfaces.

## Verification

- Use `testing` with external test packages under `test/unit/` and `test/functional/`, never beside production code. Mirror the relevant production packages for unit tests and exercise public contracts with injected fakes. Keep tests that require a running environment out of the default unit run.
- Use `make format` to apply `gofmt` and `make unit-tests` to run Go unit tests with `go test -race`. `make check` verifies formatting, runs unit tests, then runs `go vet ./...` and `go build ./...`. Use the shared functional-test lifecycle separately.
