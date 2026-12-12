package httpx

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"gitlab.com/shaninalex/lumna/app/core/errs"
)

type Validatable interface {
	Verify() error
}

// BindPayload decodes a JSON body into payload and verifies it.
func BindPayload[T Validatable](c *gin.Context, payload T) (T, error) {
	var zero T
	if c.ContentType() != "application/json" {
		return zero, ErrUnsupportedMediaType
	}
	if err := c.ShouldBindJSON(&payload); err != nil {
		return zero, Invalid(err)
	}
	if err := payload.Verify(); err != nil {
		return zero, Invalid(err)
	}

	return payload, nil
}

// GetParamInt reads an integer path parameter.
func GetParamInt(c *gin.Context, name string) (int, error) {
	return parseInt(name, c.Param(name))
}

// GetQueryInt reads an integer query parameter.
func GetQueryInt(c *gin.Context, name string) (int, error) {
	return parseInt(name, c.Query(name))
}

// GetQueryIntOptional reads an optional integer query parameter, returning 0 when absent or empty.
func GetQueryIntOptional(c *gin.Context, name string) (int, error) {
	raw := c.Query(name)
	if raw == "" {
		return 0, nil
	}
	return parseInt(name, raw)
}

func parseInt(name, raw string) (int, error) {
	v, err := strconv.Atoi(raw)
	if err != nil {
		return 0, ErrValidation.Wrap(err).WithDetails(errs.Fields{name: "must be an integer"})
	}
	return v, nil
}
