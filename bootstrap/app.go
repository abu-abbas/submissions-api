package bootstrap

import (
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/routes"
	"app/security"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			API:    routes.API,
			Health: "/up",
		},
		Configure:  configure,
		Middleware: configureMiddleware,
		Errors: web.Errors{
			Respond: respondWithError,
		},

		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands: commands.All,
		Schedule: commands.Schedule,

		Services: laravel.BuildServices(services.New),
	}
}

// configure menyetel koneksi SQLite untuk throughput tinggi dengan memori
// kecil. Driver Laravel sudah menyalakan WAL, foreign key, dan busy timeout.
func configure(cfg *config.Config, env *config.Env) {
	cfg.Database.Init = append(cfg.Database.Init,
		"PRAGMA synchronous = NORMAL",
		"PRAGMA temp_store = MEMORY",
		"PRAGMA cache_size = -8000",
	)
}

func configureMiddleware(m *laravel.Middleware, cfg *config.Config) {
	m.API.Prepend(security.Headers{HSTS: cfg.App.Env == config.Production})

	// Token dikirim lewat header Authorization (bukan cookie), sehingga origin
	// lain tidak bisa memakai kredensial pengguna; batasi AllowedOrigins bila
	// API hanya dipakai frontend tertentu.
	m.Replace(middleware.HandleCORS{
		Paths:          []string{"api/*"},
		AllowedMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Authorization", "Content-Type", "Accept", "X-Request-Id"},
		ExposedHeaders: []string{"X-Request-Id", "X-RateLimit-Limit", "X-RateLimit-Remaining", "Retry-After"},
		MaxAge:         time.Hour,
	})
}
