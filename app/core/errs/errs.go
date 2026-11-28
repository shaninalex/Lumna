package errs

import (
	"fmt"
	"sort"
	"sync"
)

type Kind uint8

const (
	KindInternal Kind = iota
	KindValidation
	KindNotFound
	KindConflict
	KindForbidden
	KindUnauthenticated
	KindRateLimited
	KindUnsupported
)

var kindNames = [...]string{
	KindInternal:        "internal",
	KindValidation:      "validation",
	KindNotFound:        "not_found",
	KindConflict:        "conflict",
	KindForbidden:       "forbidden",
	KindUnauthenticated: "unauthenticated",
	KindRateLimited:     "rate_limited",
	KindUnsupported:     "unsupported",
}

func (k Kind) String() string {
	if int(k) < len(kindNames) {
		return kindNames[k]
	}
	return fmt.Sprintf("kind(%d)", k)
}

type Fields map[string]string

type Def struct {
	kind Kind
	code string
	msg  string
}

var (
	//codeFormat = regexp.MustCompile(`^[A-Z][A-Z0-9]*(_[A-Z0-9]+)*$`)

	registryMu sync.Mutex
	registry   = map[string]Def{}
)

func Define(kind Kind, code, msg string) Def {
	//if !codeFormat.MatchString(code) {
	//	panic(fmt.Sprintf("errs: code %q is not UPPER_SNAKE_CASE", code))
	//}

	registryMu.Lock()
	defer registryMu.Unlock()
	if prev, dup := registry[code]; dup {
		panic(fmt.Sprintf("errs: code %s is already defined (%q)", code, prev.msg))
	}

	d := Def{kind: kind, code: code, msg: msg}
	registry[code] = d
	return d
}

func Defs() []Def {
	registryMu.Lock()
	defer registryMu.Unlock()

	out := make([]Def, 0, len(registry))
	for _, d := range registry {
		out = append(out, d)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].code < out[j].code })
	return out
}

func (d Def) Kind() Kind      { return d.kind }
func (d Def) Code() string    { return d.code }
func (d Def) Message() string { return d.msg }
func (d Def) Error() string   { return d.code + ": " + d.msg }

func (d Def) New() *Error { return newError(d, nil) }

func (d Def) Wrap(cause error) *Error { return newError(d, cause) }

func (d Def) WithDetails(details any) *Error {
	e := newError(d, nil)
	e.details = details
	return e
}

// ===== Error =====

// Error is one occurrence of a Def.
type Error struct {
	def     Def
	cause   error
	details any
	stack   []uintptr
}

func newError(d Def, cause error) *Error {
	e := &Error{def: d, cause: cause}
	if d.kind == KindInternal {
		e.stack = callers(4) // skip Callers, callers, newError and the Def method
	}
	return e
}

func (e *Error) Kind() Kind      { return e.def.kind }
func (e *Error) Code() string    { return e.def.code }
func (e *Error) Message() string { return e.def.msg }
func (e *Error) Details() any    { return e.details }
func (e *Error) Def() Def        { return e.def }
func (e *Error) Unwrap() error   { return e.cause }

// WithDetails sets the details of this occurrence.
func (e *Error) WithDetails(details any) *Error {
	e.details = details
	return e
}

func (e *Error) Error() string {
	if e.cause == nil {
		return e.def.Error()
	}
	return e.def.Error() + ": " + e.cause.Error()
}

// Is makes errors.Is(err, SomeDef) true for every occurrence of SomeDef.
func (e *Error) Is(target error) bool {
	switch t := target.(type) {
	case Def:
		return t.code == e.def.code
	case *Error:
		return t.def.code == e.def.code
	}
	return false
}

// ===== Inspecting =====

// ErrInternal is what a user sees instead of any error they must not see.
var ErrInternal = Define(KindInternal, "INTERNAL", "internal error")

// Public is the part of an error that may be shown to a user.
type Public struct {
	Kind    Kind
	Code    string
	Message string
	Details any
}

// PublicOf returns what a user may see of err. The outermost classified error
// in the chain decides. Internal and unclassified errors become ErrInternal,
// with no details.
func PublicOf(err error) Public {
	d, details, ok := classify(err)
	if !ok || d.kind == KindInternal {
		return Public{Kind: KindInternal, Code: ErrInternal.code, Message: ErrInternal.msg}
	}
	return Public{Kind: d.kind, Code: d.code, Message: d.msg, Details: details}
}

// KindOf reports the kind of err. Unclassified errors are internal.
func KindOf(err error) Kind {
	if d, _, ok := classify(err); ok {
		return d.kind
	}
	return KindInternal
}

// CodeOf returns the code of err, or "" when it is unclassified.
func CodeOf(err error) string {
	if d, _, ok := classify(err); ok {
		return d.code
	}
	return ""
}

// classify finds the outermost Def or *Error in err's chain.
func classify(err error) (Def, any, bool) {
	var found Def
	var details any
	ok := false
	walk(err, func(e error) bool {
		switch v := e.(type) {
		case *Error:
			found, details, ok = v.def, v.details, true
			return false
		case Def:
			found, ok = v, true
			return false
		}
		return true
	})
	return found, details, ok
}

// walk visits err and its causes depth-first until visit returns false.
func walk(err error, visit func(error) bool) bool {
	if err == nil {
		return true
	}
	if !visit(err) {
		return false
	}
	switch u := err.(type) {
	case interface{ Unwrap() error }:
		return walk(u.Unwrap(), visit)
	case interface{ Unwrap() []error }:
		for _, e := range u.Unwrap() {
			if !walk(e, visit) {
				return false
			}
		}
	}
	return true
}

var _ error = Def{}
var _ error = (*Error)(nil)
