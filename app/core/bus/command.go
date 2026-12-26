package bus

import "context"

type CommandBus struct{ registry }

func NewCommandBus(mw ...Middleware) *CommandBus {
	return &CommandBus{newRegistry(mw)}
}

func RegisterCommand[C Command[R], R any](
	b *CommandBus,
	h func(context.Context, C) (R, error),
) error {
	return register(&b.registry, h)
}

func Execute[R any](ctx context.Context, b *CommandBus, cmd Command[R]) (R, error) {
	return dispatch(ctx, &b.registry, cmd)
}

type Command[R any] interface {
	commandResult() R
}

type Returns[R any] struct{}

func (Returns[R]) commandResult() R {
	var zero R
	return zero
}
