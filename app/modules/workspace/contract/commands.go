package contract

import (
	"context"

	"gitlab.com/shaninalex/lumna/app/core"
	"gitlab.com/shaninalex/lumna/app/core/bus"
)

type CreateProject struct {
	bus.Returns[ProjectView]
	Title       string
	WorkspaceId int
	OwnerId     int
}

func (CreateProject) Permission() (action string, scope int) { return "", 0 }

func ExecCreateProject(ctx context.Context, a *core.App, cmd CreateProject) (ProjectView, error) {
	return bus.Execute(ctx, a.Commands, cmd)
}

// CreateWorkspace — Creates workspace
type CreateWorkspace struct {
	bus.Returns[WorkspaceView]
	Title      string
	OwnerEmail string
	Active     bool
}

func (CreateWorkspace) Permission() (action string, scope int) { return "", 0 }

func ExecCreateWorkspace(ctx context.Context, a *core.App, c CreateWorkspace) (WorkspaceView, error) {
	return bus.Execute(ctx, a.Commands, c)
}

type AddIdentityToWorkspace struct {
	bus.Returns[bool]
	IdentityId  int
	WorkspaceId int
	Role        string
}

func (AddIdentityToWorkspace) Permission() (action string, scope int) { return "", 0 }

func ExecAddIdentityToWorkspace(ctx context.Context, a *core.App, cmd AddIdentityToWorkspace) (bool, error) {
	return bus.Execute(ctx, a.Commands, cmd)
}

type CreateInvitation struct {
	bus.Returns[InvitationView]
	Invitation InvitationView
}

func (CreateInvitation) Permission() (action string, scope int) { return "admin", 0 }

func ExecCreateInvitation(ctx context.Context, a *core.App, cmd CreateInvitation) (InvitationView, error) {
	return bus.Execute(ctx, a.Commands, cmd)
}

type DeleteInvitation struct {
	bus.Returns[bool]
	InvitationId int
}

func (DeleteInvitation) Permission() (action string, scope int) { return "", 0 }

func ExecDeleteInvitation(ctx context.Context, a *core.App, cmd DeleteInvitation) (bool, error) {
	return bus.Execute(ctx, a.Commands, cmd)
}

type RevokeInvitation struct {
	bus.Returns[InvitationView]
	InvitationId int
}

func (RevokeInvitation) Permission() (action string, scope int) { return "", 0 }

func ExecRevokeInvitation(ctx context.Context, a *core.App, cmd RevokeInvitation) (InvitationView, error) {
	return bus.Execute(ctx, a.Commands, cmd)
}

type AcceptInvitation struct {
	bus.Returns[InvitationView]
	InvitationId int
	IdentityId   int
}

func (AcceptInvitation) Permission() (action string, scope int) { return "", 0 }

func ExecAcceptInvitation(ctx context.Context, a *core.App, cmd AcceptInvitation) (InvitationView, error) {
	return bus.Execute(ctx, a.Commands, cmd)
}

type RemoveWorkspace struct {
	bus.Returns[bool]
	WorkspaceID int
	AdminID     int
}

func (RemoveWorkspace) Permission() (action string, scope int) { return "", 0 }

func ExecRemoveWorkspace(ctx context.Context, a *core.App, cmd RemoveWorkspace) (bool, error) {
	return bus.Execute(ctx, a.Commands, cmd)
}

type RemoveMember struct {
	bus.Returns[bool]
	MemberID    int
	WorkspaceID int
}

func (RemoveMember) Permission() (action string, scope int) { return "", 0 }

func ExecRemoveMember(ctx context.Context, a *core.App, cmd RemoveMember) (bool, error) {
	return bus.Execute(ctx, a.Commands, cmd)
}

type UpdateProject struct {
	bus.Returns[ProjectView]
	ProjectID int
	Title     string
}

func (UpdateProject) Permission() (action string, scope int) { return "", 0 }

func ExecUpdateProject(ctx context.Context, a *core.App, cmd UpdateProject) (ProjectView, error) {
	return bus.Execute(ctx, a.Commands, cmd)
}

type RemoveProject struct {
	bus.Returns[bool]
	ProjectID int
}

func (RemoveProject) Permission() (action string, scope int) { return "", 0 }

func ExecRemoveProject(ctx context.Context, a *core.App, cmd RemoveProject) (bool, error) {
	return bus.Execute(ctx, a.Commands, cmd)
}
