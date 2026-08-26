package apperr

import (
	"errors"
	"fmt"
	"net/http"
)

type Error struct {
	Status  int    `json:"-"`
	Code    string `json:"code"`
	Message string `json:"message"`
	Detail  string `json:"detail,omitempty"`
	Inner   error  `json:"-"`
}

func (e *Error) Error() string {
	if e.Inner != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Inner)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *Error) Unwrap() error { return e.Inner }

func New(status int, code, message string) *Error {
	return &Error{Status: status, Code: code, Message: message}
}

func Wrap(status int, code, message string, inner error) *Error {
	return &Error{Status: status, Code: code, Message: message, Inner: inner}
}

var (
	ErrNotFound        = New(http.StatusNotFound, "NOT_FOUND", "Resource not found")
	ErrConflict        = New(http.StatusConflict, "CONFLICT", "Resource already exists")
	ErrValidation      = New(http.StatusBadRequest, "VALIDATION", "Validation failed")
	ErrUnauthorized    = New(http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
	ErrForbidden       = New(http.StatusForbidden, "FORBIDDEN", "You don't have permission")
	ErrInternal        = New(http.StatusInternalServerError, "INTERNAL", "Internal server error")
	ErrInvalidQuantity = New(http.StatusBadRequest, "INVALID_QUANTITY", "Quantity must be positive")
	ErrInsufficientStock = New(http.StatusUnprocessableEntity, "INSUFFICIENT_STOCK", "Insufficient stock for operation")
)

// As extracts an *Error from err if present.
func As(err error) (*Error, bool) {
	var e *Error
	if errors.As(err, &e) {
		return e, true
	}
	return nil, false
}
