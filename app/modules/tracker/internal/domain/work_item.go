package domain

import (
	"strings"
	"time"
)

type WorkItemType string

const (
	WorkItemTypeEpic    = "epic"
	WorkItemTypeStory   = "story"
	WorkItemTypeTask    = "task"
	WorkItemTypeBug     = "bug"
	WorkItemTypeSubtask = "subtask"
)

func WorkItemTypeFromString(s string) WorkItemType {
	switch WorkItemType(s) {
	case WorkItemTypeEpic,
		WorkItemTypeStory,
		WorkItemTypeTask,
		WorkItemTypeBug,
		WorkItemTypeSubtask:
		return WorkItemType(s)
	default:
		return WorkItemTypeTask
	}
}

type Priority string

const (
	PriorityHigh    Priority = "high"
	PriorityWarning Priority = "warning"
	PriorityNormal  Priority = "normal"
)

type EstimateType string

const (
	EstimateTypeStoryPoints EstimateType = "story_points" // Scrum points (1, 2, 3, 5, 8...)
	EstimateTypeMinutes     EstimateType = "minutes"      // time in minutes
	EstimateTypeTShirt      EstimateType = "t_shirt"      // XS, S, M, L, XL
)

type Estimate struct {
	Value int          `json:"value"`
	Type  EstimateType `json:"type"`
}

// WorkItem - is the core entity. Main idea is instead of defining every entity type as a separate table or domain type,
// define single polymorphic type for all of them. This is how Linear, Gitlab Work Items and others do.
type WorkItem struct {
	ID        int
	ProjectID int
	Type      WorkItemType

	ParentID    int
	Title       string
	Description string

	// Work context and execution stage:
	ScopeID int
	StageID int

	// Rank orders work items within a stage using fractional-indexing keys.
	Rank string

	Priority    Priority
	AssigneeIDs []int
	SprintID    int
	Estimate    *Estimate

	DueTo     time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewWorkItem(
	projectID int,
	scope Scope,
	stage Stage,
	title string,
	description string,
	rank string,
	dueTo time.Time,
	now time.Time,
) (WorkItem, error) {
	if scope.ProjectID != projectID {
		return WorkItem{}, ErrScopeProjectMismatch
	}
	if stage.ScopeID != scope.ID {
		return WorkItem{}, ErrStageScopeMismatch
	}
	title = strings.TrimSpace(title)
	if title == "" {
		return WorkItem{}, ErrEmptyTitle
	}
	if rank == "" {
		rank = DefaultRank
	} else if err := ValidateRank(rank); err != nil {
		return WorkItem{}, err
	}

	return WorkItem{
		ProjectID:   projectID,
		Type:        WorkItemTypeTask,
		Title:       title,
		Description: description,
		ScopeID:     scope.ID,
		StageID:     stage.ID,
		Rank:        rank,
		DueTo:       dueTo,
		CreatedAt:   now,
	}, nil
}

func (w *WorkItem) UpdateContent(title, description string, now time.Time) error {
	title = strings.TrimSpace(title)
	if title == "" {
		return ErrEmptyTitle
	}
	w.Title = title
	w.Description = description
	w.UpdatedAt = now
	return nil
}

func (w *WorkItem) MoveInScope(scope Scope, rank string, now time.Time) error {
	if w.ScopeID != scope.ID {
		return ErrScopeItemMismatch
	}
	return w.ChangeRank(rank, now)
}

func (w *WorkItem) TransferTo(scope Scope, stage Stage, rank string, now time.Time) error {
	if stage.ScopeID != scope.ID {
		return ErrStageScopeMismatch
	}
	if scope.ProjectID != w.ProjectID {
		return ErrItemScopeProjectMismatch
	}
	return w.ChangeStage(scope.ID, stage.ID, rank, now)
}

func (w *WorkItem) ChangeRank(rank string, t time.Time) error {
	if err := ValidateRank(rank); err != nil {
		return err
	}
	w.Rank = rank
	w.UpdatedAt = t
	return nil
}

func (w *WorkItem) ChangeStage(scopeId, stageId int, rank string, t time.Time) error {
	if err := ValidateRank(rank); err != nil {
		return err
	}
	w.ScopeID = scopeId
	w.StageID = stageId
	w.Rank = rank
	w.UpdatedAt = t
	return nil
}
