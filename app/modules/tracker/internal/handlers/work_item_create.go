package handlers

import (
	"context"

	"gitlab.com/shaninalex/lumna/app/core/bus"
	"gitlab.com/shaninalex/lumna/app/modules/tracker/contract"
	"gitlab.com/shaninalex/lumna/app/modules/tracker/internal/domain"
	"gitlab.com/shaninalex/lumna/app/platform/clock"
)

type WorkItemCreate struct {
	repo      domain.WorkingItemRepo
	stageRepo domain.StageRepo
	scopeRepo domain.ScopeRepo
	clock     clock.Clock
	bus       *bus.EventBus
}

func NewWorkItemCreate(
	repo domain.WorkingItemRepo,
	stageRepo domain.StageRepo,
	scopeRepo domain.ScopeRepo,
	clock clock.Clock,
	bus *bus.EventBus,
) *WorkItemCreate {
	return &WorkItemCreate{
		repo:      repo,
		stageRepo: stageRepo,
		scopeRepo: scopeRepo,
		clock:     clock,
		bus:       bus,
	}
}

func (s *WorkItemCreate) Handle(ctx context.Context, cmd contract.WorkItemCreate) (contract.WorkItemView, error) {
	scope, err := s.scopeRepo.Get(ctx, cmd.ScopeId)
	if err != nil {
		return contract.WorkItemView{}, err
	}

	stage, err := s.stageRepo.Get(ctx, cmd.StageId)
	if err != nil {
		return contract.WorkItemView{}, err
	}

	item, err := domain.NewWorkItem(
		cmd.ProjectId,
		scope,
		stage,
		cmd.Title,
		cmd.Description,
		cmd.Position,
		cmd.DueTo,
		s.clock.Now(),
	)
	if err != nil {
		return contract.WorkItemView{}, err
	}

	w, err := s.repo.Create(ctx, item)
	if err != nil {
		return contract.WorkItemView{}, err
	}
	if err := s.bus.Publish(ctx, contract.WorkItemCreated{
		WorkItemId: w.ID,
		ActorId:    actorID(ctx),
	}); err != nil {
		return contract.WorkItemView{}, err
	}
	return toWorkItemView(w), nil
}
