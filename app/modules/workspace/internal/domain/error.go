package domain

import "gitlab.com/shaninalex/lumna/app/core/errs"

var (
	ErrWorkspaceNotFound             = errs.Define(errs.KindNotFound, "WORKSPACE_NOT_FOUND", "workspace not found")
	InvitationAlreadyExistsError     = errs.Define(errs.KindConflict, "WORKSPACE_INVITATION_EXISTS", "user already invited in this workspace")
	InvitationAlreadyAcceptedError   = errs.Define(errs.KindConflict, "WORKSPACE_INVITATION_ACCEPTED", "user already accepted in this workspace")
	InvitationAlreadyRevokedError    = errs.Define(errs.KindConflict, "WORKSPACE_INVITATION_REVOKED", "invitation was revoked for this user")
	InvitationNotFoundError          = errs.Define(errs.KindNotFound, "WORKSPACE_INVITATION_NOT_FOUND", "invitation not found")
	InvitationExpiredOrAcceptedError = errs.Define(errs.KindConflict, "WORKSPACE_INVITATION_EXPIRED", "invitation expired or already accepted")
	ErrUnknownRole                   = errs.Define(errs.KindValidation, "WORKSPACE_UNKNOWN_ROLE", "unknown workspace role")
	ErrMemberNotFound                = errs.Define(errs.KindNotFound, "WORKSPACE_MEMBER_NOT_FOUND", "member not found")
	ErrProjectNotFound               = errs.Define(errs.KindNotFound, "WORKSPACE_PROJECT_NOT_FOUND", "project not found")
)
