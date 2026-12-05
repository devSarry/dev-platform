package factories

import (
	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
	"app/renderer"
)

var Application = factory.New(func(fake *factory.Faker) models.Application {
	return models.Application{
		Slug:    fake.Unique().Slug(),
		Name:    fake.Sentence(),
		Runtime: models.RuntimeDotnet,
		Settings: db.NewJSON(renderer.AppSettings{
			Processes: map[string]renderer.Process{
				"web": {Type: "web", Port: 8080, HealthCheck: "/healthz"},
			},
		}),
	}
}).For("tenant", Tenant)
