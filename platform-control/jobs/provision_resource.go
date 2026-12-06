package jobs

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/alerts"
	"app/events"
	"app/models"
	"app/notify"
	"app/provisioning"
	"app/services"
)

const (
	ResourceProvision = "provision"
	ResourceRotate    = "rotate"
	ResourceDetach    = "detach"
)

// ProvisionResource attaches, rotates or detaches one managed resource. Each
// attempt stores the credentials the provisioner returns, because provisioning
// re-issues them even when the resource already exists.
type ProvisionResource struct {
	ResourceID int64
	Action     string
}

func (ProvisionResource) JobOptions() queue.Options {
	return queue.Options{
		RetryFor:  10 * time.Minute,
		MaxErrors: 5,
		Timeout:   2 * time.Minute,
	}
}

func (j ProvisionResource) Handle(ctx context.Context) error {
	resource, err := model.Find[models.EnvironmentResource](ctx, j.ResourceID)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return queue.Delete()
	case err != nil:
		return err
	}

	tenant, application, environment, err := resourceScope(ctx, resource)
	if err != nil {
		return err
	}

	provisioner, err := provisionerFor(services.From(ctx).Provisioners, resource.Kind)
	if err != nil {
		return j.fail(ctx, resource, tenant, application, environment, err)
	}

	request := provisioning.Request{
		Tenant:      tenant.Slug,
		App:         application.Slug,
		Environment: environment.Name,
		Namespace:   environment.Namespace(),
		Tier:        string(environment.Tier),
	}

	if j.Action == ResourceDetach {
		return j.detach(ctx, resource, tenant, application, environment, provisioner, request)
	}

	provisioned, err := j.provision(ctx, provisioner, request)
	if err != nil {
		return j.fail(ctx, resource, tenant, application, environment, err)
	}

	key := tenant.Slug + "-" + application.Slug + "-" + environment.Name
	if err := services.From(ctx).Secrets.Put(ctx, key, provisioned.Secrets); err != nil {
		return j.fail(ctx, resource, tenant, application, environment, err)
	}

	git := services.From(ctx).GitOps
	if len(provisioned.Manifests) > 0 && git.Enabled() {
		if _, err := git.PutPlatformResourceManifests(ctx, provisioned.Manifests); err != nil {
			return j.fail(ctx, resource, tenant, application, environment, err)
		}
	}

	secretNames := make([]string, 0, len(provisioned.Secrets))
	for name := range provisioned.Secrets {
		secretNames = append(secretNames, name)
	}

	if err := model.Update(ctx, &resource, db.Values{
		"status":       string(models.ResourceReady),
		"summary":      db.NewJSON(provisioned.Summary),
		"env":          db.NewJSON(provisioned.Env),
		"secret_names": db.NewJSON(secretNames),
		"error":        nil,
	}); err != nil {
		return err
	}

	if err := j.rerender(ctx, &environment); err != nil {
		return err
	}

	j.notify(ctx, tenant, application, environment, j.successTitle(resource.Kind, application.Slug, environment.Name), resource.Kind)

	return nil
}

func (j ProvisionResource) provision(ctx context.Context, provisioner provisioning.Provisioner, request provisioning.Request) (provisioning.Provisioned, error) {
	if j.Action == ResourceRotate {
		return provisioner.Rotate(ctx, request)
	}

	return provisioner.Provision(ctx, request)
}

func (j ProvisionResource) detach(ctx context.Context, resource models.EnvironmentResource, tenant models.Tenant, application models.Application, environment models.Environment, provisioner provisioning.Provisioner, request provisioning.Request) error {
	if err := provisioner.Deprovision(ctx, request); err != nil {
		return j.fail(ctx, resource, tenant, application, environment, err)
	}

	key := request.Tenant + "-" + request.App + "-" + request.Environment
	if names := resource.SecretNames.V; len(names) > 0 {
		if err := services.From(ctx).Secrets.Delete(ctx, key, names...); err != nil {
			return j.fail(ctx, resource, tenant, application, environment, err)
		}
	}

	git := services.From(ctx).GitOps
	if git.Enabled() {
		path := provisioning.ManifestPath(request, provisioning.Kind(resource.Kind))
		if path != "" {
			if _, err := git.DeletePlatformResourceManifests(ctx, []string{path}); err != nil {
				return j.fail(ctx, resource, tenant, application, environment, err)
			}
		}
	}

	if err := model.Delete(ctx, &resource); err != nil {
		return err
	}

	// The environment is gone from the render input now, so this only removes
	// the stored settings rows; a later attach recreates them with defaults.
	if err := alerts.RemoveResourceDefaults(ctx, environment.ID, resource.Kind); err != nil {
		slog.WarnContext(ctx, "could not remove resource alert rules", "environment", environment.ID, "kind", resource.Kind, "error", err)
	}

	if err := j.rerender(ctx, &environment); err != nil {
		return err
	}

	title := resourceLabel(resource.Kind) + " detached from " + application.Slug + " · " + environment.Name
	j.notify(ctx, tenant, application, environment, title, resource.Kind)

	return nil
}

func (j ProvisionResource) rerender(ctx context.Context, environment *models.Environment) error {
	if err := model.Update(ctx, environment, db.Values{"secrets_generation": environment.SecretsGeneration + 1}); err != nil {
		return err
	}

	return event.Dispatch(ctx, events.EnvironmentUpdated{EnvironmentID: environment.ID})
}

func (j ProvisionResource) fail(ctx context.Context, resource models.EnvironmentResource, tenant models.Tenant, application models.Application, environment models.Environment, cause error) error {
	message := cause.Error()
	_, err := db.Table("environment_resources").
		WhereEq("id", resource.ID).
		Update(ctx, db.Values{
			"status": string(models.ResourceFailed),
			"error":  message,
		})
	if err != nil {
		return err
	}

	if resource.Status != models.ResourceFailed {
		title := resourceLabel(resource.Kind) + " " + j.failureAction() + " failed: " + redactCredentials(message)
		j.notify(ctx, tenant, application, environment, title, resource.Kind)
	}

	return cause
}

func (j ProvisionResource) failureAction() string {
	switch j.Action {
	case ResourceRotate:
		return "credential rotation"
	case ResourceDetach:
		return "detach"
	default:
		return "provisioning"
	}
}

func (j ProvisionResource) successTitle(kind models.ResourceKind, app, environment string) string {
	if j.Action == ResourceRotate {
		return resourceLabel(kind) + " credentials rotated"
	}

	return resourceLabel(kind) + " attached to " + app + " · " + environment
}

func (j ProvisionResource) notify(ctx context.Context, tenant models.Tenant, application models.Application, environment models.Environment, title string, kind models.ResourceKind) {
	label := strings.ToLower(resourceLabel(kind))
	body := tenant.Slug + " · " + label + " was attached to " + application.Slug + " · " + environment.Name + ". The app redeploys with the new connection variables."
	switch j.Action {
	case ResourceRotate:
		body = tenant.Slug + " · new " + label + " credentials are live in " + application.Slug + " · " + environment.Name + "."
	case ResourceDetach:
		body = tenant.Slug + " · " + label + " was detached from " + application.Slug + " · " + environment.Name + ". The app redeploys without it."
	}

	err := notify.Dispatch(ctx, services.From(ctx).Notify, tenant.ID, notify.Event{
		Category: notify.CategoryResource,
		Message: notify.Message{
			Title: title,
			Body:  body,
			URL: strings.TrimRight(config.From(ctx).App.URL, "/") +
				"/tenants/" + tenant.Slug + "/apps/" + application.Slug + "/envs/" + environment.Name,
		},
	})
	if err != nil {
		slog.WarnContext(ctx, "resource notification failed", "tenant", tenant.Slug, "kind", kind, "error", err)
	}
}

func resourceLabel(kind models.ResourceKind) string {
	switch kind {
	case models.ResourceDatabase:
		return "Database"
	case models.ResourceCache:
		return "Cache"
	case models.ResourceBucket:
		return "Bucket"
	case models.ResourceEmail:
		return "Email"
	default:
		return "Resource"
	}
}

var credentialPattern = regexp.MustCompile(`(//[^:/@\s]+):[^@\s]+@`)

// redactCredentials keeps passwords that a driver may echo out of a failure
// notification. Webhook and SMTP values never travel through this path.
func redactCredentials(message string) string {
	return credentialPattern.ReplaceAllString(message, "$1:***@")
}

func resourceScope(ctx context.Context, resource models.EnvironmentResource) (models.Tenant, models.Application, models.Environment, error) {
	environment, err := model.Find[models.Environment](ctx, resource.EnvironmentID)
	if err != nil {
		return models.Tenant{}, models.Application{}, models.Environment{}, err
	}

	application, err := model.Find[models.Application](ctx, environment.ApplicationID)
	if err != nil {
		return models.Tenant{}, models.Application{}, models.Environment{}, err
	}

	tenant, err := model.Find[models.Tenant](ctx, application.TenantID)
	if err != nil {
		return models.Tenant{}, models.Application{}, models.Environment{}, err
	}

	environment.Application = &application
	application.Tenant = &tenant

	return tenant, application, environment, nil
}

func provisionerFor(set provisioning.Set, kind models.ResourceKind) (provisioning.Provisioner, error) {
	switch kind {
	case models.ResourceDatabase:
		return set.Database, nil
	case models.ResourceCache:
		return set.Cache, nil
	case models.ResourceBucket:
		return set.Bucket, nil
	case models.ResourceEmail:
		return set.Email, nil
	default:
		return nil, fmt.Errorf("provisioning: unsupported resource kind %q", kind)
	}
}
