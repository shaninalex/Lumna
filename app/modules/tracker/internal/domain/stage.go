package domain

import (
	"strings"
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

func NewStage(
	scopeID int,
	name string,
	description string,
	category contract.StageCategory,
	position string,
	wipLimit int,
	now time.Time,
) (Stage, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Stage{}, ErrEmptyName
	}
	if !category.IsValid() {
		return Stage{}, ErrInvalidStageCategory
	}
	if position == "" {
		position = DefaultRank
	} else if err := ValidateRank(position); err != nil {
		return Stage{}, err
	}
	if wipLimit < 0 {
		return Stage{}, ErrInvalidWIPLimit
	}

	return Stage{
		ScopeID:     scopeID,
		Name:        name,
		Description: description,
		Category:    category,
		Position:    position,
		WIPLimit:    wipLimit,
		CreatedAt:   now,
	}, nil
}

func (s *Stage) MoveInScope(scopeID int, position string, timestamp time.Time) error {
	if s.ScopeID != scopeID {
		return ErrStageScopeMismatch
	}
	return s.UpdatePosition(position, timestamp)
}

func (s *Stage) UpdatePosition(position string, timestamp time.Time) error {
	if err := ValidateRank(position); err != nil {
		return err
	}
	s.Position = position
	s.UpdatedAt = timestamp
	return nil
}
