package domain

import (
	"time"

	"gitlab.com/shaninalex/lumna/app/modules/tracker/contract"
)

// Stage represents a specific step or phase in the work lifecycle within a Scope.
type Stage struct {
	ID          int
	ScopeID     int
	Name        string
	Description string
	Category    contract.StageCategory

	// Position orders stages within a scope using fractional-indexing keys.
	Position string

	// Work In Progress limit
	WIPLimit int

	CreatedAt time.Time
	UpdatedAt time.Time
}

func (s *Stage) UpdatePosition(position string, timestamp time.Time) error {
	if err := ValidateRank(position); err != nil {
		return err
	}
	s.Position = position
	s.UpdatedAt = timestamp
	return nil
}
