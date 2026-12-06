package notify

import (
	"context"
	"errors"
	"log/slog"

	"go.laravel.com/model"

	"app/models"
)

// Category is the Laravel Cloud scope a platform event belongs to.
type Category string

const (
	CategoryDeployment  Category = "deployment"
	CategoryEnvironment Category = "environment"
	CategoryResource    Category = "resource"
	CategoryAlert       Category = "alert"
)

// Event is one platform event to fan out to a tenant's channels. Deployment
// events carry whether the deployment failed so failures-only channels skip
// successes.
type Event struct {
	Category         Category
	Message          Message
	DeploymentFailed bool
}

// Dispatch sends event to every tenant channel whose categories accept it.
// One failing channel does not stop the others.
func Dispatch(ctx context.Context, channel Channel, tenantID int64, event Event) error {
	tenant, err := model.Find[models.Tenant](ctx, tenantID)
	if err != nil {
		return err
	}

	channels, err := model.Query[models.NotificationChannel]().
		WhereEq("tenant_id", tenantID).
		OrderBy("name").
		Get(ctx)
	if err != nil {
		return err
	}

	errs := []error{}
	for _, item := range channels {
		if !accepts(item.Categories.V.Normalized(), event) {
			continue
		}

		target := Target{Kind: string(item.Kind), Name: item.Name, Emails: item.Emails.V}
		if item.Kind == models.ChannelSlack && item.SecretName != nil {
			target.SecretKey = tenant.Slug + "-notifications"
			target.SecretName = *item.SecretName
		}

		if err := channel.Send(ctx, target, event.Message); err != nil {
			slog.WarnContext(ctx, "notification failed", "channel", item.Name, "error", err)
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}

func accepts(categories models.NotificationCategories, event Event) bool {
	switch event.Category {
	case CategoryDeployment:
		switch categories.Deployments {
		case "off":
			return false
		case "failures":
			return event.DeploymentFailed
		default:
			return true
		}
	case CategoryEnvironment:
		return categories.EnvironmentChanges == "on"
	case CategoryResource:
		return categories.ResourceChanges == "on"
	case CategoryAlert:
		return categories.Alerts == "on"
	default:
		return false
	}
}
