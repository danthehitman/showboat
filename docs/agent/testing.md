<!-- prize-agent: guides/testing.md @ 1237915 -->
# Testing

- Functional tests first: run the real service against its dependencies in containers via compose. Real anything we can (Postgres, Kafka, ...); fake what we don't own (third-party APIs, Slack, ...).
- Unit tests where they earn it: tricky logic, decision code.
- Fakes over mocks. Fakes implement the core interfaces and are wired by a fake provider. No monkeypatching internals.
- Every test has a purpose. No test spam, no coverage targets, no tests that restate the implementation.
- Every bug fix gets a regression test that fails without the fix.
- Support one local development environment per project, managed by `make up` and `make down`. Use the project's chosen runtime; do not maintain both a Compose dev stack and a Tilt dev stack. Document what starts and stops in `make help`.
- `make unit-tests` runs unit tests. `make format` applies formatting; `make check` verifies formatting without editing source files, runs unit tests, and includes stack-specific checks. Keep functional tests separate from `make check`.
- `make functional-tests` starts with clean fixtures, runs the suite, and cleans up on success or failure. Default to a separate Docker Compose project for functional tests, even when development uses Tilt.
- Compose-based suites also provide `make ft-up` and `make ft-down` to start that same test environment for manual inspection without running tests, and to remove it and its fixtures. `make functional-tests` refuses to touch a manually running test environment and directs the operator to `make ft-down` first.
