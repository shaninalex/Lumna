# Lumna Roadmap

Lumna is a self-hosted, all-in-one project management system built as a Go modular monolith
with an embedded Angular SPA. This roadmap describes where the project is going. It is a plan,
not a promise: phases are ordered by dependency, and items inside a phase can move as the work
shows what is needed.

> **Core strategy:** Build an unshakeable, self-contained, battle-tested foundation — core
> architecture, security, full Agile workflows, collaboration, CLI, documentation, and real-world
> deployment — **before** tackling the Lua extension runtime, marketplace, TUI, and desktop apps.

Issue numbers refer to [gitlab.com/shaninalex/lumna](https://gitlab.com/shaninalex/lumna/-/issues).

| Phase | Theme | Outcome |
|---|---|---|
| 1 | Architecture & Foundation | Critical bugs fixed, core refactored, Outbox + RabbitMQ event port, test suite & CI, DB & delivery decisions settled |
| 2 | Users, Access & Security | RBAC permissions, self-written Google OAuth, session hardening, full security audit |
| 3 | Collaboration & Media | File attachments, full task comments, user avatars, custom project & workspace icons |
| 4 | Full Agile & Productivity | Complete Agile workflow (sprints, backlog, hierarchy, metrics), tags, search, Table & Calendar views, built-in Google Calendar sync |
| 5 | CLI, Docs, Packaging & v1.0.0 | Agent-ready CLI with full parity, Hugo docs site, UI polish, real-world deployment & testing, packaging, v1.0.0 |
| 6 | Extensions (Lua Runtime) | Sandboxed Lua runtime, Host API, outbox/broker-driven hooks, built-in extensions, marketplace |
| 7 | Ecosystem & Growth | Terminal UI (TUI), desktop wrapper, pages/notes, time tracking, migrations from other tools |

---

## Phase 1: Architecture & Foundation

*"Don't build a house on a bad foundation."* Fix what is broken, make the architecture
consistent, introduce reliable event delivery, cover key subsystems with tests, and settle
the database and packaging strategy before layering new features.

See also: [Epic #41](https://gitlab.com/shaninalex/lumna/-/issues/41),
[docs/architecture.md](docs/architecture.md),
[docs/events-and-outbox.md](docs/events-and-outbox.md),
[ADR-0001](docs/adr/0001-database-and-distribution.md).

### 1.1 Critical bugs
- [x] Migration fails on a fresh database (#10)
- [ ] Authorization and tenant isolation (#11)
- [x] Inverted ownership check on refresh tokens (#12)
- [x] Nil pointer panic in task endpoints (#13)
- [x] Invitation `revoked_at` column mapping (#14)
- [x] Task due date (`due_to`) lost on update (#15)
- [x] CSRF protection: SameSite cookies and content-type checks (#16)
- [x] SQLite pragmas per connection (#17)
- [ ] Frontend: session auth interceptor and session flow (#42)
- [ ] Frontend: kanban drag-and-drop loses moves (#44)

### 1.2 Core refactoring
- [ ] Replace Gin with `net/http` (`http.ServeMux` + stdlib middleware) (#52)
- [ ] Event bus redesign: one pipeline, typed messages, visible subscriptions, recovery middleware (#24)
- [x] Error taxonomy and API error contract (#18, #19)
- [ ] Persistence port and Unit of Work; incremental exit from GORM (#31)
- [ ] Observability: structured logging with request IDs, metrics, health/readiness endpoints, build version exposure (#30, #54)
- [ ] WebSocket stack redesign on `gorilla/websocket` with topic subscriptions and graceful shutdown (#29)
- [ ] Config, bootstrap and CLI lifecycle: lazy app init, clean shutdown, proper exit codes (#34, #35)
- [ ] API design and OpenAPI as the single source of truth (#37)
- [ ] Naming conventions, dead code, lint debt (#36, #38, #49, ~~#50~~)
- [ ] Module fixes: invitations (#25), workspace ownership (#26), tracker (#27), notifications (#28), `/setup` race (#33), secrets in logs (#40)
- [ ] Frontend fixes: WebSocket handling (#43), store (#45), effects (#46), components (#47), ~~contract mismatches (#48)~~, tooling & testing setup (#51)

### 1.3 Transactional Outbox & Event Broker (RabbitMQ)
See [docs/events-and-outbox.md](docs/events-and-outbox.md).
- [ ] Split synchronous in-transaction **domain events** from asynchronous **integration events** (#23)
- [ ] Implement the `outbox` table and `outbox.Record(ctx, event)` inside command transactions
- [ ] Build the outbox relay worker with retries, exponential backoff, dead-letter handling, and idempotent delivery
- [ ] Migrate `journal`, `notifications`, and WebSocket broadcasts to consume from the outbox
- [ ] Define a pluggable **Event Broker interface** (`Publisher` / `Consumer`) for external integration events:
  - In-process / database-backed default driver (zero external dependencies for simple installs)
  - **RabbitMQ** driver (AMQP publish & subscribe) so external services and future extensions/mods can listen to and publish Lumna events

### 1.4 Testing & CI
- [ ] Standardize backend test setup with Ginkgo v2 + Gomega, shared DB/HTTP fixtures, and CI on every push (#39)
- [ ] Regression test for every fixed bug
- [ ] Unit & integration tests for critical subsystems:
  - Auth & session lifecycle (login, session rotation, sliding/absolute expiry, instant HTTP/WS revocation, CSRF, authz/tenant isolation)
  - Bus pipeline, transactions, and outbox delivery/rollback guarantees
  - Repository round-trip tests and migration up/down/up checks
  - Command handler & HTTP API contract tests
- [ ] End-to-end backend flows: setup → login → workspace → invite → project → board → task
- [ ] Frontend unit tests (Vitest) for reducers, effects, auth interceptor, and critical components (#51)

### 1.5 Database & distribution architecture decision
See [ADR-0001](docs/adr/0001-database-and-distribution.md).
- [ ] Finalize database strategy: evaluate PostgreSQL-only vs Turso/libSQL vs dual-driver (SQLite/libSQL for local/desktop + Postgres for server/team) behind the persistence port
- [ ] Finalize the core domain schema: proper types, indexes, constraints, and naming consistency (#32)
- [ ] Define production migrations, backups, and broken-migration recovery policy (`ADR-0003`, #53)
- [ ] Decide desktop and self-hosted delivery targets (single Docker image, AppImage, `.deb` / `.rpm`) aligned with the chosen database strategy

**Done when:** no open critical bugs, outbox + event broker port are working, key flows are
covered by automated tests running in CI on every push, and the database & distribution ADR is approved.

---

## Phase 2: Users, Access & Security

Build a rock-solid, self-contained identity, access control, and security layer on top of
Phase 1. Lumna avoids third-party SaaS auth tools — authentication is built directly in Go.

See also: [docs/security.md](docs/security.md),
[ADR-0002](docs/adr/0002-auth-and-sessions.md).

> **Auth scope note:** Until Phase 5, Lumna uses **browser session authentication only** (stateful
> opaque `HttpOnly` sessions for SPA + WebSockets). Personal Access Tokens (PATs) for remote CLI
> and AI agents are introduced in Phase 5.1.

### 2.1 Roles & permissions
- [ ] RBAC matrix as data (workspace owner/admin, member, guest/viewer) evaluated by a fail-closed policy middleware on the bus (#11)
- [ ] Workspace invariants: e.g. a workspace always has at least one admin (#26)
- [ ] Project-level access overrides (optional private projects within a workspace)
- [ ] Invitation flow redesign on top of the RBAC and identity model (#25)

### 2.2 Self-written authentication & Google OAuth
- [ ] Pluggable authentication strategies behind a clean `AuthProvider` interface (email/password as the default strategy)
- [ ] **Google OAuth 2.0 / OIDC login — self-written in Go** (direct Authorization Code + PKCE flow, `state` & `nonce` validation, JWKS ID-token verification; no third-party auth SaaS or black-box wrappers)
- [ ] Just-in-time user provisioning and linking/unlinking multiple login methods on one account using the existing `credentials` table
- [ ] Email case normalization and identity model cleanup (#21)
- [ ] User management: profiles, deactivation, account deletion with re-authentication (`sudo_until`)

### 2.3 Session hardening & security audit
- [ ] Stateful opaque server-side sessions replacing JWT/refresh tokens: sliding idle + absolute expiry, session rotation on privilege changes, active sessions management, instant HTTP & WebSocket revocation, sudo-mode re-auth, and revoke-all on password change (#20, [ADR-0002](docs/adr/0002-auth-and-sessions.md))
- [ ] Login hardening: anti-enumeration, per-IP and per-account rate limiting, brute-force backoff (#22)
- [ ] Full security audit & hardening pass (tracked in [docs/security.md](docs/security.md)):
  - Tenant isolation & IDOR audit across every HTTP/WS endpoint and CLI command
  - HTTP security headers (`CSP`, `X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy`, `HSTS`) and strict CORS
  - Secrets hygiene in configs, logs, errors, and frontend storage (#40)
  - Input validation, HTML/Markdown sanitization (XSS prevention in task descriptions & comments)
  - Automated dependency & vulnerability scanning (`govulncheck`, `yarn audit`) in CI
- [ ] Notifications: per-workspace inbox API, read/unread state, delivery state machine (#28)

**Done when:** a team can sign in with self-written Google OAuth or password using hardened
browser sessions, every action is enforced by fail-closed RBAC, and the v1 security checklist passes.

---

## Phase 3: Collaboration & Media

Add the foundational collaboration and media primitives required for real daily team usage.

See also: [docs/agile-and-tracker.md](docs/agile-and-tracker.md).

### 3.1 File attachments
- [ ] Pluggable `BlobStorage` port: local filesystem driver (default for single-node/self-hosted) + S3-compatible driver (MinIO, R2, AWS S3)
- [ ] Attachment metadata model (owner, workspace scope, entity reference, filename, content type, size, checksum)
- [ ] Upload & authenticated download endpoints with streaming, size limits, workspace quotas, MIME sniffing, safe `Content-Disposition`, and SVG/script neutralization
- [ ] Attach files to work items (drag-and-drop upload, image previews, download, delete)
- [ ] Background garbage collection for orphaned/deleted files

### 3.2 Full-featured task comments
- [ ] Comments domain model & API (create, edit with `edited_at` indicator, soft/hard delete, pagination)
- [ ] Rich Markdown / editor support with safe rendering and code blocks
- [ ] `@mentions` of workspace members triggering outbox events → in-app notifications & emails
- [ ] Attachments embedded/linked directly in comments
- [ ] Unified work-item timeline (comments + activity journal events, filterable)
- [ ] Realtime comment updates over WebSockets

### 3.3 Avatars & custom icons (built on attachments)
- [ ] User profile avatars (upload, crop/resize thumbnail generation, fallback initials)
- [ ] Custom icons / logos for workspaces and projects
- [ ] Optional cover images / visual identity per project or board

**Done when:** teammates can discuss tasks in full-featured comments with `@mentions` and
file attachments, and personalize their profiles, projects, and workspaces with avatars and icons.

---

## Phase 4: Full Agile & Productivity

Turn the tracker into a complete Agile project management tool with rich views, fast search,
and built-in calendar sync.

See also: [docs/agile-and-tracker.md](docs/agile-and-tracker.md).

### 4.1 Full Agile methodology
- [ ] **Backlog management:** dedicated project backlog view, drag-to-prioritize ranking, quick triage, bulk move into sprints
- [ ] **Sprints lifecycle:** create, plan (goal, start/end dates, capacity), start active sprint, complete sprint with carry-over of unfinished items to backlog or next sprint (building on the `sprints` table)
- [ ] **Work item hierarchy & types:** Epics, Stories, Tasks, Bugs, and Subtasks (`parent_id`), with progress rollups on parent items
- [ ] **Work item relations:** `blocks`, `is_blocked_by`, `relates_to`, `duplicates` (building on `work_item_relations`), with blocked indicators on cards
- [ ] **Estimates & WIP limits:** story points (Fibonacci / custom scale) and/or time estimates, stage WIP limit warnings
- [ ] **Agile metrics & reporting:** sprint burndown chart, sprint velocity chart, cumulative flow / cycle time basics

### 4.2 Tags, search & filtering
- [ ] **Tags / labels:** project- and workspace-scoped colored tags, CRUD management, multi-tag assignment on work items
- [ ] **Board & global search:** fast full-text search across work item titles, descriptions, comments, and IDs
- [ ] **Structured filtering & saved views:** filter by assignee, tag, priority, type, sprint, stage, due date, and blocked status; quick filter chips on the board

### 4.3 Multiple views
- [ ] **Kanban board view** (existing, upgraded with swimlanes by assignee/epic/priority, WIP limits, quick filters, and live updates)
- [ ] **Table view:** compact spreadsheet-like list with sortable columns, inline editing (stage, priority, assignee, tags, estimate, due date), and bulk actions
- [ ] **Calendar view:** monthly/weekly calendar displaying work items by `due_to` and sprint date ranges, with drag-to-reschedule and quick task creation

### 4.4 Built-in Google Calendar integration
- [ ] Self-written Google Calendar API v3 integration (reusing the Phase 2 self-written OAuth2 infrastructure with calendar scopes and encrypted refresh token storage)
- [ ] Sync work items with due dates and sprint milestones to a dedicated Lumna calendar (one-way push first, optional two-way sync via webhooks/incremental sync tokens)
- [ ] Per-user calendar connection settings & selective sync rules (e.g. "only assigned to me")
- [ ] Designed behind a clean module/event boundary so it can later be extracted into an official Lua extension in Phase 6 without breaking user workflows

**Done when:** a team can run full Scrum or Kanban cycles end-to-end (backlog → sprint planning →
board/table/calendar views → burndown/velocity) with tags, search, and Google Calendar sync.

---

## Phase 5: CLI, Docs, Packaging & v1.0.0

Polish the user experience, make Lumna completely drivable by humans and AI agents via CLI,
publish real documentation, package it cleanly, and battle-test it in real deployments.

See also: [docs/cli.md](docs/cli.md), [docs/docs-site.md](docs/docs-site.md),
[ADR-0001](docs/adr/0001-database-and-distribution.md).

### 5.1 Agent-ready CLI with full feature parity
- [ ] **Personal Access Tokens (PATs) / API keys** (`lmn_pat_...` Bearer tokens, stored hashed, workspace- and permission-scoped, expiring, revocable) for remote CLI, scripts, and AI agents ([ADR-0002](docs/adr/0002-auth-and-sessions.md))
- [ ] Dual operating mode:
  - **Operator / local mode** (direct DB/admin tasks: `serve`, `migrate`, backup/restore, password reset, role promotion)
  - **Client / remote mode** (talks to a running Lumna HTTP API using PAT auth, configurable profiles/contexts)
- [ ] Full command coverage across all domains: workspaces, projects, scopes/boards, stages, sprints, work items (CRUD, move, assign, tag, link, search), comments, attachments, identities, invitations
- [ ] **AI-agent & automation ergonomics:** `--json` structured output on every command, non-interactive flags (no forced prompts), deterministic exit codes, stdin/pipe support, concise schema/help descriptions
- [ ] Shell completions (`bash`, `zsh`, `fish`) and generated `man`-style CLI docs

### 5.2 Design system & UI polish
- [ ] Finish retiring legacy Bootstrap utility remnants (`resources/assets/css/styles.css` and compatibility classes) in favor of a unified token-based SCSS + Angular Material design system
- [ ] Design tokens (colors, spacing, typography), polished light & dark themes, consistent empty/loading/error states
- [ ] UX review of core flows: onboarding/setup, boards, backlog & sprints, task detail, comments, attachments, settings
- [ ] Accessibility: keyboard navigation & shortcuts, focus management, contrast, ARIA labels
- [ ] Responsive layout for tablets and phones
- [ ] Realtime collaboration on boards, tables, and task details without reload

### 5.3 Documentation site (Hugo)
See [docs/docs-site.md](docs/docs-site.md).
- [ ] Set up a simple static documentation site using **Hugo** (fast, single-binary, zero heavy JS toolchain, Go-native)
- [ ] Content: quick start, installation guides (binary, Docker, Linux packages), configuration reference, database/backup/upgrade runbooks, Agile user guide, CLI reference, architecture & contribution guide
- [ ] Interactive API reference generated directly from `resources/openapi/openapi.yaml`
- [ ] Automated build & deployment (Netlify or GitLab Pages) on push to `main`

### 5.4 Packaging, real-world deployment & battle-testing
- [ ] **Container delivery:** production multi-stage `Dockerfile` (single image), example `docker-compose.yml` (with DB, optional RabbitMQ, reverse proxy / TLS)
- [ ] **Linux & desktop packaging:** release artifacts according to [ADR-0001](docs/adr/0001-database-and-distribution.md) — static binaries, `.deb` (Debian/Ubuntu), `.rpm` (Fedora/RHEL `dnf`), and `AppImage`
- [ ] Automated release pipeline: versioned binaries, checksums, container images, packages, changelog
- [ ] **Real-world deployment & dogfooding:**
  - Install and configure Lumna from scratch on a real VPS/server (behind Caddy/Nginx with HTTPS, real SMTP, real Google OAuth & Calendar)
  - Test backup, restore, and version upgrade migrations on real data
  - Use Lumna daily to manage Lumna's own roadmap and issues, fixing every rough edge found in real usage
  - Basic load, WebSocket reconnect, and soak testing
- [ ] Squash all pre-release SQL migrations into a single initial schema before v1.0.0
- [ ] **Release v1.0.0**

**Done when:** v1.0.0 is tagged, packaged, documented on the public Hugo site, controllable end-to-end
by both humans and AI agents via CLI, and proven in a real production-like deployment.

---

## Phase 6: Extensions (Lua Runtime & Marketplace)

Only after v1.0.0 is solid: open Lumna up for safe, sandboxed scripting and community extensions.
Integrations that other project managers hardcode into their core can live here as Lua extensions.

Prerequisites completed in Phases 1–5: Transactional Outbox & RabbitMQ event broker,
fail-closed RBAC authorization layer, stable API/domain contracts, and production storage.

### 6.1 Extension engine foundation
- [ ] `app/extensions` subsystem: manager, installer, registry, dispatcher, host, runtime
- [ ] Package format (ZIP + `manifest.yaml`) and manifest schema (permissions, hooks, config schema)
- [ ] Install / enable / disable / configure lifecycle
- [ ] Versioned Extension Host API

### 6.2 Lua runtime
- [ ] Runtime interface with a GopherLua (or equivalent) implementation
- [ ] Strict sandbox: no `io`, `os`, or `debug`; module loader restricted to the extension's directory
- [ ] Namespaced Host API (`lumna.work_items`, `lumna.events`, `lumna.notifications`, `lumna.storage`, `lumna.http`), mapped to module contracts via DTOs
- [ ] One VM per execution worker, instruction limits, memory limits, timeouts, and context cancellation

### 6.3 Extension security
- [ ] Dedicated extension actor with least-privilege permissions and explicit workspace scope
- [ ] Permission checks on every Host API call
- [ ] Opaque credential handles for secrets (never exposed as raw strings to Lua)
- [ ] Egress HTTP client enforcing domain allowlists and blocking SSRF / private IP ranges
- [ ] Rate limits, audit logs, and package validation (path traversal, zip bombs, size limits)

### 6.4 Events & extension storage
- [ ] Extension dispatcher fed by the outbox / RabbitMQ event broker with retries, timeouts, and dead-letter logs
- [ ] Extension storage API: isolated collections, per-extension quotas, and pagination

### 6.5 First extensions & marketplace
- [ ] Official extensions: GitLab/GitHub integration, webhooks, Discord/Slack/Telegram notifications, and optional extraction of Google Calendar sync
- [ ] Extension SDK, templates, local dev mode, and live extension log viewer
- [ ] Install from local ZIP or Git repository
- [ ] Extension marketplace / app store and private registries: signed packages, checksums, update verification (TUF / Sigstore)
- [ ] Optional process or container isolation for untrusted community extensions

**Done when:** a developer can write, install, and run a sandboxed Lua extension that reacts to
Lumna events and talks to external services under enforced permissions.

---

## Phase 7: Ecosystem & Growth

Post-extension ecosystem expansion, prioritized by real usage. See also
[docs/feature-ideas.md](docs/feature-ideas.md).

- [ ] **Terminal UI (TUI):** LazyGit-style interactive terminal interface (new adapter in `app/adapters/tui`)
- [ ] **Standalone desktop app:** lightweight desktop wrapper (e.g., Wails/WebView or local launcher) paired with `AppImage` / native installers
- [ ] **Pages, notes & knowledge base:** wiki/docs module with a modern Markdown editor linked to projects and work items
- [ ] **Time tracking & Pomodoro mode:** timers, work logs, and browser notifications (ideally built as an official extension)
- [ ] **Browser extension:** quick-capture tasks with screenshots during meetings or UI reviews
- [ ] **Data export, import & migration:** full JSON workspace export/import; importers from Jira, Trello, Linear, and GitLab Issues
- [ ] **Custom email templates & branding:** customizable SMTP templates and board backgrounds
- [ ] **Reactions & lightweight project discussions:** emoji reactions on comments, GitHub Discussions-style threads

---

## Principles

- **Foundation first:** no flashy features on top of broken core behavior, missing tests, or unverified security.
- **Self-written core:** avoid heavy third-party SaaS lock-in (e.g. external auth platforms); keep core subsystems understandable and self-contained.
- **Every bug fix lands with a test** at the lowest level that reproduces it.
- **Self-hosting stays simple:** minimal setup and configuration, optional external services (like RabbitMQ or S3).
- **Module boundaries hold:** modules communicate only through `contract` packages and events; extensions only through the Host API.
- **Security by default:** fail closed on permissions, sanitize untrusted input, and treat third-party extensions as untrusted.
- **Agent-friendly by design:** every user workflow should also be scriptable via the CLI and documented API.
