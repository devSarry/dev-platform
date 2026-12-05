package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Tenant = factory.New(func(fake *factory.Faker) models.Tenant {
	return models.Tenant{
		Slug: fake.Unique().Slug(),
		Name: fake.Company(),
	}
})
