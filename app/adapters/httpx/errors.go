package httpx

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	validation "github.com/go-ozzo/ozzo-validation"
	"gitlab.com/shaninalex/lumna/app/core/errs"
)

var (
	ErrValidation           = errs.Define(errs.KindValidation, "VALIDATION_ERROR", "invalid request")
	ErrUnsupportedMediaType = errs.Define(errs.KindUnsupported, "UNSUPPORTED_MEDIA_TYPE", "Content-Type must be application/json")
	ErrAuthRequired         = errs.Define(errs.KindUnauthenticated, "AUTH_REQUIRED", "authentication required")
	ErrCrossOrigin          = errs.Define(errs.KindForbidden, "CROSS_ORIGIN_REJECTED", "cross-origin request rejected")
	ErrRateLimited          = errs.Define(errs.KindRateLimited, "RATE_LIMITED", "too many requests")
)

var httpStatus = map[errs.Kind]int{
	errs.KindInternal:        http.StatusInternalServerError,
	errs.KindValidation:      http.StatusBadRequest,
	errs.KindNotFound:        http.StatusNotFound,
	errs.KindConflict:        http.StatusConflict,
	errs.KindForbidden:       http.StatusForbidden,
	errs.KindUnauthenticated: http.StatusUnauthorized,
	errs.KindRateLimited:     http.StatusTooManyRequests,
	errs.KindUnsupported:     http.StatusUnsupportedMediaType,
}

func Fail(c *gin.Context, err error) {
	_ = c.Error(err)

	p := errs.PublicOf(err)
	status, ok := httpStatus[p.Kind]
	if !ok {
		status = http.StatusInternalServerError
	}

	ReturnJSON(c, status, nil, ApiError{
		Code:      p.Code,
		Message:   p.Message,
		Meta:      p.Details,
		RequestID: RequestIDOf(c),
	})
}

func Invalid(err error) error {
	if errs.CodeOf(err) != "" {
		return err // already classified, e.g. a Def returned by Verify
	}
	if fields := FieldsOf(err); fields != nil {
		return ErrValidation.Wrap(err).WithDetails(fields)
	}
	return ErrValidation.Wrap(err)
}

func FieldsOf(err error) errs.Fields {
	var verrs validation.Errors
	if !errors.As(err, &verrs) {
		return nil
	}
	fields := make(errs.Fields, len(verrs))
	for name, e := range verrs {
		fields[name] = e.Error()
	}
	return fields
}
