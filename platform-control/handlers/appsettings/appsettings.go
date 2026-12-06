package appsettings

import (
	"fmt"
	"sort"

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

type ProcessInput struct {
	Name         string `json:"name" transform:"lowercase"`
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

func (p *ProcessInput) Rules() validation.Rules {
	return validation.For(p,
		rule.Field(&p.Name, rule.Required, rule.Max(63), rule.Regex(`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`)),
		rule.Field(&p.Type, rule.Required, rule.In("web", "handler", "job", "worker")),
		rule.Field(&p.Command, rule.Max(1000)),
		rule.Field(&p.Port, rule.Between(0, 65535)),
		rule.Field(&p.HealthCheck, rule.When(p.HealthCheck != "", rule.StartsWith("/"))),
		rule.Field(&p.MinScale, rule.Min(0)),
		rule.Field(&p.MaxScale, rule.Min(0)),
		rule.Field(&p.TriggerKind, rule.In("", "none", "cron", "event", "pubsub", "preDeploy")),
	)
}

type EnvVarInput struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

func (e *EnvVarInput) Rules() validation.Rules {
	return validation.For(e,
		rule.Field(&e.Key, rule.Required, rule.Max(253), rule.Regex(`^[A-Za-z_][A-Za-z0-9_]*$`)),
		rule.Field(&e.Value, rule.Max(4000)),
	)
}

type UpdateSettings struct {
	Processes []ProcessInput `json:"processes"`
	Env       []EnvVarInput  `json:"env"`
	Secrets   []string       `json:"secrets"`
	Database  *string        `json:"database"`
}

func (f *UpdateSettings) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Processes, rule.Required, rule.Max(20)),
		rule.Field(&f.Env, rule.Max(100)),
		rule.Field(&f.Secrets, rule.Max(50), rule.Each(rule.Required, rule.Regex(`^[A-Z][A-Z0-9_]*$`))),
		rule.Field(&f.Database, rule.When(f.Database != nil, rule.In("", "none", "postgres"))),
	)
}

func Edit(r *web.Request) *web.Response {
	tenant, application, err := scope(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.EditApplicationSettings(tenant)); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("applications/Settings", inertia.Props{
		"tenant": newTenantView(tenant),
		"application": applicationView{
			Slug:            application.Slug,
			Name:            application.Name,
			Runtime:         string(application.Runtime),
			SettingsVersion: application.SettingsVersion,
			Settings:        newSettingsView(application.Settings.V),
		},
	})
}

func Update(r *web.Request) *web.Response {
	tenant, application, err := scope(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.EditApplicationSettings(tenant)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateSettings]()
	if err != nil {
		return web.Fail(err)
	}

	settings, err := form.render(application)
	if err != nil {
		return web.Invalid("settings", err.Error())
	}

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

	return web.RedirectRoute("applications.show", "tenant", tenant.Slug, "app", application.Slug).
		With("status", "Settings saved.")
}

func scope(r *web.Request) (models.Tenant, models.Application, error) {
	tenant, err := model.FromRoute[models.Tenant](r, "tenant")
	if err != nil {
		return tenant, models.Application{}, err
	}

	application, err := model.Related[models.Application](&tenant, "applications").FromRoute(r, "app")

	return tenant, application, err
}

func (f *UpdateSettings) render(application models.Application) (renderer.AppSettings, error) {
	settings := renderer.AppSettings{
		APIVersion: renderer.AppAPIVersion,
		Kind:       renderer.AppKind,
		Name:       application.Slug,
		Runtime:    string(application.Runtime),
		Processes:  make(map[string]renderer.Process, len(f.Processes)),
	}

	for _, process := range f.Processes {
		if _, exists := settings.Processes[process.Name]; exists {
			return settings, fmt.Errorf("process names must be unique: %q is listed twice", process.Name)
		}

		settings.Processes[process.Name] = renderer.Process{
			Type:        process.Type,
			Command:     process.Command,
			Port:        process.Port,
			HealthCheck: process.HealthCheck,
			CPU:         process.CPU,
			Memory:      process.Memory,
			Scaling: renderer.Scaling{
				MinScale: process.MinScale,
				MaxScale: process.MaxScale,
			},
			Trigger: trigger(process),
		}
	}

	if len(f.Env) > 0 {
		settings.Env.Plain = make(map[string]string, len(f.Env))
		for _, variable := range f.Env {
			settings.Env.Plain[variable.Key] = variable.Value
		}
	}

	for _, secret := range f.Secrets {
		settings.Env.Secrets = append(settings.Env.Secrets, secret)
	}

	database := application.Settings.V.Resources.Database
	if f.Database != nil {
		database = *f.Database
	}
	if database == "none" {
		database = ""
	}
	settings.Resources.Database = database

	if err := settings.Validate(); err != nil {
		return settings, err
	}

	return settings, nil
}

func trigger(process ProcessInput) *renderer.Trigger {
	switch process.TriggerKind {
	case "cron":
		return &renderer.Trigger{Cron: process.TriggerValue}
	case "event":
		return &renderer.Trigger{Event: process.TriggerValue}
	case "pubsub":
		return &renderer.Trigger{PubsubSubscription: process.TriggerValue}
	case "preDeploy":
		return &renderer.Trigger{PreDeploy: true}
	default:
		return nil
	}
}

type tenantView struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}

func newTenantView(tenant models.Tenant) tenantView {
	return tenantView{Slug: tenant.Slug, Name: tenant.Name}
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

type envVarView struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type settingsView struct {
	Processes []processView `json:"processes"`
	Env       []envVarView  `json:"env"`
	Secrets   []string      `json:"secrets"`
	Database  string        `json:"database"`
}

type applicationView struct {
	Slug            string       `json:"slug"`
	Name            string       `json:"name"`
	Runtime         string       `json:"runtime"`
	SettingsVersion int64        `json:"settings_version"`
	Settings        settingsView `json:"settings"`
}

func newSettingsView(settings renderer.AppSettings) settingsView {
	names := make([]string, 0, len(settings.Processes))
	for name := range settings.Processes {
		names = append(names, name)
	}
	sort.Strings(names)

	processes := make([]processView, 0, len(names))
	for _, name := range names {
		process := settings.Processes[name]
		kind, value := splitTrigger(process.Trigger)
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

	env := make([]envVarView, 0, len(settings.Env.Plain))
	for key, value := range settings.Env.Plain {
		env = append(env, envVarView{Key: key, Value: value})
	}
	sort.Slice(env, func(i, j int) bool { return env[i].Key < env[j].Key })

	secrets := append([]string(nil), settings.Env.Secrets...)
	sort.Strings(secrets)

	return settingsView{
		Processes: processes,
		Env:       env,
		Secrets:   secrets,
		Database:  settings.Resources.Database,
	}
}

func splitTrigger(trigger *renderer.Trigger) (string, string) {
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
