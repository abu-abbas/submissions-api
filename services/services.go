package services

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/repositories"
)

// Services menyatukan dependensi yang dibagi semua request. Handler memakai
// repository lewat interface, sehingga implementasinya bisa diganti di sini.
type Services struct {
	Submissions repositories.SubmissionRepository
	Tokens      repositories.TokenRepository
	Auth        Auth
}

// Auth holds the API token settings.
type Auth struct {
	// TokenTTL is how long an issued token stays valid.
	TokenTTL time.Duration
	// LoginAttempts is how many login attempts an email and IP pair gets per minute.
	LoginAttempts int
	// RequestsPerMinute is each user's API limit; 0 turns the limit off.
	RequestsPerMinute int
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Submissions: repositories.Submissions{},
		Tokens:      repositories.Tokens{},
		Auth: Auth{
			TokenTTL:          time.Duration(env.Int("TOKEN_TTL_MINUTES", 1440)) * time.Minute,
			LoginAttempts:     env.Int("LOGIN_ATTEMPTS_PER_MINUTE", 5),
			RequestsPerMinute: env.Int("API_RATE_LIMIT_PER_MINUTE", 120),
		},
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
