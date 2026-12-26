package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"slices"

	"gitlab.com/shaninalex/lumna/app/core"
	"gitlab.com/shaninalex/lumna/app/core/bus"
	"gitlab.com/shaninalex/lumna/app/platform/clock"
	"gitlab.com/shaninalex/lumna/app/platform/config"
	"gitlab.com/shaninalex/lumna/app/platform/database"
	pmw "gitlab.com/shaninalex/lumna/app/platform/middleware"
	"gitlab.com/shaninalex/lumna/app/platform/outbox"
	"gitlab.com/shaninalex/lumna/app/platform/realtime"
)

type Instance struct {
	Core     *core.App
	Config   config.Interface
	Log      *slog.Logger
	Clock    clock.Clock
	Bridges  Bridges
	Workers  Workers
	Realtime *realtime.Hub
	DB       *database.DB

	modules []core.Module
	closers []func(context.Context) error
}

// Close clear resources. Required for CLI
func (a *Instance) Close(ctx context.Context) error {
	var errs []error
	for _, v := range slices.Backward(a.closers) {
		if err := v(ctx); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

type BuildInfo struct {
	Version   string
	Commit    string
	BuildDate string
}

func (b BuildInfo) String() string {
	if b.Version == "" && b.Commit == "" && b.BuildDate == "" {
		return ""
	}
	return fmt.Sprintf("%s (commit %s, built %s)", b.Version, b.Commit, b.BuildDate)
}

type Assets struct {
	Migrations fs.FS
	OpenAPI    fs.FS
	SPA        fs.FS
	Build      BuildInfo
}

func New(cfg config.Interface, assets Assets) (*Instance, error) {
	// ======= Platform (logger, db, clock...) =======
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	db := database.New(cfg)
	closers := []func(context.Context) error{
		func(context.Context) error { return db.Close() },
	}
	clk := clock.System()
	hub := realtime.NewHub(64)

	// ======= Core =======
	outboxStore := outbox.NewStore(db, clk)
	eventBus := bus.NewEventBus(outboxStore)
	outboxWorker := outbox.NewWorker(outboxStore, func(ctx context.Context, e outbox.Entry) error {
		return eventBus.Dispatch(ctx, e.EventType, e.Subscriber, e.Payload)
	}, log, clk, outbox.Config{})
	db.OnCommit(outboxWorker.Wake)

	write := []bus.Middleware{pmw.Recovery(log), pmw.ErrorContext(), pmw.Transaction(db)}
	read := []bus.Middleware{pmw.Recovery(log), pmw.ErrorContext()}

	c := &core.App{
		Commands: bus.NewCommandBus(write...),
		Queries:  bus.NewQueryBus(read...),
		Events:   eventBus,
	}

	// ======= Modules =======
	mods, bridges, workers, err := buildModules(cfg, db, log, clk, c.Events, hub)
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	workers.Outbox = outboxWorker
	for _, m := range mods {
		if err := m.Register(c); err != nil {
			return nil, fmt.Errorf("register module %s: %w", m.Name(), err)
		}
	}

	// ======= Stop registering commands, queries and events =======
	c.Commands.Seal()
	c.Queries.Seal()
	c.Events.Seal()

	return &Instance{
		Core:     c,
		Config:   cfg,
		Log:      log,
		Clock:    clk,
		Bridges:  bridges,
		Workers:  workers,
		Realtime: hub,
		DB:       db,
		modules:  mods,
		closers:  closers,
	}, nil
}
