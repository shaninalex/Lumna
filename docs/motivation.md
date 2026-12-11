# Motivation

I want to build a simple, fast, and easy-to-manage self-hosted project tracking application
with a clean UI that stays free and under my control.

Why?
- Jira is heavy and subscription-gated.
- ClickUp feels slow and overloaded with features and UI complexity.
- Notion is also slow for focused issue tracking.
- Trello is too limited without paid add-ons.

Lumna is also a hands-on engineering playground for learning architectural approaches, patterns,
and techniques (modular monoliths, CQRS/message buses, transactional outbox, self-written OAuth,
and eventually a sandboxed Lua extension runtime). Some decisions deliberately favor building
clean, self-contained components over pulling in third-party SaaS platforms or black-box wrappers.

## Core Features (v1.0.0 Foundation)
- Workspaces, projects, boards (scopes/stages), and full Agile workflows (backlog, sprints,
  epics/subtasks, estimates, relations, metrics)
- Tasks with rich descriptions, comments, file attachments, tags, and search
- Multiple views: Kanban board, Table view, Calendar view + built-in Google Calendar sync
- Role-based access control (RBAC) and self-written Google OAuth 2.0 / OIDC
- Clean REST API, realtime WebSocket updates, and a full-parity agent-friendly CLI
- Reliable event system (Transactional Outbox + optional RabbitMQ broker)

## Beyond v1.0.0 (Extensions & Ecosystem)
- Sandboxed Lua extension runtime and extension marketplace
- GitHub/GitLab integrations, webhooks, chat notifications (as extensions)
- Pages / notes / documentation module
- Time tracking & Pomodoro mode
- Terminal UI (LazyGit-style) and standalone desktop wrapper

## AI Usage

AI tools are used to assist with repetitive tasks, documentation organization, and test writing,
while architectural decisions and core design remain intentionally driven by hand.
