// Package profile menampilkan pengguna yang sedang login.
package profile

import (
	"go.laravel.com/web"

	"app/models"
	"app/responses"
)

func Show(r *web.Request) *web.Response {
	return web.JSON(responses.Item[responses.User]{Data: responses.FromUser(*models.CurrentUser(r))})
}
