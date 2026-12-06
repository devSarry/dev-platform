package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDeploymentsTable(ctx context.Context) error {
	return schema.Create(ctx, "deployments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("environment_id").Constrained().CascadeOnDelete()
		table.String("image_repository")
		table.String("image_digest")
		table.String("source_ref").Nullable()
		table.String("commit_sha").Nullable()
		table.Text("commit_message").Nullable()
		table.String("branch").Nullable()
		table.String("trigger")
		table.BigInteger("config_generation").Default("0")
		table.String("status").Default("pending")
		table.Text("status_message").Nullable()
		table.String("git_commit").Nullable()
		table.ForeignID("triggered_by_user_id").Nullable().References("users").NullOnDelete()
		table.Timestamp("started_at")
		table.Timestamp("finished_at").Nullable()
		table.Timestamps()

		table.Index("environment_id", "created_at")
		table.Index("environment_id", "status")
	})
}
