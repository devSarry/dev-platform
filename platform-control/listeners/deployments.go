package listeners

import (
	"context"

	"go.laravel.com/queue"

	"app/events"
	"app/jobs"
)

// DeployOnDeploymentCreated queues the deploy job that commits an image.
func DeployOnDeploymentCreated(ctx context.Context, e events.DeploymentCreated) error {
	_, err := queue.Dispatch(ctx, jobs.Deploy{DeploymentID: e.DeploymentID})

	return err
}
