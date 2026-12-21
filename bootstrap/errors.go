package bootstrap

import (
	"errors"
	"log/slog"
	"net/http"

	"go.laravel.com/web"

	"app/responses"
	"app/support/apierror"
)

// respondWithError adalah global exception handler: setiap error (validasi,
// otorisasi, 404, 429, panic, dsb.) dirender ke satu format JSON yang sama dan
// dicatat sebagai log terstruktur.
func respondWithError(r *web.Request, res *web.Response, err error) *web.Response {
	body := responses.Error{
		Message:   web.PublicMessage(r, err),
		ErrorCode: apierror.CodeOf(err),
		RequestID: r.ID(),
	}
	if invalid, ok := errors.AsType[*web.InputError](err); ok {
		body.Errors = invalid.Fields
	}

	logError(r, res.Status, body.ErrorCode)

	return res.WithBody(web.JSON(body))
}

// logError records every failed request with request_id (added by Laravel),
// user_id (added by apitokens.LogUser), endpoint, and error_code. Server
// failures are also logged by Laravel with their location and Go type.
func logError(r *web.Request, status int, code string) {
	level := slog.LevelInfo
	switch {
	case status >= http.StatusInternalServerError:
		level = slog.LevelError
	case status == http.StatusUnauthorized,
		status == http.StatusForbidden,
		status == http.StatusConflict,
		status == http.StatusTooManyRequests,
		status == http.StatusRequestEntityTooLarge:
		level = slog.LevelWarn
	}

	slog.Log(r, level, "Request failed.",
		"status", status,
		"error_code", code,
		"endpoint", r.Method+" "+r.URL.Path,
	)
}
