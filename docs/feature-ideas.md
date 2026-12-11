# Feature Ideas & Parking Lot

This file tracks unscheduled ideas, future Phase 7 ecosystem candidates, and notes on ideas
that have been promoted into [ROADMAP.md](../ROADMAP.md).

## Promoted to Roadmap (v1.0.0 Foundation — Phases 1–5)

The following ideas originally lived here and are now scheduled in [ROADMAP.md](../ROADMAP.md):

- **RabbitMQ & pluggable event queue** → Phase 1.3 & [docs/events-and-outbox.md](events-and-outbox.md)
- **Database engine & delivery strategy (Postgres vs Turso/libSQL, Docker, `.deb`/`.rpm`, `AppImage`)** → Phase 1.5, Phase 5.4 & [ADR-0001](adr/0001-database-and-distribution.md)
- **Self-written OAuth 2.0 & RBAC roles/permissions** → Phase 2 & [docs/security.md](security.md)
- **File attachments, full task comments, avatars & custom icons** → Phase 3 & [docs/agile-and-tracker.md](agile-and-tracker.md)
- **Full Agile (sprints, backlog, estimates, relations), tags, search, Table & Calendar views, Google Calendar sync** → Phase 4 & [docs/agile-and-tracker.md](agile-and-tracker.md)
- **Agent-ready CLI & Hugo documentation site** → Phase 5 & [docs/cli.md](cli.md), [docs/docs-site.md](docs-site.md)

## Promoted to Extensions (Phase 6)

- **Plugins / Lua runtime & marketplace** — Safe sandboxed scripting loaded via manifest + Host API
- **Webhooks & external integrations** — Outbound webhooks, GitHub/GitLab commit & MR linking, Discord/Slack/Telegram notifications
- **Optional extraction of Google Calendar / Outlook Calendar sync** into official extensions

---

## Future Ideas (Phase 7 & Parking Lot)

### Pages, Notes & Knowledge Base
Built-in project documentation and notes with a modern Markdown editor (replacing or upgrading
`ngx-editor`), linked directly to projects and work items.

### Terminal UI (TUI) Mode
A full interactive terminal interface styled after LazyGit — implemented as a dedicated adapter
in `app/adapters/tui` talking to module contracts or the remote HTTP API without requiring a
browser. Includes `man`-like built-in command documentation.

### Standalone Desktop App
Rather than a separate PyQt6 rewrite, package the Angular UI in a lightweight standalone window
(e.g., Wails / system WebView) paired with an `AppImage` or native OS installer.

### Time Tracking & Pomodoro Mode
Built-in timer and Pomodoro working mode with start/stop logs attached to work items and
browser notifications — strong candidate to build as one of the first official Lua extensions.

### Browser Extension
Quick-capture extension to create a task or note on the fly (including capturing a screenshot
and URL during a meeting or UI review).

### Data Export, Backup & Migration Tools
- Full workspace export/import as portable JSON via the application layer.
- Importers from Trello, Jira, Linear, and GitLab Issues.

### Custom Email Templates & Board Personalization
- Customizable HTML/text templates for system notifications and invitations.
- Optional board background images, solid colors, or gradients (Trello-style).

### Reactions & Project Discussions
- Emoji reactions on task comments.
- Lightweight GitHub Discussions-style project conversations (distinct from a full Slack
  real-time chat clone, which is likely out of scope for Lumna).
