package auth

import (
	validation "github.com/go-ozzo/ozzo-validation"
	"github.com/go-ozzo/ozzo-validation/is"
	"gitlab.com/shaninalex/lumna/app/adapters/httpx"
	"gitlab.com/shaninalex/lumna/app/core/errs"
)

var ErrLoginInvalid = errs.Define(errs.KindUnauthenticated, "LOGIN_INVALID", "invalid credentials")

type passwordLoginDTO struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (a passwordLoginDTO) Verify() error {
	err := validation.ValidateStruct(&a,
		validation.Field(&a.Email, validation.Required, is.Email),
		validation.Field(&a.Password, validation.Required),
	)
	if err != nil {
		return ErrLoginInvalid.Wrap(err).WithDetails(httpx.FieldsOf(err))
	}

	return nil
}
