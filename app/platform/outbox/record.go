package outbox

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
	"uuid"
)

const (
	StatusPending    = "pending"
	StatusProcessing = "processing"
	StatusCompleted  = "completed"
	StatusDead       = "dead"

	DefaultMaxAttempts = 5
)

// Message is the input payload inserted into the outbox table for a subscriber.
type Message struct {
	EventID     string
	EventType   string
	Subscriber  string
	Payload     string
	Headers     map[string]string
	MaxAttempts int
}

// Entry represents a persisted row in the outbox table.
type Entry struct {
	ID          int64
	EventID     string
	EventType   string
	Subscriber  string
	Payload     string
	Headers     map[string]string
	Status      string
	Attempts    int
	MaxAttempts int
	NextRunAt   time.Time
	LockedUntil *time.Time
	LastError   string
	CreatedAt   time.Time
	ProcessedAt *time.Time
}

type record struct {
	ID          int64          `gorm:"primaryKey;autoIncrement;column:id"`
	EventID     string         `gorm:"column:event_id;not null"`
	EventType   string         `gorm:"column:event_type;not null"`
	Subscriber  string         `gorm:"column:subscriber;not null"`
	Payload     string         `gorm:"column:payload;not null"`
	Headers     sql.NullString `gorm:"column:headers"`
	Status      string         `gorm:"column:status;not null"`
	Attempts    int            `gorm:"column:attempts;not null"`
	MaxAttempts int            `gorm:"column:max_attempts;not null"`
	NextRunAt   time.Time      `gorm:"column:next_run_at;not null"`
	LockedUntil sql.NullTime   `gorm:"column:locked_until"`
	LastError   sql.NullString `gorm:"column:last_error"`
	CreatedAt   time.Time      `gorm:"column:created_at;not null"`
	ProcessedAt sql.NullTime   `gorm:"column:processed_at"`
}

func (record) TableName() string { return "outbox" }

func recordFromMessage(msg Message, now time.Time) (record, error) {
	if msg.EventType == "" {
		return record{}, fmt.Errorf("outbox: event_type is required")
	}
	if msg.Subscriber == "" {
		return record{}, fmt.Errorf("outbox: subscriber is required")
	}

	eventID := msg.EventID
	if eventID == "" {
		eventID = uuid.NewV7().String()
	}

	maxAttempts := msg.MaxAttempts
	if maxAttempts <= 0 {
		maxAttempts = DefaultMaxAttempts
	}

	var headers sql.NullString
	if len(msg.Headers) > 0 {
		raw, err := json.Marshal(msg.Headers)
		if err != nil {
			return record{}, fmt.Errorf("outbox: marshal headers: %w", err)
		}
		headers = sql.NullString{String: string(raw), Valid: true}
	}

	utcNow := now.UTC()
	return record{
		EventID:     eventID,
		EventType:   msg.EventType,
		Subscriber:  msg.Subscriber,
		Payload:     msg.Payload,
		Headers:     headers,
		Status:      StatusPending,
		Attempts:    0,
		MaxAttempts: maxAttempts,
		NextRunAt:   utcNow,
		CreatedAt:   utcNow,
	}, nil
}

func (r record) toEntry() (Entry, error) {
	entry := Entry{
		ID:          r.ID,
		EventID:     r.EventID,
		EventType:   r.EventType,
		Subscriber:  r.Subscriber,
		Payload:     r.Payload,
		Status:      r.Status,
		Attempts:    r.Attempts,
		MaxAttempts: r.MaxAttempts,
		NextRunAt:   r.NextRunAt.UTC(),
		CreatedAt:   r.CreatedAt.UTC(),
	}

	if r.Headers.Valid && r.Headers.String != "" {
		var h map[string]string
		if err := json.Unmarshal([]byte(r.Headers.String), &h); err != nil {
			return Entry{}, fmt.Errorf("outbox: unmarshal headers for entry %d: %w", r.ID, err)
		}
		entry.Headers = h
	}

	if r.LockedUntil.Valid {
		t := r.LockedUntil.Time.UTC()
		entry.LockedUntil = &t
	}
	if r.LastError.Valid {
		entry.LastError = r.LastError.String
	}
	if r.ProcessedAt.Valid {
		t := r.ProcessedAt.Time.UTC()
		entry.ProcessedAt = &t
	}

	return entry, nil
}
