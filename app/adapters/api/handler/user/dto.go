package user

import (
	"net/mail"

	"gitlab.com/shaninalex/lumna/app/adapters/httpx"
	"gitlab.com/shaninalex/lumna/app/core/errs"
)

type profileDTO struct {
	ID       int    `json:"id"`
	Email    string `json:"email"`
	FullName string `json:"full_name"`
	Active   bool   `json:"active"`
}

type changePasswordDTO struct {
	Password        string `json:"password"`
	PasswordConfirm string `json:"password_confirm"`
}

func (s changePasswordDTO) Verify() error {
	if s.Password != s.PasswordConfirm {
		return ErrPasswordsDoesNotMatch
	}

	return nil
}

type accountChangeDTO struct {
	Email    string `json:"email"`
	FullName string `json:"full_name"`
}

func (s accountChangeDTO) Verify() error {
	if _, err := mail.ParseAddress(s.Email); err != nil {
		return httpx.ErrValidation.Wrap(err).WithDetails(errs.Fields{"email": "must be a valid email address"})
	}

	return nil
}
