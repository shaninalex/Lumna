# Agile Methodology, Collaboration & Views Specification

This document outlines the functional scope for **Phase 3 (Collaboration & Media)** and
**Phase 4 (Full Agile & Productivity)** in [ROADMAP.md](../ROADMAP.md).

## 1. Collaboration & Media (Phase 3)

### File Attachments
- **Storage port (`BlobStorage`):**
  - `local`: stores files on disk under a configured data directory using content-addressed or
    UUID keys (never raw user filenames).
  - `s3`: S3-compatible object storage (MinIO, Cloudflare R2, AWS S3) for multi-replica setups.
- **Capabilities:**
  - Upload files via multipart or presigned/streamed endpoints, attach to work items and comments.
  - Workspace-scoped authorization on every upload/download (no public unauthenticated file URLs).
  - MIME sniffing, max file size & workspace storage quotas, safe download headers
    (`Content-Disposition`, `X-Content-Type-Options: nosniff`).
  - Orphan cleanup job removes unreferenced blobs after a grace period.

### Task Comments
- Full CRUD comments attached to a `work_item`:
  - Markdown/rich text content (sanitized before render), edit history/edited badge, soft delete.
  - `@username` / member mentions resolved on save → emits `tracker.comment.mentioned` via
    the outbox → creates in-app notification + optional email.
  - Inline attachment references (screenshots, logs, documents).
  - Unified activity feed on the task detail view: toggle between **All**, **Comments**, and
    **Activity (Journal)**.
  - Live updates via WebSockets when teammates post or edit comments.

### Avatars & Custom Icons
Built directly on top of the Attachments subsystem:
- **User avatars:** upload image → server-side validation & resized thumbnail (WebP/PNG) →
  fallback to monogram initials.
- **Project & Workspace icons:** custom uploaded icon or built-in icon/color preset so teams can
  distinguish workspaces and projects at a glance.

---

## 2. Full Agile Methodology (Phase 4)

The initial schema (`resources/migrations/20261116005709_init.up.sql`) already anticipates
`sprints`, `work_items.type`, `parent_id`, `sprint_id`, `estimate`, `priority`, `due_to`,
`stages.wip_limit`, and `work_item_relations`. Phase 4 turns these primitives into a complete
Agile workflow.

### Work Item Hierarchy & Relations
- **Types:** `epic`, `story`, `task`, `bug`, `subtask`.
- **Hierarchy:** `parent_id` links subtasks to stories/tasks and stories/tasks to epics, with
  automatic completion progress indicators on parent cards.
- **Relations:** `blocks`, `blocked_by`, `relates_to`, `duplicates` backed by
  `work_item_relations`, with visual "Blocked" badges and cycle prevention.

### Backlog & Sprint Lifecycle
- **Backlog view:** dedicated prioritized list of items not yet in an active sprint (`sprint_id IS NULL`),
  supporting drag-and-drop ranking, quick inline creation, estimation, and dragging items into
  upcoming sprints.
- **Sprint states:** `planned` → `active` → `completed`.
  - Fields: `name`, `goal`, `start_date`, `end_date`, `status`.
  - Starting a sprint validates dates/scope; completing a sprint prompts where to move unfinished
    items (backlog or next planned sprint) and records a completion snapshot for reporting.
- **Kanban mode:** teams that do not use time-boxed sprints can run continuous Kanban with
  per-stage **WIP limits** and visual limit warnings.

### Estimation & Agile Metrics
- **Estimates:** configurable estimation unit per project (Story Points — Fibonacci `1, 2, 3, 5, 8, 13, 21` —
  or hours).
- **Charts & reports:**
  - **Sprint Burndown:** remaining points/items per day vs ideal guideline.
  - **Velocity Chart:** committed vs completed points across recent sprints.
  - **Cycle / Lead Time:** time spent in active stages based on `journal` transition timestamps.

---

## 3. Tags, Search & Multiple Views

### Tags / Labels
- Project- or workspace-scoped tags (`name`, `color`, `description`), many-to-many join table
  `work_item_tags`.
- Manage tags from project settings or create inline while editing a task.

### Board & Global Search
- Instant filtering on the active board/table by keyword, assignee, tag, priority, type, sprint,
  stage, due date range, and blocked state.
- Backend full-text search across work item titles, descriptions, comments, and numeric/key IDs
  (using Postgres `tsvector` + GIN or SQLite FTS5 depending on [ADR-0001](adr/0001-database-and-distribution.md)).

### Views
Users can switch views on any project/scope while preserving active filters:
1. **Kanban Board View:** columns by stage, optional swimlanes (by assignee, epic, or priority),
   drag-and-drop reordering, WIP indicators.
2. **Table View:** dense, sortable tabular view with inline editing (stage, assignee, priority,
   tags, sprint, estimate, due date) and multi-select bulk actions.
3. **Calendar View:** monthly/weekly grid displaying tasks by `due_to` and sprint date bars,
   supporting drag-to-reschedule and click-to-create on a date.

---

## 4. Built-in Google Calendar Integration

Calendar sync is treated as **essential core functionality** in Phase 4 so Lumna is immediately
useful for day-to-day scheduling, while being structured cleanly behind an internal module
boundary so it can optionally be extracted into an official Lua extension in Phase 6.

- **Self-written OAuth & API client:** reuses the self-written Google OAuth2 flow from Phase 2
  with Google Calendar REST API v3 calls directly from Go (no third-party sync SaaS).
- **Security:** OAuth refresh tokens stored encrypted at rest using application key material.
- **Sync behavior:**
  - Triggered asynchronously via the Transactional Outbox (`tracker.work_item.updated`,
    `tracker.sprint.started`, etc.) so calendar latency never slows down board actions.
  - Phase 4.4 MVP: one-way push of assigned/project work items with `due_to` and sprint
    milestones into a dedicated "Lumna" calendar.
  - Follow-up: optional two-way sync via Google Calendar `syncToken` / webhook channel so
    rescheduling an event in Google Calendar updates `due_to` in Lumna.
