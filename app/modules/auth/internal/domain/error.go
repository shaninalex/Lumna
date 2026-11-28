package domain

import "gitlab.com/shaninalex/lumna/app/core/errs"

var (
	ErrBadCredentials      = errs.Define(errs.KindUnauthenticated, "AUTH_BAD_CREDENTIALS", "invalid credentials")
	ErrTokenUnknown        = errs.Define(errs.KindUnauthenticated, "AUTH_TOKEN_UNKNOWN", "refresh token is not recognized")
	ErrTokenExpired        = errs.Define(errs.KindUnauthenticated, "AUTH_TOKEN_EXPIRED", "refresh token has expired")
	ErrTokenRevoked        = errs.Define(errs.KindUnauthenticated, "AUTH_TOKEN_REVOKED", "refresh token has been revoked")
	ErrEmptyToken          = errs.Define(errs.KindValidation, "AUTH_TOKEN_EMPTY", "refresh token is empty")
	ErrBadAccessToken      = errs.Define(errs.KindUnauthenticated, "AUTH_ACCESS_TOKEN_INVALID", "access token is missing or invalid")
	ErrAccessClaimsInvalid = errs.Define(errs.KindValidation, "AUTH_ACCESS_CLAIMS_INVALID", "invalid access claims")
	ErrTokenNotBelongs     = errs.Define(errs.KindNotFound, "AUTH_TOKEN_NOT_BELONGS", "token not belongs to given actor")
	ErrNotFound            = errs.Define(errs.KindNotFound, "AUTH_NOT_FOUND", "not found")
)
