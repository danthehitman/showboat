<!-- prize-agent: guides/architecture.md @ 8a5b24f -->
# Architecture

Clean architecture. Dependencies point inward: delivery → application → core. Infrastructure implements core interfaces.

## Layers
| Layer | Contains | May depend on |
|---|---|---|
| `core` | `model`, `error`, `iface` (interfaces/ports) | nothing |
| `application` | `service` (e.g. `auth_service`, `<resource>_service`) | core |
| `infrastructure` | `db` (`postgres`, `dynamo`, ...), `client` (`email`, `<service_b>`, ...) | core |
| delivery: `web` / `tui` / `cli` | `dto`, `error`, `middleware`, `router`, ... | application, core |

## Composition: service provider
- A provider builds and exposes every dependency (repos, clients, services).
- Providers live with the entry point, outside the layers (Go: `cmd/`; Python: top level beside `main`). They are the only code that knows every layer.
- One provider per environment: `ProdServiceProvider`, `MockServiceProvider`, etc.
- Delivery code receives a provider; it never constructs infrastructure itself.
- Swapping environments = swapping providers. No DI framework.

## Notes
- Adapt names to language idioms (Go packages, Python modules, Rust crates/modules); keep the layer boundaries.
