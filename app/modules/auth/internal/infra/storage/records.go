package storage

import (
	"database/sql"
	"time"

	"gitlab.com/shaninalex/lumna/app/modules/auth/internal/domain"
)

type sessionRecord struct {
	ID                int            `gorm:"primaryKey;autoIncrement"`
	IdentityID        int            `gorm:"column:identity_id;not null;index"`
	TokenHash         string         `gorm:"column:token_hash;not null;uniqueIndex"`
	IP                sql.NullString `gorm:"column:ip;null"`
	UserAgent         sql.NullString `gorm:"column:user_agent;null"`
	CreatedAt         time.Time      `gorm:"column:created_at;not null"`
	LastSeenAt        time.Time      `gorm:"column:last_seen_at;not null"`
	IdleExpiresAt     time.Time      `gorm:"column:idle_expires_at;not null"`
	AbsoluteExpiresAt time.Time      `gorm:"column:absolute_expires_at;not null"`
	SudoUntil         sql.NullTime   `gorm:"column:sudo_until;null"`
	RevokedAt         sql.NullTime   `gorm:"column:revoked_at;null"`
	RevokedReason     sql.NullString `gorm:"column:revoked_reason;null"`
}

func (sessionRecord) TableName() string { return "sessions" }

func toSessionRecord(s domain.Session) sessionRecord {
	rec := sessionRecord{
		ID:                s.ID,
		IdentityID:        s.IdentityID,
		TokenHash:         s.TokenHash,
		IP:                sql.NullString{String: s.IP, Valid: s.IP != ""},
		UserAgent:         sql.NullString{String: s.UserAgent, Valid: s.UserAgent != ""},
		CreatedAt:         s.CreatedAt,
		LastSeenAt:        s.LastSeenAt,
		IdleExpiresAt:     s.IdleExpiresAt,
		AbsoluteExpiresAt: s.AbsoluteExpiresAt,
		RevokedReason:     sql.NullString{String: s.RevokedReason, Valid: s.RevokedReason != ""},
	}
	if s.SudoUntil != nil {
		rec.SudoUntil = sql.NullTime{Time: *s.SudoUntil, Valid: true}
	}
	if s.RevokedAt != nil {
		rec.RevokedAt = sql.NullTime{Time: *s.RevokedAt, Valid: true}
	}
	return rec
}

func toDomainSession(rec sessionRecord) domain.Session {
	s := domain.Session{
		ID:                rec.ID,
		IdentityID:        rec.IdentityID,
		TokenHash:         rec.TokenHash,
		IP:                rec.IP.String,
		UserAgent:         rec.UserAgent.String,
		CreatedAt:         rec.CreatedAt,
		LastSeenAt:        rec.LastSeenAt,
		IdleExpiresAt:     rec.IdleExpiresAt,
		AbsoluteExpiresAt: rec.AbsoluteExpiresAt,
		RevokedReason:     rec.RevokedReason.String,
	}
	if rec.SudoUntil.Valid {
		t := rec.SudoUntil.Time
		s.SudoUntil = &t
	}
	if rec.RevokedAt.Valid {
		t := rec.RevokedAt.Time
		s.RevokedAt = &t
	}
	return s
}
