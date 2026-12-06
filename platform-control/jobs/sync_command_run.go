package jobs

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/queue"

	"app/commandruns"
)

// SyncCommandRun commits a pending command run to the tenant deploy repository.
type SyncCommandRun struct {
	CommandRunID int64
}

func (SyncCommandRun) JobOptions() queue.Options {
	return queue.Options{
		Tries:   3,
		Backoff: []time.Duration{5 * time.Second, 30 * time.Second},
		Timeout: 2 * time.Minute,
	}
}

func (j SyncCommandRun) Handle(ctx context.Context) error {
	err := commandruns.Sync(ctx, j.CommandRunID)
	if db.IsNotFound(err) {
		return queue.Delete()
	}

	return err
}
