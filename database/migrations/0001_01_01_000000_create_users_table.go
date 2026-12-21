package migrations

import (
	"context"

	"go.laravel.com/schema"

	"app/models"
)

func createUsersTable(ctx context.Context) error {
	return schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("email").Unique()
		table.String("password")
		table.Enum("role", string(models.RoleAdmin), string(models.RoleUser)).Default(string(models.RoleUser))
		table.RememberToken()
		table.Timestamps()
	})
}
