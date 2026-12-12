package contract

type StageCategory string

const (
	StageCategoryBacklog    StageCategory = "backlog"
	StageCategoryUnstarted  StageCategory = "unstarted"
	StageCategoryInProgress StageCategory = "in_progress"
	StageCategoryCompleted  StageCategory = "completed"
	StageCategoryCanceled   StageCategory = "canceled"
)

func (c StageCategory) IsValid() bool {
	switch c {
	case StageCategoryBacklog,
		StageCategoryUnstarted,
		StageCategoryInProgress,
		StageCategoryCompleted,
		StageCategoryCanceled:
		return true
	}
	return false
}
