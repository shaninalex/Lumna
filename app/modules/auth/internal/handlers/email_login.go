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
	clock        clock.Clock
}

func NewEmailLogin(
	identities contract.IdentityAuthenticator,
	sessions *SessionIssuer,
	tokens domain.SessionTokens,
	repo domain.SessionRepo,
	disconnector contract.SessionDisconnector,
	clk clock.Clock,
) *EmailLogin {
	return &EmailLogin{
		identities:   identities,
		sessions:     sessions,
		tokens:       tokens,
		repo:         repo,
		disconnector: disconnector,
		clock:        clk,
	}
}

func (u *EmailLogin) Handle(ctx context.Context, cmd contract.EmailLogin) (contract.SessionView, error) {
	identityID, err := u.identities.VerifyPassword(ctx, cmd.Email, cmd.Password)
	if err != nil {
		return contract.SessionView{}, err
	}

	now := u.clock.Now()
	if prev := cmd.CurrentToken.Reveal(); u.tokens.ValidFormat(prev) {
		if existing, err := u.repo.ByTokenHash(ctx, u.tokens.Hash(prev)); err == nil && existing.RevokedAt == nil {
			existing.Revoke(now, domain.RevokeReasonRotated)
			if _, err := u.repo.Save(ctx, existing); err != nil {
				return contract.SessionView{}, err
			}
			if u.disconnector != nil {
				u.disconnector.DisconnectSession(ctx, existing.ID)
			}
		} else if err != nil && !errors.Is(err, domain.ErrSessionInvalid) {
			return contract.SessionView{}, err
		}
	}

	return u.sessions.Issue(ctx, identityID, cmd.IP, cmd.UserAgent, now, true)
}
