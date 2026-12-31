# Architecture

```text
Browser (React + Vite)
        | HTTPS / JSON
        v
Go + Gin REST API
        |
        +---- Neon PostgreSQL (project inventory)
        +---- GitHub API (repository metadata)
        +---- Firebase RTDB (IoT telemetry)
```

## Responsibilities
- React: presentation, forms, client-side routing and API calls.
- Go API: validation, business rules, persistence and integrations.
- Neon: canonical project inventory and relationships.
- Firebase RTDB: current and real-time sensor data.
- GitHub: source of truth for firmware source code.

## Boundaries
- Do not copy sensor telemetry into Neon unless a reporting requirement needs it.
- Store RTDB path and project identifiers as metadata, not service-account secrets.
- Derive online/offline from heartbeat timestamps and a configurable timeout.
- Keep integrations behind service interfaces so they can be enabled independently.
- Frontend and backend are independently deployable.
