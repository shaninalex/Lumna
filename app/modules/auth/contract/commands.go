package contract

import (
	"context"

	"gitlab.com/shaninalex/lumna/app/core"
	"gitlab.com/shaninalex/lumna/app/core/bus"
	"gitlab.com/shaninalex/lumna/app/core/secure"
)

type EmailLogin struct {
	Email        string
	Password     secure.Secret
	IP           string
	UserAgent    string
	CurrentToken secure.Secret
}

func (EmailLogin) Permission() (action string, scope int) { return "", 0 }
func (EmailLogin) NoTx()                                  {}

func ExecEmailLogin(ctx context.Context, a *core.App, c EmailLogin) (SessionView, error) {
	return bus.Execute[EmailLogin, SessionView](ctx, a.Commands, c)
}

type Logout struct {
	SessionToken secure.Secret
}

func (Logout) Permission() (action string, scope int) { return "", 0 }

func ExecLogout(ctx context.Context, a *core.App, c Logout) (LogoutView, error) {
	return bus.Execute[Logout, LogoutView](ctx, a.Commands, c)
}

type RotateSession struct {
	IP          string
	UserAgent   string
	ElevateSudo bool
}

func (RotateSession) Permission() (action string, scope int) { return "", 0 }

func ExecRotateSession(ctx context.Context, a *core.App, c RotateSession) (SessionView, error) {
	return bus.Execute[RotateSession, SessionView](ctx, a.Commands, c)
}

type ElevateSession struct {
	Password  secure.Secret
	IP        string
	UserAgent string
}

func (ElevateSession) Permission() (action string, scope int) { return "", 0 }
func (ElevateSession) NoTx()                                  {}

func ExecElevateSession(ctx context.Context, a *core.App, c ElevateSession) (SessionView, error) {
	return bus.Execute[ElevateSession, SessionView](ctx, a.Commands, c)
}

type RevokeSession struct {
	SessionID int
}

func (RevokeSession) Permission() (action string, scope int) { return "", 0 }

func ExecRevokeSession(ctx context.Context, a *core.App, c RevokeSession) (SessionItemView, error) {
	return bus.Execute[RevokeSession, SessionItemView](ctx, a.Commands, c)
}

type RevokeOtherSessions struct{}

func (RevokeOtherSessions) Permission() (action string, scope int) { return "", 0 }

func ExecRevokeOtherSessions(ctx context.Context, a *core.App, c RevokeOtherSessions) (int, error) {
	return bus.Execute[RevokeOtherSessions, int](ctx, a.Commands, c)
}

type InvitationSession struct {
	Email        string
	Role         string
	InvitationID int
	WorkspaceId  int
}

func (InvitationSession) Permission() (action string, scope int) { return "", 0 }
func (InvitationSession) NoTx()                                  {}

func ExecInvitationSession(ctx context.Context, a *core.App, cmd InvitationSession) (InvitationSessionView, error) {
	return bus.Execute[InvitationSession, InvitationSessionView](ctx, a.Commands, cmd)
}
