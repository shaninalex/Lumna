package bus

import "context"

type QueryBus struct{ registry }

func NewQueryBus(mw ...Middleware) *QueryBus {
	return &QueryBus{newRegistry(mw)}
}

func RegisterQuery[Q Command[R], R any](b *QueryBus, h func(context.Context, Q) (R, error)) error {
	return register(&b.registry, h)
}

func Ask[R any](ctx context.Context, b *QueryBus, q Command[R]) (R, error) {
	return dispatch(ctx, &b.registry, q)
}
