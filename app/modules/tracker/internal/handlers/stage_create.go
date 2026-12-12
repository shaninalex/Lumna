package handlers

import (
	"context"

	"gitlab.com/shaninalex/lumna/app/modules/tracker/contract"
	"gitlab.com/shaninalex/lumna/app/modules/tracker/internal/domain"
	"gitlab.com/shaninalex/lumna/app/platform/clock"
)

type StateCreate struct {
	clock clock.Clock
	repo  domain.StageRepo
}

func NewCreateStage(repo domain.StageRepo, clock clock.Clock) *StateCreate {
	return &StateCreate{
		clock: clock,
		repo:  repo,
	}
}

func (s *StateCreate) Handle(ctx context.Context, cmd contract.StageCreate) (contract.StageView, error) {
	stage, err := domain.NewStage(
		cmd.ScopeID,
		cmd.Name,
		cmd.Description,
		cmd.Category,
		cmd.Position,
		cmd.WIPLimit,
		s.clock.Now(),
	)
	if err != nil {
		return contract.StageView{}, err
	}

	created, err := s.repo.Create(ctx, stage)
	if err != nil {
		return contract.StageView{}, err
	}

	return toStageView(created), nil
}
