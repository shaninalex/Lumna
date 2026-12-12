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
	if scope.ProjectID != cmd.ProjectId {
		return contract.WorkItemView{}, domain.ErrScopeProjectMismatch
	}

	stage, err := s.stageRepo.Get(ctx, cmd.StageId)
	if err != nil {
		return contract.WorkItemView{}, err
	}
	if stage.ScopeID != cmd.ScopeId {
		return contract.WorkItemView{}, domain.ErrStageScopeMismatch
	}

	rank := cmd.Position
	if rank == "" {
		rank = domain.DefaultRank
	} else if err := domain.ValidateRank(rank); err != nil {
		return contract.WorkItemView{}, err
	}

	w, err := s.repo.Create(ctx, domain.WorkItem{
		Title:       cmd.Title,
		Type:        domain.WorkItemTypeTask,
		Description: cmd.Description,
		ProjectID:   cmd.ProjectId,
		Rank:        rank,
		StageID:     cmd.StageId,
		ScopeID:     cmd.ScopeId,
		DueTo:       cmd.DueTo,
		CreatedAt:   s.clock.Now(),
	})
	if err != nil {
		return contract.WorkItemView{}, err
	}
	_ = s.bus.Publish(ctx, contract.WorkItemCreated{
		WorkItemId: w.ID,
		ActorId:    actorID(ctx),
	})
	return toWorkItemView(w), nil
}
