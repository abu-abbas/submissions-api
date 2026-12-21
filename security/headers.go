// Package security berisi middleware pengamanan respons API (OWASP Secure
// Headers).
package security

import "go.laravel.com/web"

// Headers adds security headers suited to a JSON API to every response.
type Headers struct {
	// HSTS sends Strict-Transport-Security; enable it only behind HTTPS.
	HSTS bool
}

func (h Headers) Handle(r *web.Request, next web.Next) *web.Response {
	res := next(r)

	res.Header.Set("Cache-Control", "no-store")
	res.Header.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
	res.Header.Set("Referrer-Policy", "no-referrer")
	res.Header.Set("X-Content-Type-Options", "nosniff")
	res.Header.Set("X-Frame-Options", "DENY")
	res.Header.Set("Cross-Origin-Resource-Policy", "same-origin")
	if h.HSTS {
		res.Header.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
	}

	return res
}
