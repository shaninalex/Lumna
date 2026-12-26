package outbox_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"gitlab.com/shaninalex/lumna/app/platform/clock"
	"gitlab.com/shaninalex/lumna/app/platform/config"
	"gitlab.com/shaninalex/lumna/app/platform/database"
	"gitlab.com/shaninalex/lumna/app/platform/outbox"
)

var migrations = os.DirFS("../../../resources/migrations")

func openMigratedDB() *database.DB {
	dir := GinkgoT().TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	body := "env: testing\ndatabase:\n  url: \"" + filepath.Join(dir, "lumna.db") + "\"\n"
	Expect(os.WriteFile(cfgPath, []byte(body), 0o600)).To(Succeed())

	db := database.New(config.ReadConfig(cfgPath))
	DeferCleanup(db.Close)

	m, err := database.NewMigrator(db.From(context.Background()), migrations)
	Expect(err).NotTo(HaveOccurred())
	Expect(m.Up()).To(Succeed())
	return db
}

type rawRow struct {
	ID          int64
	EventID     string
	EventType   string
	Subscriber  string
	Payload     string
	Headers     *string
	Status      string
	Attempts    int
	MaxAttempts int
	NextRunAt   time.Time
	LockedUntil *time.Time
	LastError   *string
	ProcessedAt *time.Time
}

func loadRows(db *database.DB) []rawRow {
	var rows []rawRow
	Expect(db.From(context.Background()).
		Raw("SELECT id, event_id, event_type, subscriber, payload, headers, status, attempts, max_attempts, next_run_at, locked_until, last_error, processed_at FROM outbox ORDER BY id ASC").
		Scan(&rows).Error).To(Succeed())
	return rows
}

var _ = Describe("Outbox", func() {
	var (
		ctx   context.Context
		db    *database.DB
		clk   *clock.Mock
		store *outbox.Store
		log   *slog.Logger
	)

	BeforeEach(func() {
		ctx = context.Background()
		db = openMigratedDB()
		clk = clock.NewMock(time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC))
		store = outbox.NewStore(db, clk)
		log = slog.New(slog.NewTextHandler(io.Discard, nil))
	})

	Describe("Store", func() {
		It("participates in the caller transaction and rolls back with it", func() {
			_, err := db.InTx(ctx, func(txCtx context.Context) (any, error) {
				Expect(store.Insert(txCtx, outbox.Message{
					EventID:    "evt-rollback",
					EventType:  "tracker.work_item.created",
					Subscriber: "journal",
					Payload:    `{"id":1}`,
				})).To(Succeed())
				return nil, errors.New("command failed")
			})
			Expect(err).To(HaveOccurred())
			Expect(loadRows(db)).To(BeEmpty())
		})

		It("persists messages with headers inside a committed transaction", func() {
			_, err := db.InTx(ctx, func(txCtx context.Context) (any, error) {
				return nil, store.Insert(txCtx,
					outbox.Message{
						EventID:    "evt-1",
						EventType:  "tracker.work_item.moved",
						Subscriber: "journal",
						Payload:    `{"id":42}`,
						Headers:    map[string]string{"trace_id": "abc-123"},
					},
					outbox.Message{
						EventID:     "evt-1",
						EventType:   "tracker.work_item.moved",
						Subscriber:  "ws",
						Payload:     `{"id":42}`,
						MaxAttempts: 1,
					},
				)
			})
			Expect(err).NotTo(HaveOccurred())

			claimed, err := store.Claim(ctx, 10, 30*time.Second)
			Expect(err).NotTo(HaveOccurred())
			Expect(claimed).To(HaveLen(2))

			Expect(claimed[0].EventID).To(Equal("evt-1"))
			Expect(claimed[0].Subscriber).To(Equal("journal"))
			Expect(claimed[0].Headers).To(Equal(map[string]string{"trace_id": "abc-123"}))
			Expect(claimed[0].Status).To(Equal(outbox.StatusProcessing))
			Expect(claimed[0].MaxAttempts).To(Equal(outbox.DefaultMaxAttempts))
			Expect(claimed[0].LockedUntil).NotTo(BeNil())

			Expect(claimed[1].Subscriber).To(Equal("ws"))
			Expect(claimed[1].Headers).To(BeNil())
			Expect(claimed[1].MaxAttempts).To(Equal(1))
		})

		It("reclaims processing entries only after their lease expires", func() {
			Expect(store.Insert(ctx, outbox.Message{
				EventID:    "evt-lease",
				EventType:  "tracker.work_item.created",
				Subscriber: "notifications",
				Payload:    `{}`,
			})).To(Succeed())

			first, err := store.Claim(ctx, 10, 30*time.Second)
			Expect(err).NotTo(HaveOccurred())
			Expect(first).To(HaveLen(1))

			// Still locked before lease expiration.
			clk.Advance(20 * time.Second)
			second, err := store.Claim(ctx, 10, 30*time.Second)
			Expect(err).NotTo(HaveOccurred())
			Expect(second).To(BeEmpty())

			// Lease expired -> reclaimed (simulating crash recovery).
			clk.Advance(15 * time.Second)
			third, err := store.Claim(ctx, 10, 30*time.Second)
			Expect(err).NotTo(HaveOccurred())
			Expect(third).To(HaveLen(1))
			Expect(third[0].ID).To(Equal(first[0].ID))
		})

		It("cleans up only completed entries older than cutoff", func() {
			Expect(store.Insert(ctx,
				outbox.Message{EventID: "e1", EventType: "t", Subscriber: "s", Payload: `{}`},
				outbox.Message{EventID: "e2", EventType: "t", Subscriber: "s", Payload: `{}`},
				outbox.Message{EventID: "e3", EventType: "t", Subscriber: "s", Payload: `{}`},
			)).To(Succeed())

			claimed, err := store.Claim(ctx, 2, 30*time.Second)
			Expect(err).NotTo(HaveOccurred())
			Expect(claimed).To(HaveLen(2))

			// Complete e1 at t=0, e2 at t=10d; e3 stays pending.
			Expect(store.Complete(ctx, claimed[0].ID)).To(Succeed())
			clk.Advance(10 * 24 * time.Hour)
			Expect(store.Complete(ctx, claimed[1].ID)).To(Succeed())

			// Cutoff at t=5d deletes e1, keeps e2 (recent) and e3 (pending).
			deleted, err := store.Cleanup(ctx, clk.Now().Add(-5*24*time.Hour))
			Expect(err).NotTo(HaveOccurred())
			Expect(deleted).To(Equal(int64(1)))

			rows := loadRows(db)
			Expect(rows).To(HaveLen(2))
			Expect(rows[0].EventID).To(Equal("e2"))
			Expect(rows[1].EventID).To(Equal("e3"))
		})

		It("replays dead entries back to pending", func() {
			Expect(store.Insert(ctx, outbox.Message{
				EventID:     "e-dead",
				EventType:   "t",
				Subscriber:  "s",
				Payload:     `{}`,
				MaxAttempts: 1,
			})).To(Succeed())

			claimed, err := store.Claim(ctx, 10, 30*time.Second)
			Expect(err).NotTo(HaveOccurred())
			Expect(store.Fail(ctx, claimed[0], "boom", clk.Now().Add(time.Minute))).To(Succeed())

			rows := loadRows(db)
			Expect(rows[0].Status).To(Equal(outbox.StatusDead))

			replayed, err := store.ReplayDead(ctx)
			Expect(err).NotTo(HaveOccurred())
			Expect(replayed).To(Equal(int64(1)))

			rows = loadRows(db)
			Expect(rows[0].Status).To(Equal(outbox.StatusPending))
			Expect(rows[0].Attempts).To(Equal(0))
			Expect(rows[0].LastError).To(BeNil())
		})
	})

	Describe("Worker", func() {
		It("delivers pending entries and marks them completed", func() {
			Expect(store.Insert(ctx,
				outbox.Message{EventID: "e1", EventType: "work.created", Subscriber: "journal", Payload: `{"n":1}`},
				outbox.Message{EventID: "e1", EventType: "work.created", Subscriber: "notifications", Payload: `{"n":1}`},
			)).To(Succeed())

			var delivered []string
			w := outbox.NewWorker(store, func(_ context.Context, e outbox.Entry) error {
				delivered = append(delivered, e.Subscriber+":"+e.Payload)
				return nil
			}, log, clk, outbox.Config{})

			n, err := w.ProcessOnce(ctx)
			Expect(err).NotTo(HaveOccurred())
			Expect(n).To(Equal(2))
			Expect(delivered).To(Equal([]string{`journal:{"n":1}`, `notifications:{"n":1}`}))

			rows := loadRows(db)
			for _, r := range rows {
				Expect(r.Status).To(Equal(outbox.StatusCompleted))
				Expect(r.ProcessedAt).NotTo(BeNil())
				Expect(r.LockedUntil).To(BeNil())
				Expect(r.LastError).To(BeNil())
			}
		})

		It("retries with backoff and marks entry dead after max_attempts", func() {
			Expect(store.Insert(ctx, outbox.Message{
				EventID:     "e-retry",
				EventType:   "work.moved",
				Subscriber:  "notifications",
				Payload:     `{}`,
				MaxAttempts: 3,
			})).To(Succeed())

			var calls int
			w := outbox.NewWorker(store, func(_ context.Context, _ outbox.Entry) error {
				calls++
				return errors.New("smtp down")
			}, log, clk, outbox.Config{
				Backoff: func(attempt int) time.Duration {
					return time.Duration(attempt) * 10 * time.Second
				},
			})

			// Attempt 1 -> pending with 10s backoff
			n, err := w.ProcessOnce(ctx)
			Expect(err).NotTo(HaveOccurred())
			Expect(n).To(Equal(1))
			Expect(calls).To(Equal(1))

			rows := loadRows(db)
			Expect(rows[0].Status).To(Equal(outbox.StatusPending))
			Expect(rows[0].Attempts).To(Equal(1))
			Expect(*rows[0].LastError).To(Equal("smtp down"))

			// Before backoff expires -> nothing claimed
			clk.Advance(5 * time.Second)
			n, err = w.ProcessOnce(ctx)
			Expect(err).NotTo(HaveOccurred())
			Expect(n).To(Equal(0))

			// Attempt 2 -> pending with 20s backoff
			clk.Advance(5 * time.Second)
			n, err = w.ProcessOnce(ctx)
			Expect(err).NotTo(HaveOccurred())
			Expect(n).To(Equal(1))
			Expect(calls).To(Equal(2))

			// Attempt 3 -> hits max_attempts -> dead
			clk.Advance(20 * time.Second)
			n, err = w.ProcessOnce(ctx)
			Expect(err).NotTo(HaveOccurred())
			Expect(n).To(Equal(1))
			Expect(calls).To(Equal(3))

			rows = loadRows(db)
			Expect(rows[0].Status).To(Equal(outbox.StatusDead))
			Expect(rows[0].Attempts).To(Equal(3))

			// Dead entries are no longer claimed
			clk.Advance(time.Hour)
			n, err = w.ProcessOnce(ctx)
			Expect(err).NotTo(HaveOccurred())
			Expect(n).To(Equal(0))
		})

		It("recovers panics in subscribers without crashing and isolates sibling subscribers", func() {
			Expect(store.Insert(ctx,
				outbox.Message{EventID: "e-panic", EventType: "work.moved", Subscriber: "bad", Payload: `{}`, MaxAttempts: 2},
				outbox.Message{EventID: "e-panic", EventType: "work.moved", Subscriber: "good", Payload: `{}`},
			)).To(Succeed())

			w := outbox.NewWorker(store, func(_ context.Context, e outbox.Entry) error {
				if e.Subscriber == "bad" {
					panic("unexpected nil pointer")
				}
				return nil
			}, log, clk, outbox.Config{})

			n, err := w.ProcessOnce(ctx)
			Expect(err).NotTo(HaveOccurred())
			Expect(n).To(Equal(2))

			rows := loadRows(db)
			Expect(rows[0].Subscriber).To(Equal("bad"))
			Expect(rows[0].Status).To(Equal(outbox.StatusPending))
			Expect(rows[0].Attempts).To(Equal(1))
			Expect(*rows[0].LastError).To(ContainSubstring("panic: unexpected nil pointer"))

			Expect(rows[1].Subscriber).To(Equal("good"))
			Expect(rows[1].Status).To(Equal(outbox.StatusCompleted))
		})

		It("wakes up immediately on Wake() when Run is active", func() {
			var delivered atomic.Int32
			w := outbox.NewWorker(store, func(_ context.Context, _ outbox.Entry) error {
				delivered.Add(1)
				return nil
			}, log, clk, outbox.Config{
				PollInterval: time.Hour, // long poll proves Wake() drove delivery
			})

			runCtx, cancel := context.WithCancel(ctx)
			done := make(chan struct{})
			go func() {
				defer close(done)
				w.Run(runCtx)
			}()

			Expect(store.Insert(ctx, outbox.Message{
				EventID:    "e-wake",
				EventType:  "work.created",
				Subscriber: "ws",
				Payload:    `{}`,
			})).To(Succeed())
			w.Wake()

			Eventually(delivered.Load, time.Second, 10*time.Millisecond).Should(Equal(int32(1)))

			cancel()
			Eventually(done, time.Second).Should(BeClosed())
		})
	})
})
