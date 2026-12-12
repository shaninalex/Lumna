package handlers

import (
	"context"

	"gitlab.com/shaninalex/lumna/app/modules/auth/contract"
	"gitlab.com/shaninalex/lumna/app/modules/auth/internal/domain"
	identityc "gitlab.com/shaninalex/lumna/app/modules/identity/contract"
)

type IdentityEventHandler struct {
	repo         domain.SessionRepo
	disconnector contract.SessionDisconnector
}

func NewIdentityEventHandler(repo domain.SessionRepo, disconnector contract.SessionDisconnector) *IdentityEventHandler {
	return &IdentityEventHandler{repo: repo, disconnector: disconnector}
}

func (h *IdentityEventHandler) OnPasswordChanged(ctx context.Context, e identityc.PasswordChanged) error {
	if _, err := h.repo.RevokeByIdentity(ctx, e.IdentityID, e.SessionID, e.At, domain.RevokeReasonPasswordChanged); err != nil {
		return err
	}
	if h.disconnector != nil {
		h.disconnector.DisconnectIdentity(ctx, e.IdentityID, e.SessionID)
	}
	return nil
}

func (h *IdentityEventHandler) OnIdentityDeactivated(ctx context.Context, e identityc.IdentityDeactivated) error {
	if _, err := h.repo.RevokeByIdentity(ctx, e.IdentityID, 0, e.At, domain.RevokeReasonAccountDeactivated); err != nil {
		return err
	}
	if h.disconnector != nil {
		h.disconnector.DisconnectIdentity(ctx, e.IdentityID, 0)
	}
	return nil
}

func (h *IdentityEventHandler) OnIdentityDeleted(ctx context.Context, e identityc.IdentityDeleted) error {
	if _, err := h.repo.RevokeByIdentity(ctx, e.IdentityID, 0, e.At, domain.RevokeReasonAccountDeleted); err != nil {
		return err
	}
	if h.disconnector != nil {
		h.disconnector.DisconnectIdentity(ctx, e.IdentityID, 0)
	}
	return nil
}
