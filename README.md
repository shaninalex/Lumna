# Lumna

> **In active development.** Features are still evolving toward `v1.0.0`. See [ROADMAP.md](ROADMAP.md)
> and [GitLab Issues](https://gitlab.com/shaninalex/lumna/-/issues) for current progress.

**Lumna** is a self-hosted, all-in-one project management system built as a Go modular monolith
with an embedded Angular SPA. It is designed to be fast, self-contained, and straightforward to
run on your own VPS, homelab, or local machine with minimal configuration.

## Highlights & Direction

- **Single-binary architecture:** Go backend with embedded migrations, templates, OpenAPI spec,
  and compiled Angular frontend.
- **Modular monolith:** Clean `contract` / `internal` module boundaries over typed Command,
  Query, and Event buses (see [docs/architecture.md](docs/architecture.md)).
- **Self-written core:** Built without third-party SaaS lock-in (including self-written Google
  OAuth 2.0 / OIDC and Google Calendar sync).
- **Full Agile & collaboration (in progress):** Workspaces, projects, boards, sprints, backlog,
  epics/subtasks, estimates, tags, search, Table & Calendar views, comments, and file attachments.
- **Event-driven & agent-friendly:** Transactional Outbox with optional RabbitMQ transport and
  a full-parity CLI designed for both operators and AI agents.

## Tech Stack

- **Backend:** Go, Cobra CLI, Gorilla WebSocket, `golang-migrate`, Ginkgo v2 + Gomega
- **Frontend:** Angular 22, NgRx, Angular Material + custom SCSS, Vitest
- **Storage:** SQLite (dev) — production engine & delivery strategy under evaluation in [ADR-0001](docs/adr/0001-database-and-distribution.md)
- **Dev services:** Mailpit via `dev/docker-compose.yml`

---

## Roadmap

Lumna follows a **foundation-first** roadmap — finishing core architecture, security,
collaboration, full Agile workflows, CLI parity, documentation, and real-world deployment
before introducing the Lua extension runtime and ecosystem tools.

| Phase | Theme | Outcome |
|---|---|---|
| **1** | Architecture & Foundation | Critical bugs fixed, core refactored, Outbox + RabbitMQ event port, test suite & CI, DB & delivery decisions settled |
| **2** | Users, Access & Security | RBAC permissions, self-written Google OAuth, session hardening, full security audit |
| **3** | Collaboration & Media | File attachments, full task comments, user avatars, custom project & workspace icons |
| **4** | Full Agile & Productivity | Complete Agile workflow (sprints, backlog, hierarchy, metrics), tags, search, Table & Calendar views, built-in Google Calendar sync |
| **5** | CLI, Docs, Packaging & v1.0.0 | Agent-ready CLI with full parity, Hugo docs site, UI polish, real-world deployment & testing, packaging, `v1.0.0` |
| **6** | Extensions (Lua Runtime) | Sandboxed Lua runtime, Host API, outbox/broker-driven hooks, built-in extensions, marketplace |
| **7** | Ecosystem & Growth | Terminal UI (TUI), desktop wrapper, pages/notes, time tracking, migrations from other tools |

For detailed tasks, issue links, and milestones, see **[ROADMAP.md](ROADMAP.md)**.

---

## Quick Start (Development)

### Prerequisites
- Go (see `go.mod`)
- Node.js & Yarn (for `frontend/`)
- Optional: Docker (for Mailpit / local services in `dev/docker-compose.yml`)

### 1. Configure
```bash
go mod tidy
cp ./config/config.example.yaml ./config/config.yaml
# Edit config/config.yaml (set database.url to a local file, e.g. ./lumna.db, and set secret_key)
```

### 2. Apply migrations & run backend
```bash
make migrate
make run
```
Alternatively, seed a local demo workspace, admin user, project, and board in one step:
```bash
make init
make run
```

### 3. Run frontend (with live reload)
```bash
yarn --cwd=./frontend install
make run_frontend
```

For fresh installs without `make init`, provision the initial administrator account, workspace,
project, and board via the CLI (see the `init` target in `Makefile` and [docs/cli.md](docs/cli.md)).

To catch outgoing development emails locally:
```bash
docker compose -f dev/docker-compose.yml up -d
# Mailpit UI available at http://localhost:8025
```

## Build

Build the Angular SPA into `resources/frontend_build/dist` and compile the standalone Go binary
with embedded assets (`bin/lumna`):

```bash
make build
```

To rebuild only the Go backend (reusing the previously built frontend assets):
```bash
make build-backend
```

See [docs/bin.md](docs/bin.md) for all `Makefile` targets and the release script.

---

## Documentation

Full documentation index: **[docs/README.md](docs/README.md)**

| Document | Description |
|---|---|
| [ROADMAP.md](ROADMAP.md) | Detailed phased roadmap & GitLab issue tracking |
| [docs/architecture.md](docs/architecture.md) | Modular monolith layout, bus pipeline, and module boundaries |
| [docs/events-and-outbox.md](docs/events-and-outbox.md) | Transactional Outbox & RabbitMQ event broker design |
| [docs/agile-and-tracker.md](docs/agile-and-tracker.md) | Attachments, comments, Agile sprints/backlog, views, and Google Calendar sync |
| [docs/security.md](docs/security.md) | Security architecture, self-written Google OAuth, and pre-v1.0.0 audit checklist |
| [docs/adr/0001-database-and-distribution.md](docs/adr/0001-database-and-distribution.md) | Database (PostgreSQL vs Turso/libSQL) & delivery (Docker, `.deb`/`.rpm`, `AppImage`) ADR |
| [docs/cli.md](docs/cli.md) | CLI commands & planned agent-ready CLI v2 |
| [docs/docs-site.md](docs/docs-site.md) | Hugo static documentation site plan |
| [docs/motivation.md](docs/motivation.md) | Project motivation & design philosophy |
| [docs/feature-ideas.md](docs/feature-ideas.md) | Future ideas & Phase 7 parking lot |
| [frontend/README.md](frontend/README.md) | Angular frontend structure & commands |
| [CHANGELOG.md](CHANGELOG.md) | Release history |

## License

See [LICENSE](LICENSE).
