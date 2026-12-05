package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTenantsTable(ctx context.Context) error {
	return schema.Create(ctx, "tenants", func(table *schema.Blueprint) {
		table.ID()
		table.String("slug").Unique()
		table.String("name")
		table.Text("description").Nullable()
		table.Timestamps()
	})
}
