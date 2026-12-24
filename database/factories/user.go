package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// User makes an active requester whose password is "password".
var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Name:            fake.Name(),
		Email:           fake.Unique().Email(),
		EmailVerifiedAt: new(fake.Now()),
		Password:        fake.Password(),
		Role:            models.RoleRequester,
		IsActive:        true,
	}
})

func Unverified(_ *factory.Faker, user *models.User) {
	user.EmailVerifiedAt = nil
}

func AsAdmin(_ *factory.Faker, user *models.User) {
	user.Role = models.RoleAdmin
}

func AsTechnician(_ *factory.Faker, user *models.User) {
	user.Role = models.RoleTechnician
}

func AsRequester(_ *factory.Faker, user *models.User) {
	user.Role = models.RoleRequester
}

func Inactive(_ *factory.Faker, user *models.User) {
	user.IsActive = false
}
