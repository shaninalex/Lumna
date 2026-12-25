package handlers

import (
	"context"
	"time"

	"gitlab.com/shaninalex/lumna/app/core/secure"
	"gitlab.com/shaninalex/lumna/app/modules/auth/contract"
	"gitlab.com/shaninalex/lumna/app/modules/auth/internal/domain"
)

type SessionIssuer struct {
	tokens      domain.SessionTokens
	repo        domain.SessionRepo
	idleTTL     time.Duration
	absoluteTTL time.Duration
	sudoTTL     time.Duration
}

func NewSessionIssuer(
	tokens domain.SessionTokens,
	repo domain.SessionRepo,
	idleTTL time.Duration,
	absoluteTTL time.Duration,
	sudoTTL time.Duration,
) *SessionIssuer {
	return &SessionIssuer{
		tokens:      tokens,
		repo:        repo,
		idleTTL:     idleTTL,
		absoluteTTL: absoluteTTL,
		sudoTTL:     sudoTTL,
	}
}

func (s *SessionIssuer) Issue(ctx context.Context, identityID int, ip, userAgent string, now time.Time, withSudo bool) (contract.SessionView, error) {
	plain, hash, err := s.tokens.Generate()
	if err != nil {
		return contract.SessionView{}, err
	}

	sudoTTL := time.Duration(0)
	if withSudo {
		sudoTTL = s.sudoTTL
	}

	sess := domain.NewSession(identityID, hash, ip, userAgent, now, s.idleTTL, s.absoluteTTL, sudoTTL)
	saved, err := s.repo.Save(ctx, sess)
	if err != nil {
		return contract.SessionView{}, err
	}

	return contract.SessionView{
		SessionID:         saved.ID,
		IdentityID:        saved.IdentityID,
		Token:             secure.Secret(plain),
		Duration:          saved.AbsoluteExpiresAt.Sub(now),
		IdleExpiresAt:     saved.IdleExpiresAt,
		AbsoluteExpiresAt: saved.AbsoluteExpiresAt,
		SudoUntil:         saved.SudoUntil,
	}, nil
}
