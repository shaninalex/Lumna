package domain

import (
	"context"
	"time"
)

type SessionRepo interface {
	Save(ctx context.Context, s Session) (Session, error)
	ByID(ctx context.Context, id int) (Session, error)
	ByTokenHash(ctx context.Context, hash string) (Session, error)
	ListActiveByIdentity(ctx context.Context, identityID int, now time.Time) ([]Session, error)
	Touch(ctx context.Context, id int, lastSeenAt, idleExpiresAt time.Time) error
	RevokeByIdentity(ctx context.Context, identityID int, exceptSessionID int, now time.Time, reason string) (int, error)
	DeleteExpiredOrRevokedBefore(ctx context.Context, cutoff time.Time, limit int) (int64, error)
}

type SessionTokens interface {
	Generate() (plain, hash string, err error)
	Hash(plain string) string
	ValidFormat(plain string) bool
}

type TokenCodec[P any] interface {
	Issue(p P, now time.Time) (token string, ttl time.Duration, err error)
	Parse(token string) (P, error)
}

type TxRunner interface {
	InTx(ctx context.Context, fn func(context.Context) (any, error)) (any, error)
}
