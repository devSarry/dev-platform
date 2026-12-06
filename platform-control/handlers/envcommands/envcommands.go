package envcommands

import (
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/commandruns"
	"app/events"
	"app/models"
	"app/observability"
	"app/services"
	"app/support/shellwords"
)

type StoreCommand struct {
	Command string `json:"command"`
	Process string `json:"process"`
}

func (f *StoreCommand) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Command, rule.Required, rule.Max(1000)),
		rule.Field(&f.Process, rule.Max(63)),
	)
}

func Index(r *web.Request) *web.Response {
	tenant, application, environment, err := scope(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewTenant(tenant)); err != nil {
		return web.Fail(err)
	}

	runs, err := model.Query[models.CommandRun]().
		WhereEq("environment_id", environment.ID).
		With("triggered_by").
		OrderByDesc("id").
		Limit(100).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	deployment, err := environment.ActiveDeployment(r)
	if err != nil {
		return web.Fail(err)
	}

	processes := processViews(application)

	return inertia.Render("environments/Commands", inertia.Props{
		"tenant":         tenantView{Slug: tenant.Slug, Name: tenant.Name},
		"application":    applicationView{Slug: application.Slug, Name: application.Name, Runtime: string(application.Runtime)},
		"environment":    environmentViewFor(tenant, application, environment),
		"commands":       runViews(runs, date.Now(r)),
		"processes":      processes,
		"suggestions":    suggestions(application, processes),
		"has_deployment": deployment != nil,
		"can": map[string]bool{
			"run": models.CurrentUser(r).CanRunCommands(tenant, environment),
		},
	})
}

func Store(r *web.Request) *web.Response {
	tenant, application, environment, err := scope(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.RunCommands(tenant, environment)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreCommand]()
	if err != nil {
		return web.Fail(err)
	}

	process := strings.TrimSpace(form.Process)
	if process == "" {
		process = "web"
	}
	if _, ok := application.Settings.V.Processes[process]; !ok {
		return web.Invalid("process", "Unknown process "+process)
	}

	args, err := shellwords.Parse(form.Command)
	if err != nil {
		return web.Invalid("command", "Could not parse the command: "+err.Error())
	}
	if len(args) == 0 {
		return web.Invalid("command", "Enter a command to run.")
	}

	deployment, err := environment.ActiveDeployment(r)
	if err != nil {
		return web.Fail(err)
	}
	if deployment == nil {
		return web.Invalid("command", "Deploy first — commands run in your app's image")
	}

	user := models.CurrentUser(r)
	run := models.CommandRun{
		EnvironmentID:     environment.ID,
		Command:           strings.TrimSpace(form.Command),
		Args:              db.NewJSON(args),
		Process:           process,
		Image:             deployment.ImageDigest,
		Status:            models.CommandRunPending,
		TriggeredByUserID: &user.ID,
	}
	if err := model.Create(r, &run); err != nil {
		return web.Fail(err)
	}

	if err := models.RecordAudit(r, user, &tenant.ID, "command.run", "command_run", &run.ID, map[string]any{
		"application_id": application.ID,
		"environment_id": environment.ID,
		"command":        run.Command,
		"process":        process,
		"image":          deployment.ImageDigest,
	}); err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(r, events.CommandRunCreated{CommandRunID: run.ID}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("environments.commands", "tenant", tenant.Slug, "app", application.Slug, "env", environment.Name).
		With("status", "Command queued.")
}

func Show(r *web.Request) *web.Response {
	tenant, application, environment, err := scope(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewTenant(tenant)); err != nil {
		return web.Fail(err)
	}

	run, err := model.FromRoute[models.CommandRun](r, "command")
	if err != nil {
		return web.Fail(err)
	}
	if run.EnvironmentID != environment.ID {
		return web.Abort(http.StatusNotFound)
	}

	lines, err := services.From(r).Logs.Query(r, observability.LogQuery{
		Namespace: tenant.Slug + "-" + application.Slug + "-" + environment.Name,
		Selector:  commandruns.CommandLabel + "=" + strconv.FormatInt(run.ID, 10),
		Since:     run.CreatedAt,
		Limit:     2000,
	})
	if err != nil {
		return web.Fail(err)
	}

	available := len(lines) > 0 || !run.Finished()
	message := ""
	if !available {
		message = "Output no longer available — pods are removed 1 hour after completion"
	}

	return web.JSON(map[string]any{
		"command":   runView(run, nil, date.Now(r)),
		"lines":     lines,
		"available": available,
		"message":   message,
	})
}

type runViewData struct {
	ID              int64      `json:"id"`
	Command         string     `json:"command"`
	Args            []string   `json:"args"`
	Process         string     `json:"process"`
	Status          string     `json:"status"`
	ExitCode        *int       `json:"exit_code"`
	StartedAt       *time.Time `json:"started_at"`
	FinishedAt      *time.Time `json:"finished_at"`
	CreatedAt       time.Time  `json:"created_at"`
	GitCommit       *string    `json:"git_commit"`
	TriggeredByName string     `json:"triggered_by_name"`
	DurationSeconds *int64     `json:"duration_seconds"`
}

func runViews(runs []models.CommandRun, now time.Time) []runViewData {
	views := make([]runViewData, 0, len(runs))
	for i := range runs {
		views = append(views, runView(runs[i], runs[i].TriggeredBy, now))
	}

	return views
}

func runView(run models.CommandRun, user *models.User, now time.Time) runViewData {
	name := ""
	if user != nil {
		name = user.Name
	}

	return runViewData{
		ID:              run.ID,
		Command:         run.Command,
		Args:            run.Args.V,
		Process:         run.Process,
		Status:          string(run.Status),
		ExitCode:        run.ExitCode,
		StartedAt:       run.StartedAt,
		FinishedAt:      run.FinishedAt,
		CreatedAt:       run.CreatedAt,
		GitCommit:       run.GitCommit,
		TriggeredByName: name,
		DurationSeconds: duration(run, now),
	}
}

func duration(run models.CommandRun, now time.Time) *int64 {
	if run.StartedAt == nil {
		return nil
	}
	end := now
	if run.FinishedAt != nil {
		end = *run.FinishedAt
	}
	seconds := int64(end.Sub(*run.StartedAt).Seconds())
	if seconds < 0 {
		seconds = 0
	}

	return &seconds
}

type processView struct {
	Name    string `json:"name"`
	Type    string `json:"type"`
	Command string `json:"command"`
}

func processViews(application models.Application) []processView {
	processes := application.Settings.V.Processes
	names := make([]string, 0, len(processes))
	for name := range processes {
		names = append(names, name)
	}
	sort.Strings(names)

	views := make([]processView, 0, len(names))
	for _, name := range names {
		process := processes[name]
		views = append(views, processView{Name: name, Type: process.Type, Command: process.Command})
	}

	return views
}

// suggestions offers the app's own command lines first, then the common
// framework commands a first run usually needs.
func suggestions(application models.Application, processes []processView) []string {
	seen := map[string]bool{}
	values := []string{}

	add := func(value string) {
		value = strings.TrimSpace(value)
		if value == "" || seen[value] {
			return
		}
		seen[value] = true
		values = append(values, value)
	}

	for _, process := range processes {
		add(process.Command)
	}
	if application.Runtime == models.RuntimePython {
		add("python manage.py migrate")
		add("python manage.py check")
	}
	if len(values) > 6 {
		values = values[:6]
	}

	return values
}

type tenantView struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}

type applicationView struct {
	Slug    string `json:"slug"`
	Name    string `json:"name"`
	Runtime string `json:"runtime"`
}

type environmentView struct {
	Name      string `json:"name"`
	Tier      string `json:"tier"`
	Namespace string `json:"namespace"`
	Status    string `json:"status"`
}

func environmentViewFor(tenant models.Tenant, application models.Application, environment models.Environment) environmentView {
	return environmentView{
		Name:      environment.Name,
		Tier:      string(environment.Tier),
		Namespace: tenant.Slug + "-" + application.Slug + "-" + environment.Name,
		Status:    string(environment.Status),
	}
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
