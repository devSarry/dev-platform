// Package clustersettings edits the per-environment compute, autoscaling and
// scale-to-zero settings of an application's processes.
package clustersettings

import (
	"fmt"
	"sort"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/events"
	"app/models"
	"app/renderer"
	"app/services"
	"app/support/platform"
)

type Advanced struct {
	Command     string `json:"command"`
	Port        int    `json:"port"`
	HealthCheck string `json:"health_check"`
}

type UpdateSettings struct {
	Process               string    `json:"process" transform:"lowercase"`
	Compute               string    `json:"compute"`
	Min                   int       `json:"min"`
	Max                   int       `json:"max"`
	Target                int       `json:"target"`
	ScaleToZero           bool      `json:"scale_to_zero"`
	SleepAfterMinutes     int       `json:"sleep_after_minutes"`
	WakeUpIntervalMinutes int       `json:"wake_up_interval_minutes"`
	Scheduler             *bool     `json:"scheduler"`
	Advanced              *Advanced `json:"advanced"`
}

func (f *UpdateSettings) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Process, rule.Required, rule.Max(63), rule.Regex(`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`)),
		rule.Field(&f.Compute, rule.Max(63)),
		rule.Field(&f.Min, rule.Between(0, 100)),
		rule.Field(&f.Max, rule.Between(0, 100)),
		rule.Field(&f.Target, rule.Between(0, 1000)),
		rule.Field(&f.SleepAfterMinutes, rule.Between(0, 1440)),
		rule.Field(&f.WakeUpIntervalMinutes, rule.Between(0, 1440)),
	)
}

type NewProcess struct {
	Name         string `json:"name" transform:"lowercase"`
	Type         string `json:"type"`
	Command      string `json:"command"`
	TriggerKind  string `json:"trigger_kind"`
	TriggerValue string `json:"trigger_value"`
}

func (f *NewProcess) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(63), rule.Regex(`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`)),
		rule.Field(&f.Type, rule.Required, rule.In("worker", "handler")),
		rule.Field(&f.Command, rule.Max(1000)),
		rule.Field(&f.TriggerKind, rule.In("", "cron", "event")),
	)
}

func Update(r *web.Request) *web.Response {
	tenant, application, environment, err := scope(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageClusterSettings(tenant, environment)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateSettings]()
	if err != nil {
		return web.Fail(err)
	}

	settings := application.Settings.V
	process, ok := settings.Processes[form.Process]
	if !ok {
		return web.Invalid("process", "This application has no process with that name.")
	}

	platformSettings := services.From(r).Platform
	if form.Compute != "" {
		if _, ok := platformSettings.Preset(form.Compute); !ok {
			return web.Invalid("compute", "Choose one of the available compute presets.")
		}
	}
	if invalid := guardrails(string(environment.Tier), form); invalid != nil {
		return invalid
	}
	if invalid := validateAdvanced(form.Advanced); invalid != nil {
		return invalid
	}

	if form.Advanced != nil {
		settings.Processes = cloneProcesses(settings.Processes)
		process.Command = strings.TrimSpace(form.Advanced.Command)
		process.Port = form.Advanced.Port
		process.HealthCheck = form.Advanced.HealthCheck
		settings.Processes[form.Process] = process
		if err := settings.Validate(); err != nil {
			return web.Invalid("advanced", err.Error())
		}
		if err := model.Update(r, &application, db.Values{
			"settings":         db.NewJSON(settings),
			"settings_version": application.SettingsVersion + 1,
		}); err != nil {
			return web.Fail(err)
		}
	}

	cluster := environment.ClusterSettings.V
	processes := make(map[string]renderer.ProcessOverride, len(cluster.Processes)+1)
	for name, existing := range cluster.Processes {
		processes[name] = existing
	}
	cluster.Processes = processes
	scaleToZero := form.ScaleToZero
	cluster.Processes[form.Process] = renderer.ProcessOverride{
		Compute:               form.Compute,
		MinScale:              form.Min,
		MaxScale:              form.Max,
		Target:                form.Target,
		ScaleToZero:           &scaleToZero,
		SleepAfterMinutes:     form.SleepAfterMinutes,
		WakeUpIntervalMinutes: form.WakeUpIntervalMinutes,
	}
	if form.Scheduler != nil {
		cluster.Scheduler = form.Scheduler
	}

	if err := model.Update(r, &environment, db.Values{"cluster_settings": db.NewJSON(cluster)}); err != nil {
		return web.Fail(err)
	}

	if err := models.RecordAudit(r, models.CurrentUser(r), &tenant.ID, "cluster_settings.updated", "environment", &environment.ID, map[string]any{
		"application_id": application.ID,
		"process":        form.Process,
		"compute":        form.Compute,
		"min_scale":      form.Min,
		"max_scale":      form.Max,
		"target":         form.Target,
		"scale_to_zero":  form.ScaleToZero,
		"advanced":       form.Advanced != nil,
	}); err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(r, events.EnvironmentUpdated{EnvironmentID: environment.ID}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("environments.show", "tenant", tenant.Slug, "app", application.Slug, "env", environment.Name).
		With("status", "Cluster settings saved. The change takes effect immediately.")
}

func StoreProcess(r *web.Request) *web.Response {
	tenant, application, environment, err := scope(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.EditApplicationSettings(tenant)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[NewProcess]()
	if err != nil {
		return web.Fail(err)
	}

	settings := application.Settings.V
	settings.Processes = cloneProcesses(settings.Processes)
	if _, exists := settings.Processes[form.Name]; exists {
		return web.Invalid("name", "This application already has a process with that name.")
	}

	process := renderer.Process{
		Type:    form.Type,
		Command: form.Command,
	}
	switch {
	case form.TriggerKind == "cron" && form.TriggerValue != "":
		process.Trigger = &renderer.Trigger{Cron: form.TriggerValue}
	case form.TriggerKind == "event" && form.TriggerValue != "":
		process.Trigger = &renderer.Trigger{Event: form.TriggerValue}
	case form.Type == "handler":
		return web.Invalid("trigger_kind", "Handlers need a cron or event trigger.")
	}

	settings.Processes[form.Name] = process
	if err := settings.Validate(); err != nil {
		return web.Invalid("processes", err.Error())
	}

	if err := model.Update(r, &application, db.Values{
		"settings":         db.NewJSON(settings),
		"settings_version": application.SettingsVersion + 1,
	}); err != nil {
		return web.Fail(err)
	}

	if err := models.RecordAudit(r, models.CurrentUser(r), &tenant.ID, "application.settings_updated", "application", &application.ID, map[string]any{
		"settings_version": application.SettingsVersion,
		"process":          form.Name,
	}); err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(r, events.ApplicationSettingsUpdated{ApplicationID: application.ID}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("environments.show", "tenant", tenant.Slug, "app", application.Slug, "env", environment.Name).
		With("status", "Process "+form.Name+" added. The change takes effect immediately.")
}

func validateAdvanced(advanced *Advanced) *web.Response {
	if advanced == nil {
		return nil
	}
	if len(advanced.Command) > 1000 {
		return web.Invalid("command", "The command may not exceed 1000 characters.")
	}
	if advanced.Port < 0 || advanced.Port > 65535 {
		return web.Invalid("port", "The port must be between 0 and 65535.")
	}
	if advanced.HealthCheck != "" && !strings.HasPrefix(advanced.HealthCheck, "/") {
		return web.Invalid("health_check", "The health check path must start with /.")
	}

	return nil
}

func guardrails(tier string, form UpdateSettings) *web.Response {
	if tier == "prod" && form.Min < 1 {
		return web.Invalid("min", "Production environments need at least one instance.")
	}
	if tier == "preview" && form.Max > 2 {
		return web.Invalid("max", "Preview environments allow at most two instances.")
	}
	if form.Max > 0 && form.Min > form.Max {
		return web.Invalid("min", "Minimum instances cannot exceed the maximum.")
	}
	if form.ScaleToZero && tier == "prod" {
		return web.Invalid("scale_to_zero", "Production environments never scale to zero.")
	}
	if form.ScaleToZero && form.SleepAfterMinutes > 0 && form.SleepAfterMinutes < renderer.MinimumSleepMinutes(tier) {
		return web.Invalid("sleep_after_minutes", fmt.Sprintf("%s environments sleep for at least %d minute(s).", tier, renderer.MinimumSleepMinutes(tier)))
	}

	return nil
}

func scope(r *web.Request) (models.Tenant, models.Application, models.Environment, error) {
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

type PresetView struct {
	Name   string  `json:"name"`
	Label  string  `json:"label"`
	CPU    string  `json:"cpu"`
	Memory string  `json:"memory"`
	VCPU   float64 `json:"vcpu"`
	GiB    float64 `json:"gib"`
}

type ProcessView struct {
	Name                  string  `json:"name"`
	Type                  string  `json:"type"`
	Compute               string  `json:"compute"`
	ComputeLabel          string  `json:"compute_label"`
	CPU                   string  `json:"cpu"`
	Memory                string  `json:"memory"`
	Min                   int     `json:"min"`
	Max                   int     `json:"max"`
	Target                int     `json:"target"`
	ScaleToZero           bool    `json:"scale_to_zero"`
	SleepAfterMinutes     int     `json:"sleep_after_minutes"`
	WakeUpIntervalMinutes int     `json:"wake_up_interval_minutes"`
	Command               string  `json:"command"`
	Port                  int     `json:"port"`
	HealthCheck           string  `json:"health_check"`
	TriggerKind           string  `json:"trigger_kind"`
	TriggerValue          string  `json:"trigger_value"`
	VCPU                  float64 `json:"vcpu"`
	GiB                   float64 `json:"gib"`
	MonthlyCost           float64 `json:"monthly_cost"`
}

type View struct {
	Processes     []ProcessView `json:"processes"`
	Presets       []PresetView  `json:"presets"`
	Scheduler     bool          `json:"scheduler"`
	CanManage     bool          `json:"can_manage"`
	Prod          bool          `json:"prod"`
	PricePerVCPU  float64       `json:"price_per_vcpu"`
	PricePerGiB   float64       `json:"price_per_gib"`
	MinimumSleep  int           `json:"minimum_sleep_minutes"`
	PreviewMaxIns int           `json:"preview_max_instances"`
	ProdMinIns    int           `json:"prod_min_instances"`
}

// ViewFor builds the environment canvas and sheet data for one environment.
func ViewFor(application models.Application, environment models.Environment, settings platform.Settings, canManage bool) View {
	cluster := environment.ClusterSettings.V
	scheduler := cluster.Scheduler == nil || *cluster.Scheduler
	names := make([]string, 0, len(application.Settings.V.Processes))
	for name := range application.Settings.V.Processes {
		names = append(names, name)
	}
	sort.Strings(names)

	processes := make([]ProcessView, 0, len(names))
	for _, name := range names {
		process := application.Settings.V.Processes[name]
		override := cluster.Processes[name]
		effective := renderer.ApplyOverride(process, override, settings.ComputePresets)
		cpu, memory := effective.Resources()

		presetName := override.Compute
		preset, ok := settings.Preset(presetName)
		if !ok {
			if matched, matchedPreset, found := settings.PresetFor(cpu, memory); found {
				presetName, preset = matched, matchedPreset
			}
		}

		label := cpu + " · " + memory
		if presetName != "" {
			label = preset.Label(presetName)
		}

		bounds := renderer.EffectiveScaling(effective, string(environment.Tier), environment.ScaleToZero, override)
		kind, value := triggerParts(process.Trigger)
		processes = append(processes, ProcessView{
			Name:                  name,
			Type:                  process.Type,
			Compute:               presetName,
			ComputeLabel:          label,
			CPU:                   cpu,
			Memory:                memory,
			Min:                   bounds.Min,
			Max:                   bounds.Max,
			Target:                bounds.Target,
			ScaleToZero:           bounds.ScaleToZero,
			SleepAfterMinutes:     bounds.SleepAfterMinutes,
			WakeUpIntervalMinutes: override.WakeUpIntervalMinutes,
			Command:               process.Command,
			Port:                  process.Port,
			HealthCheck:           process.HealthCheck,
			TriggerKind:           kind,
			TriggerValue:          value,
			VCPU:                  renderer.CPUValue(cpu),
			GiB:                   renderer.MemoryGiB(memory),
			MonthlyCost:           settings.MonthlyCost(renderer.CPUValue(cpu), renderer.MemoryGiB(memory), bounds.Max),
		})
	}

	presets := make([]PresetView, 0, len(settings.ComputePresets))
	for _, name := range renderer.PresetNames(settings.ComputePresets) {
		preset := settings.ComputePresets[name]
		presets = append(presets, PresetView{
			Name:   name,
			Label:  preset.Label(name),
			CPU:    preset.CPU(),
			Memory: preset.Memory,
			VCPU:   preset.VCPU,
			GiB:    renderer.MemoryGiB(preset.Memory),
		})
	}
	sort.SliceStable(presets, func(i, j int) bool { return presets[i].VCPU < presets[j].VCPU })

	return View{
		Processes:     processes,
		Presets:       presets,
		Scheduler:     scheduler,
		CanManage:     canManage,
		Prod:          environment.Tier == models.TierProd,
		PricePerVCPU:  settings.PricePerVCPU,
		PricePerGiB:   settings.PricePerGiB,
		MinimumSleep:  renderer.MinimumSleepMinutes(string(environment.Tier)),
		PreviewMaxIns: 2,
		ProdMinIns:    1,
	}
}

func cloneProcesses(processes map[string]renderer.Process) map[string]renderer.Process {
	cloned := make(map[string]renderer.Process, len(processes))
	for name, process := range processes {
		cloned[name] = process
	}

	return cloned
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
