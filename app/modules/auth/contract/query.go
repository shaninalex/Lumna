package contract

import (
	"context"

	"gitlab.com/shaninalex/lumna/app/core"
	"gitlab.com/shaninalex/lumna/app/core/bus"
)

type SessionsList struct {
	bus.Returns[[]SessionItemView]
}

func (SessionsList) Permission() (action string, scope int) { return "", 0 }

func AskSessionsList(ctx context.Context, a *core.App, q SessionsList) ([]SessionItemView, error) {
	return bus.Ask(ctx, a.Queries, q)
}
