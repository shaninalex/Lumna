package domain

import "time"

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
