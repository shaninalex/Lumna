# ADR-0001: Database Engine & Application Distribution Strategy

- **Status:** Proposed (Decision required before end of Phase 1)
- **Related issues:** [#31](https://gitlab.com/shaninalex/lumna/-/issues/31),
  [#32](https://gitlab.com/shaninalex/lumna/-/issues/32),
  [#53](https://gitlab.com/shaninalex/lumna/-/issues/53)

## Context

Lumna aims to be easy to self-host and run locally, while also being reliable for multi-user
teams in production. Currently, development uses SQLite (via GORM), while earlier plans leaned
toward moving to **PostgreSQL-only** for production.

However, moving to PostgreSQL-only creates a tension with **desktop and lightweight local
distribution** (`AppImage`, `.deb`, `.rpm` for `dnf`, single binary):

- Requiring a local user to install, configure, and maintain a separate PostgreSQL daemon breaks
  the "download and run" experience of a desktop package or single binary.
- Conversely, SQLite alone hits concurrency, typing, and operational limitations for multi-user
  team deployments (single writer lock, no `LISTEN/NOTIFY`, weaker schema enforcement, harder
  horizontal/backup operations).

We need a clear decision on both **database engine(s)** and **distribution targets** so that
the persistence refactor ([#31](https://gitlab.com/shaninalex/lumna/-/issues/31)), schema design
([#32](https://gitlab.com/shaninalex/lumna/-/issues/32)), and Phase 5 packaging align.

---

## Database Options Evaluated

### Option A: PostgreSQL Only
Drop SQLite completely and build exclusively on PostgreSQL (`pgx` + `sqlc` or explicit SQL).

- **Pros:**
  - Single SQL dialect, single migration set, zero behavioral divergence between dev and prod.
  - First-class types (`timestamptz`, `citext`, `jsonb`, arrays), `LISTEN/NOTIFY` for instant
    outbox wakeups, strong full-text search (`tsvector` + GIN), high concurrent write throughput.
  - Proven production backup/PITR tooling (`pg_dump`, `pgBackRest`, managed Postgres).
- **Cons:**
  - Local / desktop packaging (`AppImage`, `.deb`, `.rpm`) cannot run completely standalone
    unless it either (1) requires Docker / system PostgreSQL, or (2) bundles an embedded
    PostgreSQL runtime (large binary ~50–100 MB, extra process lifecycle complexity).

### Option B: Turso / libSQL (Embedded + Server)
Use libSQL (Turso's SQLite fork) as the single database engine — embedded local file for
desktop/single-node, or `sqld` / Turso server for remote/replicated deployments.

- **Pros:**
  - True single-file local mode (ideal for `AppImage`, standalone binary, and `.deb`/`.rpm`
    desktop installs with zero external daemon).
  - SQLite-compatible SQL dialect with optional embedded replicas and HTTP/remote server mode.
  - Much simpler local setup than PostgreSQL.
- **Cons:**
  - Still inherits SQLite's core write-concurrency model (single writer per DB unless sharded)
    and looser type system compared to Postgres.
  - No native `LISTEN/NOTIFY` (outbox relay relies on polling or in-process signaling).
  - Smaller operational ecosystem than PostgreSQL for enterprise self-hosters (fewer DBA tools,
    fewer managed self-host expectations).
  - Go driver maturity / CGO considerations (`go-libsql` vs pure-Go `modernc.org/sqlite`).

### Option C: Dual-Driver Behind a Strict Persistence Port (SQLite/libSQL + PostgreSQL)
Keep the persistence layer behind a clean repository / Unit of Work port ([#31](https://gitlab.com/shaninalex/lumna/-/issues/31)):
- **SQLite / libSQL** for single-user, local desktop (`AppImage`), and tiny single-binary installs.
- **PostgreSQL** for team / server / Docker production installs.

- **Pros:**
  - Best user experience for *both* worlds: zero-setup local/desktop app AND battle-tested
    PostgreSQL for teams.
  - Encourages clean, portable repository boundaries.
- **Cons:**
  - Highest maintenance cost: two sets of SQL migrations, two SQL dialects (`$1` vs `?`,
    `FTS5` vs `tsvector`, `RETURNING` nuances), and CI must run the entire test suite against
    both drivers.

---

## Distribution Formats Evaluated

| Format | Target Audience | Fit with Postgres-only | Fit with libSQL / Dual-Driver |
|---|---|---|---|
| **Single Docker image (+ Compose)** | Self-hosters, VPS, homelab, teams | **Excellent** (app container + `postgres` service in `docker-compose.yml`, optional `rabbitmq`) | **Excellent** (single container with mounted volume, or external Postgres) |
| **Static binary (`lumna`)** | Power users, CLI/AI agents, custom Linux servers | **Good** (connects to external Postgres via DSN) | **Excellent** (runs out-of-the-box with local file DB, or connects to Postgres) |
| **`.deb` / `.rpm` (`apt` / `dnf`)** | Linux server & desktop users | **Good for servers** (systemd service + optional `Suggests: postgresql`) | **Excellent** (works immediately as local service or desktop backend) |
| **`AppImage`** | Linux desktop / zero-install local usage | **Poor** (requires external/Docker DB or heavy bundled Postgres) | **Excellent** (truly portable single-file local app) |

---

## Preliminary Recommendation

Before committing, weigh how important **zero-dependency desktop (`AppImage`)** is for v1.0.0:

1. **If v1.0.0 prioritizes server/self-hosted teams first** (VPS, Docker Compose, systemd `.deb`/`.rpm` + external Postgres):
   - Choose **Option A (PostgreSQL-only)** for v1.0.0.
   - Ship a **single Docker image** + `docker-compose.yml`, static binaries, and `.deb`/`.rpm`
     server packages.
   - Revisit desktop `AppImage` in Phase 7 either as a thin desktop client connecting to a Lumna
     server or via an embedded DB adapter later.
2. **If v1.0.0 must also work as a standalone zero-setup desktop/local app (`AppImage` / single binary with no external DB):**
   - Compare **Option B (libSQL/Turso)** vs **Option C (SQLite/libSQL + PostgreSQL)** via a
     short 2-day spike once the Persistence Port ([#31](https://gitlab.com/shaninalex/lumna/-/issues/31))
     is in place: test migrations, full-text search, outbox polling, and concurrent writes under
     realistic load.

## Next Steps

- [ ] Finish Persistence Port & Unit of Work refactor ([#31](https://gitlab.com/shaninalex/lumna/-/issues/31))
- [ ] Run a focused spike comparing PostgreSQL (`pgx`) vs libSQL (`sqld`/embedded) on migrations,
      full-text search, and outbox throughput
- [ ] Record the final decision in this ADR (change status from `Proposed` to `Accepted`)
- [ ] Follow up with `ADR-0002` covering production migrations, backups, and recovery ([#53](https://gitlab.com/shaninalex/lumna/-/issues/53))
