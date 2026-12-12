package domain

import "gitlab.com/shaninalex/lumna/app/core/errs"

var (
	ErrScopeNotFound            = errs.Define(errs.KindNotFound, "SCOPE_NOT_FOUND", "scope not found")
	ErrStageNotFound            = errs.Define(errs.KindNotFound, "STAGE_NOT_FOUND", "stage not found")
	ErrWorkItemNotFound         = errs.Define(errs.KindNotFound, "WORK_ITEM_NOT_FOUND", "work item not found")
	ErrAssignmentNotFound       = errs.Define(errs.KindNotFound, "ASSIGNMENT_NOT_FOUND", "work item assignment not found")
	ErrStageScopeMismatch       = errs.Define(errs.KindValidation, "STAGE_SCOPE_MISMATCH", "stage does not belong to this scope")
	ErrScopeProjectMismatch     = errs.Define(errs.KindValidation, "SCOPE_PROJECT_MISMATCH", "scope does not belong to this project")
	ErrItemScopeProjectMismatch = errs.Define(errs.KindValidation, "ITEM_SCOPE_MISMATCH", "scope does not belong to item's project")
	ErrScopeItemMismatch        = errs.Define(errs.KindValidation, "SCOPE_ITEM_MISMATCH", "item scope is not equal to provided scope")
	ErrInvalidStageCategory     = errs.Define(errs.KindValidation, "INVALID_STAGE_CATEGORY", "invalid stage category")
)
