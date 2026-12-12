package domain

import (
	"unicode/utf8"

	"gitlab.com/shaninalex/lumna/app/core/secure"
)

const (
	MinPasswordLength = 8
	MaxPasswordLength = 128
)

// ValidatePassword enforces NIST SP 800-63B length-based password rules.
func ValidatePassword(pwd secure.Secret) error {
	plain := pwd.Reveal()
	if utf8.RuneCountInString(plain) < MinPasswordLength {
		return ErrPasswordTooShort
	}
	if len(plain) > MaxPasswordLength {
		return ErrPasswordTooLong
	}
	return nil
}
