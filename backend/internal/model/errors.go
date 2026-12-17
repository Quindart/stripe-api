package model

import (
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("not found")

type ValidationError struct{ Msg string }

func (e *ValidationError) Error() string { return e.Msg }

func Invalid(msg string) error { return &ValidationError{Msg: msg} }

func Invalidf(format string, a ...any) error { return &ValidationError{Msg: fmt.Sprintf(format, a...)} }

type NotFoundError struct{ Msg string }

func (e *NotFoundError) Error() string { return e.Msg }

func (e *NotFoundError) Is(target error) bool { return target == ErrNotFound }

func NotFound(msg string) error { return &NotFoundError{Msg: msg} }

type ExternalError struct {
	Msg string
	Err error
}

func (e *ExternalError) Error() string { return "Stripe: " + e.Msg }

func (e *ExternalError) Unwrap() error { return e.Err }

type InternalError struct {
	Msg string
	Err error
}

func (e *InternalError) Error() string { return e.Msg + ": " + e.Err.Error() }

func (e *InternalError) Unwrap() error { return e.Err }

func Internal(msg string, err error) error { return &InternalError{Msg: msg, Err: err} }
