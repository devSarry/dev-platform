package factories

import (
	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
)

var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Name:            fake.Name(),
		Email:           fake.Unique().Email(),
		EmailVerifiedAt: new(fake.Now()),
		Password:        new(fake.Password()),
		Provider:        "local",
		Groups:          db.NewJSON([]string{}),
	}
})

func Unverified(_ *factory.Faker, user *models.User) {
	user.EmailVerifiedAt = nil
}

// Identity makes a user as the static development identity provider describes it.
func Identity(id, email, name string, groups ...string) func(*factory.Faker, *models.User) {
	return func(_ *factory.Faker, user *models.User) {
		if groups == nil {
			groups = []string{}
		}

		user.ExternalID = &id
		user.Email = email
		user.Name = name
		user.Provider = "local"
		user.Groups = db.NewJSON(groups)
	}
}
