package apperrors

import "errors"

// Common application errors.
var (
	ErrNotFound      = errors.New("not found")
	ErrUnauthorized  = errors.New("unauthorized")
	ErrForbidden     = errors.New("forbidden")
	ErrConflict      = errors.New("conflict")
	ErrBadRequest    = errors.New("bad request")
	ErrInternal      = errors.New("internal error")
)

// AppError is an HTTP-facing error with a stable code.
type AppError struct {
	Code    string
	Message string
	Err     error
	Status  int
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return e.Message + ": " + e.Err.Error()
	}
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func New(code, message string, status int, err error) *AppError {
	return &AppError{Code: code, Message: message, Status: status, Err: err}
}

func NotFound(message string) *AppError {
	return New("NOT_FOUND", message, 404, ErrNotFound)
}

func Unauthorized(message string) *AppError {
	return New("UNAUTHORIZED", message, 401, ErrUnauthorized)
}

func BadRequest(message string) *AppError {
	return New("BAD_REQUEST", message, 400, ErrBadRequest)
}

func Conflict(message string) *AppError {
	return New("CONFLICT", message, 409, ErrConflict)
}

func Forbidden(message string) *AppError {
	return New("FORBIDDEN", message, 403, ErrForbidden)
}

func Internal(message string, err error) *AppError {
	return New("INTERNAL_ERROR", message, 500, err)
}
