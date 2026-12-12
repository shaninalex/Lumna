package domain

import "time"

const (
	RevokeReasonLogout             = "logout"
	RevokeReasonUserRevoked        = "user_revoked"
	RevokeReasonPasswordChanged    = "password_changed"
	RevokeReasonAccountDeactivated = "account_deactivated"
	RevokeReasonAccountDeleted     = "account_deleted"
	RevokeReasonRotated            = "rotated"
)

type Session struct {
	ID                int
	IdentityID        int
	TokenHash         string
	IP                string
	UserAgent         string
	CreatedAt         time.Time
	LastSeenAt        time.Time
	IdleExpiresAt     time.Time
	AbsoluteExpiresAt time.Time
	SudoUntil         *time.Time
	RevokedAt         *time.Time
	RevokedReason     string
}

func NewSession(
	identityID int,
	tokenHash string,
	ip string,
	userAgent string,
	now time.Time,
	idleTTL time.Duration,
	absoluteTTL time.Duration,
	sudoTTL time.Duration,
) Session {
	absExp := now.Add(absoluteTTL)
	idleExp := now.Add(idleTTL)
	if idleExp.After(absExp) {
		idleExp = absExp
	}

	var sudoUntil *time.Time
	if sudoTTL > 0 {
		t := now.Add(sudoTTL)
		sudoUntil = &t
	}

	return Session{
		IdentityID:        identityID,
		TokenHash:         tokenHash,
		IP:                ip,
		UserAgent:         userAgent,
		CreatedAt:         now,
		LastSeenAt:        now,
		IdleExpiresAt:     idleExp,
		AbsoluteExpiresAt: absExp,
		SudoUntil:         sudoUntil,
	}
}

func (s *Session) Usable(now time.Time) error {
	if s.RevokedAt != nil {
		return ErrSessionRevoked
	}
	if !now.Before(s.IdleExpiresAt) || !now.Before(s.AbsoluteExpiresAt) {
		return ErrSessionExpired
	}
	return nil
}

func (s *Session) ShouldTouch(now time.Time, interval time.Duration) bool {
	if interval <= 0 {
		return true
	}
	return now.Sub(s.LastSeenAt) >= interval
}

func (s *Session) Touch(now time.Time, idleTTL time.Duration) {
	s.LastSeenAt = now
	idleExp := now.Add(idleTTL)
	if idleExp.After(s.AbsoluteExpiresAt) {
		idleExp = s.AbsoluteExpiresAt
	}
	s.IdleExpiresAt = idleExp
}

func (s *Session) Revoke(now time.Time, reason string) {
	s.RevokedAt = &now
	s.RevokedReason = reason
}

func (s *Session) SudoTime() time.Time {
	if s.SudoUntil == nil {
		return time.Time{}
	}
	return *s.SudoUntil
}
