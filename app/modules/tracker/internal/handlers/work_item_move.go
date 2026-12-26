package handlers

import (
	"context"

	"gitlab.com/shaninalex/lumna/app/core/bus"
	"gitlab.com/shaninalex/lumna/app/modules/tracker/contract"
	"gitlab.com/shaninalex/lumna/app/modules/tracker/internal/domain"
	"gitlab.com/shaninalex/lumna/app/platform/clock"
)

type WorkItemMove struct {
	repo   domain.WorkingItemRepo
	scopes domain.ScopeRepo
	clock  clock.Clock
	bus    *bus.EventBus
}

func NewWorkItemMove(repo domain.WorkingItemRepo, clock clock.Clock, scopes domain.ScopeRepo, bus *bus.EventBus) *WorkItemMove {
	return &WorkItemMove{
		repo:   repo,
		scopes: scopes,
		clock:  clock,
		bus:    bus,
	}
}

func (s *WorkItemMove) Handle(ctx context.Context, cmd contract.WorkItemMove) (contract.WorkItemView, error) {
	w, err := s.repo.Get(ctx, cmd.WorkItemId)
	if err != nil {
		return contract.WorkItemView{}, err
	}

	scope, err := s.scopes.Get(ctx, cmd.ScopeId)
	if err != nil {
		return contract.WorkItemView{}, err
	}
	if err := w.MoveInScope(scope, cmd.Rank, s.clock.Now()); err != nil {
		return contract.WorkItemView{}, err
	}

	if err := s.repo.Update(ctx, w); err != nil {
		return contract.WorkItemView{}, err
	}

	if err := s.bus.Publish(ctx, contract.WorkItemMoved{
		WorkItemId: cmd.WorkItemId,
		ActorId:    actorID(ctx),
		Assignees:  w.AssigneeIDs,
	}); err != nil {
		return contract.WorkItemView{}, err
	}
	return toWorkItemView(w), nil
}
