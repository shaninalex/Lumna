package handlers

import (
	"context"

	"gitlab.com/shaninalex/lumna/app/core/actor"
	"gitlab.com/shaninalex/lumna/app/modules/auth/contract"
	"gitlab.com/shaninalex/lumna/app/modules/auth/internal/domain"
	"gitlab.com/shaninalex/lumna/app/platform/clock"
)

type SessionList struct {
	repo  domain.SessionRepo
	clock clock.Clock
}

func NewSessionList(repo domain.SessionRepo, clk clock.Clock) *SessionList {
	return &SessionList{repo: repo, clock: clk}
}

func (s *SessionList) Handle(ctx context.Context, _ contract.SessionsList) ([]contract.SessionItemView, error) {
	a, ok := actor.From(ctx)
	if !ok || a.IdentityID == 0 {
		return nil, domain.ErrSessionInvalid
	}

	sessions, err := s.repo.ListActiveByIdentity(ctx, a.IdentityID, s.clock.Now())
	if err != nil {
		return nil, err
	}

	views := make([]contract.SessionItemView, 0, len(sessions))
	for _, sess := range sessions {
		views = append(views, toSessionItemView(sess, a.SessionID))
	}
	return views, nil
}

func toSessionItemView(s domain.Session, currentSessionID int) contract.SessionItemView {
	return contract.SessionItemView{
		ID:                s.ID,
		IP:                s.IP,
		UserAgent:         s.UserAgent,
		CreatedAt:         s.CreatedAt,
		LastSeenAt:        s.LastSeenAt,
		IdleExpiresAt:     s.IdleExpiresAt,
		AbsoluteExpiresAt: s.AbsoluteExpiresAt,
		RevokedAt:         s.RevokedAt,
		IsCurrent:         s.ID == currentSessionID,
	}
}
