# Lumna CLI

The Lumna CLI is a first-class interface to the application — not just a way to start the
HTTP server. It is used for server lifecycle, migrations, operator administration, scripting,
and (as it matures in Phase 5) full day-to-day usage by humans and **AI coding agents**.

```bash
lumna --config=<path-to-config.yaml> <command> [flags]
```

## Current Commands

> **Status:** The current CLI only covers server startup, database migrations, and a minimal
> set of entity creation commands (see issue [#35](https://gitlab.com/shaninalex/lumna/-/issues/35)
> and Phase 5.1 of [ROADMAP.md](../ROADMAP.md)).

### Server & Migrations
- `lumna serve [--email-queue] [--refresh-tokens-cleaner]` — Run the HTTP/WebSocket server and background workers
- `lumna migrate apply` — Apply all pending database migrations
- `lumna migrate down [N]` — Roll back `N` migrations (or `--all`)
- `lumna migrate force VERSION` — Force the schema migration version (recovery)
- `lumna migrate version` — Print current migration version and dirty state
- `lumna migrate create <name>` — Generate a new `.up.sql` / `.down.sql` migration pair

### Entity Commands (Local / Direct DB)
- `lumna identity create` / `lumna identity list`
- `lumna workspace create` / `lumna workspace add_member`
- `lumna project create`
- `lumna scope create`
- `lumna stage create`

Run `lumna <command> --help` for flags on each subcommand.

---

## Planned CLI v2 (Phase 1.2 + Phase 5.1)

Today's CLI is missing task/work-item operations, read/update/delete commands, remote API
access, and machine-readable output — which prevents both operators and AI agents from driving
Lumna reliably from the terminal.

### 1. Lifecycle & Operator Fixes (Phase 1.2, #35)
- Lazy app initialization so `--help` and `migrate create` work without a database or config file.
- Non-zero exit codes on all errors and recovered panics; errors strictly on `stderr`.
- Operator recovery commands: `identity set-password`, `workspace list`, `workspace set-role`,
  and backup/restore helpers.

### 2. Full Feature Parity & Remote Mode (Phase 5.1)
- **Dual mode:**
  - **Local / operator mode** (uses `--config` and talks to the DB directly for admin/server ops).
  - **Remote / client mode** (talks to a running Lumna instance over HTTP using Personal Access
    Tokens introduced in Phase 5, with named server profiles in `~/.config/lumna/`).
- **Complete domain coverage:**
  - `work-item` (`list`, `get`, `create`, `update`, `move`, `assign`, `tag`, `link`, `delete`, `search`)
  - `comment` (`list`, `add`, `edit`, `delete`)
  - `attachment` (`upload`, `download`, `list`, `delete`)
  - `sprint` (`list`, `create`, `start`, `complete`, `add-item`)
  - `workspace`, `project`, `scope`, `stage`, `tag`, `identity`, `invitation` (full CRUD)

### 3. AI-Agent & Automation Ergonomics
- `--json` flag on every command returning stable, documented JSON payloads on `stdout`
  (zero ANSI escape codes or extra banners when piping).
- Fully non-interactive flags on all commands (never hang waiting for stdin prompts when
  required flags are provided).
- Deterministic exit codes (validation vs auth vs not-found vs server error).
- Auto-generated shell completions (`bash`, `zsh`, `fish`) and `man`-style command reference
  published on the Hugo docs site.
