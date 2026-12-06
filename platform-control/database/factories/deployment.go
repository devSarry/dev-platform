package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Deployment = factory.New(func(fake *factory.Faker) models.Deployment {
	return models.Deployment{
		ImageRepository: "localhost:5001/sample/payments-api",
		ImageDigest:     "sha256:61531b862b6af1f59b66b4cbbddbc854d4886cf1477d2cb5fa1192938494224e",
		Trigger:         models.TriggerManual,
		Status:          models.DeploymentPending,
		StartedAt:       fake.Now(),
	}
}).For("environment", Environment)
