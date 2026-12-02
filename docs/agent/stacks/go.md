<!-- prize-agent: stacks/go.md @ f050286 -->
# Go

Applies the [architecture](../architecture.md) and [testing](../testing.md) guides to Go.

## Toolchain and layout

- Use Go modules. Declare the supported Go version in `go.mod`, commit `go.sum`, and match the build toolchain deliberately.
- Put entrypoints and provider wiring in `cmd/`. Keep application packages under `internal/`: `core/{model,iface,error}`, `application/service`, `infrastructure/`, and delivery packages such as `web/` or `cli/`.
- Define narrow interfaces at service and external dependency boundaries. Keep transport tags, database records, and SDK types out of core. Implementations declare compile-time interface conformance.

## Composition and HTTP

- Load and validate settings at startup. Wire constructors by hand with one provider per environment; select the provider at the composition root. Missing dependencies fail startup rather than triggering a fallback.
- Default to `net/http`, `encoding/json`, and `log/slog`. Database drivers, SDKs, and other third-party modules require project approval.
- Pass `context.Context` through request-driven services and adapters. Use typed or sentinel errors and `errors.Is`/`errors.As`; map application errors to public responses only at the delivery boundary. Do not expose raw dependency errors or log credentials.

## Approved when needed

These are approved choices for the listed roles, not default dependencies. Get explicit project approval before adding a dependency and record it in the project's exceptions.

- AWS SDK for Go v2 for AWS service clients; import only the modules the app needs.
- `github.com/aws/aws-lambda-go` for a Go Lambda entrypoint.
- `github.com/awslabs/aws-lambda-go-api-proxy` when adapting API Gateway HTTP API payload-v2 events to an existing `net/http` handler.
- `github.com/felixge/httpsnoop` when wrapping an HTTP response for instrumentation must preserve optional `http.ResponseWriter` interfaces.

## Verification

- Use `testing` with external test packages under `test/unit/` and `test/functional/`, never beside production code. Mirror the relevant production packages for unit tests and exercise public contracts with injected fakes. Keep tests that require a running environment out of the default unit run.
- Use `make format` to apply `gofmt` and `make unit-tests` to run Go unit tests with `go test -race`. `make check` verifies formatting, runs unit tests, then runs `go vet ./...` and `go build ./...`. Use the shared functional-test lifecycle separately.
