package factories

import (
	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
)

var CommandRun = factory.New(func(fake *factory.Faker) models.CommandRun {
	return models.CommandRun{
		Command: "python manage.py migrate",
		Args:    db.NewJSON([]string{"python", "manage.py", "migrate"}),
		Process: "web",
		Image:   "sha256:61531b862b6af1f59b66b4cbbddbc854d4886cf1477d2cb5fa1192938494224e",
		Status:  models.CommandRunPending,
	}
}).For("environment", Environment)
