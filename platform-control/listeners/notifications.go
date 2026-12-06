package listeners

import (
	"context"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/model"

	"app/events"
	"app/models"
	"app/notify"
	"app/services"
)

func NotifyOnEnvironmentCreated(ctx context.Context, e events.EnvironmentCreated) error {
	return notifyEnvironment(ctx, e.EnvironmentID, "created")
}

func NotifyOnEnvironmentUpdated(ctx context.Context, e events.EnvironmentUpdated) error {
	if !e.Notify {
		return nil
	}

	return notifyEnvironment(ctx, e.EnvironmentID, "updated")
}

func NotifyOnEnvironmentDeleted(ctx context.Context, e events.EnvironmentDeleted) error {
	application, err := model.Find[models.Application](ctx, e.ApplicationID)
	if err != nil {
		return err
	}
	tenant, err := model.Find[models.Tenant](ctx, e.TenantID)
	if err != nil {
		return err
	}

	return sendEnvironmentNotification(ctx, tenant, application, e.Name, "deleted")
}

func notifyEnvironment(ctx context.Context, environmentID int64, verb string) error {
	environment, err := model.Find[models.Environment](ctx, environmentID)
	if err != nil {
		return err
	}
	application, err := model.Find[models.Application](ctx, environment.ApplicationID)
	if err != nil {
		return err
	}
	tenant, err := model.Find[models.Tenant](ctx, application.TenantID)
	if err != nil {
		return err
	}

	return sendEnvironmentNotification(ctx, tenant, application, environment.Name, verb)
}

func sendEnvironmentNotification(ctx context.Context, tenant models.Tenant, application models.Application, environment, verb string) error {
	label := application.Slug + " · " + environment

	return notify.Dispatch(ctx, services.From(ctx).Notify, tenant.ID, notify.Event{
		Category: notify.CategoryEnvironment,
		Message: notify.Message{
			Title: label + ": environment " + verb,
			Body:  tenant.Slug + " · " + label + " was " + verb + ".",
			URL: strings.TrimRight(config.From(ctx).App.URL, "/") +
				"/tenants/" + tenant.Slug + "/apps/" + application.Slug + "/envs/" + environment,
		},
	})
}
