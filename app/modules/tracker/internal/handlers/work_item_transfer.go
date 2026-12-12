package handlers

import (
	"context"

	"gitlab.com/shaninalex/lumna/app/core/bus"
	"gitlab.com/shaninalex/lumna/app/modules/tracker/contract"
	"gitlab.com/shaninalex/lumna/app/modules/tracker/internal/domain"
	"gitlab.com/shaninalex/lumna/app/platform/clock"
)

type WorkItemTransfer struct {
	items  domain.WorkingItemRepo
	stages domain.StageRepo
	scopes domain.ScopeRepo
	clock  clock.Clock
	bus    *bus.EventBus
}

func NewWorkItemTransfer(
	items domain.WorkingItemRepo,
	stages domain.StageRepo,
	scopes domain.ScopeRepo,
	clock clock.Clock,
	bus *bus.EventBus,
) *WorkItemTransfer {
	return &WorkItemTransfer{
		items:  items,
		stages: stages,
		scopes: scopes,
		clock:  clock,
		bus:    bus,
	}
}

func (s *WorkItemTransfer) Handle(ctx context.Context, cmd contract.WorkItemTransfer) (contract.WorkItemView, error) {
	stage, err := s.stages.Get(ctx, cmd.StageId)
	if err != nil {
		return contract.WorkItemView{}, err
	}

	if stage.ScopeID != cmd.ScopeId {
		return contract.WorkItemView{}, domain.ErrStageScopeMismatch
	}

	r, err := s.items.Get(ctx, cmd.WorkItemId)
	if err != nil {
		return contract.WorkItemView{}, err
	}

	scope, err := s.scopes.Get(ctx, cmd.ScopeId)
	if err != nil {
		return contract.WorkItemView{}, err
	}
	if scope.ProjectID != r.ProjectID {
		return contract.WorkItemView{}, domain.ErrItemScopeProjectMismatch
	}

	if err := r.ChangeStage(cmd.ScopeId, cmd.StageId, cmd.Rank, s.clock.Now()); err != nil {
		return contract.WorkItemView{}, err
	}

	if err := s.items.Update(ctx, r); err != nil {
		return contract.WorkItemView{}, err
	}

	_ = s.bus.Publish(ctx, contract.WorkItemStageChanged{
		WorkItemId:  cmd.WorkItemId,
		StageId:     cmd.StageId,
		ActorId:     actorID(ctx),
		AssigneeIds: r.AssigneeIDs,
	})

	return toWorkItemView(r), nil
}
