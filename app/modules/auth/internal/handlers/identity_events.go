package handlers

import (
	"context"
	"time"

	"gitlab.com/shaninalex/lumna/app/modules/auth/contract"
	"gitlab.com/shaninalex/lumna/app/modules/auth/internal/domain"
)

// SessionRevoker revokes sessions in the caller's database transaction and
// schedules realtime disconnection after commit.
type SessionRevoker struct {
	repo         domain.SessionRepo
	disconnector contract.SessionDisconnector
}

func NewSessionRevoker(repo domain.SessionRepo, disconnector contract.SessionDisconnector) *SessionRevoker {
	return &SessionRevoker{repo: repo, disconnector: disconnector}
}

func (r *SessionRevoker) RevokeForPasswordChange(ctx context.Context, identityID, exceptSessionID int, at time.Time) error {
	if _, err := r.repo.RevokeByIdentity(ctx, identityID, exceptSessionID, at, domain.RevokeReasonPasswordChanged); err != nil {
		return err
	}
	if r.disconnector != nil {
		r.disconnector.DisconnectIdentity(ctx, identityID, exceptSessionID)
	}
	return nil
}

func (r *SessionRevoker) RevokeForAccountDeactivation(ctx context.Context, identityID int, at time.Time) error {
	if _, err := r.repo.RevokeByIdentity(ctx, identityID, 0, at, domain.RevokeReasonAccountDeactivated); err != nil {
		return err
	}
	if r.disconnector != nil {
		r.disconnector.DisconnectIdentity(ctx, identityID, 0)
	}
	return nil
}

func (r *SessionRevoker) RevokeForAccountDeletion(ctx context.Context, identityID int, at time.Time) error {
	if _, err := r.repo.RevokeByIdentity(ctx, identityID, 0, at, domain.RevokeReasonAccountDeleted); err != nil {
		return err
	}
	if r.disconnector != nil {
		r.disconnector.DisconnectIdentity(ctx, identityID, 0)
	}
	return nil
}
