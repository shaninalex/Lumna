package errs_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"gitlab.com/shaninalex/lumna/app/core/errs"
)

var (
	errTestNotFound = errs.Define(errs.KindNotFound, "TEST_NOT_FOUND", "thing not found")
	errTestInternal = errs.Define(errs.KindInternal, "TEST_INTERNAL", "storage failed")
)

func TestPublicOf(t *testing.T) {
	cause := errors.New("sql: no rows")

	tests := []struct {
		name     string
		err      error
		wantCode string
		wantMsg  string
	}{
		{"def returned as is", errTestNotFound, "TEST_NOT_FOUND", "thing not found"},
		{"wrapped cause stays hidden", errTestNotFound.Wrap(cause), "TEST_NOT_FOUND", "thing not found"},
		{"behind fmt.Errorf", fmt.Errorf("tracker.Get: %w", errTestNotFound.Wrap(cause)), "TEST_NOT_FOUND", "thing not found"},
		{"internal def is hidden", errTestInternal.Wrap(cause), "INTERNAL", "internal error"},
		{"unclassified is internal", cause, "INTERNAL", "internal error"},
		{"outermost wins", errTestInternal.Wrap(errTestNotFound), "INTERNAL", "internal error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := errs.PublicOf(tt.err)
			if p.Code != tt.wantCode || p.Message != tt.wantMsg {
				t.Errorf("PublicOf = %s %q, want %s %q", p.Code, p.Message, tt.wantCode, tt.wantMsg)
			}
			if strings.Contains(p.Message, "sql") {
				t.Errorf("cause leaked to the public message: %q", p.Message)
			}
		})
	}
}

func TestOccurrencesAreIndependent(t *testing.T) {
	a := errTestNotFound.Wrap(errors.New("cause a"))
	b := errTestNotFound.Wrap(errors.New("cause b"))

	if !errors.Is(a, errTestNotFound) || !errors.Is(fmt.Errorf("ctx: %w", b), errTestNotFound) {
		t.Fatal("errors.Is must match every occurrence of the Def")
	}
	if strings.Contains(a.Error(), "cause b") {
		t.Fatalf("occurrences share state: %q", a.Error())
	}
	if !strings.Contains(a.Error(), "cause a") {
		t.Fatalf("Error() must show the cause for the log: %q", a.Error())
	}
}

func TestDefineRejectsDuplicateAndBadCodes(t *testing.T) {
	for _, code := range []string{"TEST_NOT_FOUND", "lower_case", "TRAILING_"} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("Define(%q) must panic", code)
				}
			}()
			errs.Define(errs.KindConflict, code, "x")
		}()
	}
}
