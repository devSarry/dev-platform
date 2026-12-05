package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAuditEventsTable(ctx context.Context) error {
	return schema.Create(ctx, "audit_events", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("actor_user_id").Nullable().References("users").NullOnDelete()
		table.String("actor_external_id")
		table.String("actor_email")
		table.ForeignID("tenant_id").Nullable().References("tenants").NullOnDelete()
		table.String("action")
		table.String("subject_type")
		table.BigInteger("subject_id").Nullable()
		table.JSONB("metadata").Default("{}")
		table.Timestamp("created_at")

		table.Index("tenant_id", "created_at")
	})
}
