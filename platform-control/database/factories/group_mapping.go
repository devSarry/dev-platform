package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var GroupMapping = factory.New(func(fake *factory.Faker) models.GroupMapping {
	externalID := fake.Unique().Slug()

	return models.GroupMapping{
		Provider:   models.GroupProviderStatic,
		ExternalID: externalID,
		GroupName:  externalID,
	}
})
