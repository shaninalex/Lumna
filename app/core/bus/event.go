package bus

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"uuid"
)

// Event is a domain or integration fact published through the EventBus.
type Event interface {
	EventName() string
}

// OutboxRecord is a single subscriber delivery persisted by an EventStore.
type OutboxRecord struct {
	EventID     string
	EventType   string
	Subscriber  string
	Payload     string
	Headers     map[string]string
	MaxAttempts int
}

// EventStore persists event deliveries inside the caller's database transaction.
type EventStore interface {
	Enqueue(ctx context.Context, records ...OutboxRecord) error
}

// SubscribeOption customizes how a subscriber's outbox deliveries are recorded.
type SubscribeOption func(*subscription)

// WithMaxAttempts overrides the default outbox retry limit for this subscriber.
func WithMaxAttempts(n int) SubscribeOption {
	return func(s *subscription) {
		s.maxAttempts = n
	}
}

type subKey struct {
	eventType  string
	subscriber string
}

type subscription struct {
	subscriber  string
	maxAttempts int
	call        func(ctx context.Context, payload string) error
}

type EventBus struct {
	store   EventStore
	byEvent map[string][]subscription
	byKey   map[subKey]subscription
	chain   []Middleware
	sealed  bool
}

func NewEventBus(store EventStore, mw ...Middleware) *EventBus {
	return &EventBus{
		store:   store,
		byEvent: make(map[string][]subscription),
		byKey:   make(map[subKey]subscription),
		chain:   mw,
	}
}

func (b *EventBus) Seal() { b.sealed = true }

// Subscribe registers a named subscriber for events of concrete type E.
func Subscribe[E Event](b *EventBus, subscriber string, h func(context.Context, E) error, opts ...SubscribeOption) error {
	if b.sealed {
		return errors.New("bus: subscription after Seal()")
	}
	if subscriber == "" {
		return errors.New("bus: subscriber name is required")
	}
	if h == nil {
		return errors.New("bus: subscriber handler is nil")
	}

	var zero E
	eventType := zero.EventName()
	if eventType == "" {
		return fmt.Errorf("bus: event %T has empty EventName()", zero)
	}

	key := subKey{eventType: eventType, subscriber: subscriber}
	if _, dup := b.byKey[key]; dup {
		return fmt.Errorf("bus: duplicate subscriber %q for event %q", subscriber, eventType)
	}

	wrapped := wrap(b.chain, func(ctx context.Context, msg any) (any, error) {
		return nil, h(ctx, msg.(E))
	})

	sub := subscription{
		subscriber: subscriber,
		call: func(ctx context.Context, payload string) error {
			var evt E
			if err := json.Unmarshal([]byte(payload), &evt); err != nil {
				return fmt.Errorf("bus: unmarshal %s for %s: %w", eventType, subscriber, err)
			}
			_, err := wrapped(ctx, evt)
			return err
		},
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&sub)
		}
	}

	b.byEvent[eventType] = append(b.byEvent[eventType], sub)
	b.byKey[key] = sub
	return nil
}

// Publish serializes e and enqueues one outbox delivery per registered subscriber.
func (b *EventBus) Publish(ctx context.Context, e Event) error {
	if !b.sealed {
		return errors.New("bus: publish before Seal()")
	}
	if e == nil {
		return errors.New("bus: nil event")
	}

	eventType := e.EventName()
	subs := b.byEvent[eventType]
	if len(subs) == 0 {
		return nil
	}
	if b.store == nil {
		return errors.New("bus: event store is not configured")
	}

	payload, err := json.Marshal(e)
	if err != nil {
		return fmt.Errorf("bus: marshal %s: %w", eventType, err)
	}

	eventID := uuid.NewV7().String()
	records := make([]OutboxRecord, len(subs))
	for i, sub := range subs {
		records[i] = OutboxRecord{
			EventID:     eventID,
			EventType:   eventType,
			Subscriber:  sub.subscriber,
			Payload:     string(payload),
			MaxAttempts: sub.maxAttempts,
		}
	}
	return b.store.Enqueue(ctx, records...)
}

// Dispatch unmarshals a persisted event payload and invokes the target subscriber.
func (b *EventBus) Dispatch(ctx context.Context, eventType, subscriber, payload string) error {
	if !b.sealed {
		return errors.New("bus: dispatch before Seal()")
	}
	sub, ok := b.byKey[subKey{eventType: eventType, subscriber: subscriber}]
	if !ok {
		return fmt.Errorf("bus: no subscriber %q registered for event %q", subscriber, eventType)
	}
	return sub.call(ctx, payload)
}
