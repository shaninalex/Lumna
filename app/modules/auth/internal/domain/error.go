package domain

import "gitlab.com/shaninalex/lumna/app/core/errs"

var (
	ErrSessionInvalid     = errs.Define(errs.KindUnauthenticated, "SESSION_INVALID", "session is missing or invalid")
	ErrSessionExpired     = errs.Define(errs.KindUnauthenticated, "SESSION_EXPIRED", "session has expired")
	ErrSessionRevoked     = errs.Define(errs.KindUnauthenticated, "SESSION_REVOKED", "session has been revoked")
	ErrSessionNotFound    = errs.Define(errs.KindNotFound, "SESSION_NOT_FOUND", "session not found")
	ErrSessionNotOwned    = errs.Define(errs.KindNotFound, "SESSION_NOT_OWNED", "session does not belong to actor")
	ErrBadInvitationToken = errs.Define(errs.KindUnauthenticated, "INVITATION_TOKEN_INVALID", "invitation token is missing or invalid")
)
