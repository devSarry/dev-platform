package listeners

import (
	"context"
	"database/sql"
	"errors"

	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/events"
	"app/jobs"
	"app/models"
)

func SyncTenantOnTenantCreated(ctx context.Context, e events.TenantCreated) error {
	return queueTenantSync(ctx, e.TenantID, "tenant-created")
}

func SyncTenantOnApplicationCreated(ctx context.Context, e events.ApplicationCreated) error {
	return queueApplicationSync(ctx, e.ApplicationID, "application-created")
}

func SyncTenantOnApplicationSettingsUpdated(ctx context.Context, e events.ApplicationSettingsUpdated) error {
	return queueApplicationSync(ctx, e.ApplicationID, "application-settings-updated")
}

func SyncTenantOnEnvironmentCreated(ctx context.Context, e events.EnvironmentCreated) error {
	return queueEnvironmentSync(ctx, e.EnvironmentID, "environment-created")
}

func SyncTenantOnEnvironmentUpdated(ctx context.Context, e events.EnvironmentUpdated) error {
	return queueEnvironmentSync(ctx, e.EnvironmentID, "environment-updated")
}

func SyncTenantOnEnvironmentDeleted(ctx context.Context, e events.EnvironmentDeleted) error {
	return queueTenantSync(ctx, e.TenantID, "environment-deleted")
}

func ProvisionResourceOnResourceRequested(ctx context.Context, e events.ResourceRequested) error {
	_, err := queue.Dispatch(ctx, jobs.ProvisionResource{ResourceID: e.ResourceID, Action: e.Action})

	return err
}

func queueTenantSync(ctx context.Context, tenantID int64, reason string) error {
	_, err := queue.Dispatch(ctx, jobs.SyncTenant{TenantID: tenantID, Reason: reason})

	return err
}

func queueApplicationSync(ctx context.Context, applicationID int64, reason string) error {
	application, err := model.Find[models.Application](ctx, applicationID)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil
	case err != nil:
		return err
	}

	return queueTenantSync(ctx, application.TenantID, reason)
}

func queueEnvironmentSync(ctx context.Context, environmentID int64, reason string) error {
	environment, err := model.Find[models.Environment](ctx, environmentID)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil
	case err != nil:
		return err
	}

	return queueApplicationSync(ctx, environment.ApplicationID, reason)
}
