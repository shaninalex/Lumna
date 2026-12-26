package handlers

import (
	"context"

	"gitlab.com/shaninalex/lumna/app/core/bus"
	"gitlab.com/shaninalex/lumna/app/modules/tracker/contract"
	"gitlab.com/shaninalex/lumna/app/modules/tracker/internal/domain"
	"gitlab.com/shaninalex/lumna/app/platform/clock"
)

type StageMove struct {
	repo  domain.StageRepo
	clock clock.Clock
	bus   *bus.EventBus
}

func NewStageMove(repo domain.StageRepo, clock clock.Clock, bus *bus.EventBus) *StageMove {
	return &StageMove{
		repo:  repo,
		clock: clock,
		bus:   bus,
	}
}

func (s *StageMove) Handle(ctx context.Context, cmd contract.StageMove) (contract.StageView, error) {
	stage, err := s.repo.Get(ctx, cmd.StageId)
	if err != nil {
		return contract.StageView{}, err
	}

	if err := stage.MoveInScope(cmd.ScopeId, cmd.Position, s.clock.Now()); err != nil {
		return contract.StageView{}, err
	}
	if err := s.repo.Update(ctx, stage); err != nil {
		return contract.StageView{}, err
	}

	if err := s.bus.Publish(ctx, contract.StageMoved{
		StageID: cmd.StageId,
		ActorID: actorID(ctx),
	}); err != nil {
		return contract.StageView{}, err
	}

	return toStageView(stage), nil
}
