package domain

import "time"

type Member struct {
	ID         int
	IdentityID int
	Email      string
	FullName   string
	Image      string
	Role       string
	DateJoined time.Time
}
