package user

import (
	validation "github.com/go-ozzo/ozzo-validation"
	"github.com/go-ozzo/ozzo-validation/is"
)

type profileDTO struct {
	ID       int    `json:"id"`
	Email    string `json:"email"`
	FullName string `json:"full_name"`
	Active   bool   `json:"active"`
}

type changePasswordDTO struct {
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
	PasswordConfirm string `json:"password_confirm"`
}

func (s changePasswordDTO) Verify() error {
	if s.Password != s.PasswordConfirm {
		return ErrPasswordsDoesNotMatch
	}
	return nil
}

type deleteAccountDTO struct {
	CurrentPassword string `json:"current_password"`
}

func (deleteAccountDTO) Verify() error { return nil }

type accountChangeDTO struct {
	Email    string `json:"email"`
	FullName string `json:"full_name"`
}

func (s accountChangeDTO) Verify() error {
	return validation.ValidateStruct(&s,
		validation.Field(&s.Email, validation.Required, is.Email),
	)
}
