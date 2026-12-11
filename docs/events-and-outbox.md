# Events, Transactional Outbox & RabbitMQ Interface

Related issue: [#23](https://gitlab.com/shaninalex/lumna/-/issues/23).

## Problem

Today, `EventBus.Publish` executes all subscribers synchronously inside the command's database
transaction. This creates several reliability and architectural issues:

- Subscriber errors behave inconsistently (some handlers roll back the whole business action,
  others swallow errors silently).
- External side effects (WebSocket pushes, emails, future webhooks or integrations) risk
  firing before transaction commit or being lost on crash.
- Subscribers cannot open new transactions or execute follow-up commands.
- External consumers and future Lua extensions have no reliable, replayable event stream.

## Two Event Categories

Lumna splits events into two explicit categories:

1. **Domain Events (synchronous, in-transaction):**
   - Strictly for invariants within the same bounded context where a subscriber failure *must*
     roll back the command.
   - Kept minimal and explicit.
2. **Integration Events (asynchronous, Transactional Outbox):**
   - Used for cross-module reactions (`journal`, `notifications`, WebSocket broadcasts,
     calendar sync, webhooks) and external/extension consumers.
   - Written to the `outbox` table inside the **same database transaction** as the business state
     change via `outbox.Record(ctx, event)`.
   - If the command rolls back, no outbox row exists; if it commits, delivery is guaranteed
     (at-least-once).

## Transactional Outbox Flow

```text
Command Handler
  ├── Mutate domain tables (within DB Tx)
  └── outbox.Record(ctx, IntegrationEvent) (same DB Tx)
        │
        ▼ (Tx commits)
Outbox Relay Worker (background goroutine in `serve`)
  ├── Poll pending rows (or wake via Postgres LISTEN/NOTIFY)
  ├── Dispatch to EventBroker.Publish(ctx, envelope)
  ├── Retry with exponential backoff on transient failure
  ├── Move to dead-letter state after max attempts
  └── Mark processed_at on success
```

### Outbox Record Shape (Draft)

| Column | Purpose |
|---|---|
| `id` / `event_id` | Monotonic ID + globally unique UUID for consumer idempotency |
| `topic` / `event_type` | Dot-delimited event name (e.g. `tracker.work_item.moved`, `tracker.comment.created`) |
| `workspace_id` | Tenant scope for routing, filtering, and permission checks |
| `actor_id` | Identity (or system/extension actor) that triggered the event |
| `payload` | Versioned JSON DTO (never internal DB models) |
| `attempts` / `next_attempt_at` | Retry scheduling with backoff |
| `last_error` | Diagnostic string for failed deliveries |
| `created_at` / `processed_at` / `dead_lettered_at` | Lifecycle timestamps |

### Handler & Consumer Rules

- **No swallowed errors:** `outbox.Record` only fails if writing the row fails; handlers always
  return that error.
- **Idempotent consumers:** Every subscriber deduplicates by `event_id` (or uses idempotent
  upserts) because outbox delivery is at-least-once.

## Pluggable Event Broker Interface (In-Process & RabbitMQ)

To keep simple single-node self-hosting dependency-free while enabling external integrations
and future modding/extensions, the outbox relay publishes through a transport-agnostic broker
interface:

```go
type Envelope struct {
    EventID     string
    Topic       string
    WorkspaceID int64
    ActorID     int64
    OccurredAt  time.Time
    Payload     []byte
}

type Publisher interface {
    Publish(ctx context.Context, env Envelope) error
}

type Consumer interface {
    Subscribe(ctx context.Context, topicPattern string, group string, handler func(context.Context, Envelope) error) error
}
```

### Drivers

1. **In-process driver (default):**
   - Dispatches directly from the outbox relay to registered in-process module subscribers
     (`journal`, `notifications`, `ws` hub) with zero extra infrastructure.
2. **RabbitMQ driver (optional, configured in `config.yaml`):**
   - Uses a topic exchange (e.g. `lumna.events`) so consumers can bind routing keys like
     `tracker.work_item.*` or `workspace.#`.
   - Supports **both publishing** Lumna domain events to RabbitMQ and **consuming** external
     commands/events back into Lumna (with strict schema validation and actor authorization).
   - Enables out-of-process workers, external automation pipelines, and future Phase 6
     extensions/mods (both in-process Lua and external services) to integrate cleanly without
     modifying Lumna's core code.
