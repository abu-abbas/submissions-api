// Package requests mendefinisikan input yang diterima API beserta aturan
// validasinya (setara FormRequest). Handler tidak pernah membaca body atau
// query string secara langsung, dan input tidak pernah divalidasi langsung
// ke struct model (mencegah mass assignment).
package requests

import (
	"go.laravel.com/hash"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type Login struct {
	Email      string `json:"email" transform:"lowercase"`
	Password   string `json:"password"`
	DeviceName string `json:"device_name"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Password, rule.Required, hash.Password),
		rule.Field(&f.DeviceName, rule.Max(100)),
	)
}

// TokenName returns the name to store with the issued token.
func (f *Login) TokenName() string {
	if f.DeviceName == "" {
		return "api"
	}

	return f.DeviceName
}
