package storage

import (
	"context"
	"errors"
	"time"

	"gitlab.com/shaninalex/lumna/app/modules/auth/internal/domain"
	"gitlab.com/shaninalex/lumna/app/platform/database"
	"gorm.io/gorm"
)

type SessionRepo struct{ db *database.DB }

var _ domain.SessionRepo = (*SessionRepo)(nil)

func NewSessionRepo(db *database.DB) *SessionRepo {
	return &SessionRepo{db: db}
}

func (r *SessionRepo) Save(ctx context.Context, s domain.Session) (domain.Session, error) {
	rec := toSessionRecord(s)
	if err := r.db.From(ctx).Save(&rec).Error; err != nil {
		return domain.Session{}, err
	}
	return toDomainSession(rec), nil
}

func (r *SessionRepo) ByID(ctx context.Context, id int) (domain.Session, error) {
	rec, err := gorm.G[sessionRecord](r.db.From(ctx)).Where("id = ?", id).First(ctx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.Session{}, domain.ErrSessionNotFound
	}
	if err != nil {
		return domain.Session{}, err
	}
	return toDomainSession(rec), nil
}

func (r *SessionRepo) ByTokenHash(ctx context.Context, hash string) (domain.Session, error) {
	rec, err := gorm.G[sessionRecord](r.db.From(ctx)).Where("token_hash = ?", hash).First(ctx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.Session{}, domain.ErrSessionInvalid
	}
	if err != nil {
		return domain.Session{}, err
	}
	return toDomainSession(rec), nil
}

func (r *SessionRepo) ListActiveByIdentity(ctx context.Context, identityID int, now time.Time) ([]domain.Session, error) {
	records, err := gorm.G[sessionRecord](r.db.From(ctx)).
		Where("identity_id = ? AND revoked_at IS NULL AND idle_expires_at > ? AND absolute_expires_at > ?", identityID, now, now).
		Order("last_seen_at DESC").
		Find(ctx)
	if err != nil {
		return nil, err
	}

	sessions := make([]domain.Session, 0, len(records))
	for _, rec := range records {
		sessions = append(sessions, toDomainSession(rec))
	}
	return sessions, nil
}

func (r *SessionRepo) Touch(ctx context.Context, id int, lastSeenAt, idleExpiresAt time.Time) error {
	return r.db.From(ctx).
		Model(&sessionRecord{}).
		Where("id = ? AND revoked_at IS NULL", id).
		Updates(map[string]any{
			"last_seen_at":    lastSeenAt,
			"idle_expires_at": idleExpiresAt,
		}).Error
}

func (r *SessionRepo) RevokeByIdentity(ctx context.Context, identityID int, exceptSessionID int, now time.Time, reason string) (int, error) {
	q := r.db.From(ctx).
		Model(&sessionRecord{}).
		Where("identity_id = ? AND revoked_at IS NULL", identityID)
	if exceptSessionID > 0 {
		q = q.Where("id <> ?", exceptSessionID)
	}
	res := q.Updates(map[string]any{
		"revoked_at":     now,
		"revoked_reason": reason,
	})
	return int(res.RowsAffected), res.Error
}

func (r *SessionRepo) DeleteExpiredOrRevokedBefore(ctx context.Context, cutoff time.Time, limit int) (int64, error) {
	res := r.db.From(ctx).Exec(
		`DELETE FROM sessions WHERE id IN (
			SELECT id FROM sessions
			WHERE (revoked_at IS NOT NULL AND revoked_at <= ?)
			   OR idle_expires_at <= ?
			   OR absolute_expires_at <= ?
			LIMIT ?
		)`,
		cutoff, cutoff, cutoff, limit,
	)
	return res.RowsAffected, res.Error
}
