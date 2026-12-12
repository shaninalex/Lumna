package infra

import (
	"context"
	"log/slog"
	"time"

	"gitlab.com/shaninalex/lumna/app/core/actor"
	"gitlab.com/shaninalex/lumna/app/core/errs"
	"gitlab.com/shaninalex/lumna/app/modules/auth/contract"
	"gitlab.com/shaninalex/lumna/app/modules/auth/internal/domain"
	"gitlab.com/shaninalex/lumna/app/platform/clock"
)

type SessionVerifier struct {
	tokens        domain.SessionTokens
	repo          domain.SessionRepo
	clock         clock.Clock
	log           *slog.Logger
	idleTTL       time.Duration
	touchInterval time.Duration
}

var _ contract.Verifier[actor.Actor] = (*SessionVerifier)(nil)

func NewSessionVerifier(
	tokens domain.SessionTokens,
	repo domain.SessionRepo,
	clk clock.Clock,
	log *slog.Logger,
	idleTTL time.Duration,
	touchInterval time.Duration,
) *SessionVerifier {
	return &SessionVerifier{
		tokens:        tokens,
		repo:          repo,
		clock:         clk,
		log:           log,
		idleTTL:       idleTTL,
		touchInterval: touchInterval,
	}
}

func (v *SessionVerifier) Verify(ctx context.Context, token string) (actor.Actor, error) {
	if !v.tokens.ValidFormat(token) {
		return actor.Actor{}, domain.ErrSessionInvalid
	}

	s, err := v.repo.ByTokenHash(ctx, v.tokens.Hash(token))
	if err != nil {
		return actor.Actor{}, err
	}

	now := v.clock.Now()
	if err := s.Usable(now); err != nil {
		return actor.Actor{}, err
	}

	if s.ShouldTouch(now, v.touchInterval) {
		s.Touch(now, v.idleTTL)
		if err := v.repo.Touch(ctx, s.ID, s.LastSeenAt, s.IdleExpiresAt); err != nil && v.log != nil {
			v.log.WarnContext(ctx, "auth: failed to touch session", errs.Attr(err))
		}
	}

	return actor.Actor{
		IdentityID: s.IdentityID,
		SessionID:  s.ID,
		SudoUntil:  s.SudoTime(),
	}, nil
}
