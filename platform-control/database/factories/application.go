package factories

import (
	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
)

var Application = factory.New(func(fake *factory.Faker) models.Application {
	return models.Application{
		Slug:    fake.Unique().Slug(),
		Name:    fake.Sentence(),
		Runtime: models.RuntimeDotnet,
		Settings: db.NewJSON(models.ApplicationSettings{
			Processes: []models.ApplicationProcess{
				{
					Name:        "web",
					Type:        models.ProcessWeb,
					Port:        8080,
					HealthCheck: "/healthz",
				},
			},
			Env: map[string]string{},
		}),
	}
}).For("tenant", Tenant)
