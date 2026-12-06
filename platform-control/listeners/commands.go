package listeners

import (
	"context"

	"go.laravel.com/queue"

	"app/events"
	"app/jobs"
)

func SyncCommandRunOnCreated(ctx context.Context, e events.CommandRunCreated) error {
	_, err := queue.Dispatch(ctx, jobs.SyncCommandRun{CommandRunID: e.CommandRunID})

	return err
}
