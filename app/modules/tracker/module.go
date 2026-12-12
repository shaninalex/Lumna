package tracker

import (
	"errors"
	"log/slog"

	"gitlab.com/shaninalex/lumna/app/core"
	"gitlab.com/shaninalex/lumna/app/core/bus"
	identityc "gitlab.com/shaninalex/lumna/app/modules/identity/contract"
	"gitlab.com/shaninalex/lumna/app/modules/tracker/internal/handlers"
	"gitlab.com/shaninalex/lumna/app/modules/tracker/internal/infra/storage"
	"gitlab.com/shaninalex/lumna/app/platform/clock"
	"gitlab.com/shaninalex/lumna/app/platform/database"
)

type Deps struct {
	DB       *database.DB
	Log      *slog.Logger
	Clock    clock.Clock
	Profiler identityc.Profiler
	EventBus *bus.EventBus
}

type Module struct {
	deps Deps

	// commands
	createScope        *handlers.ScopeCreate
	createStage        *handlers.StateCreate
	stageMove          *handlers.StageMove
	stageDelete        *handlers.StageDelete
	createWorkItem     *handlers.WorkItemCreate
	workItemMove       *handlers.WorkItemMove
	workItemTransfer   *handlers.WorkItemTransfer
	workItemUpdate   *handlers.WorkItemUpdate
	workItemAssign   *handlers.WorkItemAssign
	workItemUnassign *handlers.WorkItemUnassign
	workItemDelete   *handlers.WorkItemDelete

	// queries
	scopeList    *handlers.ScopeList
	stageList    *handlers.StageList
	workItemList *handlers.WorkItemList
}

func New(d Deps) *Module {
	scopeRepo := storage.NewScopeRepo(d.DB)
	stageRepo := storage.NewStageRepo(d.DB)
	workItemRepo := storage.NewWorkingItemRepo(d.DB, d.Clock)

	return &Module{
		deps: d,

		createScope:        handlers.NewCreateScope(scopeRepo, d.Clock),
		createStage:        handlers.NewCreateStage(stageRepo, d.Clock),
		stageDelete:        handlers.NewStageDelete(workItemRepo, stageRepo),
		scopeList:          handlers.NewScopeList(scopeRepo, stageRepo, workItemRepo),
		stageList:          handlers.NewStageList(stageRepo),
		stageMove:          handlers.NewStageMove(stageRepo, d.Clock, d.EventBus),
		createWorkItem:     handlers.NewWorkItemCreate(workItemRepo, stageRepo, scopeRepo, d.Clock, d.EventBus),
		workItemList:       handlers.NewWorkItemList(workItemRepo, d.Clock),
		workItemMove:       handlers.NewWorkItemMove(workItemRepo, d.Clock, scopeRepo, d.EventBus),
		workItemTransfer:   handlers.NewWorkItemTransfer(workItemRepo, stageRepo, scopeRepo, d.Clock, d.EventBus),
		workItemUpdate:   handlers.NewWorkItemUpdate(workItemRepo, d.Clock, d.EventBus),
		workItemAssign:   handlers.NewWorkItemAssign(workItemRepo, d.Profiler, d.EventBus),
		workItemUnassign: handlers.NewWorkItemUnassign(workItemRepo, d.Profiler, d.EventBus),
		workItemDelete:   handlers.NewWorkItemDelete(workItemRepo, d.EventBus),
	}
}

func (m *Module) Name() string { return "tracker" }

func (m *Module) Register(a *core.App) error {
	return errors.Join(
		bus.RegisterCommand(a.Commands, m.createScope.Handle),
		bus.RegisterQuery(a.Queries, m.scopeList.Handle),

		bus.RegisterCommand(a.Commands, m.createStage.Handle),
		bus.RegisterCommand(a.Commands, m.stageMove.Handle),
		bus.RegisterCommand(a.Commands, m.stageDelete.Handle),
		bus.RegisterQuery(a.Queries, m.stageList.Handle),

		bus.RegisterCommand(a.Commands, m.createWorkItem.Handle),
		bus.RegisterCommand(a.Commands, m.workItemMove.Handle),
		bus.RegisterCommand(a.Commands, m.workItemTransfer.Handle),
		bus.RegisterCommand(a.Commands, m.workItemUpdate.Handle),
		bus.RegisterCommand(a.Commands, m.workItemAssign.Handle),
		bus.RegisterCommand(a.Commands, m.workItemUnassign.Handle),
		bus.RegisterCommand(a.Commands, m.workItemDelete.Handle),
		bus.RegisterQuery(a.Queries, m.workItemList.Handle),
	)
}
