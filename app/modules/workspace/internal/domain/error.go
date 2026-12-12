package domain

import "gitlab.com/shaninalex/lumna/app/core/errs"

var (
	ErrWorkspaceNotFound             = errs.Define(errs.KindNotFound, "WORKSPACE_NOT_FOUND", "workspace not found")
	InvitationAlreadyExistsError     = errs.Define(errs.KindConflict, "INVITATION_EXISTS", "user already invited in this workspace")
	InvitationAlreadyAcceptedError   = errs.Define(errs.KindConflict, "INVITATION_ACCEPTED", "user already accepted in this workspace")
	InvitationAlreadyRevokedError    = errs.Define(errs.KindConflict, "INVITATION_REVOKED", "invitation was revoked for this user")
	InvitationNotFoundError          = errs.Define(errs.KindNotFound, "INVITATION_NOT_FOUND", "invitation not found")
	InvitationExpiredOrAcceptedError = errs.Define(errs.KindConflict, "INVITATION_INVALID", "invitation is expired or no longer valid")
	ErrUnknownRole                   = errs.Define(errs.KindValidation, "ROLE_UNKNOWN", "unknown workspace role")
	ErrMemberNotFound                = errs.Define(errs.KindNotFound, "MEMBER_NOT_FOUND", "member not found")
	ErrProjectNotFound               = errs.Define(errs.KindNotFound, "PROJECT_NOT_FOUND", "project not found")
	ErrEmptyProjectTitle             = errs.Define(errs.KindValidation, "PROJECT_TITLE_EMPTY", "project title must not be empty")
)
