package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createGroupMappingsTable(ctx context.Context) error {
	return schema.Create(ctx, "group_mappings", func(table *schema.Blueprint) {
		table.ID()
		table.String("provider")
		table.String("external_id")
		table.String("group_name")

		table.Unique("provider", "external_id")
	})
}
