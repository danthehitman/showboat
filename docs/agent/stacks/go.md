<!-- prize-agent: stacks/go.md @ 8a5b24f -->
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

## Verification

- Use `testing` with external test packages under `test/unit/` and `test/functional/`, never beside production code. Mirror the relevant production packages for unit tests and exercise public contracts with injected fakes. Keep tests that require a running environment out of the default unit run.
- Expose `gofmt`, `go vet`, `go test -race`, and `go build` through Make. Use `make test` for unit tests and the shared functional-test lifecycle for services that need it.
