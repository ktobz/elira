// Package apperr defines the machine-readable error surface of the API.
// Every handler returns an *Error so the HTTP layer can map it to a stable
// status code and error code without leaking internals.
package apperr

import (
	"errors"
	"fmt"
)

type Kind string

const (
	KindValidation Kind = "validation"
	KindUnauthorized Kind = "unauthorized"
	KindForbidden  Kind = "forbidden"
	KindNotFound   Kind = "not_found"
	KindConflict   Kind = "conflict"
	KindRateLimited Kind = "rate_limited"
	KindInternal   Kind = "internal"
)

type Error struct {
	Kind    Kind
	Code    string
	Message string
	Err     error
}

func (e *Error) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *Error) Unwrap() error { return e.Err }

func New(kind Kind, code, msg string) *Error {
	return &Error{Kind: kind, Code: code, Message: msg}
}

func Wrap(kind Kind, code, msg string, err error) *Error {
	return &Error{Kind: kind, Code: code, Message: msg, Err: err}
}

func Validation(code, msg string) *Error { return New(KindValidation, code, msg) }
func Unauthorized(msg string) *Error     { return New(KindUnauthorized, "unauthorized", msg) }
func Forbidden(msg string) *Error        { return New(KindForbidden, "forbidden", msg) }
func NotFound(msg string) *Error         { return New(KindNotFound, "not_found", msg) }
func Conflict(msg string) *Error         { return New(KindConflict, "conflict", msg) }
func Internal(err error) *Error          { return Wrap(KindInternal, "internal", "internal error", err) }

// As extracts an *Error if the chain contains one.
func As(err error) (*Error, bool) {
	var e *Error
	if errors.As(err, &e) {
		return e, true
	}
	return nil, false
}
