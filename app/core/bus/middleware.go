package bus

import "context"

type Invoke func(ctx context.Context, msg any) (any, error)

type Middleware func(next Invoke) Invoke

// NoTx is implemented by commands that manage their own transaction boundaries
// (for example, to avoid holding a database transaction open during slow
// password hashing or verification).
type NoTx interface {
	NoTx()
}
