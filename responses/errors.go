package responses

import "go.laravel.com/validation"

// Error is the body of every error response.
type Error struct {
	Message   string            `json:"message"`
	ErrorCode string            `json:"error_code"`
	RequestID string            `json:"request_id"`
	Errors    validation.Errors `json:"errors,omitzero"`
}
