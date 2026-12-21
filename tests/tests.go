package tests

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":           "testing",
			"APP_DEBUG":         "false",
			"BCRYPT_ROUNDS":     "4",
			"CACHE_STORE":       "memory",
			"LOG_LEVEL":         "error",
			"DATABASE_URL":      "sqlite:storage/testing.sqlite",
			"OTEL_SDK_DISABLED": "true",
			"QUEUE_CONNECTION":  "sync",
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}
