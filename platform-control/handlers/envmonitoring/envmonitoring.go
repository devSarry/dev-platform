package envmonitoring

import (
	"sort"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/alerts"
	"app/models"
	"app/observability"
	"app/services"
)

var logLevels = []string{"", "trace", "debug", "info", "warn", "error"}

type Range struct {
	Value string        `json:"value"`
	Label string        `json:"label"`
	Span  time.Duration `json:"-"`
}

var ranges = []Range{
	{Value: "15m", Label: "15m", Span: 15 * time.Minute},
	{Value: "1h", Label: "1h", Span: time.Hour},
	{Value: "6h", Label: "6h", Span: 6 * time.Hour},
	{Value: "24h", Label: "24h", Span: 24 * time.Hour},
	{Value: "7d", Label: "7d", Span: 7 * 24 * time.Hour},
}

type Filters struct {
	Range   string `json:"range"`
	Process string `json:"process"`
	Level   string `json:"level"`
	Q       string `json:"q"`
	System  bool   `json:"system"`
	Since   string `json:"since"`
	Limit   int    `json:"limit"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Range, rule.In("15m", "1h", "6h", "24h", "7d")),
		rule.Field(&f.Level, rule.In(logLevels...)),
		rule.Field(&f.Q, rule.Max(200)),
		rule.Field(&f.Process, rule.Max(63)),
		rule.Field(&f.Limit, rule.Min(1), rule.Max(2000)),
	)
}

func Show(r *web.Request) *web.Response {
	return render(r, "overview")
}

func Requests(r *web.Request) *web.Response {
	return render(r, "requests")
}

func Metrics(r *web.Request) *web.Response {
	return render(r, "metrics")
}

func Logs(r *web.Request) *web.Response {
	return render(r, "logs")
}

func Alerts(r *web.Request) *web.Response {
	return render(r, "alerts")
}

func render(r *web.Request, view string) *web.Response {
	tenant, application, environment, err := scope(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewTenant(tenant)); err != nil {
		return web.Fail(err)
	}

	filters := Filters{Range: "1h", Limit: 500}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	window := rangeFor(filters.Range)
	start, end := now.Add(-window.Span), now
	namespace := namespace(tenant, application, environment)

	props := inertia.Props{
		"tenant":           tenantView{Slug: tenant.Slug, Name: tenant.Name},
		"application":      applicationView{Slug: application.Slug, Name: application.Name, Runtime: string(application.Runtime)},
		"environment":      environmentViewFor(tenant, application, environment),
		"view":             view,
		"range":            window,
		"ranges":           ranges,
		"has_data":         environment.LatestRevision != nil,
		"processes":        processViews(application),
		"filters":          filters,
		"monitoring_error": "",
		"alerts":           []alertView{},
		"rules":            []ruleView{},
		"alerts_error":     "",
	}

	if environment.LatestRevision == nil && view != "alerts" {
		return inertia.Render("environments/Monitoring", props)
	}

	monitoring := services.From(r)

	switch view {
	case "overview", "metrics":
		overview, err := monitoring.Metrics.Overview(r, observability.MetricsQuery{
			Namespace: namespace,
			Start:     start,
			End:       end,
			Step:      stepFor(window.Span),
		})
		if err != nil {
			props["monitoring_error"] = err.Error()
			break
		}
		props["overview"] = overview
	case "requests":
		breakdown, err := monitoring.Metrics.Requests(r, observability.MetricsQuery{
			Namespace: namespace,
			Start:     start,
			End:       end,
			Step:      stepFor(window.Span),
		})
		if err != nil {
			props["monitoring_error"] = err.Error()
			break
		}
		props["breakdown"] = breakdown
	case "alerts":
		if err := alerts.EnsureDefaults(r, tenant.ID); err != nil {
			props["alerts_error"] = err.Error()
			break
		}

		active, err := monitoring.Alerts.Active(r, tenant.Slug)
		if err != nil {
			props["alerts_error"] = err.Error()
		} else {
			visible := make([]alertView, 0, len(active))
			for _, alert := range active {
				if alert.App != application.Slug || alert.Environment != environment.Name {
					continue
				}
				visible = append(visible, alertView{
					Severity:    alert.Severity,
					Title:       alert.Title,
					Description: alert.Description,
					Since:       alert.Since,
				})
			}
			props["alerts"] = visible
		}

		stored, err := alerts.RulesFor(r, tenant, application, environment)
		if err != nil {
			props["alerts_error"] = err.Error()
			break
		}
		rules := make([]ruleView, 0, len(stored))
		for _, item := range stored {
			rules = append(rules, ruleView{
				ID:         item.ID,
				Name:       item.Name,
				Condition:  alerts.Condition(item),
				Severity:   item.Severity,
				Enabled:    item.Enabled,
				MutedUntil: item.MutedUntil,
			})
		}
		props["rules"] = rules
	case "logs":
		lines, err := monitoring.Logs.Query(r, logQuery(filters, namespace, start, end))
		if err != nil {
			props["monitoring_error"] = err.Error()
			break
		}
		if filters.Since != "" {
			props["logs"] = inertia.Merge(lines)
		} else {
			props["logs"] = lines
		}
	}

	return inertia.Render("environments/Monitoring", props)
}

func logQuery(filters Filters, namespace string, start, end time.Time) observability.LogQuery {
	since := start
	if parsed, err := time.Parse(time.RFC3339Nano, filters.Since); err == nil {
		since = parsed.Add(time.Nanosecond)
	}

	limit := filters.Limit
	if limit <= 0 {
		limit = 500
	}

	return observability.LogQuery{
		Namespace:     namespace,
		Process:       filters.Process,
		Since:         since,
		Until:         end,
		Contains:      filters.Q,
		Level:         filters.Level,
		Limit:         limit,
		IncludeSystem: filters.System,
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

func namespace(tenant models.Tenant, application models.Application, environment models.Environment) string {
	return tenant.Slug + "-" + application.Slug + "-" + environment.Name
}

func rangeFor(value string) Range {
	for _, window := range ranges {
		if window.Value == value {
			return window
		}
	}

	return ranges[1]
}

func stepFor(span time.Duration) time.Duration {
	switch {
	case span <= 15*time.Minute:
		return 15 * time.Second
	case span <= time.Hour:
		return 30 * time.Second
	case span <= 6*time.Hour:
		return time.Minute
	case span <= 24*time.Hour:
		return 5 * time.Minute
	default:
		return 30 * time.Minute
	}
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
	Name           string  `json:"name"`
	Tier           string  `json:"tier"`
	Namespace      string  `json:"namespace"`
	Status         string  `json:"status"`
	URL            *string `json:"url"`
	LatestRevision *string `json:"latest_revision"`
}

func environmentViewFor(tenant models.Tenant, application models.Application, environment models.Environment) environmentView {
	return environmentView{
		Name:           environment.Name,
		Tier:           string(environment.Tier),
		Namespace:      namespace(tenant, application, environment),
		Status:         string(environment.Status),
		URL:            environment.URL,
		LatestRevision: environment.LatestRevision,
	}
}

type alertView struct {
	Severity    string    `json:"severity"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Since       time.Time `json:"since"`
}

type ruleView struct {
	ID         int64      `json:"id"`
	Name       string     `json:"name"`
	Condition  string     `json:"condition"`
	Severity   string     `json:"severity"`
	Enabled    bool       `json:"enabled"`
	MutedUntil *time.Time `json:"muted_until"`
}

type processView struct {
	Name   string `json:"name"`
	Type   string `json:"type"`
	CPU    string `json:"cpu"`
	Memory string `json:"memory"`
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
		views = append(views, processView{
			Name:   name,
			Type:   process.Type,
			CPU:    process.CPU,
			Memory: process.Memory,
		})
	}

	return views
}
