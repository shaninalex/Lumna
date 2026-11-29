package domain

import "gitlab.com/shaninalex/lumna/app/core/errs"

var (
	ErrInvalidEmail = errs.Define(errs.KindValidation, "EMAIL_INVALID", "invalid email")
	ErrEmailTaken   = errs.Define(errs.KindConflict, "EMAIL_TAKEN", "email already registered")
	ErrNotFound     = errs.Define(errs.KindNotFound, "USER_NOT_FOUND", "user not found")
	ErrNotActive    = errs.Define(errs.KindUnauthenticated, "ACCOUNT_NOT_ACTIVE", "account is not active")
	ErrEmptyName    = errs.Define(errs.KindValidation, "NAME_EMPTY", "empty name")
)
