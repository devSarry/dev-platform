package commands

import (
	"context"

	"go.laravel.com/console"

	"app/jobs"
)

// CollectStatus refreshes every environment's deployment status.
type CollectStatus struct{}

func (*CollectStatus) Name() string        { return "platform:collect-status" }
func (*CollectStatus) Description() string { return "Refresh environment status from Flux and Knative" }

func (*CollectStatus) Run(ctx context.Context, _ *console.Console) error {
	return (jobs.CollectStatus{}).Handle(ctx)
}
