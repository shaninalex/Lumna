package middleware_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"

	"gitlab.com/shaninalex/lumna/app/core/bus"
	"gitlab.com/shaninalex/lumna/app/platform/database"
	pmw "gitlab.com/shaninalex/lumna/app/platform/middleware"
)

type panicCmd struct{ err error }
type panicQuery struct{}

func TestRecoveryConvertsCommandPanicToError(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	b := bus.NewCommandBus(pmw.Recovery(log), pmw.ErrorContext())

	sentinel := errors.New("boom")
	if err := bus.RegisterCommand(b, func(_ context.Context, cmd panicCmd) (bool, error) {
		if cmd.err != nil {
			panic(cmd.err)
		}
		panic("string panic")
	}); err != nil {
		t.Fatal(err)
	}

	_, err := bus.Execute[panicCmd, bool](context.Background(), b, panicCmd{err: sentinel})
	if !errors.Is(err, sentinel) {
		t.Fatalf("expected wrapped sentinel error, got %v", err)
	}

	_, err = bus.Execute[panicCmd, bool](context.Background(), b, panicCmd{})
	if err == nil || !strings.Contains(err.Error(), "panic: string panic") {
		t.Fatalf("expected string panic error, got %v", err)
	}
}

func TestRecoveryConvertsQueryPanicToError(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	b := bus.NewQueryBus(pmw.Recovery(log), pmw.ErrorContext())

	if err := bus.RegisterQuery(b, func(_ context.Context, _ panicQuery) (string, error) {
		panic("query boom")
	}); err != nil {
		t.Fatal(err)
	}

	_, err := bus.Ask[panicQuery, string](context.Background(), b, panicQuery{})
	if err == nil || !strings.Contains(err.Error(), "panic: query boom") {
		t.Fatalf("expected query panic error, got %v", err)
	}
}

func TestAfterCommitPanicIsRecoveredWithoutBreakingCommittedTx(t *testing.T) {
	db := openDB(t)

	var secondRan bool
	var onCommitRan bool
	db.OnCommit(func() { onCommitRan = true })

	res, err := db.InTx(context.Background(), func(txCtx context.Context) (any, error) {
		if err := db.From(txCtx).Exec("INSERT INTO notes (body) VALUES (?)", "committed").Error; err != nil {
			return nil, err
		}
		database.AfterCommit(txCtx, func() { panic("hook exploded") })
		database.AfterCommit(txCtx, func() { secondRan = true })
		return "ok", nil
	})
	if err != nil {
		t.Fatalf("expected committed tx to succeed despite panicking hook, got %v", err)
	}
	if res != "ok" {
		t.Fatalf("res = %v, want ok", res)
	}
	if got := countNotes(t, db); got != 1 {
		t.Fatalf("rows = %d, want 1", got)
	}
	if !secondRan {
		t.Fatal("expected subsequent AfterCommit hook to still run")
	}
	if !onCommitRan {
		t.Fatal("expected OnCommit callback to still run")
	}
}
