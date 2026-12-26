package contract

import "time"

type Registered struct {
	IdentityID int       `json:"identity_id"`
	Email      string    `json:"email"`
	At         time.Time `json:"at"`
}

func (Registered) EventName() string { return "identity.registered" }

type PasswordChanged struct {
	IdentityID int       `json:"identity_id"`
	SessionID  int       `json:"session_id"`
	At         time.Time `json:"at"`
}

func (PasswordChanged) EventName() string { return "identity.password_changed" }

type IdentityDeactivated struct {
	IdentityID int       `json:"identity_id"`
	At         time.Time `json:"at"`
}

func (IdentityDeactivated) EventName() string { return "identity.deactivated" }

type IdentityDeleted struct {
	IdentityID int       `json:"identity_id"`
	At         time.Time `json:"at"`
}

func (IdentityDeleted) EventName() string { return "identity.deleted" }
