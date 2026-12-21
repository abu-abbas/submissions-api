// Package apitokens berisi request guard untuk token Bearer (pengganti
// Laravel Sanctum pada Laravel Go).
package apitokens

import (
	"go.laravel.com/log"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

// User authenticates the request from its Authorization: Bearer token.
func User(r *web.Request) (*models.User, error) {
	token := r.BearerToken()
	if token == "" {
		return nil, nil
	}

	return services.From(r).Tokens.FindUser(r, token)
}

// LogUser adds the authenticated user's ID to every later log line of the
// request, so errors carry user_id alongside request_id.
type LogUser struct{}

func (LogUser) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return next(r)
	}

	return next(r.WithContext(log.With(r, "user_id", user.ID)))
}
