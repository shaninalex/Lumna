package domain

import (
	"strings"
	"time"

	"gitlab.com/shaninalex/lumna/app/core/email"
)

type Identity struct {
	ID       int
	Email    string
	FullName string
	Active   bool
	Created  time.Time
	Updated  time.Time
}

type Hasher interface {
	Hash(plain string) (string, error)
	Verify(hash, plain string) error
}

// NewIdentity - makes new identity
func NewIdentity(email, fullName string, now time.Time) Identity {
	return Identity{
		Email:    email,
		FullName: fullName,
		Active:   true,
		Created:  now,
	}
}

func (i *Identity) UpdateProfile(rawEmail, fullName string, now time.Time) error {
	addr, err := email.New(rawEmail)
	if err != nil {
		return ErrInvalidEmail.Wrap(err)
	}
	fullName = strings.TrimSpace(fullName)
	if fullName == "" {
		return ErrEmptyName
	}
	i.Email = addr.String()
	i.FullName = fullName
	i.Updated = now
	return nil
}
