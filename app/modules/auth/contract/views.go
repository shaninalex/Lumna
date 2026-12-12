package contract

import "time"

type SessionView struct {
	SessionID         int
	IdentityID        int
	Token             string
	Duration          time.Duration
	IdleExpiresAt     time.Time
	AbsoluteExpiresAt time.Time
	SudoUntil         *time.Time
}

type InvitationSessionView struct {
	Email    string
	Role     string
	Token    string
	Duration time.Duration
}

type LogoutView struct {
	Revoked bool
}

type SessionItemView struct {
	ID                int
	IP                string
	UserAgent         string
	CreatedAt         time.Time
	LastSeenAt        time.Time
	IdleExpiresAt     time.Time
	AbsoluteExpiresAt time.Time
	RevokedAt         *time.Time
	IsCurrent         bool
}
