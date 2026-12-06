package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addLatestRevisionToEnvironmentsTable(ctx context.Context) error {
	return schema.Alter(ctx, "environments", func(table *schema.Blueprint) {
		table.String("latest_revision").Nullable()
	})
}
