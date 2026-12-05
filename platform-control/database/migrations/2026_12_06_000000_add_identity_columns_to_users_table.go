package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addIdentityColumnsToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("external_id").Nullable().Unique()
		table.String("provider").Default("local")
		table.JSONB("groups").Default("[]")
		table.String("password").Nullable().Change()
	})
}
