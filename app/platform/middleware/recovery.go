package middleware

import (
	"context"
	"fmt"
	"log/slog"
	"runtime/debug"

	"gitlab.com/shaninalex/lumna/app/core/bus"
)

// Recovery converts panics from command or query handlers into returned errors
// and logs the stack trace, protecting HTTP, CLI, and background callers alike.
func Recovery(log *slog.Logger) bus.Middleware {
	return func(next bus.Invoke) bus.Invoke {
		return func(ctx context.Context, msg any) (res any, err error) {
			defer func() {
				if r := recover(); r != nil {
					if log != nil {
						log.ErrorContext(ctx, "bus handler panic",
							"message", fmt.Sprintf("%T", msg),
							"panic", r,
							"stack", string(debug.Stack()),
						)
					}
					if pe, ok := r.(error); ok {
						err = fmt.Errorf("panic: %w", pe)
					} else {
						err = fmt.Errorf("panic: %v", r)
					}
				}
			}()
			return next(ctx, msg)
		}
	}
}
