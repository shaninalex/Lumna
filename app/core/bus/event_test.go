package bus_test

import (
	"context"
	"errors"
	"testing"

	"gitlab.com/shaninalex/lumna/app/core/bus"
)

type TestEvent struct {
	Message string `json:"message"`
}

func (e TestEvent) EventName() string {
	return "test.event"
}

type OtherEvent struct{}

func (OtherEvent) EventName() string { return "other.event" }

type memoryStore struct {
	records []bus.OutboxRecord
	err     error
}

func (m *memoryStore) Enqueue(_ context.Context, records ...bus.OutboxRecord) error {
	if m.err != nil {
		return m.err
	}
	m.records = append(m.records, records...)
	return nil
}

func TestEventBus_PublishEnqueuesAndDispatches(t *testing.T) {
	store := &memoryStore{}
	b := bus.NewEventBus(store)
	ctx := context.Background()

	var received []string
	if err := bus.Subscribe(b, "sub-a", func(_ context.Context, e TestEvent) error {
		received = append(received, "a:"+e.Message)
		return nil
	}); err != nil {
		t.Fatalf("unexpected subscribe error: %v", err)
	}

	if err := bus.Subscribe(b, "sub-b", func(_ context.Context, e TestEvent) error {
		received = append(received, "b:"+e.Message)
		return nil
	}, bus.WithMaxAttempts(1)); err != nil {
		t.Fatalf("unexpected subscribe error: %v", err)
	}

	b.Seal()

	if err := b.Publish(ctx, TestEvent{Message: "hello"}); err != nil {
		t.Fatalf("unexpected publish error: %v", err)
	}

	// Publish must NOT execute subscribers synchronously.
	if len(received) != 0 {
		t.Fatalf("expected no synchronous delivery, got %+v", received)
	}

	if len(store.records) != 2 {
		t.Fatalf("expected 2 outbox records, got %d", len(store.records))
	}
	if store.records[0].EventID == "" || store.records[0].EventID != store.records[1].EventID {
		t.Fatalf("expected shared non-empty EventID, got %q and %q", store.records[0].EventID, store.records[1].EventID)
	}
	if store.records[0].Subscriber != "sub-a" || store.records[0].MaxAttempts != 0 {
		t.Fatalf("unexpected first record: %+v", store.records[0])
	}
	if store.records[1].Subscriber != "sub-b" || store.records[1].MaxAttempts != 1 {
		t.Fatalf("unexpected second record: %+v", store.records[1])
	}

	// Dispatch delivers each persisted record to its target subscriber.
	for _, rec := range store.records {
		if err := b.Dispatch(ctx, rec.EventType, rec.Subscriber, rec.Payload); err != nil {
			t.Fatalf("unexpected dispatch error for %s: %v", rec.Subscriber, err)
		}
	}
	if len(received) != 2 || received[0] != "a:hello" || received[1] != "b:hello" {
		t.Fatalf("unexpected received events: %+v", received)
	}
}

func TestEventBus_PublishWithoutSubscribersIsNoop(t *testing.T) {
	store := &memoryStore{}
	b := bus.NewEventBus(store)
	b.Seal()

	if err := b.Publish(context.Background(), OtherEvent{}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(store.records) != 0 {
		t.Fatalf("expected 0 records, got %d", len(store.records))
	}
}

func TestEventBus_SealChecks(t *testing.T) {
	store := &memoryStore{}
	b := bus.NewEventBus(store)

	if err := b.Publish(context.Background(), TestEvent{}); err == nil {
		t.Fatal("expected error when publishing before Seal(), got nil")
	}
	if err := b.Dispatch(context.Background(), "test.event", "sub", `{}`); err == nil {
		t.Fatal("expected error when dispatching before Seal(), got nil")
	}

	b.Seal()

	if err := bus.Subscribe(b, "sub", func(_ context.Context, _ TestEvent) error { return nil }); err == nil {
		t.Fatal("expected error when subscribing after Seal(), got nil")
	}
}

func TestEventBus_SubscribeValidation(t *testing.T) {
	b := bus.NewEventBus(&memoryStore{})

	if err := bus.Subscribe(b, "", func(_ context.Context, _ TestEvent) error { return nil }); err == nil {
		t.Fatal("expected error for empty subscriber name")
	}
	if err := bus.Subscribe[TestEvent](b, "sub", nil); err == nil {
		t.Fatal("expected error for nil handler")
	}
	if err := bus.Subscribe(b, "sub", func(_ context.Context, _ TestEvent) error { return nil }); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := bus.Subscribe(b, "sub", func(_ context.Context, _ TestEvent) error { return nil }); err == nil {
		t.Fatal("expected error for duplicate subscriber on same event")
	}
}

func TestEventBus_StoreAndDispatchErrors(t *testing.T) {
	storeErr := errors.New("db write failed")
	b := bus.NewEventBus(&memoryStore{err: storeErr})
	_ = bus.Subscribe(b, "sub", func(_ context.Context, _ TestEvent) error {
		return errors.New("handler failed")
	})
	b.Seal()

	err := b.Publish(context.Background(), TestEvent{Message: "x"})
	if !errors.Is(err, storeErr) {
		t.Fatalf("expected store error, got %v", err)
	}

	err = b.Dispatch(context.Background(), "test.event", "sub", `{"message":"x"}`)
	if err == nil || err.Error() != "handler failed" {
		t.Fatalf("expected handler error, got %v", err)
	}

	if err := b.Dispatch(context.Background(), "test.event", "unknown", `{}`); err == nil {
		t.Fatal("expected error for unknown subscriber")
	}
}

func TestEventBus_NilStoreFailsWhenSubscribersExist(t *testing.T) {
	b := bus.NewEventBus(nil)
	_ = bus.Subscribe(b, "sub", func(_ context.Context, _ TestEvent) error { return nil })
	b.Seal()

	if err := b.Publish(context.Background(), TestEvent{}); err == nil {
		t.Fatal("expected error when store is nil and subscribers exist")
	}
}
