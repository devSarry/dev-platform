package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCommandRunsTable(ctx context.Context) error {
	return schema.Create(ctx, "command_runs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("environment_id").Constrained().CascadeOnDelete()
		table.Text("command")
		table.JSON("args")
		table.String("process").Default("web")
		table.String("image")
		table.String("status").Default("pending")
		table.Integer("exit_code").Nullable()
		table.Timestamp("started_at").Nullable()
		table.Timestamp("finished_at").Nullable()
		table.String("git_commit").Nullable()
		table.ForeignID("triggered_by_user_id").Nullable().References("users").NullOnDelete()
		table.Timestamps()

		table.Index("environment_id", "created_at")
		table.Index("environment_id", "status")
	})
}
