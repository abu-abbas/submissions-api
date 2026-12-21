package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/handlers/apitokens"
	"app/handlers/profile"
	"app/handlers/sessions"
	"app/handlers/submissions"
	"app/security"
)

// API mendaftarkan seluruh endpoint. Laravel menambahkan prefix /api.
func API(route *routing.Router, cfg *config.Config) {
	route.Post("/login", sessions.Store).
		Name("login").
		Middleware(middleware.ThrottlePerMinute(20).WithBucket("login"))

	route.Middleware(
		auth.Via(apitokens.User),
		apitokens.LogUser{},
		security.Throttle{},
	).Where("submission", routing.Number).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")
		route.Get("/user", profile.Show).Name("user.show")

		route.Get("/submissions", submissions.Index).Name("submissions.index")
		route.Post("/submissions", submissions.Store).Name("submissions.store")
		route.Get("/submissions/{submission}", submissions.Show).Name("submissions.show")
		route.Put("/submissions/{submission}", submissions.Update).Name("submissions.update")
		route.Patch("/submissions/{submission}", submissions.Update)
		route.Delete("/submissions/{submission}", submissions.Destroy).Name("submissions.destroy")
	})
}
