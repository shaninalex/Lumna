package handlers

import (
	"context"

	"gitlab.com/shaninalex/lumna/app/core/actor"
	"gitlab.com/shaninalex/lumna/app/modules/auth/contract"
	"gitlab.com/shaninalex/lumna/app/modules/auth/internal/domain"
	"gitlab.com/shaninalex/lumna/app/platform/clock"
)

type SessionRevokeOthers struct {
	repo         domain.SessionRepo
	disconnector contract.SessionDisconnector
	clock        clock.Clock
}

func NewSessionRevokeOthers(repo domain.SessionRepo, disconnector contract.SessionDisconnector, clk clock.Clock) *SessionRevokeOthers {
	return &SessionRevokeOthers{repo: repo, disconnector: disconnector, clock: clk}
}

func (s *SessionRevokeOthers) Handle(ctx context.Context, _ contract.RevokeOtherSessions) (int, error) {
	a, ok := actor.From(ctx)
	if !ok || a.IdentityID == 0 || a.SessionID == 0 {
		return 0, domain.ErrSessionInvalid
	}

	revoked, err := s.repo.RevokeByIdentity(ctx, a.IdentityID, a.SessionID, s.clock.Now(), domain.RevokeReasonUserRevoked)
	if err != nil {
		return 0, err
	}

	if s.disconnector != nil {
		s.disconnector.DisconnectIdentity(ctx, a.IdentityID, a.SessionID)
	}

	return revoked, nil
}
