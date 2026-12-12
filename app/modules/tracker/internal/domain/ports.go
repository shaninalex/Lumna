package domain

import "context"

type ScopeRepo interface {
	Get(ctx context.Context, scopeId int) (Scope, error)
	Create(ctx context.Context, scope Scope) (Scope, error)
	Update(ctx context.Context, scope Scope) error
	ListByProject(ctx context.Context, projectId int) ([]Scope, error)
}

type StageRepo interface {
	Create(ctx context.Context, stage Stage) (Stage, error)
	Update(ctx context.Context, stage Stage) error
	Get(ctx context.Context, stageId int) (Stage, error)
	ListByScope(ctx context.Context, scopeId int) ([]Stage, error)
	Delete(ctx context.Context, stageId int) error
}

type WorkItemFilter struct {
	ScopeID    int
	ProjectID  int
	StageID    int
	AssigneeID int
	Search     string
	Limit      int
	Offset     int
}

type WorkingItemRepo interface {
	Create(ctx context.Context, wi WorkItem) (WorkItem, error)
	Update(ctx context.Context, wi WorkItem) error
	Get(ctx context.Context, itemId int) (WorkItem, error)
	List(ctx context.Context, filter WorkItemFilter) ([]WorkItem, int64, error)
	ListIDsByStage(ctx context.Context, stageID int) ([]int, error)
	Assign(ctx context.Context, identityID, itemID int) (bool, error)
	Unassign(ctx context.Context, identityID, itemID int) (bool, error)
	Delete(ctx context.Context, itemId int) error
	BatchDelete(ctx context.Context, itemIds []int) error
}
