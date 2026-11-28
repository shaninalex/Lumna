package domain

import "gitlab.com/shaninalex/lumna/app/core/errs"

var (
	ErrScopeNotFound      = errs.Define(errs.KindNotFound, "TRACKER_SCOPE_NOT_FOUND", "scope not found")
	ErrStageNotFound      = errs.Define(errs.KindNotFound, "TRACKER_STAGE_NOT_FOUND", "stage not found")
	ErrWorkItemNotFound   = errs.Define(errs.KindNotFound, "TRACKER_WORK_ITEM_NOT_FOUND", "work item not found")
	ErrAssignmentNotFound = errs.Define(errs.KindNotFound, "TRACKER_ASSIGNMENT_NOT_FOUND", "work item assignment not found")
	ErrStageScopeMismatch = errs.Define(errs.KindValidation, "TRACKER_STAGE_SCOPE_MISMATCH", "stage does not belong to this scope")
)
