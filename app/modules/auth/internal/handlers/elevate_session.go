package handlers

import (
	"context"

	"gitlab.com/shaninalex/lumna/app/core/actor"
	"gitlab.com/shaninalex/lumna/app/modules/auth/contract"
	"gitlab.com/shaninalex/lumna/app/modules/auth/internal/domain"
)

type ElevateSession struct {
	identities contract.IdentityAuthenticator
	rotate     *RotateSession
}

func NewElevateSession(identities contract.IdentityAuthenticator, rotate *RotateSession) *ElevateSession {
	return &ElevateSession{identities: identities, rotate: rotate}
}

func (h *ElevateSession) Handle(ctx context.Context, cmd contract.ElevateSession) (contract.SessionView, error) {
	a, ok := actor.From(ctx)
	if !ok || a.IdentityID == 0 || a.SessionID == 0 {
		return contract.SessionView{}, domain.ErrSessionInvalid
	}

	if err := h.identities.VerifyPasswordByID(ctx, a.IdentityID, cmd.Password); err != nil {
		return contract.SessionView{}, err
	}

	return h.rotate.Handle(ctx, contract.RotateSession{
		IP:          cmd.IP,
		UserAgent:   cmd.UserAgent,
		ElevateSudo: true,
	})
}
