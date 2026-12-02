<!-- prize-agent: guides/testing.md @ 8a5b24f -->
# Testing

- Functional tests first: run the real service against its dependencies in containers via compose. Real anything we can (Postgres, Kafka, ...); fake what we don't own (third-party APIs, Slack, ...).
- Unit tests where they earn it: tricky logic, decision code.
- Fakes over mocks. Fakes implement the core interfaces and are wired by a fake provider. No monkeypatching internals.
- Every test has a purpose. No test spam, no coverage targets, no tests that restate the implementation.
- Every bug fix gets a regression test that fails without the fix.
- Commands: `make test` (unit), `make functional-tests` (start clean → test → clean up on success or failure).
- For containerized services, use an isolated functional-test environment, separate from everyday development. `make ft-up` starts that same environment for manual inspection without running tests; `make ft-down` removes it and its fixtures. `make functional-tests` refuses to touch a manually running test environment and directs the operator to `make ft-down` first.
