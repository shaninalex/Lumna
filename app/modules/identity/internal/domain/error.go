package domain

import "gitlab.com/shaninalex/lumna/app/core/errs"

var (
	ErrInvalidEmail   = errs.Define(errs.KindValidation, "IDENTITY_INVALID_EMAIL", "invalid email")
	ErrEmailTaken     = errs.Define(errs.KindConflict, "IDENTITY_EMAIL_TAKEN", "email already registered")
	ErrNotFound       = errs.Define(errs.KindNotFound, "IDENTITY_NOT_FOUND", "identity not found")
	ErrNotActive      = errs.Define(errs.KindUnauthenticated, "IDENTITY_NOT_ACTIVE", "account is not active")
	ErrBadCredentials = errs.Define(errs.KindUnauthenticated, "IDENTITY_BAD_CREDENTIALS", "invalid credentials")
	ErrEmptyName      = errs.Define(errs.KindValidation, "IDENTITY_EMPTY_NAME", "empty name")
)
