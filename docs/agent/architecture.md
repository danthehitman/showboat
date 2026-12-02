<!-- prize-agent: guides/architecture.md @ 23757a2 -->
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
- A provider builds and wires repositories, clients, and services. It exposes only the dependencies the entry point needs.
- Providers live with the entry point, outside the layers (Go: `cmd/`; Python: beside `main`). Only the composition root knows all the layers.
- One provider per environment: `ProdServiceProvider`, `MockServiceProvider`, etc. The composition root selects it and assembles delivery.
- The delivery assembly boundary may take a provider or receive the needed interfaces directly. Handlers receive only the dependencies they use. Delivery never constructs infrastructure.
- Swapping environments = swapping providers. No DI framework.

## Notes
- Adapt names to language idioms (Go packages, Python modules, Rust crates/modules); keep the layer boundaries.
