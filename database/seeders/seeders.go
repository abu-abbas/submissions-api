package seeders

import (
	"context"

	laravel "go.laravel.com"

	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

// database membuat akun demo (password: "password") dan beberapa pengajuan.
func database(ctx context.Context) error {
	if _, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Admin"
		user.Email = "admin@example.com"
		user.Role = models.RoleAdmin
	}); err != nil {
		return err
	}

	user, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Pengguna Demo"
		user.Email = "user@example.com"
	})
	if err != nil {
		return err
	}

	_, err = factories.Submission.For(user).CreateMany(ctx, 3)
	if err != nil {
		return err
	}

	_, err = factories.Submission.For(user).State(factories.Submitted).Create(ctx)

	return err
}
