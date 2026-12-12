package contract

import "gitlab.com/shaninalex/lumna/app/core/errs"

var (
	ErrInvalidCredentials = errs.Define(errs.KindUnauthenticated, "INVALID_CREDENTIALS", "invalid credentials")
	ErrReauthRequired     = errs.Define(errs.KindForbidden, "REAUTH_REQUIRED", "re-authentication required")
)
