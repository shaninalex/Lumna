package errs

import (
	"fmt"
	"log/slog"
	"runtime"
	"strings"
)

const maxStackDepth = 32

func callers(skip int) []uintptr {
	pcs := make([]uintptr, maxStackDepth)
	n := runtime.Callers(skip, pcs)
	return pcs[:n]
}

// Attr is the slog attribute to log err with: the full message with every
// cause, the code and kind when the error is classified, and the stack of
// the first internal error in the chain.
//
//	log.Error("request failed", errs.Attr(err))
func Attr(err error) slog.Attr {
	if err == nil {
		return slog.Attr{Key: "err", Value: slog.StringValue("<nil>")}
	}

	attrs := []slog.Attr{slog.String("msg", err.Error())}
	if d, _, ok := classify(err); ok {
		attrs = append(attrs, slog.String("code", d.code), slog.String("kind", d.kind.String()))
	} else {
		attrs = append(attrs, slog.String("kind", KindInternal.String()))
	}
	if st := stackOf(err); st != "" {
		attrs = append(attrs, slog.String("stack", st))
	}

	return slog.Attr{Key: "err", Value: slog.GroupValue(attrs...)}
}

// LogValue lets slog log an *Error passed directly as a value.
func (e *Error) LogValue() slog.Value { return Attr(e).Value }

func stackOf(err error) string {
	var pcs []uintptr
	walk(err, func(e error) bool {
		if v, ok := e.(*Error); ok && len(v.stack) > 0 {
			pcs = v.stack
			return false
		}
		return true
	})
	if len(pcs) == 0 {
		return ""
	}

	var b strings.Builder
	frames := runtime.CallersFrames(pcs)
	for {
		f, more := frames.Next()
		fmt.Fprintf(&b, "%s\n\t%s:%d\n", f.Function, f.File, f.Line)
		if !more {
			break
		}
	}
	return b.String()
}
