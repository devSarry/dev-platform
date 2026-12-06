package jobs

import (
	"context"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/commandruns"
	"app/deployments"
	"app/models"
)

// CollectStatus reads Flux and Knative status for every environment and
// records what the portal shows.
type CollectStatus struct{}

func (CollectStatus) JobOptions() queue.Options {
	return queue.Options{Timeout: 2 * time.Minute}
}

func (CollectStatus) Handle(ctx context.Context) error {
	environmentIDs, err := model.Query[models.Environment]().OrderBy("id").Pluck[int64](ctx, "id")
	if err != nil {
		return err
	}

	for _, environmentID := range environmentIDs {
		if err := deployments.CollectEnvironmentStatus(ctx, environmentID); err != nil {
			return err
		}
		if err := commandruns.CollectEnvironment(ctx, environmentID); err != nil {
			return err
		}
	}

	return nil
}
