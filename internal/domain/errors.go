package domain

import "errors"

var (
	ErrNotFound             = errors.New("not found")
	ErrVersionConflict      = errors.New("version conflict")
	ErrInvalidTransition    = errors.New("invalid state transition")
	ErrInvalidArgument      = errors.New("invalid argument")
	ErrRuleViolation        = errors.New("rule violation")
	ErrIdempotencyConflict  = errors.New("idempotency conflict")
	ErrConcurrentModification = errors.New("concurrent modification")
	ErrBatchPartialFailure  = errors.New("batch partial failure")
	ErrContextCanceled      = errors.New("context canceled")
)

type Error struct {
	Code    string
	Message string
	Err     error
}

func (e *Error) Error() string {
	if e.Err != nil {
		return e.Message + ": " + e.Err.Error()
	}
	return e.Message
}

func (e *Error) Unwrap() error {
	return e.Err
}

func NewError(code, message string, err error) *Error {
	return &Error{Code: code, Message: message, Err: err}
}
