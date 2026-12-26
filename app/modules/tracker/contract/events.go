package contract

import journal "gitlab.com/shaninalex/lumna/app/modules/journal/contract"

const entityWorkItem = "work_item"
const entityStage = "stage"

var (
	_ journal.Recordable = WorkItemCreated{}
	_ journal.Recordable = WorkItemChanged{}
	_ journal.Recordable = WorkItemStageChanged{}
	_ journal.Recordable = WorkItemAssigned{}
	_ journal.Recordable = WorkItemUnassigned{}
	_ journal.Recordable = WorkItemMoved{}
	_ journal.Recordable = WorkItemDeleted{}
	_ journal.Recordable = StageMoved{}
)

type WorkItemChanged struct {
	WorkItemId int `json:"work_item_id"`
	ActorId    int `json:"actor_id"`
}

func (e WorkItemChanged) EventName() string             { return "work_item/changed" }
func (e WorkItemChanged) JournalSubject() (string, int) { return entityWorkItem, e.WorkItemId }
func (e WorkItemChanged) JournalActor() int             { return e.ActorId }

type WorkItemStageChanged struct {
	WorkItemId int `json:"work_item_id"`
	StageId    int `json:"stage_id"`
	ActorId    int `json:"actor_id"`
	// AssigneeIds are the work item's assignees at the moment of the change.
	AssigneeIds []int `json:"assignee_ids"`
}

func (e WorkItemStageChanged) EventName() string             { return "work_item/stage_changed" }
func (e WorkItemStageChanged) JournalSubject() (string, int) { return entityWorkItem, e.WorkItemId }
func (e WorkItemStageChanged) JournalActor() int             { return e.ActorId }

type WorkItemAssigned struct {
	WorkItemId int `json:"work_item_id"`
	AssigneeId int `json:"assignee_id"`
	ActorId    int `json:"actor_id"`
}

func (e WorkItemAssigned) EventName() string             { return "work_item/assigned" }
func (e WorkItemAssigned) JournalSubject() (string, int) { return entityWorkItem, e.WorkItemId }
func (e WorkItemAssigned) JournalActor() int             { return e.ActorId }

type WorkItemUnassigned struct {
	WorkItemId int `json:"work_item_id"`
	AssigneeId int `json:"assignee_id"`
	ActorId    int `json:"actor_id"`
}

func (e WorkItemUnassigned) EventName() string             { return "work_item/unassigned" }
func (e WorkItemUnassigned) JournalSubject() (string, int) { return entityWorkItem, e.WorkItemId }
func (e WorkItemUnassigned) JournalActor() int             { return e.ActorId }

type WorkItemDeleted struct {
	WorkItemId int `json:"work_item_id"`
	ActorId    int `json:"actor_id"`
}

func (e WorkItemDeleted) EventName() string             { return "work_item/deleted" }
func (e WorkItemDeleted) JournalSubject() (string, int) { return entityWorkItem, e.WorkItemId }
func (e WorkItemDeleted) JournalActor() int             { return e.ActorId }

type WorkItemCreated struct {
	WorkItemId int `json:"work_item_id"`
	ActorId    int `json:"actor_id"`
}

func (e WorkItemCreated) EventName() string             { return "work_item/created" }
func (e WorkItemCreated) JournalSubject() (string, int) { return entityWorkItem, e.WorkItemId }
func (e WorkItemCreated) JournalActor() int             { return e.ActorId }

type WorkItemMoved struct {
	WorkItemId int   `json:"work_item_id"`
	Assignees  []int `json:"assignees"`
	ActorId    int   `json:"actor_id"`
}

func (e WorkItemMoved) EventName() string             { return "work_item/moved" }
func (e WorkItemMoved) JournalSubject() (string, int) { return entityWorkItem, e.WorkItemId }
func (e WorkItemMoved) JournalActor() int             { return e.ActorId }

type StageMoved struct {
	StageID int `json:"stage_id"`
	ActorID int `json:"actor_id"`
}

func (e StageMoved) EventName() string             { return "stage/moved" }
func (e StageMoved) JournalSubject() (string, int) { return entityStage, e.StageID }
func (e StageMoved) JournalActor() int             { return e.ActorID }
