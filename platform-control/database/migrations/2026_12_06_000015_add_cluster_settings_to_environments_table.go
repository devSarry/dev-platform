package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addClusterSettingsToEnvironmentsTable(ctx context.Context) error {
	return schema.Alter(ctx, "environments", func(table *schema.Blueprint) {
		table.JSONB("cluster_settings").Default("{}")
	})
}
