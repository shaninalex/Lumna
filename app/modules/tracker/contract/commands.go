package contract

import (
	"context"
	"time"

	"gitlab.com/shaninalex/lumna/app/core"
	"gitlab.com/shaninalex/lumna/app/core/bus"
)

type CreateScope struct {
	Name        string
	Description string
	ProjectId   int
}

func (CreateScope) Permission() (action string, scope int) { return "", 0 }

func ExecCreateScope(ctx context.Context, a *core.App, cmd CreateScope) (ScopeView, error) {
	return bus.Execute[CreateScope, ScopeView](ctx, a.Commands, cmd)
}

type StageCreate struct {
	ScopeID     int
	Name        string
	Description string
	Category    StageCategory
	Position    float64
	WIPLimit    int
}

func (StageCreate) Permission() (action string, scope int) { return "", 0 }

func ExecCreateStage(ctx context.Context, a *core.App, cmd StageCreate) (StageView, error) {
	return bus.Execute[StageCreate, StageView](ctx, a.Commands, cmd)
}

type WorkItemCreate struct {
	Title       string
	Description string
	ProjectId   int
	Position    float64
	StageId     int
	ScopeId     int
	DueTo       time.Time
}

func (WorkItemCreate) Permission() (action string, scope int) { return "", 0 }

func ExecWorkItemCreate(ctx context.Context, a *core.App, cmd WorkItemCreate) (WorkItemView, error) {
	return bus.Execute[WorkItemCreate, WorkItemView](ctx, a.Commands, cmd)
}

// WorkItemMove - a post request data described moving item in a single column
// TODO: rename properties and tags
type WorkItemMove struct {
	Rank       float64
	ScopeId    int
	WorkItemId int
}

func (WorkItemMove) Permission() (action string, scope int) { return "", 0 }

func ExecWorkItemMove(ctx context.Context, a *core.App, cmd WorkItemMove) (WorkItemView, error) {
	return bus.Execute[WorkItemMove, WorkItemView](ctx, a.Commands, cmd)
}

// WorkItemTransfer - moves an item into another stage of the same scope,
// placing it at Rank within that stage.
type WorkItemTransfer struct {
	Rank       float64
	ScopeId    int
	StageId    int
	WorkItemId int
}

func (WorkItemTransfer) Permission() (action string, scope int) { return "", 0 }

func ExecWorkItemTransfer(ctx context.Context, a *core.App, cmd WorkItemTransfer) (WorkItemView, error) {
	return bus.Execute[WorkItemTransfer, WorkItemView](ctx, a.Commands, cmd)
}

// StageMove - reorders a stage within its scope.
type StageMove struct {
	Position float64
	ScopeId  int
	StageId  int
}

func (StageMove) Permission() (action string, scope int) { return "", 0 }

func ExecStageMove(ctx context.Context, a *core.App, cmd StageMove) (StageView, error) {
	return bus.Execute[StageMove, StageView](ctx, a.Commands, cmd)
}

// WorkItemUpdate - update task fields, related to it's content, not position or state
type WorkItemUpdate struct {
	WorkItemId  int
	Title       string
	Description string
}

func (WorkItemUpdate) Permission() (action string, scope int) { return "", 0 }

func ExecWorkItemUpdate(ctx context.Context, a *core.App, cmd WorkItemUpdate) (WorkItemView, error) {
	return bus.Execute[WorkItemUpdate, WorkItemView](ctx, a.Commands, cmd)
}

// WorkItemAssign assigns a member to a work item.
type WorkItemAssign struct {
	IdentityId int
	WorkItemId int
}

func (WorkItemAssign) Permission() (action string, scope int) { return "", 0 }

func ExecWorkItemAssign(ctx context.Context, a *core.App, cmd WorkItemAssign) (bool, error) {
	return bus.Execute[WorkItemAssign, bool](ctx, a.Commands, cmd)
}

// WorkItemUnassign removes a member's assignment from a work item.
type WorkItemUnassign struct {
	IdentityId int
	WorkItemId int
}

func (WorkItemUnassign) Permission() (action string, scope int) { return "", 0 }

func ExecWorkItemUnassign(ctx context.Context, a *core.App, cmd WorkItemUnassign) (bool, error) {
	return bus.Execute[WorkItemUnassign, bool](ctx, a.Commands, cmd)
}

// WorkItemDelete - assign work item on a member
type WorkItemDelete struct {
	WorkItemId int
}

func (WorkItemDelete) Permission() (action string, scope int) { return "", 0 }

func ExecWorkItemDelete(ctx context.Context, a *core.App, cmd WorkItemDelete) (bool, error) {
	return bus.Execute[WorkItemDelete, bool](ctx, a.Commands, cmd)
}

type StageDelete struct {
	StageId   int
	WithTasks bool
}

func (StageDelete) Permission() (action string, scope int) { return "", 0 }

func ExecStageDelete(ctx context.Context, a *core.App, cmd StageDelete) (StageDeleteView, error) {
	return bus.Execute[StageDelete, StageDeleteView](ctx, a.Commands, cmd)
}
