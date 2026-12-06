package applications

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
	"app/renderer"
)

type NewApplication struct {
	Name          string  `json:"name"`
	Slug          string  `json:"slug" transform:"lowercase"`
	Runtime       string  `json:"runtime"`
	RepositoryURL *string `json:"repository_url"`
}

func (f *NewApplication) Rules(r *web.Request) (validation.Rules, error) {
	tenant, err := model.FromRoute[models.Tenant](r, "tenant")
	if err != nil {
		return validation.Rules{}, err
	}

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Slug,
			rule.Required,
			rule.Max(63),
			rule.Regex(`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`),
			model.Unique[models.Application]().Where("tenant_id", tenant.ID),
		),
		rule.Field(&f.Runtime, rule.Required, rule.In(string(models.RuntimeDotnet), string(models.RuntimePython), string(models.RuntimeNode), string(models.RuntimeGo), string(models.RuntimeOther))),
		rule.Field(&f.RepositoryURL, rule.URL),
	), nil
}

func Create(r *web.Request) *web.Response {
	tenant, err := tenantFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageApplications(tenant)); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("applications/Create", inertia.Props{
		"tenant": newTenantView(tenant),
	})
}

func Store(r *web.Request) *web.Response {
	tenant, err := tenantFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageApplications(tenant)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[NewApplication]()
	if err != nil {
		return web.Fail(err)
	}

	application := models.Application{
		TenantID:      tenant.ID,
		Slug:          form.Slug,
		Name:          form.Name,
		Runtime:       models.Runtime(form.Runtime),
		RepositoryURL: form.RepositoryURL,
		Settings:      db.NewJSON(defaultSettings(form.Slug, form.Runtime)),
	}
	if err := model.Create(r, &application); err != nil {
		return web.Fail(err)
	}

	if err := models.RecordAudit(r, models.CurrentUser(r), &tenant.ID, "application.created", "application", &application.ID, map[string]any{
		"slug":    application.Slug,
		"name":    application.Name,
		"runtime": string(application.Runtime),
	}); err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(r, events.ApplicationCreated{ApplicationID: application.ID}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("applications.show", "tenant", tenant.Slug, "app", application.Slug).
		With("status", "Application "+application.Name+" created.")
}

func Show(r *web.Request) *web.Response {
	tenant, err := tenantFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewTenant(tenant)); err != nil {
		return web.Fail(err)
	}

	application, err := model.Related[models.Application](&tenant, "applications").FromRoute(r, "app")
	if err != nil {
		return web.Fail(err)
	}

	environments, err := model.Query[models.Environment]().
		WhereEq("application_id", application.ID).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)

	return inertia.Render("applications/Show", inertia.Props{
		"tenant":       newTenantView(tenant),
		"application":  newApplicationView(application),
		"environments": environmentSummaries(tenant, application, environments),
		"can": map[string]bool{
			"manage":       user.CanManageApplications(tenant),
			"editSettings": user.CanEditApplicationSettings(tenant),
		},
	})
}

func Destroy(r *web.Request) *web.Response {
	tenant, err := tenantFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageApplications(tenant)); err != nil {
		return web.Fail(err)
	}

	application, err := model.Related[models.Application](&tenant, "applications").FromRoute(r, "app")
	if err != nil {
		return web.Fail(err)
	}

	environments, err := model.Query[models.Environment]().WhereEq("application_id", application.ID).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if environments > 0 {
		return web.Invalid("application", "Delete this application's environments first.")
	}

	if err := model.Delete(r, &application); err != nil {
		return web.Fail(err)
	}

	if err := models.RecordAudit(r, models.CurrentUser(r), &tenant.ID, "application.deleted", "application", &application.ID, map[string]any{
		"slug": application.Slug,
		"name": application.Name,
	}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("tenants.applications", "tenant", tenant.Slug).
		With("status", "Application "+application.Name+" deleted.")
}

func tenantFromRoute(r *web.Request) (models.Tenant, error) {
	return model.FromRoute[models.Tenant](r, "tenant")
}

type tenantView struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}

func newTenantView(tenant models.Tenant) tenantView {
	return tenantView{Slug: tenant.Slug, Name: tenant.Name}
}

type triggerView struct {
	Kind  string `json:"kind"`
	Value string `json:"value"`
}

type processView struct {
	Name        string       `json:"name"`
	Type        string       `json:"type"`
	Command     string       `json:"command"`
	Port        int          `json:"port"`
	HealthCheck string       `json:"healthCheck"`
	CPU         string       `json:"cpu"`
	Memory      string       `json:"memory"`
	MinScale    int          `json:"minScale"`
	MaxScale    int          `json:"maxScale"`
	Trigger     *triggerView `json:"trigger"`
}

type envVarView struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type applicationView struct {
	Slug            string        `json:"slug"`
	Name            string        `json:"name"`
	Runtime         string        `json:"runtime"`
	RepositoryURL   *string       `json:"repository_url"`
	SettingsVersion int64         `json:"settings_version"`
	Processes       []processView `json:"processes"`
	Env             []envVarView  `json:"env"`
	Secrets         []string      `json:"secrets"`
	Database        string        `json:"database"`
}

type environmentSummary struct {
	Name            string     `json:"name"`
	Tier            string     `json:"tier"`
	DeployTrigger   string     `json:"deploy_trigger"`
	Status          string     `json:"status"`
	StatusMessage   *string    `json:"status_message"`
	URL             *string    `json:"url"`
	StatusCheckedAt *time.Time `json:"status_checked_at"`
	Namespace       string     `json:"namespace"`
	ScaleToZero     *bool      `json:"scale_to_zero"`
}

func newApplicationView(application models.Application) applicationView {
	settings := application.Settings.V

	names := make([]string, 0, len(settings.Processes))
	for name := range settings.Processes {
		names = append(names, name)
	}
	sort.Strings(names)

	processes := make([]processView, 0, len(names))
	for _, name := range names {
		process := settings.Processes[name]
		var trigger *triggerView
		if process.Trigger != nil {
			kind, value := triggerValues(process.Trigger)
			trigger = &triggerView{Kind: kind, Value: value}
		}

		processes = append(processes, processView{
			Name:        name,
			Type:        process.Type,
			Command:     process.Command,
			Port:        process.Port,
			HealthCheck: process.HealthCheck,
			CPU:         process.CPU,
			Memory:      process.Memory,
			MinScale:    process.Scaling.MinScale,
			MaxScale:    process.Scaling.MaxScale,
			Trigger:     trigger,
		})
	}

	env := make([]envVarView, 0, len(settings.Env.Plain))
	for key, value := range settings.Env.Plain {
		env = append(env, envVarView{Key: key, Value: value})
	}
	sort.Slice(env, func(i, j int) bool { return env[i].Key < env[j].Key })

	secrets := append([]string(nil), settings.Env.Secrets...)
	sort.Strings(secrets)

	return applicationView{
		Slug:            application.Slug,
		Name:            application.Name,
		Runtime:         string(application.Runtime),
		RepositoryURL:   application.RepositoryURL,
		SettingsVersion: application.SettingsVersion,
		Processes:       processes,
		Env:             env,
		Secrets:         secrets,
		Database:        settings.Resources.Database,
	}
}

func environmentSummaries(tenant models.Tenant, application models.Application, environments []models.Environment) []environmentSummary {
	summaries := make([]environmentSummary, 0, len(environments))
	for _, environment := range environments {
		summaries = append(summaries, environmentSummary{
			Name:            environment.Name,
			Tier:            string(environment.Tier),
			DeployTrigger:   string(environment.DeployTrigger),
			Status:          string(environment.Status),
			StatusMessage:   environment.StatusMessage,
			URL:             environment.URL,
			StatusCheckedAt: environment.StatusCheckedAt,
			Namespace:       tenant.Slug + "-" + application.Slug + "-" + environment.Name,
			ScaleToZero:     environment.ScaleToZero,
		})
	}

	return summaries
}

func triggerValues(trigger *renderer.Trigger) (string, string) {
	switch {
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

func defaultSettings(slug, runtime string) renderer.AppSettings {
	healthCheck := ""
	if runtime == string(models.RuntimeDotnet) || runtime == string(models.RuntimePython) {
		healthCheck = "/healthz"
	}

	return renderer.AppSettings{
		APIVersion: renderer.AppAPIVersion,
		Kind:       renderer.AppKind,
		Name:       slug,
		Runtime:    runtime,
		Processes: map[string]renderer.Process{
			"web": {Type: "web", Port: 8080, HealthCheck: healthCheck},
		},
	}
}
