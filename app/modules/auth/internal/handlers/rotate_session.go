package handlers

import (
	"context"

	"gitlab.com/shaninalex/lumna/app/core/actor"
	"gitlab.com/shaninalex/lumna/app/modules/auth/contract"
	"gitlab.com/shaninalex/lumna/app/modules/auth/internal/domain"
	"gitlab.com/shaninalex/lumna/app/platform/clock"
)

type RotateSession struct {
	sessions     *SessionIssuer
	repo         domain.SessionRepo
	disconnector contract.SessionDisconnector
	clock        clock.Clock
}

func NewRotateSession(
	sessions *SessionIssuer,
	repo domain.SessionRepo,
	disconnector contract.SessionDisconnector,
	clk clock.Clock,
) *RotateSession {
	return &RotateSession{
		sessions:     sessions,
		repo:         repo,
		disconnector: disconnector,
		clock:        clk,
	}
}

func (h *RotateSession) Handle(ctx context.Context, cmd contract.RotateSession) (contract.SessionView, error) {
	a, ok := actor.From(ctx)
	if !ok || a.IdentityID == 0 || a.SessionID == 0 {
		return contract.SessionView{}, domain.ErrSessionInvalid
	}

	current, err := h.repo.ByID(ctx, a.SessionID)
	if err != nil {
		return contract.SessionView{}, err
	}
	if current.IdentityID != a.IdentityID {
		return contract.SessionView{}, domain.ErrSessionNotOwned
	}

	now := h.clock.Now()
	current.Revoke(now, domain.RevokeReasonRotated)
	if _, err := h.repo.Save(ctx, current); err != nil {
		return contract.SessionView{}, err
	}

	view, err := h.sessions.Issue(ctx, a.IdentityID, cmd.IP, cmd.UserAgent, now, cmd.ElevateSudo || a.HasSudo(now))
	if err != nil {
		return contract.SessionView{}, err
	}

	if h.disconnector != nil {
		h.disconnector.DisconnectSession(ctx, current.ID)
	}

	return view, nil
}
