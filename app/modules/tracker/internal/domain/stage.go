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

	// Position - within the workflow. Using float64 solves the issue of mass updates.
	Position float64

	// Work In Progress limit
	WIPLimit int

	WorkItems []WorkItem

	CreatedAt time.Time
	UpdatedAt time.Time
}

func (s *Stage) UpdatePosition(position float64, timestamp time.Time) {
	s.Position = position
	s.UpdatedAt = timestamp
}
