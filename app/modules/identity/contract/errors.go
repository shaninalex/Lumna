package contract

import "gitlab.com/shaninalex/lumna/app/core/errs"

// ErrInvalidCredentials is the one error for every failed credentials check
var ErrInvalidCredentials = errs.Define(errs.KindUnauthenticated, "INVALID_CREDENTIALS", "invalid credentials")
