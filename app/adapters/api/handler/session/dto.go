package session

import (
	"time"

	"gitlab.com/shaninalex/lumna/app/modules/auth/contract"
)

type sessionDTO struct {
	ID                int        `json:"id"`
	IP                string     `json:"ip"`
	UserAgent         string     `json:"user_agent"`
	CreatedAt         time.Time  `json:"created_at"`
	LastSeenAt        time.Time  `json:"last_seen_at"`
	IdleExpiresAt     time.Time  `json:"idle_expires_at"`
	AbsoluteExpiresAt time.Time  `json:"absolute_expires_at"`
	RevokedAt         *time.Time `json:"revoked_at,omitempty"`
	IsCurrent         bool       `json:"is_current"`
}

func toSessionDTO(s contract.SessionItemView) sessionDTO {
	return sessionDTO{
		ID:                s.ID,
		IP:                s.IP,
		UserAgent:         s.UserAgent,
		CreatedAt:         s.CreatedAt,
		LastSeenAt:        s.LastSeenAt,
		IdleExpiresAt:     s.IdleExpiresAt,
		AbsoluteExpiresAt: s.AbsoluteExpiresAt,
		RevokedAt:         s.RevokedAt,
		IsCurrent:         s.IsCurrent,
	}
}
