package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSecretVersionsTable(ctx context.Context) error {
	return schema.Create(ctx, "secret_versions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("environment_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.Integer("version").Default(1)
		table.ForeignID("updated_by_user_id").Nullable().References("users").NullOnDelete()
		table.Timestamps()

		table.Unique("environment_id", "name")
	})
}
