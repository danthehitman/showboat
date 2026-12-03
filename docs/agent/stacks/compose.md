<!-- prize-agent: stacks/compose.md @ 0e7f08d -->
# Docker Compose

Use the [functional-test lifecycle](../testing.md) for containerized services.

- Compose runs local dev dependencies in every [dev mode](../testing.md). In Compose mode it also runs the app, managed by `make up` and `make down`. In Tilt and host modes it runs only the dependencies; the app never also runs in Compose. In host mode, publish dependency ports on `127.0.0.1` only.
- Give functional tests their own explicitly named Compose project, network, volumes, and fixtures, separate from the dev project. They never reset dev data.
- `make ft-up`, `make ft-down`, and `make functional-tests` use the same functional-test Compose definition and project. `ft-up` waits for readiness without running tests. `functional-tests` refuses to reset a manually running environment; otherwise it starts clean, runs the tests, and removes the environment and fixture data on success or failure.
- Run tests on the test network when practical. Publish no test ports by default; if host access is needed, bind only to loopback. Do not mount the Docker socket or host cloud credentials into service or test containers.
- Prefer real dependencies you can run locally and fakes or emulators for external services. Give emulators explicit local endpoints and fake credentials, not a fallback to real services.
