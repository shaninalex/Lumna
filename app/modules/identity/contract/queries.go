package contract

import (
	"context"

	"gitlab.com/shaninalex/lumna/app/core"
	"gitlab.com/shaninalex/lumna/app/core/bus"
)

type GetProfile struct {
	bus.Returns[ProfileView]
	IdentityID int
}

func (q GetProfile) Permission() (string, int) {
	return "identity.read", q.IdentityID
}

func AskGetProfile(ctx context.Context, a *core.App, q GetProfile) (ProfileView, error) {
	return bus.Ask(ctx, a.Queries, q)
}

type ListProfiles struct {
	bus.Returns[ListProfilesView]
	Limit  int
	Offset int
}

func (q ListProfiles) Permission() (string, int) {
	return "identity.read", 0
}

func AskListProfiles(ctx context.Context, a *core.App, q ListProfiles) (ListProfilesView, error) {
	return bus.Ask(ctx, a.Queries, q)
}

type GetProfileByEmail struct {
	bus.Returns[ProfileView]
	Email string
}

func (q GetProfileByEmail) Permission() (string, int) {
	return "", 0
}

func AskGetProfileByEmail(ctx context.Context, a *core.App, q GetProfileByEmail) (ProfileView, error) {
	return bus.Ask(ctx, a.Queries, q)
}
