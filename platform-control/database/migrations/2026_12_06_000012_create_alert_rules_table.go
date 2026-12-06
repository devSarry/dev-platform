package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAlertRulesTable(ctx context.Context) error {
	return schema.Create(ctx, "alert_rules", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.ForeignID("application_id").Nullable().References("applications").CascadeOnDelete()
		table.ForeignID("environment_id").Nullable().References("environments").CascadeOnDelete()
		table.String("key")
		table.String("name")
		table.Text("expr").Nullable()
		table.Float("threshold").Default(0)
		table.String("for_duration").Default("5m")
		table.String("severity").Default("warning")
		table.Boolean("enabled").Default(true)
		table.Timestamp("muted_until").Nullable()
		table.Timestamps()
	})
}
