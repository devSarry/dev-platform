package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAlertRoutesTable(ctx context.Context) error {
	return schema.Create(ctx, "alert_routes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("application_id").Constrained().CascadeOnDelete()
		table.ForeignID("channel_id").Constrained().References("notification_channels").CascadeOnDelete()
		table.Timestamps()

		table.Unique("application_id", "channel_id")
	})
}
