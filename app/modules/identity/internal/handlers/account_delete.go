package handlers

import (
	"context"

	"gitlab.com/shaninalex/lumna/app/core/actor"
	"gitlab.com/shaninalex/lumna/app/core/bus"
	"gitlab.com/shaninalex/lumna/app/modules/identity/contract"
	"gitlab.com/shaninalex/lumna/app/modules/identity/internal/domain"
	"gitlab.com/shaninalex/lumna/app/platform/clock"
)

type AccountDelete struct {
	repo      domain.IdentityRepo
	credsRepo domain.CredentialRepo
	hasher    domain.Hasher
	events    *bus.EventBus
	sessions  contract.SessionRevoker
	tx        domain.TxRunner
	clock     clock.Clock
}

func NewAccountDelete(
	repo domain.IdentityRepo,
	credsRepo domain.CredentialRepo,
	hasher domain.Hasher,
	events *bus.EventBus,
	sessions contract.SessionRevoker,
	tx domain.TxRunner,
	clk clock.Clock,
) *AccountDelete {
	return &AccountDelete{
		repo:      repo,
		credsRepo: credsRepo,
		hasher:    hasher,
		events:    events,
		sessions:  sessions,
		tx:        tx,
		clock:     clk,
	}
}

func (s *AccountDelete) Handle(ctx context.Context, cmd contract.AccountDelete) (bool, error) {
	a, ok := actor.From(ctx)
	if !ok || a.IdentityID != cmd.IdentityID {
		return false, contract.ErrInvalidCredentials
	}

	now := s.clock.Now()
	if current := cmd.CurrentPassword.Reveal(); current != "" {
		cred, err := s.credsRepo.ByIdentityAndProvider(ctx, cmd.IdentityID, domain.EmailCredentialProvider)
		if err != nil {
			return false, err
		}
		if err := s.hasher.Verify(cred.PasswordHash, current); err != nil {
			return false, contract.ErrInvalidCredentials
		}
	} else if !a.HasSudo(now) {
		return false, contract.ErrReauthRequired
	}

	deleteAccount := func(txCtx context.Context) (any, error) {
		if err := s.repo.Delete(txCtx, cmd.IdentityID); err != nil {
			return false, err
		}

		if s.sessions != nil {
			if err := s.sessions.RevokeForAccountDeletion(txCtx, cmd.IdentityID, now); err != nil {
				return false, err
			}
		}

		if s.events != nil {
			if err := s.events.Publish(txCtx, contract.IdentityDeleted{
				IdentityID: cmd.IdentityID,
				At:         now,
			}); err != nil {
				return false, err
			}
		}

		return true, nil
	}

	if s.tx != nil {
		out, err := s.tx.InTx(ctx, deleteAccount)
		if err != nil {
			return false, err
		}
		return out.(bool), nil
	}

	out, err := deleteAccount(ctx)
	if err != nil {
		return false, err
	}
	return out.(bool), nil
}
