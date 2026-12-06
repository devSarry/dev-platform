package envsecrets

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/events"
	"app/models"
	"app/services"
)

type StoreSecret struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

func (f *StoreSecret) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(253), rule.Regex(`^[A-Z][A-Z0-9_]*$`)),
		rule.Field(&f.Value, rule.Required, rule.Max(65536)),
	)
}

type UpdateSecret struct {
	Value string `json:"value"`
}

func (f *UpdateSecret) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Value, rule.Required, rule.Max(65536)))
}

// Store adds a secret name to the application settings and writes its value
// for this environment.
func Store(r *web.Request) *web.Response {
	tenant, application, environment, err := environmentScope(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageEnvironmentSecrets(tenant, environment)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreSecret]()
	if err != nil {
		return web.Fail(err)
	}

	settings := application.Settings.V
	if !contains(settings.Env.Secrets, form.Name) {
		settings.Env.Secrets = append(settings.Env.Secrets, form.Name)
		if err := model.Update(r, &application, db.Values{
			"settings":         db.NewJSON(settings),
			"settings_version": application.SettingsVersion + 1,
		}); err != nil {
			return web.Fail(err)
		}

		if err := models.RecordAudit(r, models.CurrentUser(r), &tenant.ID, "application.settings_updated", "application", &application.ID, map[string]any{
			"settings_version": application.SettingsVersion,
		}); err != nil {
			return web.Fail(err)
		}

		if err := event.Dispatch(r, events.ApplicationSettingsUpdated{ApplicationID: application.ID}); err != nil {
			return web.Fail(err)
		}
	}

	if err := storeValue(r, tenant, application, environment, form.Name, form.Value); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("environments.variables", "tenant", tenant.Slug, "app", application.Slug, "env", environment.Name).
		With("status", "Secret "+form.Name+" saved. The change takes effect immediately.")
}

// Update sets or rotates a secret that the application already requests.
func Update(r *web.Request) *web.Response {
	tenant, application, environment, err := environmentScope(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageEnvironmentSecrets(tenant, environment)); err != nil {
		return web.Fail(err)
	}

	name := r.PathValue("secret")
	if !contains(application.Settings.V.Env.Secrets, name) {
		return web.Invalid("value", "Add this secret to the application before setting a value.")
	}

	form, err := r.Validate[UpdateSecret]()
	if err != nil {
		return web.Fail(err)
	}

	existing, err := services.From(r).Secrets.Names(r, secretKey(tenant, application, environment))
	if err != nil {
		return web.Fail(err)
	}
	_, hadValue := existing[name]

	if err := storeValue(r, tenant, application, environment, name, form.Value); err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(r, events.EnvironmentUpdated{EnvironmentID: environment.ID}); err != nil {
		return web.Fail(err)
	}

	action := "Secret " + name + " rotated."
	if !hadValue {
		action = "Secret " + name + " saved. The change takes effect immediately."
	}

	return web.RedirectRoute("environments.variables", "tenant", tenant.Slug, "app", application.Slug, "env", environment.Name).
		With("status", action)
}

func Destroy(r *web.Request) *web.Response {
	tenant, application, environment, err := environmentScope(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageEnvironmentSecrets(tenant, environment)); err != nil {
		return web.Fail(err)
	}

	name := r.PathValue("secret")
	if !contains(application.Settings.V.Env.Secrets, name) {
		return web.Invalid("value", "This application does not request that secret.")
	}

	if err := services.From(r).Secrets.Delete(r, secretKey(tenant, application, environment), name); err != nil {
		return web.Fail(err)
	}

	if err := bumpGeneration(r, &environment); err != nil {
		return web.Fail(err)
	}

	if err := models.RecordAudit(r, models.CurrentUser(r), &tenant.ID, "secret.deleted", "secret", &environment.ID, map[string]any{
		"name": name,
	}); err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(r, events.EnvironmentUpdated{EnvironmentID: environment.ID}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("environments.variables", "tenant", tenant.Slug, "app", application.Slug, "env", environment.Name).
		With("status", "Secret "+name+" deleted. The app now shows it as missing.")
}

func storeValue(r *web.Request, tenant models.Tenant, application models.Application, environment models.Environment, name, value string) error {
	ctx := r
	if err := services.From(r).Secrets.Put(ctx, secretKey(tenant, application, environment), map[string]string{name: value}); err != nil {
		return err
	}

	user := models.CurrentUser(r)
	record, created, err := model.FirstOrCreate[models.SecretVersion](ctx,
		db.Values{"environment_id": environment.ID, "name": name},
		db.Values{"version": 1, "updated_by_user_id": user.ID},
	)
	if err != nil {
		return err
	}
	if !created {
		next := record.Version + 1
		if err := model.Update(ctx, &record, db.Values{
			"version":            next,
			"updated_by_user_id": user.ID,
		}); err != nil {
			return err
		}
		record.Version = next
	}

	if err := bumpGeneration(r, &environment); err != nil {
		return err
	}

	action := "secret.rotated"
	if created {
		action = "secret.set"
	}

	return models.RecordAudit(r, user, &tenant.ID, action, "secret", &environment.ID, map[string]any{
		"name":    name,
		"version": record.Version,
	})
}

func bumpGeneration(r *web.Request, environment *models.Environment) error {
	return model.Update(r, environment, db.Values{"secrets_generation": environment.SecretsGeneration + 1})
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

func secretKey(tenant models.Tenant, application models.Application, environment models.Environment) string {
	return tenant.Slug + "-" + application.Slug + "-" + environment.Name
}

func contains(names []string, name string) bool {
	for _, candidate := range names {
		if candidate == name {
			return true
		}
	}

	return false
}
