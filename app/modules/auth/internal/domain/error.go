package domain

import "gitlab.com/shaninalex/lumna/app/core/errs"

var (
	ErrTokenUnknown        = errs.Define(errs.KindUnauthenticated, "REFRESH_TOKEN_UNKNOWN", "refresh token is not recognized")
	ErrTokenExpired        = errs.Define(errs.KindUnauthenticated, "REFRESH_TOKEN_EXPIRED", "refresh token has expired")
	ErrTokenRevoked        = errs.Define(errs.KindUnauthenticated, "REFRESH_TOKEN_REVOKED", "refresh token has been revoked")
	ErrEmptyToken          = errs.Define(errs.KindValidation, "REFRESH_TOKEN_EMPTY", "refresh token is empty")
	ErrBadAccessToken      = errs.Define(errs.KindUnauthenticated, "ACCESS_TOKEN_INVALID", "access token is missing or invalid")
	ErrAccessClaimsInvalid = errs.Define(errs.KindValidation, "ACCESS_CLAIMS_INVALID", "invalid access claims")
	ErrTokenNotBelongs     = errs.Define(errs.KindNotFound, "REFRESH_TOKEN_NOT_OWNED", "token not belongs to given actor")
	ErrNotFound            = errs.Define(errs.KindNotFound, "REFRESH_TOKEN_NOT_FOUND", "refresh token not found")
)
