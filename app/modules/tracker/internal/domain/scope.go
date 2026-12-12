package domain

import (
	"strings"
	"time"
)

// Scope is a working context or space, groups together related stages and tasks.
type Scope struct {
	ID          int
	ProjectID   int
	Name        string
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func NewScope(projectID int, name, description string, now time.Time) (Scope, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Scope{}, ErrEmptyName
	}
	return Scope{
		ProjectID:   projectID,
		Name:        name,
		Description: description,
		CreatedAt:   now,
	}, nil
}
