package jobs

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/queue"

	"app/deployments"
)

// Deploy commits a deployment's image to the tenant's deploy repository.
type Deploy struct {
	DeploymentID int64
}

func (Deploy) JobOptions() queue.Options {
	return queue.Options{
		Tries:   3,
		Backoff: []time.Duration{5 * time.Second, 30 * time.Second},
		Timeout: 2 * time.Minute,
	}
}

func (j Deploy) Handle(ctx context.Context) error {
	err := deployments.SyncDeployment(ctx, j.DeploymentID)
	if db.IsNotFound(err) {
		return queue.Delete()
	}

	return err
}
