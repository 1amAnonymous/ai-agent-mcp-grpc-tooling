package errors

import "fmt"

type AppError struct {
	Code    int
	Message string
	Err     error
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%d] %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("[%d] %s", e.Code, e.Message)
}

func (e *AppError) Unwrap() error {
	return e.Err
}

var (
	ErrNotFound       = &AppError{Code: 404, Message: "resource not found"}
	ErrAlreadyExists  = &AppError{Code: 409, Message: "resource already exists"}
	ErrInvalidInput   = &AppError{Code: 400, Message: "invalid input"}
	ErrInternal       = &AppError{Code: 500, Message: "internal server error"}
	ErrUnauthorized   = &AppError{Code: 401, Message: "unauthorized"}
	ErrForbidden      = &AppError{Code: 403, Message: "forbidden"}
)

func NewNotFound(msg string) *AppError {
	return &AppError{Code: 404, Message: msg}
}

func NewAlreadyExists(msg string) *AppError {
	return &AppError{Code: 409, Message: msg}
}

func NewInvalidInput(msg string) *AppError {
	return &AppError{Code: 400, Message: msg}
}

func NewInternal(msg string) *AppError {
	return &AppError{Code: 500, Message: msg}
}

func NewNotFoundErr(msg string, err error) *AppError {
	return &AppError{Code: 404, Message: msg, Err: err}
}

func NewInternalErr(msg string, err error) *AppError {
	return &AppError{Code: 500, Message: msg, Err: err}
}
