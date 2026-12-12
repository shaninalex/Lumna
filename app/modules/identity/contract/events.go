package contract

import "time"

type Registered struct {
	IdentityID int
	Email      string
	At         time.Time
}

func (Registered) EventName() string { return "identity.registered" }

type PasswordChanged struct {
	IdentityID int
	SessionID  int
	At         time.Time
}

func (PasswordChanged) EventName() string { return "identity.password_changed" }

type IdentityDeactivated struct {
	IdentityID int
	At         time.Time
}

func (IdentityDeactivated) EventName() string { return "identity.deactivated" }

type IdentityDeleted struct {
	IdentityID int
	At         time.Time
}

func (IdentityDeleted) EventName() string { return "identity.deleted" }
