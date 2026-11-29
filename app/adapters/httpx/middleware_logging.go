package httpx

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/gin-gonic/gin"
	"gitlab.com/shaninalex/lumna/app/core/errs"
)

const (
	headerRequestID = "X-Request-Id"
	keyRequestID    = "request_id"
)

func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		var b [8]byte
		_, _ = rand.Read(b[:])
		id := hex.EncodeToString(b[:])

		c.Set(keyRequestID, id)
		c.Header(headerRequestID, id)
		c.Next()
	}
}

func RequestIDOf(c *gin.Context) string {
	return c.GetString(keyRequestID)
}

func LoggingMiddleware(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next()

		status := c.Writer.Status()
		attrs := []any{
			slog.String("request_id", RequestIDOf(c)),
			slog.String("method", c.Request.Method),
			slog.String("path", c.Request.URL.RequestURI()),
			slog.Int("status", status),
			slog.Duration("latency", time.Since(start)),
			slog.String("ip", c.ClientIP()),
		}

		ctx := c.Request.Context()
		if len(c.Errors) == 0 {
			log.InfoContext(ctx, "request", attrs...)
			return
		}

		level := slog.LevelDebug
		if status >= http.StatusInternalServerError {
			level = slog.LevelError
		}
		for _, ge := range c.Errors {
			log.Log(ctx, level, "request failed", append(attrs, errs.Attr(ge.Err))...)
		}
	}
}

func RecoveryMiddleware(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			r := recover()
			if r == nil {
				return
			}
			log.ErrorContext(c.Request.Context(), "panic",
				slog.String("request_id", RequestIDOf(c)),
				slog.String("method", c.Request.Method),
				slog.String("path", c.Request.URL.RequestURI()),
				slog.String("panic", fmt.Sprint(r)),
				slog.String("stack", string(debug.Stack())),
			)
			if !c.Writer.Written() {
				ReturnJSON(c, http.StatusInternalServerError, nil, ApiError{
					Code:      errs.ErrInternal.Code(),
					Message:   errs.ErrInternal.Message(),
					RequestID: RequestIDOf(c),
				})
			}
			c.Abort()
		}()
		c.Next()
	}
}
