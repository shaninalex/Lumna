package auth

import (
	validation "github.com/go-ozzo/ozzo-validation"
	"github.com/go-ozzo/ozzo-validation/is"
	"gitlab.com/shaninalex/lumna/app/adapters/httpx"
	identity "gitlab.com/shaninalex/lumna/app/modules/identity/contract"
)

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
		return identity.ErrInvalidCredentials.Wrap(err).WithDetails(httpx.FieldsOf(err))
	}
	return nil
}

type sudoDTO struct {
	Password string `json:"password"`
}

func (s sudoDTO) Verify() error {
	err := validation.ValidateStruct(&s,
		validation.Field(&s.Password, validation.Required),
	)
	if err != nil {
		return identity.ErrInvalidCredentials.Wrap(err).WithDetails(httpx.FieldsOf(err))
	}
	return nil
}
