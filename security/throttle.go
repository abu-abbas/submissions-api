package security

import (
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/services"
)

// Throttle limits each authenticated user to API_RATE_LIMIT_PER_MINUTE
// requests (OWASP API4: Unrestricted Resource Consumption). It must run after
// the token guard so requests are counted per user rather than per IP.
type Throttle struct{}

func (Throttle) Handle(r *web.Request, next web.Next) *web.Response {
	limit := services.From(r).Auth.RequestsPerMinute
	if limit <= 0 {
		return next(r)
	}

	return middleware.ThrottlePerMinute(limit).Handle(r, next)
}
