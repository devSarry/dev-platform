package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createEnvironmentsTable(ctx context.Context) error {
	return schema.Create(ctx, "environments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("application_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("tier")
		table.String("cluster").Default("local")
		table.JSONB("env").Default("{}")
		table.Boolean("scale_to_zero").Nullable()
		table.String("deploy_trigger")
		table.String("status").Default("pending")
		table.Text("status_message").Nullable()
		table.String("url").Nullable()
		table.Timestamp("status_checked_at").Nullable()
		table.Timestamps()

		table.Unique("application_id", "name")
	})
}
