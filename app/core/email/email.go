package email

import (
	"net/mail"
	"strings"

	"gitlab.com/shaninalex/lumna/app/core/errs"
)

var (
	ErrEmailParse = errs.Define(errs.KindValidation, "EMAIL_PARSE", "email format is invalid")
)

type Email string

func (s Email) String() string { return string(s) }

func New(v string) (Email, error) {
	_, err := mail.ParseAddress(v)
	if err != nil {
		return "", ErrEmailParse.Wrap(err)
	}

	v = strings.TrimSpace(v)
	v = strings.ToLower(v)

	return Email(v), nil
}
