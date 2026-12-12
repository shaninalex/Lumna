package domain

import "gitlab.com/shaninalex/lumna/app/core/errs"

var (
	ErrScopeNotFound            = errs.Define(errs.KindNotFound, "SCOPE_NOT_FOUND", "scope not found")
	ErrStageNotFound            = errs.Define(errs.KindNotFound, "STAGE_NOT_FOUND", "stage not found")
	ErrWorkItemNotFound         = errs.Define(errs.KindNotFound, "WORK_ITEM_NOT_FOUND", "work item not found")
	ErrStageScopeMismatch       = errs.Define(errs.KindValidation, "STAGE_SCOPE_MISMATCH", "stage does not belong to this scope")
	ErrScopeProjectMismatch     = errs.Define(errs.KindValidation, "SCOPE_PROJECT_MISMATCH", "scope does not belong to this project")
	ErrItemScopeProjectMismatch = errs.Define(errs.KindValidation, "ITEM_SCOPE_MISMATCH", "scope does not belong to item's project")
	ErrScopeItemMismatch        = errs.Define(errs.KindValidation, "SCOPE_ITEM_MISMATCH", "item scope is not equal to provided scope")
	ErrInvalidStageCategory     = errs.Define(errs.KindValidation, "INVALID_STAGE_CATEGORY", "invalid stage category")
	ErrInvalidRank              = errs.Define(errs.KindValidation, "INVALID_RANK", "invalid rank value")
	ErrEmptyTitle               = errs.Define(errs.KindValidation, "WORK_ITEM_TITLE_EMPTY", "title must not be empty")
	ErrEmptyName                = errs.Define(errs.KindValidation, "TRACKER_NAME_EMPTY", "name must not be empty")
	ErrInvalidWIPLimit          = errs.Define(errs.KindValidation, "STAGE_WIP_LIMIT_INVALID", "wip limit must be non-negative")
)
