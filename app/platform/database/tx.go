package database

import (
	"context"
	"errors"
	"log/slog"
	"runtime/debug"
	"slices"

	"gorm.io/gorm"
)

type txKey struct{}

func (d *DB) From(ctx context.Context) *gorm.DB {
	if tx, ok := ctx.Value(txKey{}).(*gorm.DB); ok {
		return tx
	}
	return d.gorm.WithContext(ctx)
}

// OnCommit registers a callback invoked after every committed InTx call
// (for example, waking an outbox worker). Callbacks must be fast and non-blocking.
func (d *DB) OnCommit(fn func()) {
	if fn == nil {
		return
	}
	d.mu.Lock()
	d.onCommit = append(d.onCommit, fn)
	d.mu.Unlock()
}

type hooksKey struct{}

func AfterCommit(ctx context.Context, fn func()) {
	if h, ok := ctx.Value(hooksKey{}).(*[]func()); ok {
		*h = append(*h, fn)
		return
	}
	safeRunHook(fn)
}

func (d *DB) InTx(ctx context.Context, fn func(context.Context) (any, error)) (any, error) {
	if _, nested := ctx.Value(txKey{}).(*gorm.DB); nested {
		return nil, errors.New("database: nested transaction")
	}
	var out any
	var hooks []func()
	ctx = context.WithValue(ctx, hooksKey{}, &hooks)
	err := d.gorm.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var e error
		out, e = fn(context.WithValue(ctx, txKey{}, tx))
		return e
	})

	if err == nil {
		for _, h := range hooks {
			safeRunHook(h)
		}
		d.mu.RLock()
		callbacks := slices.Clone(d.onCommit)
		d.mu.RUnlock()
		for _, cb := range callbacks {
			safeRunHook(cb)
		}
	}
	return out, err
}

func safeRunHook(fn func()) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("database: after-commit hook panic",
				"panic", r,
				"stack", string(debug.Stack()),
			)
		}
	}()
	fn()
}
