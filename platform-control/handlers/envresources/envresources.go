package envresources

import (
	"sort"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/events"
	"app/jobs"
	"app/models"
)

type NewResource struct {
	Kind string `json:"kind"`
}

type ResourceEnvVar struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type ResourceView struct {
	ID          int64             `json:"id"`
	Kind        string            `json:"kind"`
	Status      string            `json:"status"`
	Error       *string           `json:"error"`
	Summary     map[string]string `json:"summary"`
	Env         []ResourceEnvVar  `json:"env"`
	SecretNames []string          `json:"secret_names"`
}

// Views builds the portal payload for resources. It never includes secret
// values, only their names.
func Views(resources []models.EnvironmentResource) []ResourceView {
	views := make([]ResourceView, 0, len(resources))
	for _, resource := range resources {
		env := make([]ResourceEnvVar, 0, len(resource.Env.V))
		for name, value := range resource.Env.V {
			env = append(env, ResourceEnvVar{Name: name, Value: value})
		}
		sort.Slice(env, func(i, j int) bool { return env[i].Name < env[j].Name })

		secrets := append([]string(nil), resource.SecretNames.V...)
		sort.Strings(secrets)

		views = append(views, ResourceView{
			ID:          resource.ID,
			Kind:        string(resource.Kind),
			Status:      string(resource.Status),
			Error:       resource.Error,
			Summary:     resource.Summary.V,
			Env:         env,
			SecretNames: secrets,
		})
	}

	sort.SliceStable(views, func(i, j int) bool {
		return models.ResourceKind(views[i].Kind).Order() < models.ResourceKind(views[j].Kind).Order()
	})

	return views
}

func Store(r *web.Request) *web.Response {
	tenant, application, environment, err := environmentScope(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageEnvironments(tenant)); err != nil {
		return web.Fail(err)
	}

	var form NewResource
	if err := r.ValidateInto(&form, rule.Field(&form.Kind,
		rule.Required,
		rule.In(string(models.ResourceDatabase), string(models.ResourceCache), string(models.ResourceBucket), string(models.ResourceEmail)),
		model.Unique[models.EnvironmentResource]().Where("environment_id", environment.ID),
	)); err != nil {
		return web.Fail(err)
	}

	resource := models.EnvironmentResource{
		EnvironmentID: environment.ID,
		Kind:          models.ResourceKind(form.Kind),
		Status:        models.ResourceProvisioning,
	}
	if err := model.Create(r, &resource); err != nil {
		return web.Fail(err)
	}

	if err := models.RecordAudit(r, models.CurrentUser(r), &tenant.ID, "resource.attached", "resource", &resource.ID, map[string]any{
		"environment_id": environment.ID,
		"kind":           string(resource.Kind),
	}); err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(r, events.ResourceRequested{ResourceID: resource.ID, Action: jobs.ResourceProvision}); err != nil {
		return web.Fail(err)
	}

	return redirectToEnvironment(tenant, application, environment).
		With("status", "Adding "+string(resource.Kind)+". It applies immediately once ready.")
}

// Update rotates the credentials of an attached resource.
func Update(r *web.Request) *web.Response {
	tenant, application, environment, err := environmentScope(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageEnvironmentSecrets(tenant, environment)); err != nil {
		return web.Fail(err)
	}

	resource, err := resourceFromRoute(r, environment)
	if err != nil {
		return web.Fail(err)
	}
	if resource.Status == models.ResourceDetaching {
		return web.Invalid("resource", "This resource is being detached.")
	}

	if err := model.Update(r, &resource, db.Values{
		"status": string(models.ResourceProvisioning),
		"error":  nil,
	}); err != nil {
		return web.Fail(err)
	}

	if err := models.RecordAudit(r, models.CurrentUser(r), &tenant.ID, "resource.rotated", "resource", &resource.ID, map[string]any{
		"environment_id": environment.ID,
		"kind":           string(resource.Kind),
	}); err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(r, events.ResourceRequested{ResourceID: resource.ID, Action: jobs.ResourceRotate}); err != nil {
		return web.Fail(err)
	}

	return redirectToEnvironment(tenant, application, environment).
		With("status", "Rotating "+string(resource.Kind)+" credentials. The app redeploys when the new revision rolls.")
}

func Destroy(r *web.Request) *web.Response {
	tenant, application, environment, err := environmentScope(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageEnvironments(tenant)); err != nil {
		return web.Fail(err)
	}

	resource, err := resourceFromRoute(r, environment)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &resource, db.Values{
		"status": string(models.ResourceDetaching),
		"error":  nil,
	}); err != nil {
		return web.Fail(err)
	}

	if err := models.RecordAudit(r, models.CurrentUser(r), &tenant.ID, "resource.detached", "resource", &resource.ID, map[string]any{
		"environment_id": environment.ID,
		"kind":           string(resource.Kind),
	}); err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(r, events.ResourceRequested{ResourceID: resource.ID, Action: jobs.ResourceDetach}); err != nil {
		return web.Fail(err)
	}

	return redirectToEnvironment(tenant, application, environment).
		With("status", "Detaching "+string(resource.Kind)+". The app redeploys without it.")
}

func resourceFromRoute(r *web.Request, environment models.Environment) (models.EnvironmentResource, error) {
	return model.Related[models.EnvironmentResource](&environment, "resources").FromRoute(r, "resource")
}

func redirectToEnvironment(tenant models.Tenant, application models.Application, environment models.Environment) *web.Response {
	return web.RedirectRoute("environments.show", "tenant", tenant.Slug, "app", application.Slug, "env", environment.Name)
}

func environmentScope(r *web.Request) (models.Tenant, models.Application, models.Environment, error) {
	tenant, err := model.FromRoute[models.Tenant](r, "tenant")
	if err != nil {
		return tenant, models.Application{}, models.Environment{}, err
	}

	application, err := model.Related[models.Application](&tenant, "applications").FromRoute(r, "app")
	if err != nil {
		return tenant, application, models.Environment{}, err
	}

	environment, err := model.Related[models.Environment](&application, "environments").FromRoute(r, "env")

	return tenant, application, environment, err
}
