package contract

import (
	"context"

	"gitlab.com/shaninalex/lumna/app/core"
	"gitlab.com/shaninalex/lumna/app/core/bus"
)

type WorkspaceList struct {
	bus.Returns[[]WorkspaceView]
}

func (WorkspaceList) Permission() (action string, scope int) { return "", 0 }

func AskWorkspaceList(ctx context.Context, a *core.App, q WorkspaceList) ([]WorkspaceView, error) {
	return bus.Ask(ctx, a.Queries, q)
}

type ProjectList struct {
	bus.Returns[[]ProjectView]
	WorkspaceId int
}

func (ProjectList) Permission() (action string, scope int) { return "", 0 }

func AskProjectList(ctx context.Context, a *core.App, q ProjectList) ([]ProjectView, error) {
	return bus.Ask(ctx, a.Queries, q)
}

type MembersList struct {
	bus.Returns[[]MemberView]
	WorkspaceId int
}

func (MembersList) Permission() (action string, scope int) { return "", 0 }

func AskMembersList(ctx context.Context, a *core.App, q MembersList) ([]MemberView, error) {
	return bus.Ask(ctx, a.Queries, q)
}

type InvitationList struct {
	bus.Returns[[]InvitationView]
	WorkspaceId int
}

func (InvitationList) Permission() (action string, scope int) { return "", 0 }

func AskInvitationList(ctx context.Context, a *core.App, q InvitationList) ([]InvitationView, error) {
	return bus.Ask(ctx, a.Queries, q)
}

type InvitationValidate struct {
	bus.Returns[InvitationView]
	Hash string
}

func (InvitationValidate) Permission() (action string, scope int) { return "", 0 }

func AskInvitationValidate(ctx context.Context, a *core.App, q InvitationValidate) (InvitationView, error) {
	return bus.Ask(ctx, a.Queries, q)
}
