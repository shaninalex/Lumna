# Architecture Overview

Lumna is designed as a **Go modular monolith** with an embedded Angular SPA. The codebase
separates domain modules, cross-cutting platform services, and delivery adapters so new
surfaces (REST API, WebSockets, CLI, future TUI or Lua extensions) reuse the exact same
application logic.

## High-Level Layout

```text
app/
├── core/          # Message buses (Command, Query, Event), Actor, Errors, Security primitives
├── platform/      # Config, Database/Tx/Migrations, Clock, Mail, Realtime Hub, Bus Middleware
├── modules/       # Bounded contexts (each split into public contract/ and private internal/)
│   ├── auth/
│   ├── identity/
│   ├── workspace/
│   ├── tracker/
│   ├── journal/
│   └── notifications/
├── adapters/      # Entrypoints that talk ONLY to module contracts
│   ├── api/       # JSON REST API
│   ├── web/       # Server-rendered pages (/setup, /invitation) + embedded SPA handler
│   ├── ws/        # WebSocket realtime endpoint
│   ├── httpx/     # Shared HTTP middleware (auth, CSRF, cookies, logging, error mapping)
│   └── cli/       # Cobra CLI commands
└── bootstrap/     # Wiring, lifecycle, server startup, graceful shutdown
frontend/          # Angular 22 + NgRx + Angular Material SPA (built into resources/frontend_build/dist)
resources/         # Embedded SQL migrations, OpenAPI spec, static assets, compiled SPA
```

## Key Architectural Rules

1. **Strict module boundaries (`contract` vs `internal`):**
   - Modules expose commands, queries, events, views, and consumer-defined ports exclusively
     via `app/modules/<name>/contract`.
   - `internal/` holds domain entities, handlers, and storage implementations. No other module
     or adapter may import another module's `internal` package.
2. **Unified Command / Query / Event buses (`app/core/bus`):**
   - Adapters construct typed command or query structs and dispatch them through `core.App`.
   - Cross-cutting concerns (transactions, authorization policy checks, observability, panic
     recovery) live as bus middlewares rather than being duplicated in controllers or CLI commands.
3. **Consumer-defined ports:**
   - When module A depends on module B (e.g., `auth` needing `IdentityAuthenticator` from
     `identity`), module A defines the narrow interface in its own contract/domain and `bootstrap`
     wires the implementation.
4. **Embedded assets for single-binary delivery:**
   - `static_files.go` embeds `resources/` (SQL migrations, templates, OpenAPI spec, and the
     compiled Angular frontend) directly into the Go binary.

## Planned Core Evolution (Phases 1–5)

Tracked in [Epic #41](https://gitlab.com/shaninalex/lumna/-/issues/41) and [ROADMAP.md](../ROADMAP.md):

- **HTTP layer (`#52`):** Replace Gin with Go's standard `net/http` router and middleware.
- **Persistence port (`#31`):** Introduce a driver-neutral Unit of Work and explicit repositories
  to move incrementally away from GORM and support the chosen production database cleanly
  (see [ADR-0001](adr/0001-database-and-distribution.md)).
- **Transactional Outbox & Event Broker (`#23`):** Decouple synchronous domain invariants from
  reliable async integration events, with an optional RabbitMQ transport
  (see [events-and-outbox.md](events-and-outbox.md)).
- **Fail-closed authorization (`#11`):** Evaluate workspace/project RBAC policies on every bus
  command and query; reject unregistered policies at startup (see [security.md](security.md)).
- **Media & Collaboration modules (Phases 3–4):** Add a `storage`/attachments subsystem,
  comments, Agile sprint/backlog mechanics, and a cleanly isolated Google Calendar sync module.
- **Extension Host (Phase 6):** Once core contracts and the outbox/broker are stable, expose a
  sandboxed Lua runtime on top of module contracts and integration events.
