// Package sessions menangani login dan logout berbasis token API.
package sessions

import (
	"log/slog"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/rate"
	"go.laravel.com/web"

	"app/models"
	"app/requests"
	"app/responses"
	"app/services"
	"app/support/apierror"
)

// Store logs a user in and issues an API token.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[requests.Login]()
	if err != nil {
		return web.Fail(err)
	}

	app := services.From(r)
	key := "login:" + strings.TrimSpace(form.Email) + "|" + r.IP()
	if _, err := rate.Attempt(r, key, rate.PerMinute(app.Auth.LoginAttempts)); err != nil {
		return web.Fail(err)
	}

	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return web.Fail(apierror.ErrInvalidCredentials)
	}

	if err := rate.Clear(r, key); err != nil {
		return web.Fail(err)
	}

	plain, token, err := app.Tokens.Issue(r, user, form.TokenName(), app.Auth.TokenTTL)
	if err != nil {
		return web.Fail(err)
	}

	slog.InfoContext(r, "User logged in.", "user_id", user.ID)

	return web.JSON(responses.Item[responses.Token]{Data: responses.FromToken(plain, token, *user)}).
		WithHeader("Cache-Control", "no-store")
}

// Destroy revokes the token the request was authenticated with.
func Destroy(r *web.Request) *web.Response {
	if err := services.From(r).Tokens.Revoke(r, r.BearerToken()); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
