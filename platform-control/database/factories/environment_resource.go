package factories

import (
	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
)

var EnvironmentResource = factory.New(func(fake *factory.Faker) models.EnvironmentResource {
	return models.EnvironmentResource{
		Kind:        models.ResourceDatabase,
		Status:      models.ResourceReady,
		Summary:     db.NewJSON(map[string]string{}),
		Env:         db.NewJSON(map[string]string{}),
		SecretNames: db.NewJSON([]string{}),
	}
}).For("environment", Environment)
