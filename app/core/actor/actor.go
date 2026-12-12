package actor

import (
	"context"
	"time"
)

type Actor struct {
	IdentityID  int
	SessionID   int
	WorkspaceID int
	SudoUntil   time.Time
	IsSystem    bool
}

func (a Actor) HasSudo(now time.Time) bool {
	return !a.SudoUntil.IsZero() && now.Before(a.SudoUntil)
}

func System() Actor { return Actor{IsSystem: true} }

type actorKey struct{}

func With(ctx context.Context, a Actor) context.Context {
	return context.WithValue(ctx, actorKey{}, a)
}

func From(ctx context.Context) (Actor, bool) {
	a, ok := ctx.Value(actorKey{}).(Actor)
	return a, ok
}
