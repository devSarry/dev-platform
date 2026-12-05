package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createApplicationsTable(ctx context.Context) error {
	return schema.Create(ctx, "applications", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.String("slug")
		table.String("name")
		table.String("runtime")
		table.String("repository_url").Nullable()
		table.JSONB("settings").Default("{}")
		table.Integer("settings_version").Default(1)
		table.Timestamps()

		table.Unique("tenant_id", "slug")
	})
}
