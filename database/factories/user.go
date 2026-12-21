package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// User makes a regular user whose password is "password".
var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Name:     fake.Name(),
		Email:    fake.Unique().Email(),
		Password: fake.Password(),
		Role:     models.RoleUser,
	}
})

// Admin makes the user an admin.
func Admin(_ *factory.Faker, user *models.User) {
	user.Role = models.RoleAdmin
}
