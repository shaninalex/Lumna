package middleware

import (
	"context"
	"fmt"

	"gitlab.com/shaninalex/lumna/app/core/bus"
)

// ErrorContext prefixes every error a handler returns with the message type,
// so a log line says which command or query failed:
//
//	tracker.WorkItemMove: save work item: database is locked
//
// It only adds context. The error stays the same for errors.Is/As and for
// what the user sees, and logging is left to the adapter that ends the
// request: the bus passes errors on, it doesn't handle them.
func ErrorContext() bus.Middleware {
	return func(next bus.Invoke) bus.Invoke {
		return func(ctx context.Context, msg any) (any, error) {
			res, err := next(ctx, msg)
			if err != nil {
				return res, fmt.Errorf("%T: %w", msg, err)
			}
			return res, nil
		}
	}
}
