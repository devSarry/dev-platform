package envvariables

import (
	"sort"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/events"
	"app/models"
	"app/services"
)

type EnvVar struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

func (e *EnvVar) Rules() validation.Rules {
	return validation.For(e,
		rule.Field(&e.Key, rule.Required, rule.Max(253), rule.Regex(`^[A-Za-z_][A-Za-z0-9_]*$`)),
		rule.Field(&e.Value, rule.Max(4000)),
	)
}

type UpdateVariables struct {
	Env []EnvVar `json:"env"`
}

type secretView struct {
	Name      string     `json:"name"`
	Set       bool       `json:"set"`
	UpdatedAt *time.Time `json:"updated_at"`
	UpdatedBy string     `json:"updated_by"`
}

func Index(r *web.Request) *web.Response {
	tenant, application, environment, err := environmentScope(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewTenant(tenant)); err != nil {
		return web.Fail(err)
	}

	names, err := services.From(r).Secrets.Names(r, secretKey(tenant, application, environment))
	if err != nil {
		return web.Fail(err)
	}

	versions, err := versionViews(r, environment.ID)
	if err != nil {
		return web.Fail(err)
	}

	requested := append([]string(nil), application.Settings.V.Env.Secrets...)
	sort.Strings(requested)

	secrets := make([]secretView, 0, len(requested))
	for _, name := range requested {
		updatedAt, set := names[name]
		row := secretView{Name: name, Set: set}
		if set {
			row.UpdatedAt = &updatedAt
			if version, ok := versions[name]; ok {
				row.UpdatedAt = version.updatedAt
				row.UpdatedBy = version.updatedBy
			}
		}
		secrets = append(secrets, row)
	}

	return inertia.Render("environments/Settings", inertia.Props{
		"tenant":      tenantView{Slug: tenant.Slug, Name: tenant.Name},
		"application": newApplicationView(application),
		"environment": newEnvironmentView(environment),
		"section":     "variables",
		"variables":   variableViews(environment),
		"secrets":     secrets,
		"can_manage":  models.CurrentUser(r).CanManageSecrets(tenant, environment),
	})
}

func Update(r *web.Request) *web.Response {
	tenant, application, environment, err := environmentScope(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageEnvironmentSecrets(tenant, environment)); err != nil {
		return web.Fail(err)
	}

	var form UpdateVariables
	if err := r.ValidateInto(&form, rule.Field(&form.Env, rule.Max(100))); err != nil {
		return web.Fail(err)
	}

	env := make(map[string]string, len(form.Env))
	for _, variable := range form.Env {
		env[variable.Key] = variable.Value
	}

	if err := model.Update(r, &environment, db.Values{"env": db.NewJSON(env)}); err != nil {
		return web.Fail(err)
	}

	if err := models.RecordAudit(r, models.CurrentUser(r), &tenant.ID, "environment.updated", "environment", &environment.ID, map[string]any{
		"application_id": application.ID,
		"name":           environment.Name,
		"tier":           string(environment.Tier),
	}); err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(r, events.EnvironmentUpdated{EnvironmentID: environment.ID}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("environments.variables", "tenant", tenant.Slug, "app", application.Slug, "env", environment.Name).
		With("status", "Environment variables saved.")
}

type versionView struct {
	updatedAt *time.Time
	updatedBy string
}

func versionViews(r *web.Request, environmentID int64) (map[string]versionView, error) {
	versions, err := model.Query[models.SecretVersion]().
		WhereEq("environment_id", environmentID).
		With("updated_by").
		Get(r)
	if err != nil {
		return nil, err
	}

	result := make(map[string]versionView, len(versions))
	for _, version := range versions {
		updated := version.UpdatedAt
		by := ""
		if version.UpdatedBy != nil {
			by = version.UpdatedBy.Name
		}
		result[version.Name] = versionView{updatedAt: &updated, updatedBy: by}
	}

	return result, nil
}

func variableViews(environment models.Environment) []EnvVar {
	variables := make([]EnvVar, 0, len(environment.Env.V))
	for key, value := range environment.Env.V {
		variables = append(variables, EnvVar{Key: key, Value: value})
	}
	sort.Slice(variables, func(i, j int) bool { return variables[i].Key < variables[j].Key })

	return variables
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

type tenantView struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}

type applicationView struct {
	Slug          string  `json:"slug"`
	Name          string  `json:"name"`
	Runtime       string  `json:"runtime"`
	RepositoryURL *string `json:"repository_url"`
}

func newApplicationView(application models.Application) applicationView {
	return applicationView{
		Slug:          application.Slug,
		Name:          application.Name,
		Runtime:       string(application.Runtime),
		RepositoryURL: application.RepositoryURL,
	}
}

type environmentView struct {
	Name              string `json:"name"`
	Tier              string `json:"tier"`
	Cluster           string `json:"cluster"`
	DeployTrigger     string `json:"deploy_trigger"`
	ScaleToZero       *bool  `json:"scale_to_zero"`
	Status            string `json:"status"`
	SecretsGeneration int    `json:"secrets_generation"`
}

func newEnvironmentView(environment models.Environment) environmentView {
	return environmentView{
		Name:              environment.Name,
		Tier:              string(environment.Tier),
		Cluster:           environment.Cluster,
		DeployTrigger:     string(environment.DeployTrigger),
		ScaleToZero:       environment.ScaleToZero,
		Status:            string(environment.Status),
		SecretsGeneration: environment.SecretsGeneration,
	}
}
