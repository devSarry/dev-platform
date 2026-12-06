package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createNotificationChannelsTable(ctx context.Context) error {
	return schema.Create(ctx, "notification_channels", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.String("kind")
		table.String("name")
		table.JSONB("emails").Default("[]")
		table.String("secret_name").Nullable()
		table.Boolean("is_default").Default(false)
		table.JSONB("categories").Default("{}")
		table.Timestamps()
	})
}
