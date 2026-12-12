package handlers

import (
	"context"
	"errors"

	"gitlab.com/shaninalex/lumna/app/modules/auth/contract"
	"gitlab.com/shaninalex/lumna/app/modules/auth/internal/domain"
	"gitlab.com/shaninalex/lumna/app/platform/clock"
)

type Logout struct {
	tokens       domain.SessionTokens
	repo         domain.SessionRepo
	disconnector contract.SessionDisconnector
	clock        clock.Clock
}

func NewLogout(
	tokens domain.SessionTokens,
	repo domain.SessionRepo,
	disconnector contract.SessionDisconnector,
	clk clock.Clock,
) *Logout {
	return &Logout{tokens: tokens, repo: repo, disconnector: disconnector, clock: clk}
}

func (u *Logout) Handle(ctx context.Context, cmd contract.Logout) (contract.LogoutView, error) {
	presented := cmd.SessionToken.Reveal()
	if !u.tokens.ValidFormat(presented) {
		return contract.LogoutView{Revoked: false}, nil
	}

	stored, err := u.repo.ByTokenHash(ctx, u.tokens.Hash(presented))
	if err != nil {
		if errors.Is(err, domain.ErrSessionInvalid) {
			return contract.LogoutView{Revoked: false}, nil
		}
		return contract.LogoutView{}, err
	}

	now := u.clock.Now()
	if err = stored.Usable(now); err != nil {
		return contract.LogoutView{Revoked: false}, nil
	}

	stored.Revoke(now, domain.RevokeReasonLogout)
	if _, err = u.repo.Save(ctx, stored); err != nil {
		return contract.LogoutView{}, err
	}

	if u.disconnector != nil {
		u.disconnector.DisconnectSession(ctx, stored.ID)
	}

	return contract.LogoutView{Revoked: true}, nil
}
