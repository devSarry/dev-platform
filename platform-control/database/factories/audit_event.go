package factories

import (
	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
)

var AuditEvent = factory.New(func(fake *factory.Faker) models.AuditEvent {
	return models.AuditEvent{
		ActorExternalID: fake.Unique().Slug(),
		ActorEmail:      fake.Unique().Email(),
		Action:          "tenant.created",
		SubjectType:     "tenant",
		Metadata:        db.NewJSON(map[string]any{}),
	}
})
