package outbox

import (
	"context"
	"fmt"
	"time"

	"gitlab.com/shaninalex/lumna/app/core/bus"
	"gitlab.com/shaninalex/lumna/app/platform/clock"
	"gitlab.com/shaninalex/lumna/app/platform/database"
	"gorm.io/gorm"
)

var _ bus.EventStore = (*Store)(nil)

// Store persists and manages rows in the outbox table.
type Store struct {
	db    *database.DB
	clock clock.Clock
}

func NewStore(db *database.DB, clk clock.Clock) *Store {
	if clk == nil {
		clk = clock.System()
	}
	return &Store{
		db:    db,
		clock: clk,
	}
}

// Insert writes one or more outbox messages using the active transaction from ctx
// (if present) or a standalone statement otherwise.
func (s *Store) Insert(ctx context.Context, msgs ...Message) error {
	if len(msgs) == 0 {
		return nil
	}

	now := s.clock.Now().UTC()
	recs := make([]record, 0, len(msgs))
	for _, msg := range msgs {
		rec, err := recordFromMessage(msg, now)
		if err != nil {
			return err
		}
		recs = append(recs, rec)
	}

	if err := s.db.From(ctx).Create(&recs).Error; err != nil {
		return fmt.Errorf("outbox: insert: %w", err)
	}
	return nil
}

// Enqueue implements bus.EventStore by converting OutboxRecords to Messages
// and persisting them inside the active transaction from ctx.
func (s *Store) Enqueue(ctx context.Context, records ...bus.OutboxRecord) error {
	if len(records) == 0 {
		return nil
	}
	msgs := make([]Message, len(records))
	for i, r := range records {
		msgs[i] = Message{
			EventID:     r.EventID,
			EventType:   r.EventType,
			Subscriber:  r.Subscriber,
			Payload:     r.Payload,
			Headers:     r.Headers,
			MaxAttempts: r.MaxAttempts,
		}
	}
	return s.Insert(ctx, msgs...)
}

// Claim atomically selects up to limit due entries (either pending or processing
// with an expired lease) and marks them as processing with locked_until = now + lease.
func (s *Store) Claim(ctx context.Context, limit int, lease time.Duration) ([]Entry, error) {
	if limit <= 0 {
		return nil, nil
	}
	if lease <= 0 {
		lease = defaultLeaseDuration
	}

	now := s.clock.Now().UTC()
	lockedUntil := now.Add(lease)

	var claimed []record
	err := s.db.From(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.
			Where("(status = ? AND next_run_at <= ?) OR (status = ? AND locked_until IS NOT NULL AND locked_until <= ?)",
				StatusPending, now, StatusProcessing, now).
			Order("next_run_at ASC, id ASC").
			Limit(limit).
			Find(&claimed).Error; err != nil {
			return fmt.Errorf("outbox: select due entries: %w", err)
		}
		if len(claimed) == 0 {
			return nil
		}

		ids := make([]int64, len(claimed))
		for i, rec := range claimed {
			ids[i] = rec.ID
		}

		if err := tx.Model(&record{}).
			Where("id IN ?", ids).
			Updates(map[string]any{
				"status":       StatusProcessing,
				"locked_until": lockedUntil,
			}).Error; err != nil {
			return fmt.Errorf("outbox: lock entries: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	entries := make([]Entry, 0, len(claimed))
	for _, rec := range claimed {
		entry, err := rec.toEntry()
		if err != nil {
			return nil, err
		}
		entry.Status = StatusProcessing
		t := lockedUntil
		entry.LockedUntil = &t
		entries = append(entries, entry)
	}
	return entries, nil
}

// Complete marks a claimed entry as completed and clears any lock or previous error.
func (s *Store) Complete(ctx context.Context, id int64) error {
	now := s.clock.Now().UTC()
	if err := s.db.From(ctx).Model(&record{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"status":       StatusCompleted,
			"locked_until": nil,
			"last_error":   nil,
			"processed_at": now,
		}).Error; err != nil {
		return fmt.Errorf("outbox: complete entry %d: %w", id, err)
	}
	return nil
}

// Fail records a delivery failure for entry. If attempts reach max_attempts,
// the entry moves to dead; otherwise it is rescheduled as pending at nextRunAt.
func (s *Store) Fail(ctx context.Context, entry Entry, errMsg string, nextRunAt time.Time) error {
	attempts := entry.Attempts + 1
	updates := map[string]any{
		"attempts":     attempts,
		"locked_until": nil,
		"last_error":   errMsg,
	}

	if attempts >= entry.MaxAttempts {
		updates["status"] = StatusDead
	} else {
		updates["status"] = StatusPending
		updates["next_run_at"] = nextRunAt.UTC()
	}

	if err := s.db.From(ctx).Model(&record{}).
		Where("id = ?", entry.ID).
		Updates(updates).Error; err != nil {
		return fmt.Errorf("outbox: fail entry %d: %w", entry.ID, err)
	}
	return nil
}

// Cleanup deletes completed entries processed strictly before olderThan.
func (s *Store) Cleanup(ctx context.Context, olderThan time.Time) (int64, error) {
	res := s.db.From(ctx).
		Where("status = ? AND processed_at < ?", StatusCompleted, olderThan.UTC()).
		Delete(&record{})
	if res.Error != nil {
		return 0, fmt.Errorf("outbox: cleanup: %w", res.Error)
	}
	return res.RowsAffected, nil
}

// ReplayDead resets dead entries back to pending with attempts = 0.
// When ids is empty, all dead entries are replayed.
func (s *Store) ReplayDead(ctx context.Context, ids ...int64) (int64, error) {
	now := s.clock.Now().UTC()
	q := s.db.From(ctx).Model(&record{}).Where("status = ?", StatusDead)
	if len(ids) > 0 {
		q = q.Where("id IN ?", ids)
	}
	res := q.Updates(map[string]any{
		"status":       StatusPending,
		"attempts":     0,
		"next_run_at":  now,
		"locked_until": nil,
		"last_error":   nil,
	})
	if res.Error != nil {
		return 0, fmt.Errorf("outbox: replay dead: %w", res.Error)
	}
	return res.RowsAffected, nil
}
