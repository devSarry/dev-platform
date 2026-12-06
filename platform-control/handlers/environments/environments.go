package environments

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
	"app/handlers/clustersettings"
	deploymentdata "app/handlers/deployments"
	"app/handlers/envresources"
	"app/models"
	"app/renderer"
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

type NewEnvironment struct {
	Name          string   `json:"name" transform:"lowercase"`
	DeployTrigger string   `json:"deploy_trigger"`
	ScaleToZero   bool     `json:"scale_to_zero"`
	Env           []EnvVar `json:"env"`
}

type UpdateEnvironment struct {
	DeployTrigger string   `json:"deploy_trigger"`
	ScaleToZero   bool     `json:"scale_to_zero"`
	Env           []EnvVar `json:"env"`
}

func Create(r *web.Request) *web.Response {
	tenant, application, err := scope(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageEnvironments(tenant)); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("environments/Create", inertia.Props{
		"tenant":      newTenantView(tenant),
		"application": newApplicationView(application),
		"tiers":       tierDefaults(),
	})
}

func Store(r *web.Request) *web.Response {
	tenant, application, err := scope(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageEnvironments(tenant)); err != nil {
		return web.Fail(err)
	}

	var form NewEnvironment
	if err := r.ValidateInto(&form,
		rule.Field(&form.Name,
			rule.Required,
			rule.Max(63),
			rule.Regex(`^(dev|staging|prod|pr-[a-z0-9]+)$`),
			model.Unique[models.Environment]().Where("application_id", application.ID),
		),
		rule.Field(&form.DeployTrigger, rule.In("", "auto", "ci", "manual")),
		rule.Field(&form.Env, rule.Max(100)),
	); err != nil {
		return web.Fail(err)
	}

	tier := models.TierFor(form.Name)
	environment := models.Environment{
		ApplicationID: application.ID,
		Name:          form.Name,
		Tier:          tier,
		Cluster:       services.From(r).Platform.Cluster,
		Env:           db.NewJSON(plainEnv(form.Env)),
		DeployTrigger: models.DeployTrigger(form.DeployTrigger),
		ScaleToZero:   scaleToZero(tier, form.ScaleToZero),
	}
	if err := model.Create(r, &environment); err != nil {
		return web.Fail(err)
	}

	if err := models.RecordAudit(r, models.CurrentUser(r), &tenant.ID, "environment.created", "environment", &environment.ID, map[string]any{
		"application_id": application.ID,
		"name":           environment.Name,
		"tier":           string(environment.Tier),
	}); err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(r, events.EnvironmentCreated{EnvironmentID: environment.ID}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("environments.show", "tenant", tenant.Slug, "app", application.Slug, "env", environment.Name).
		With("status", "Environment "+environment.Name+" created.")
}

func Show(r *web.Request) *web.Response {
	tenant, application, environment, err := environmentScope(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewTenant(tenant)); err != nil {
		return web.Fail(err)
	}

	deployments, err := deploymentdata.Latest(r, application, environment.ID, 5)
	if err != nil {
		return web.Fail(err)
	}
	active, err := environment.ActiveDeployment(r)
	if err != nil {
		return web.Fail(err)
	}
	settingsChanged := active != nil && application.SettingsVersion > active.ConfigGeneration

	secretStatuses, err := secretStatuses(r, tenant, application, environment)
	if err != nil {
		return web.Fail(err)
	}

	resources, err := model.Query[models.EnvironmentResource]().
		WhereEq("environment_id", environment.ID).
		OrderBy("kind").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("environments/Show", inertia.Props{
		"tenant":            newTenantView(tenant),
		"application":       newApplicationView(application),
		"settings":          newSettingsView(application),
		"environment":       newEnvironmentView(tenant, application, environment),
		"deployments":       deploymentdata.Views(application, deployments),
		"settings_changed":  settingsChanged,
		"secret_statuses":   secretStatuses,
		"resources":         envresources.Views(resources),
		"image_placeholder": deploymentdata.Placeholder(application, services.From(r).Platform),
		"cluster": clustersettings.ViewFor(
			application, environment,
			services.From(r).Platform,
			models.CurrentUser(r).CanManageClusterSettings(tenant, environment),
		),
		"can": map[string]bool{
			"manage":           models.CurrentUser(r).CanManageEnvironments(tenant),
			"deploy":           models.CurrentUser(r).CanDeployTo(tenant, environment),
			"rotate_resources": models.CurrentUser(r).CanManageSecrets(tenant, environment),
			"manage_cluster":   models.CurrentUser(r).CanManageClusterSettings(tenant, environment),
		},
	})
}

func Edit(r *web.Request) *web.Response {
	tenant, application, environment, err := environmentScope(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageEnvironments(tenant)); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("environments/Settings", inertia.Props{
		"tenant":      newTenantView(tenant),
		"application": newApplicationView(application),
		"environment": newEnvironmentView(tenant, application, environment),
		"section":     "general",
	})
}

func SettingsDeployments(r *web.Request) *web.Response {
	return settingsSection(r, "deployments")
}

func SettingsNetwork(r *web.Request) *web.Response {
	return settingsSection(r, "network")
}

func SettingsPreview(r *web.Request) *web.Response {
	return settingsSection(r, "preview-environments")
}

func SettingsApplication(r *web.Request) *web.Response {
	return settingsSection(r, "application")
}

func settingsSection(r *web.Request, section string) *web.Response {
	tenant, application, environment, err := environmentScope(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewTenant(tenant)); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("environments/Settings", inertia.Props{
		"tenant":      newTenantView(tenant),
		"application": newApplicationView(application),
		"environment": newEnvironmentView(tenant, application, environment),
		"section":     section,
	})
}

func Update(r *web.Request) *web.Response {
	tenant, application, environment, err := environmentScope(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageEnvironments(tenant)); err != nil {
		return web.Fail(err)
	}

	var form UpdateEnvironment
	if err := r.ValidateInto(&form,
		rule.Field(&form.DeployTrigger, rule.Required, rule.In("auto", "ci", "manual")),
		rule.Field(&form.Env, rule.Max(100)),
	); err != nil {
		return web.Fail(err)
	}

	values := db.Values{
		"deploy_trigger": form.DeployTrigger,
		"scale_to_zero":  scaleToZero(environment.Tier, form.ScaleToZero),
	}
	if form.Env != nil {
		values["env"] = db.NewJSON(plainEnv(form.Env))
	}

	if err := model.Update(r, &environment, values); err != nil {
		return web.Fail(err)
	}

	if err := models.RecordAudit(r, models.CurrentUser(r), &tenant.ID, "environment.updated", "environment", &environment.ID, map[string]any{
		"application_id": application.ID,
		"name":           environment.Name,
		"tier":           string(environment.Tier),
	}); err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(r, events.EnvironmentUpdated{EnvironmentID: environment.ID, Notify: true}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("environments.show", "tenant", tenant.Slug, "app", application.Slug, "env", environment.Name).
		With("status", "Environment "+environment.Name+" saved.")
}

func Destroy(r *web.Request) *web.Response {
	tenant, application, environment, err := environmentScope(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageEnvironments(tenant)); err != nil {
		return web.Fail(err)
	}

	attached, err := model.Query[models.EnvironmentResource]().WhereEq("environment_id", environment.ID).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if attached > 0 {
		return web.Invalid("environment", "Detach this environment's resources first, so their data and credentials are removed.")
	}

	if names := application.Settings.V.Env.Secrets; len(names) > 0 {
		if err := services.From(r).Secrets.Delete(r, tenant.Slug+"-"+application.Slug+"-"+environment.Name, names...); err != nil {
			return web.Fail(err)
		}
	}

	if err := model.Delete(r, &environment); err != nil {
		return web.Fail(err)
	}

	if err := models.RecordAudit(r, models.CurrentUser(r), &tenant.ID, "environment.deleted", "environment", &environment.ID, map[string]any{
		"application_id": application.ID,
		"name":           environment.Name,
		"tier":           string(environment.Tier),
	}); err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(r, events.EnvironmentDeleted{
		TenantID:      tenant.ID,
		ApplicationID: application.ID,
		Name:          environment.Name,
	}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("applications.show", "tenant", tenant.Slug, "app", application.Slug).
		With("status", "Environment "+environment.Name+" deleted.")
}

func scope(r *web.Request) (models.Tenant, models.Application, error) {
	tenant, err := model.FromRoute[models.Tenant](r, "tenant")
	if err != nil {
		return tenant, models.Application{}, err
	}

	application, err := model.Related[models.Application](&tenant, "applications").FromRoute(r, "app")

	return tenant, application, err
}

func environmentScope(r *web.Request) (models.Tenant, models.Application, models.Environment, error) {
	tenant, application, err := scope(r)
	if err != nil {
		return tenant, application, models.Environment{}, err
	}

	environment, err := model.Related[models.Environment](&application, "environments").FromRoute(r, "env")

	return tenant, application, environment, err
}

func plainEnv(vars []EnvVar) map[string]string {
	env := make(map[string]string, len(vars))
	for _, variable := range vars {
		env[variable.Key] = variable.Value
	}

	return env
}

func scaleToZero(tier models.Tier, enabled bool) *bool {
	if tier != models.TierStaging {
		return nil
	}

	return &enabled
}

type tierDefault struct {
	Tier          string `json:"tier"`
	DeployTrigger string `json:"deploy_trigger"`
}

func tierDefaults() []tierDefault {
	tiers := []models.Tier{models.TierDev, models.TierStaging, models.TierProd, models.TierPreview}
	defaults := make([]tierDefault, 0, len(tiers))
	for _, tier := range tiers {
		defaults = append(defaults, tierDefault{
			Tier:          string(tier),
			DeployTrigger: string(models.DefaultDeployTrigger(tier)),
		})
	}

	return defaults
}

type tenantView struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}

func newTenantView(tenant models.Tenant) tenantView {
	return tenantView{Slug: tenant.Slug, Name: tenant.Name}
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

type processView struct {
	Name         string `json:"name"`
	Type         string `json:"type"`
	Command      string `json:"command"`
	Port         int    `json:"port"`
	HealthCheck  string `json:"healthCheck"`
	CPU          string `json:"cpu"`
	Memory       string `json:"memory"`
	MinScale     int    `json:"minScale"`
	MaxScale     int    `json:"maxScale"`
	TriggerKind  string `json:"trigger_kind"`
	TriggerValue string `json:"trigger_value"`
}

type settingsView struct {
	Processes []processView `json:"processes"`
	Secrets   []string      `json:"secrets"`
}

func newSettingsView(application models.Application) settingsView {
	settings := application.Settings.V
	names := make([]string, 0, len(settings.Processes))
	for name := range settings.Processes {
		names = append(names, name)
	}
	sort.Strings(names)

	processes := make([]processView, 0, len(names))
	for _, name := range names {
		process := settings.Processes[name]
		kind, value := triggerParts(process.Trigger)
		processes = append(processes, processView{
			Name:         name,
			Type:         process.Type,
			Command:      process.Command,
			Port:         process.Port,
			HealthCheck:  process.HealthCheck,
			CPU:          process.CPU,
			Memory:       process.Memory,
			MinScale:     process.Scaling.MinScale,
			MaxScale:     process.Scaling.MaxScale,
			TriggerKind:  kind,
			TriggerValue: value,
		})
	}

	secrets := append([]string(nil), settings.Env.Secrets...)
	sort.Strings(secrets)

	return settingsView{Processes: processes, Secrets: secrets}
}

func triggerParts(trigger *renderer.Trigger) (string, string) {
	switch {
	case trigger == nil:
		return "none", ""
	case trigger.Cron != "":
		return "cron", trigger.Cron
	case trigger.Event != "":
		return "event", trigger.Event
	case trigger.PubsubSubscription != "":
		return "pubsub", trigger.PubsubSubscription
	case trigger.PreDeploy:
		return "preDeploy", ""
	default:
		return "none", ""
	}
}

type envVarView struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type secretStatusView struct {
	Name string `json:"name"`
	Set  bool   `json:"set"`
}

func secretStatuses(r *web.Request, tenant models.Tenant, application models.Application, environment models.Environment) ([]secretStatusView, error) {
	requested := append([]string(nil), application.Settings.V.Env.Secrets...)
	sort.Strings(requested)
	if len(requested) == 0 {
		return []secretStatusView{}, nil
	}

	stored, err := services.From(r).Secrets.Names(r, tenant.Slug+"-"+application.Slug+"-"+environment.Name)
	if err != nil {
		return nil, err
	}

	statuses := make([]secretStatusView, 0, len(requested))
	for _, name := range requested {
		_, set := stored[name]
		statuses = append(statuses, secretStatusView{Name: name, Set: set})
	}

	return statuses, nil
}

type environmentView struct {
	Name              string       `json:"name"`
	Tier              string       `json:"tier"`
	Cluster           string       `json:"cluster"`
	DeployTrigger     string       `json:"deploy_trigger"`
	ScaleToZero       *bool        `json:"scale_to_zero"`
	Status            string       `json:"status"`
	StatusMessage     *string      `json:"status_message"`
	URL               *string      `json:"url"`
	LatestRevision    *string      `json:"latest_revision"`
	SecretsGeneration int          `json:"secrets_generation"`
	StatusCheckedAt   *time.Time   `json:"status_checked_at"`
	Namespace         string       `json:"namespace"`
	Env               []envVarView `json:"env"`
}

func newEnvironmentView(tenant models.Tenant, application models.Application, environment models.Environment) environmentView {
	env := make([]envVarView, 0, len(environment.Env.V))
	for key, value := range environment.Env.V {
		env = append(env, envVarView{Key: key, Value: value})
	}
	sort.Slice(env, func(i, j int) bool { return env[i].Key < env[j].Key })

	return environmentView{
		Name:              environment.Name,
		Tier:              string(environment.Tier),
		Cluster:           environment.Cluster,
		DeployTrigger:     string(environment.DeployTrigger),
		ScaleToZero:       environment.ScaleToZero,
		Status:            string(environment.Status),
		StatusMessage:     environment.StatusMessage,
		URL:               environment.URL,
		LatestRevision:    environment.LatestRevision,
		SecretsGeneration: environment.SecretsGeneration,
		StatusCheckedAt:   environment.StatusCheckedAt,
		Namespace:         tenant.Slug + "-" + application.Slug + "-" + environment.Name,
		Env:               env,
	}
}
