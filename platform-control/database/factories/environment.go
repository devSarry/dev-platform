package factories

import (
	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
)

var Environment = factory.New(func(fake *factory.Faker) models.Environment {
	return models.Environment{
		Name: "dev",
		Tier: models.TierDev,
		Env:  db.NewJSON(map[string]string{}),
	}
}).For("application", Application)

func Prod(_ *factory.Faker, environment *models.Environment) {
	environment.Name = "prod"
	environment.Tier = models.TierProd
	environment.DeployTrigger = models.DeployManual
}
