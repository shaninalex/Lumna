package contract

import (
	"context"

	"gitlab.com/shaninalex/lumna/app/core"
	"gitlab.com/shaninalex/lumna/app/core/bus"
)

type ScopeList struct {
	bus.Returns[[]ScopeView]
	ProjectId int
}

func (ScopeList) Permission() (action string, scope int) { return "", 0 }

func AskScopeList(ctx context.Context, a *core.App, q ScopeList) ([]ScopeView, error) {
	return bus.Ask(ctx, a.Queries, q)
}

type StageList struct {
	bus.Returns[[]StageView]
	ScopeId int
}

func (StageList) Permission() (action string, scope int) { return "", 0 }

func AskStageList(ctx context.Context, a *core.App, q StageList) ([]StageView, error) {
	return bus.Ask(ctx, a.Queries, q)
}

type WorkItemList struct {
	bus.Returns[WorkItemListView]
	ScopeId    int
	ProjectId  int
	StageId    int
	AssigneeId int
	Search     string
	Limit      int
	Offset     int
}

func (WorkItemList) Permission() (action string, scope int) { return "", 0 }

func AskWorkItemList(ctx context.Context, a *core.App, q WorkItemList) (WorkItemListView, error) {
	return bus.Ask(ctx, a.Queries, q)
}
