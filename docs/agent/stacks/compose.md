<!-- prize-agent: stacks/compose.md @ 5f0bab5 -->
# Docker Compose

Use the [functional-test lifecycle](../testing.md) for containerized services.

- If Compose is the dev runtime, `make up` and `make down` manage the one local dev environment. If dev uses Tilt, use Compose for functional tests, not for a second dev stack.
- Give functional tests their own explicitly named Compose project, network, volumes, and fixtures. They never reset dev data.
- `make ft-up`, `make ft-down`, and `make functional-tests` use the same functional-test Compose definition and project. `ft-up` waits for readiness without running tests. `functional-tests` refuses to reset a manually running environment; otherwise it starts clean, runs the tests, and removes the environment and fixture data on success or failure.
- Run tests on the test network when practical. Publish no test ports by default; if host access is needed, bind only to loopback. Do not mount the Docker socket or host cloud credentials into service or test containers.
- Prefer real dependencies you can run locally and fakes or emulators for external services. Give emulators explicit local endpoints and fake credentials, not a fallback to real services.
