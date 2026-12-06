package actions

import (
	"context"

	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

// RerenderTenant queues a GitOps render for every environment of a tenant.
// Channel changes affect every app, so they use this; rule changes use
// RerenderApplication.
func RerenderTenant(ctx context.Context, tenantID int64) error {
	applications, err := model.Query[models.Application]().
		WhereEq("tenant_id", tenantID).
		Pluck[int64](ctx, "id")
	if err != nil {
		return err
	}

	for _, applicationID := range applications {
		if err := RerenderApplication(ctx, applicationID); err != nil {
			return err
		}
	}

	return nil
}

// RerenderApplication queues a GitOps render for each environment of an app.
func RerenderApplication(ctx context.Context, applicationID int64) error {
	environmentIDs, err := model.Query[models.Environment]().
		WhereEq("application_id", applicationID).
		Pluck[int64](ctx, "id")
	if err != nil {
		return err
	}

	for _, environmentID := range environmentIDs {
		if err := event.Dispatch(ctx, events.EnvironmentUpdated{EnvironmentID: environmentID}); err != nil {
			return err
		}
	}

	return nil
}
