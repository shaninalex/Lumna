package journal

import (
	"context"
	"errors"
	"log/slog"

	"gitlab.com/shaninalex/lumna/app/core"
	"gitlab.com/shaninalex/lumna/app/core/bus"
	journalc "gitlab.com/shaninalex/lumna/app/modules/journal/contract"
	"gitlab.com/shaninalex/lumna/app/modules/journal/internal/handlers"
	"gitlab.com/shaninalex/lumna/app/modules/journal/internal/infra/storage"
	trackerc "gitlab.com/shaninalex/lumna/app/modules/tracker/contract"
	"gitlab.com/shaninalex/lumna/app/platform/clock"
	"gitlab.com/shaninalex/lumna/app/platform/database"
)

type Deps struct {
	DB    *database.DB
	Log   *slog.Logger
	Clock clock.Clock
}

type Module struct {
	deps Deps

	// event handlers
	record *handlers.Record
}

func New(d Deps) *Module {
	entries := storage.NewEntryRepo(d.DB)
	return &Module{
		deps:   d,
		record: handlers.NewRecord(entries, d.Clock),
	}
}

func (m *Module) Name() string { return "journal" }

func (m *Module) Register(a *core.App) error {
	return errors.Join(
		subscribeRecordable[trackerc.WorkItemCreated](a.Events, m.record),
		subscribeRecordable[trackerc.WorkItemChanged](a.Events, m.record),
		subscribeRecordable[trackerc.WorkItemStageChanged](a.Events, m.record),
		subscribeRecordable[trackerc.WorkItemAssigned](a.Events, m.record),
		subscribeRecordable[trackerc.WorkItemUnassigned](a.Events, m.record),
		subscribeRecordable[trackerc.WorkItemMoved](a.Events, m.record),
		subscribeRecordable[trackerc.WorkItemDeleted](a.Events, m.record),
		subscribeRecordable[trackerc.StageMoved](a.Events, m.record),
	)
}

func subscribeRecordable[E journalc.Recordable](b *bus.EventBus, r *handlers.Record) error {
	return bus.Subscribe(b, "journal", func(ctx context.Context, e E) error {
		return r.Handle(ctx, e)
	})
}
