package handlers

import (
	"context"

	"gitlab.com/shaninalex/lumna/app/core/actor"
	"gitlab.com/shaninalex/lumna/app/modules/auth/contract"
	"gitlab.com/shaninalex/lumna/app/modules/auth/internal/domain"
	"gitlab.com/shaninalex/lumna/app/platform/clock"
)

type SessionRevoke struct {
	repo         domain.SessionRepo
	disconnector contract.SessionDisconnector
	clock        clock.Clock
}

func NewSessionRevoke(repo domain.SessionRepo, disconnector contract.SessionDisconnector, clk clock.Clock) *SessionRevoke {
	return &SessionRevoke{repo: repo, disconnector: disconnector, clock: clk}
}

func (s *SessionRevoke) Handle(ctx context.Context, cmd contract.RevokeSession) (contract.SessionItemView, error) {
	a, ok := actor.From(ctx)
	if !ok || a.IdentityID == 0 {
		return contract.SessionItemView{}, domain.ErrSessionInvalid
	}

	sess, err := s.repo.ByID(ctx, cmd.SessionID)
	if err != nil {
		return contract.SessionItemView{}, err
	}
	if sess.IdentityID != a.IdentityID {
		return contract.SessionItemView{}, domain.ErrSessionNotOwned
	}

	if sess.RevokedAt == nil {
		sess.Revoke(s.clock.Now(), domain.RevokeReasonUserRevoked)
		sess, err = s.repo.Save(ctx, sess)
		if err != nil {
			return contract.SessionItemView{}, err
		}
	}

	if s.disconnector != nil {
		s.disconnector.DisconnectSession(ctx, sess.ID)
	}

	return toSessionItemView(sess, a.SessionID), nil
}
