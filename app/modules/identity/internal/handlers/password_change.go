package handlers

import (
	"context"

	"gitlab.com/shaninalex/lumna/app/core/actor"
	"gitlab.com/shaninalex/lumna/app/core/bus"
	"gitlab.com/shaninalex/lumna/app/modules/identity/contract"
	"gitlab.com/shaninalex/lumna/app/modules/identity/internal/domain"
	"gitlab.com/shaninalex/lumna/app/platform/clock"
)

type PasswordChange struct {
	identityRepo domain.IdentityRepo
	credsRepo    domain.CredentialRepo
	hasher       domain.Hasher
	events       *bus.EventBus
	sessions     contract.SessionRevoker
	tx           domain.TxRunner
	clock        clock.Clock
}

func NewPasswordChange(
	identityRepo domain.IdentityRepo,
	credsRepo domain.CredentialRepo,
	hasher domain.Hasher,
	events *bus.EventBus,
	sessions contract.SessionRevoker,
	tx domain.TxRunner,
	clk clock.Clock,
) *PasswordChange {
	return &PasswordChange{identityRepo, credsRepo, hasher, events, sessions, tx, clk}
}

func (s *PasswordChange) Handle(ctx context.Context, cmd contract.PasswordChange) (bool, error) {
	identity, err := s.identityRepo.ByID(ctx, cmd.IdentityId)
	if err != nil {
		return false, err
	}

	a, ok := actor.From(ctx)
	if !ok || a.IdentityID == 0 || a.IdentityID != identity.ID {
		return false, contract.ErrInvalidCredentials
	}

	credential, err := s.credsRepo.ByIdentityAndProvider(ctx, cmd.IdentityId, domain.EmailCredentialProvider)
	if err != nil {
		return false, err
	}

	now := s.clock.Now()
	if current := cmd.CurrentPassword.Reveal(); current != "" {
		if err := s.hasher.Verify(credential.PasswordHash, current); err != nil {
			return false, contract.ErrInvalidCredentials
		}
	} else if !a.HasSudo(now) {
		return false, contract.ErrReauthRequired
	}

	if err := domain.ValidatePassword(cmd.Password); err != nil {
		return false, err
	}

	hash, err := s.hasher.Hash(cmd.Password.Reveal())
	if err != nil {
		return false, err
	}

	credential.PasswordHash = hash

	updatePassword := func(txCtx context.Context) (any, error) {
		if err := s.credsRepo.Update(txCtx, credential); err != nil {
			return false, err
		}

		if s.sessions != nil {
			if err := s.sessions.RevokeForPasswordChange(txCtx, identity.ID, a.SessionID, now); err != nil {
				return false, err
			}
		}

		if s.events != nil {
			if err := s.events.Publish(txCtx, contract.PasswordChanged{
				IdentityID: identity.ID,
				SessionID:  a.SessionID,
				At:         now,
			}); err != nil {
				return false, err
			}
		}

		return true, nil
	}

	if s.tx != nil {
		out, err := s.tx.InTx(ctx, updatePassword)
		if err != nil {
			return false, err
		}
		return out.(bool), nil
	}

	out, err := updatePassword(ctx)
	if err != nil {
		return false, err
	}
	return out.(bool), nil
}
