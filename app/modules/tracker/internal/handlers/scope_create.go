package handlers

import (
	"context"

	"gitlab.com/shaninalex/lumna/app/modules/tracker/contract"
	"gitlab.com/shaninalex/lumna/app/modules/tracker/internal/domain"
	"gitlab.com/shaninalex/lumna/app/platform/clock"
)

type ScopeCreate struct {
	clock     clock.Clock
	scopeRepo domain.ScopeRepo
}

func NewCreateScope(scopeRepo domain.ScopeRepo, clock clock.Clock) *ScopeCreate {
	return &ScopeCreate{
		clock:     clock,
		scopeRepo: scopeRepo,
	}
}

func (s *ScopeCreate) Handle(ctx context.Context, cmd contract.CreateScope) (contract.ScopeView, error) {
	scope, err := domain.NewScope(cmd.ProjectId, cmd.Name, cmd.Description, s.clock.Now())
	if err != nil {
		return contract.ScopeView{}, err
	}

	created, err := s.scopeRepo.Create(ctx, scope)
	if err != nil {
		return contract.ScopeView{}, err
	}

	return toScopeView(created), nil
}
