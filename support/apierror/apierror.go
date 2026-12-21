// Package apierror mendefinisikan error domain yang membawa status HTTP dan
// error_code tetap, sehingga client bisa membedakan penyebab kegagalan tanpa
// mem-parsing pesan.
package apierror

import (
	"errors"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/rate"
	"go.laravel.com/web"
)

// Kode error yang dikirim di field error_code.
const (
	CodeBadRequest         = "BAD_REQUEST"
	CodeUnauthenticated    = "UNAUTHENTICATED"
	CodeInvalidCredentials = "INVALID_CREDENTIALS"
	CodeForbidden          = "FORBIDDEN"
	CodeNotFound           = "NOT_FOUND"
	CodeMethodNotAllowed   = "METHOD_NOT_ALLOWED"
	CodeConflict           = "CONFLICT"
	CodeInvalidTransition  = "INVALID_STATUS_TRANSITION"
	CodeSubmissionLocked   = "SUBMISSION_LOCKED"
	CodePayloadTooLarge    = "PAYLOAD_TOO_LARGE"
	CodeUnsupportedMedia   = "UNSUPPORTED_MEDIA_TYPE"
	CodeValidationFailed   = "VALIDATION_FAILED"
	CodeTooManyRequests    = "TOO_MANY_REQUESTS"
	CodeServerError        = "SERVER_ERROR"
	CodeServiceUnavailable = "SERVICE_UNAVAILABLE"
)

// Error is a client-facing failure with its own status and code.
type Error struct {
	Status  int
	Code    string
	Message string
}

func (e *Error) Error() string   { return e.Message }
func (e *Error) StatusCode() int { return e.Status }

func New(status int, code, message string) *Error {
	return &Error{Status: status, Code: code, Message: message}
}

var (
	ErrInvalidCredentials = New(http.StatusUnauthorized, CodeInvalidCredentials, "The provided credentials are incorrect.")
	ErrSubmissionLocked   = New(http.StatusConflict, CodeSubmissionLocked, "Only draft submissions can be changed.")
	ErrSubmissionNotFound = New(http.StatusNotFound, CodeNotFound, "Submission not found.")
)

// InvalidTransition reports a status change the workflow doesn't allow.
func InvalidTransition(from, to string) *Error {
	return New(http.StatusConflict, CodeInvalidTransition, "A submission can't move from "+from+" to "+to+".")
}

// CodeOf returns the error_code for err, falling back to the code of its
// HTTP status for framework errors.
func CodeOf(err error) string {
	if apiErr, ok := errors.AsType[*Error](err); ok {
		return apiErr.Code
	}
	if _, ok := errors.AsType[*web.InputError](err); ok {
		return CodeValidationFailed
	}
	if _, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
		return CodeTooManyRequests
	}
	if db.IsNotFound(err) {
		return CodeNotFound
	}
	if errors.Is(err, auth.ErrUnauthenticated) {
		return CodeUnauthenticated
	}

	return codeForStatus(web.StatusOf(err))
}

func codeForStatus(status int) string {
	switch status {
	case http.StatusBadRequest:
		return CodeBadRequest
	case http.StatusUnauthorized:
		return CodeUnauthenticated
	case http.StatusForbidden:
		return CodeForbidden
	case http.StatusNotFound:
		return CodeNotFound
	case http.StatusMethodNotAllowed:
		return CodeMethodNotAllowed
	case http.StatusConflict:
		return CodeConflict
	case http.StatusRequestEntityTooLarge:
		return CodePayloadTooLarge
	case http.StatusUnsupportedMediaType:
		return CodeUnsupportedMedia
	case http.StatusUnprocessableEntity:
		return CodeValidationFailed
	case http.StatusTooManyRequests:
		return CodeTooManyRequests
	case http.StatusServiceUnavailable:
		return CodeServiceUnavailable
	}
	if status >= 500 {
		return CodeServerError
	}

	return CodeBadRequest
}
