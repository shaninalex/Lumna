package outbox

import (
	"context"
	"fmt"
	"log/slog"
	"runtime/debug"
	"time"

	"gitlab.com/shaninalex/lumna/app/platform/clock"
)

const (
	defaultPollInterval    = 2 * time.Second
	defaultBatchSize       = 20
	defaultLeaseDuration   = 30 * time.Second
	defaultCleanupInterval = time.Hour
	defaultRetention       = 14 * 24 * time.Hour
	defaultMaxBackoff      = 5 * time.Minute
)

// Handler delivers a single claimed outbox entry to its target subscriber.
type Handler func(ctx context.Context, entry Entry) error

// Config controls Worker polling, batching, retry backoff, and retention cleanup.
type Config struct {
	PollInterval    time.Duration
	BatchSize       int
	LeaseDuration   time.Duration
	CleanupInterval time.Duration
	Retention       time.Duration
	Backoff         func(attempt int) time.Duration
}

func (c Config) withDefaults() Config {
	if c.PollInterval <= 0 {
		c.PollInterval = defaultPollInterval
	}
	if c.BatchSize <= 0 {
		c.BatchSize = defaultBatchSize
	}
	if c.LeaseDuration <= 0 {
		c.LeaseDuration = defaultLeaseDuration
	}
	if c.CleanupInterval <= 0 {
		c.CleanupInterval = defaultCleanupInterval
	}
	if c.Retention <= 0 {
		c.Retention = defaultRetention
	}
	if c.Backoff == nil {
		c.Backoff = DefaultBackoff
	}
	return c
}

// DefaultBackoff computes exponential backoff: 1s, 2s, 4s, ... capped at 5m.
func DefaultBackoff(attempt int) time.Duration {
	if attempt <= 1 {
		return time.Second
	}
	shift := min(attempt-1, 10)
	d := time.Second << shift
	return min(d, defaultMaxBackoff)
}

// Worker polls the outbox table and dispatches entries to Handler.
type Worker struct {
	store   *Store
	handler Handler
	log     *slog.Logger
	clock   clock.Clock
	cfg     Config
	wakeCh  chan struct{}
}

func NewWorker(store *Store, handler Handler, log *slog.Logger, clk clock.Clock, cfg Config) *Worker {
	if log == nil {
		log = slog.Default()
	}
	if clk == nil {
		clk = clock.System()
	}
	return &Worker{
		store:   store,
		handler: handler,
		log:     log,
		clock:   clk,
		cfg:     cfg.withDefaults(),
		wakeCh:  make(chan struct{}, 1),
	}
}

// Wake signals the worker to check for new entries immediately.
// It never blocks even if a wake signal is already pending or Run is not active.
func (w *Worker) Wake() {
	select {
	case w.wakeCh <- struct{}{}:
	default:
	}
}

// Run processes due outbox entries until ctx is cancelled.
func (w *Worker) Run(ctx context.Context) {
	pollTicker := time.NewTicker(w.cfg.PollInterval)
	defer pollTicker.Stop()

	cleanupTicker := time.NewTicker(w.cfg.CleanupInterval)
	defer cleanupTicker.Stop()

	// Drain any pending entries left over from before startup.
	w.drain(ctx)

	for {
		select {
		case <-ctx.Done():
			return
		case <-w.wakeCh:
			w.drain(ctx)
		case <-pollTicker.C:
			w.drain(ctx)
		case <-cleanupTicker.C:
			w.cleanup(ctx)
		}
	}
}

func (w *Worker) drain(ctx context.Context) {
	for ctx.Err() == nil {
		n, err := w.ProcessOnce(ctx)
		if err != nil {
			w.log.ErrorContext(ctx, "[OutboxWorker]: process batch failed", "error", err)
			return
		}
		if n < w.cfg.BatchSize {
			return
		}
	}
}

// ProcessOnce claims and processes up to BatchSize due entries.
func (w *Worker) ProcessOnce(ctx context.Context) (int, error) {
	entries, err := w.store.Claim(ctx, w.cfg.BatchSize, w.cfg.LeaseDuration)
	if err != nil {
		return 0, err
	}
	if len(entries) == 0 {
		return 0, nil
	}

	// An entry that has started executing must still save its final status
	// even if shutdown cancels ctx mid-flight.
	workCtx := context.WithoutCancel(ctx)
	processed := 0
	for _, entry := range entries {
		if ctx.Err() != nil {
			break
		}
		w.processEntry(workCtx, entry)
		processed++
	}
	return processed, nil
}

func (w *Worker) processEntry(ctx context.Context, entry Entry) {
	err := w.invokeSafe(ctx, entry)
	if err == nil {
		if saveErr := w.store.Complete(ctx, entry.ID); saveErr != nil {
			w.log.ErrorContext(ctx, "[OutboxWorker]: failed to mark entry completed",
				"entry_id", entry.ID,
				"event_id", entry.EventID,
				"event_type", entry.EventType,
				"subscriber", entry.Subscriber,
				"error", saveErr,
			)
		}
		return
	}

	nextAttempt := entry.Attempts + 1
	nextRun := w.clock.Now().UTC().Add(w.cfg.Backoff(nextAttempt))
	w.log.ErrorContext(ctx, "[OutboxWorker]: delivery failed",
		"entry_id", entry.ID,
		"event_id", entry.EventID,
		"event_type", entry.EventType,
		"subscriber", entry.Subscriber,
		"attempt", nextAttempt,
		"max_attempts", entry.MaxAttempts,
		"error", err,
	)

	if saveErr := w.store.Fail(ctx, entry, err.Error(), nextRun); saveErr != nil {
		w.log.ErrorContext(ctx, "[OutboxWorker]: failed to save failure status",
			"entry_id", entry.ID,
			"event_id", entry.EventID,
			"error", saveErr,
		)
	}
}

func (w *Worker) invokeSafe(ctx context.Context, entry Entry) (err error) {
	defer func() {
		if r := recover(); r != nil {
			w.log.ErrorContext(ctx, "[OutboxWorker]: subscriber panic",
				"entry_id", entry.ID,
				"event_id", entry.EventID,
				"event_type", entry.EventType,
				"subscriber", entry.Subscriber,
				"panic", r,
				"stack", string(debug.Stack()),
			)
			if pe, ok := r.(error); ok {
				err = fmt.Errorf("panic: %w", pe)
			} else {
				err = fmt.Errorf("panic: %v", r)
			}
		}
	}()

	return w.handler(ctx, entry)
}

func (w *Worker) cleanup(ctx context.Context) {
	cutoff := w.clock.Now().UTC().Add(-w.cfg.Retention)
	deleted, err := w.store.Cleanup(ctx, cutoff)
	if err != nil {
		w.log.ErrorContext(ctx, "[OutboxWorker]: cleanup failed", "error", err)
		return
	}
	if deleted > 0 {
		w.log.InfoContext(ctx, "[OutboxWorker]: cleaned up completed entries", "deleted", deleted)
	}
}
