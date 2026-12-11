# Lumna Documentation

Welcome to the repository documentation for Lumna. These files serve as engineering design
docs, architecture decision records, and source material for the upcoming Hugo documentation site.

## Overview & Planning

- [README](../README.md) — Project overview, stack, build, and local development setup
- [ROADMAP](../ROADMAP.md) — Phased roadmap from core foundation through v1.0.0 and Lua extensions
- [Motivation](motivation.md) — Why Lumna exists and its design philosophy
- [Feature Ideas](feature-ideas.md) — Unscheduled ideas and future Phase 7 / extension candidates
- [CHANGELOG](../CHANGELOG.md) — Release history

## Architecture & Design Specs

- [Architecture Overview](architecture.md) — Modular monolith layout, bus pipeline, and module boundaries
- [Events, Outbox & RabbitMQ](events-and-outbox.md) — Transactional Outbox and pluggable event broker interface
- [Agile, Collaboration & Views](agile-and-tracker.md) — Attachments, comments, avatars, sprints, backlog, tags, search, views, and Google Calendar sync
- [Security & Audit Checklist](security.md) — RBAC, self-written Google OAuth, session hardening, upload safety, and pre-v1.0.0 audit checklist
- [Documentation Site Plan (Hugo)](docs-site.md) — Structure and automation plan for the public static docs site

## Architecture Decision Records (ADRs)

- [ADR-0001: Database Engine & Application Distribution](adr/0001-database-and-distribution.md) — Evaluating PostgreSQL vs Turso/libSQL vs dual-driver alongside Docker, `.deb`/`.rpm`, and `AppImage`
- [ADR-0002: Authentication & Session Management](adr/0002-auth-and-sessions.md) — Stateful opaque browser sessions through Phase 4, self-written Google OAuth in Phase 2, and Personal Access Tokens in Phase 5

## Tooling & Interfaces

- [CLI Reference & Roadmap](cli.md) — Current CLI commands and planned agent-ready CLI v2
- [Build & Release Scripts](bin.md) — `bin/release.sh` and `Makefile` workflows
- [OpenAPI Specification](../resources/openapi/openapi.yaml) — HTTP API contract
- [Frontend README](../frontend/README.md) — Angular SPA structure and commands
