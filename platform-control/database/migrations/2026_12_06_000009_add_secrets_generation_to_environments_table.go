package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addSecretsGenerationToEnvironmentsTable(ctx context.Context) error {
	return schema.Alter(ctx, "environments", func(table *schema.Blueprint) {
		table.Integer("secrets_generation").Default(0)
	})
}
