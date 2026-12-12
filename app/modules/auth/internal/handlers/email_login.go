package handlers

import (
	"context"
	"errors"

	"gitlab.com/shaninalex/lumna/app/modules/auth/contract"
	"gitlab.com/shaninalex/lumna/app/modules/auth/internal/domain"
	"gitlab.com/shaninalex/lumna/app/platform/clock"
)

type EmailLogin struct {
	identities   contract.IdentityAuthenticator
	sessions     *SessionIssuer
	tokens       domain.SessionTokens
	repo         domain.SessionRepo
	disconnector contract.SessionDisconnector
	tx           domain.TxRunner
	clock        clock.Clock
}

func NewEmailLogin(
	identities contract.IdentityAuthenticator,
	sessions *SessionIssuer,
	tokens domain.SessionTokens,
	repo domain.SessionRepo,
	disconnector contract.SessionDisconnector,
	tx domain.TxRunner,
	clk clock.Clock,
) *EmailLogin {
	return &EmailLogin{
		identities:   identities,
		sessions:     sessions,
		tokens:       tokens,
		repo:         repo,
		disconnector: disconnector,
		tx:           tx,
		clock:        clk,
	}
}

func (u *EmailLogin) Handle(ctx context.Context, cmd contract.EmailLogin) (contract.SessionView, error) {
	identityID, err := u.identities.VerifyPassword(ctx, cmd.Email, cmd.Password)
	if err != nil {
		return contract.SessionView{}, err
	}

	writeSession := func(txCtx context.Context) (any, error) {
		now := u.clock.Now()
		if prev := cmd.CurrentToken.Reveal(); u.tokens.ValidFormat(prev) {
			if existing, err := u.repo.ByTokenHash(txCtx, u.tokens.Hash(prev)); err == nil && existing.RevokedAt == nil {
				existing.Revoke(now, domain.RevokeReasonRotated)
				if _, err := u.repo.Save(txCtx, existing); err != nil {
					return contract.SessionView{}, err
				}
				if u.disconnector != nil {
					u.disconnector.DisconnectSession(txCtx, existing.ID)
				}
			} else if err != nil && !errors.Is(err, domain.ErrSessionInvalid) {
				return contract.SessionView{}, err
			}
		}

		return u.sessions.Issue(txCtx, identityID, cmd.IP, cmd.UserAgent, now, true)
	}

	if u.tx != nil {
		out, err := u.tx.InTx(ctx, writeSession)
		if err != nil {
			return contract.SessionView{}, err
		}
		return out.(contract.SessionView), nil
	}

	out, err := writeSession(ctx)
	if err != nil {
		return contract.SessionView{}, err
	}
	return out.(contract.SessionView), nil
}
