# PhotoBattleAPI

Skeleton of Clean Architecture layers for further development.

## Suggested structure

- `cmd/api` - application entry point (composition root, startup).
- `internal/domain` - entities, value objects, domain services and interfaces.
- `internal/application` - use-cases and orchestration of domain logic.
- `internal/infrastructure` - external implementations (db, cache, external APIs).
- `internal/presentation` - transport layer (HTTP handlers, DTO, mapping).
- `internal/shared` - shared cross-cutting components (config, logging, errors).

Each layer currently contains placeholder files only, so you can add your own code.
