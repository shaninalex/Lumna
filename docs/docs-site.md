# Documentation Site Plan (Hugo)

Lumna needs a fast, clean, maintainable static documentation site before v1.0.0 (Phase 5.3 of
[ROADMAP.md](../ROADMAP.md)) so self-hosters, contributors, and AI-agent/CLI users can install,
configure, and operate Lumna without reading source code.

## Why Hugo?

- **Go-native & single binary:** matches Lumna's Go stack and avoids pulling in a heavy
  Node/React build pipeline just to render Markdown.
- **Fast & simple:** builds hundreds of pages in milliseconds; trivial to run locally and in CI.
- **Plain Markdown:** pages stay readable directly in GitLab and in editors, with minimal
  frontmatter.
- **Strong documentation themes:** lightweight themes like **Hextra** or **Hugo Book** provide
  sidebar navigation, full-text search (FlexSearch), dark mode, callouts, and code copy buttons
  out of the box.

## Proposed Site Structure (`website/` or `docs-site/`)

Keep internal engineering design docs & ADRs in `docs/` and user/operator documentation in a
dedicated Hugo site (or mount `docs/` sections via Hugo module mounts to avoid duplication):

```text
docs-site/
├── hugo.toml
└── content/
    ├── _index.md                 # Landing page & quick overview
    ├── getting-started/
    │   ├── quick-start.md        # Local run in 2 minutes
    │   ├── docker.md             # Docker & Docker Compose deployment
    │   ├── linux-packages.md     # Binary, .deb, .rpm (dnf), AppImage
    │   └── configuration.md      # config.yaml & environment variables reference
    ├── operations/
    │   ├── database-and-backups.md
    │   ├── migrations-and-upgrades.md
    │   ├── reverse-proxy-tls.md  # Caddy & Nginx (including WebSockets)
    │   ├── oauth-google.md       # Setting up Google OAuth & Calendar credentials
    │   ├── rabbitmq.md           # Optional external event broker setup
    │   └── security.md           # Hardening checklist for self-hosters
    ├── user-guide/
    │   ├── workspaces-and-roles.md
    │   ├── agile-sprints-backlog.md
    │   ├── views-and-search.md   # Kanban, Table, Calendar, Tags
    │   ├── comments-attachments.md
    │   └── google-calendar.md
    ├── cli/
    │   ├── overview.md           # Local operator vs remote API client modes
    │   ├── commands.md           # Auto-generated from Cobra CLI docs
    │   └── ai-agents.md          # Using --json & PATs with AI coding agents
    ├── api/
    │   └── reference.md          # Rendered from resources/openapi/openapi.yaml (Scalar/Redoc)
    └── development/
        ├── architecture.md
        └── contributing.md
```

## Automation & Deployment

- **CLI docs generation:** generate Markdown command reference directly from Cobra
  (`cobra/doc`) during CI so CLI documentation never drifts from the binary.
- **OpenAPI reference:** embed `resources/openapi/openapi.yaml` and render it on a static page
  (e.g., Scalar or Redoc static bundle) so API docs stay in sync with the contract.
- **Hosting:** auto-build and deploy on push to `main` via GitLab Pages or Netlify.
