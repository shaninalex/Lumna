package contract

import (
	"context"

	"gitlab.com/shaninalex/lumna/app/core"
	"gitlab.com/shaninalex/lumna/app/core/bus"
	"gitlab.com/shaninalex/lumna/app/core/secure"
)

type Register struct {
	Email    string
	Password secure.Secret
	FullName string
}

func (Register) Permission() (action string, scope int) { return "", 0 }
func (Register) NoTx()                                  {}

func ExecRegister(ctx context.Context, a *core.App, cmd Register) (ProfileView, error) {
	return bus.Execute[Register, ProfileView](ctx, a.Commands, cmd)
}

type PasswordChange struct {
	IdentityId      int
	CurrentPassword secure.Secret
	Password        secure.Secret
}

func (PasswordChange) Permission() (action string, scope int) { return "", 0 }
func (PasswordChange) NoTx()                                  {}

func ExecPasswordChange(ctx context.Context, a *core.App, cmd PasswordChange) (bool, error) {
	return bus.Execute[PasswordChange, bool](ctx, a.Commands, cmd)
}

type AccountChange struct {
	IdentityID int
	Email      string
	FullName   string
}

func (AccountChange) Permission() (action string, scope int) { return "", 0 }

func ExecAccountChange(ctx context.Context, a *core.App, cmd AccountChange) (ProfileView, error) {
	return bus.Execute[AccountChange, ProfileView](ctx, a.Commands, cmd)
}

type AccountDelete struct {
	IdentityID      int
	CurrentPassword secure.Secret
}

func (AccountDelete) Permission() (action string, scope int) { return "", 0 }
func (AccountDelete) NoTx()                                  {}

func ExecAccountDelete(ctx context.Context, a *core.App, cmd AccountDelete) (bool, error) {
	return bus.Execute[AccountDelete, bool](ctx, a.Commands, cmd)
}
