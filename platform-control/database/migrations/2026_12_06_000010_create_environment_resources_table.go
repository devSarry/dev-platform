package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createEnvironmentResourcesTable(ctx context.Context) error {
	return schema.Create(ctx, "environment_resources", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("environment_id").Constrained().CascadeOnDelete()
		table.String("kind")
		table.String("status").Default("provisioning")
		table.JSONB("summary").Default("{}")
		table.JSONB("env").Default("{}")
		table.JSONB("secret_names").Default("[]")
		table.Text("error").Nullable()
		table.Timestamps()

		table.Unique("environment_id", "kind")
	})
}
