package filtrx

import (
	"errors"
	"fmt"
)

// Sentinel errors returned by the listing helpers, wrapped around the underlying
// cause. Match them with errors.Is.
var (
	// ErrCompile indicates a filter struct could not be compiled — an unknown
	// operator, a malformed group tag, or an unsupported field type.
	ErrCompile = errors.New("filtrx: compile error")
	// ErrQuery indicates the database rejected or failed the generated query.
	ErrQuery = errors.New("filtrx: query error")
	// ErrBind indicates that Bind could not fill a filter struct from a query
	// string: the destination is not a pointer to a struct, a value does not
	// parse as its field's type, or a field's type cannot be bound.
	ErrBind = errors.New("filtrx: bind error")
	// ErrCursor indicates a keyset cursor that cannot be decoded: filtrx did
	// not produce it, or it was altered. List and ListConnection also wrap it
	// in ErrCompile.
	ErrCursor = errors.New("filtrx: invalid cursor")
)

// kindError is an error with its own message that matches one of the
// sentinels above with errors.Is. It unwraps to its cause, if it has one.
type kindError struct {
	kind  error
	msg   string
	cause error
}

func (e *kindError) Error() string { return e.msg }

// Is reports whether target is the sentinel of e.
func (e *kindError) Is(target error) bool { return target == e.kind }

func (e *kindError) Unwrap() error { return e.cause }

// compileErrorf returns an ErrCompile with the formatted message.
func compileErrorf(format string, args ...any) error {
	return &kindError{kind: ErrCompile, msg: fmt.Sprintf(format, args...)}
}

// queryErrorf returns an ErrQuery with the formatted message.
func queryErrorf(format string, args ...any) error {
	return &kindError{kind: ErrQuery, msg: fmt.Sprintf(format, args...)}
}

// bindErrorf returns an ErrBind with the formatted message.
func bindErrorf(format string, args ...any) error {
	return &kindError{kind: ErrBind, msg: fmt.Sprintf(format, args...)}
}

// bindFailed returns the ErrBind of query parameter key, caused by err. what
// names the binding: "bind", "bind page" or "bind seek".
func bindFailed(what, key string, err error) error {
	return &kindError{kind: ErrBind, msg: fmt.Sprintf("filtrx: %s %q: %v", what, key, err), cause: err}
}

// cursorErrorf returns an ErrCursor with the formatted message.
func cursorErrorf(format string, args ...any) error {
	return &kindError{kind: ErrCursor, msg: fmt.Sprintf(format, args...)}
}

// cursorFailed returns an ErrCursor whose message is "filtrx: what: err",
// caused by err.
func cursorFailed(what string, err error) error {
	return &kindError{kind: ErrCursor, msg: "filtrx: " + what + ": " + err.Error(), cause: err}
}
