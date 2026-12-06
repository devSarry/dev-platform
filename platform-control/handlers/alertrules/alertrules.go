package alertrules

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/alerts"
	"app/models"
	"app/services"
)

type tenantView struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}

type channelOption struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Kind string `json:"kind"`
}

type ruleView struct {
	ID           int64      `json:"id"`
	Key          string     `json:"key"`
	Name         string     `json:"name"`
	Expr         *string    `json:"expr"`
	Threshold    float64    `json:"threshold"`
	ForDuration  string     `json:"for_duration"`
	Severity     string     `json:"severity"`
	Enabled      bool       `json:"enabled"`
	MutedUntil   *time.Time `json:"muted_until"`
	Condition    string     `json:"condition"`
	Custom       bool       `json:"custom"`
	ChannelIDs   []int64    `json:"channel_ids"`
	ChannelNames []string   `json:"channel_names"`
}

type groupView struct {
	Application  map[string]string `json:"application"`
	Environment  map[string]string `json:"environment"`
	Rules        []ruleView        `json:"rules"`
	ChannelIDs   []int64           `json:"channel_ids"`
	ChannelNames []string          `json:"channel_names"`
	CanEdit      bool              `json:"can_edit"`
	Prod         bool              `json:"prod"`
}

func Index(r *web.Request) *web.Response {
	tenant, err := model.FromRoute[models.Tenant](r, "tenant")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewTenant(tenant)); err != nil {
		return web.Fail(err)
	}

	if err := alerts.EnsureDefaults(r, tenant.ID); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	channels, err := model.Query[models.NotificationChannel]().
		WhereEq("tenant_id", tenant.ID).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	options := make([]channelOption, 0, len(channels))
	channelNames := make(map[int64]string, len(channels))
	for _, channel := range channels {
		options = append(options, channelOption{ID: channel.ID, Name: channel.Name, Kind: string(channel.Kind)})
		channelNames[channel.ID] = channel.Name
	}

	applications, err := model.Query[models.Application]().
		With("environments").
		WhereEq("tenant_id", tenant.ID).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	groups := make([]groupView, 0)
	for _, application := range applications {
		selected, err := routedChannelIDs(r, application.ID)
		if err != nil {
			return web.Fail(err)
		}

		for _, environment := range application.Environments {
			rules, err := alerts.RulesFor(r, tenant, application, environment)
			if err != nil {
				return web.Fail(err)
			}

			if selected == nil {
				selected = defaultChannelIDs(channels)
			}

			views := make([]ruleView, 0, len(rules))
			for _, item := range rules {
				views = append(views, ruleView{
					ID:           item.ID,
					Key:          item.Key,
					Name:         item.Name,
					Expr:         item.Expr,
					Threshold:    item.Threshold,
					ForDuration:  item.ForDuration,
					Severity:     item.Severity,
					Enabled:      item.Enabled,
					MutedUntil:   item.MutedUntil,
					Condition:    alerts.Condition(item),
					Custom:       item.Key == models.AlertCustom,
					ChannelIDs:   selected,
					ChannelNames: namesOf(selected, channelNames),
				})
			}

			groups = append(groups, groupView{
				Application:  map[string]string{"slug": application.Slug, "name": application.Name},
				Environment:  map[string]string{"name": environment.Name, "tier": string(environment.Tier)},
				Rules:        views,
				ChannelIDs:   selected,
				ChannelNames: namesOf(selected, channelNames),
				CanEdit:      user.CanManageAlertRules(tenant, environment),
				Prod:         environment.Tier == models.TierProd,
			})
		}
	}

	return inertia.Render("tenants/Alerts", inertia.Props{
		"tenant":   tenantView{Slug: tenant.Slug, Name: tenant.Name},
		"groups":   groups,
		"channels": options,
		"can": map[string]bool{
			"manageAlerts": user.CanManageRulesAnywhere(tenant),
		},
	})
}

type UpdateRule struct {
	Threshold   float64 `json:"threshold"`
	ForDuration string  `json:"for_duration"`
	Severity    string  `json:"severity"`
	Enabled     bool    `json:"enabled"`
	MuteFor     string  `json:"mute_for"`
	ChannelIDs  []int64 `json:"channel_ids"`
}

func (f *UpdateRule) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Threshold, rule.Min(0)),
		rule.Field(&f.ForDuration, rule.Required, rule.Regex(`^[0-9]+[smhd]$`)),
		rule.Field(&f.Severity, rule.Required, rule.In(models.SeverityCritical, models.SeverityWarning)),
		rule.Field(&f.MuteFor, rule.In("", "1h", "4h", "24h", "unmute")),
	)
}

func Update(r *web.Request) *web.Response {
	tenant, ruleRecord, application, environment, err := ruleScope(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageAlertRules(tenant, environment)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateRule]()
	if err != nil {
		return web.Fail(err)
	}

	values := db.Values{
		"threshold":    form.Threshold,
		"for_duration": form.ForDuration,
		"severity":     form.Severity,
		"enabled":      form.Enabled,
	}
	if muted, set := muteValue(r, form.MuteFor); set {
		values["muted_until"] = muted
	}

	if err := model.Update(r, &ruleRecord, values); err != nil {
		return web.Fail(err)
	}

	if err := saveRoutes(r, tenant, application.ID, form.ChannelIDs); err != nil {
		return web.Fail(err)
	}

	if err := models.RecordAudit(r, models.CurrentUser(r), &tenant.ID, "alert_rule.updated", "alert_rule", &ruleRecord.ID, map[string]any{
		"application_id": application.ID,
		"environment_id": environment.ID,
		"key":            ruleRecord.Key,
		"severity":       form.Severity,
		"enabled":        form.Enabled,
		"mute_for":       form.MuteFor,
	}); err != nil {
		return web.Fail(err)
	}

	if err := actions.RerenderApplication(r, application.ID); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("tenants.settings.alerts", "tenant", tenant.Slug).
		With("status", ruleRecord.Name+" updated.")
}

func muteValue(r *web.Request, choice string) (any, bool) {
	now := date.Now(r)
	switch choice {
	case "unmute":
		return nil, true
	case "1h":
		return now.Add(time.Hour), true
	case "4h":
		return now.Add(4 * time.Hour), true
	case "24h":
		return now.Add(24 * time.Hour), true
	}

	return nil, false
}

type NewRule struct {
	ApplicationSlug string  `json:"application_slug"`
	EnvironmentName string  `json:"environment_name"`
	Name            string  `json:"name"`
	Expr            string  `json:"expr"`
	ForDuration     string  `json:"for_duration"`
	Severity        string  `json:"severity"`
	ChannelIDs      []int64 `json:"channel_ids"`
}

func (f *NewRule) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ApplicationSlug, rule.Required, rule.Max(63)),
		rule.Field(&f.EnvironmentName, rule.Required, rule.Max(63)),
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Expr, rule.Required, rule.Max(4000)),
		rule.Field(&f.ForDuration, rule.Required, rule.Regex(`^[0-9]+[smhd]$`)),
		rule.Field(&f.Severity, rule.Required, rule.In(models.SeverityCritical, models.SeverityWarning)),
	)
}

func Store(r *web.Request) *web.Response {
	tenant, err := model.FromRoute[models.Tenant](r, "tenant")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewTenant(tenant)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[NewRule]()
	if err != nil {
		return web.Fail(err)
	}

	application, err := model.Query[models.Application]().
		WhereEq("tenant_id", tenant.ID).
		WhereEq("slug", form.ApplicationSlug).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	environment, err := model.Query[models.Environment]().
		WhereEq("application_id", application.ID).
		WhereEq("name", form.EnvironmentName).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageAlertRules(tenant, environment)); err != nil {
		return web.Fail(err)
	}

	if err := services.From(r).Metrics.Validate(r, form.Expr); err != nil {
		return web.RedirectRoute("tenants.settings.alerts", "tenant", tenant.Slug).
			With("error", "The PromQL expression is not valid: "+err.Error())
	}

	applicationID, environmentID := application.ID, environment.ID
	record := models.AlertRule{
		TenantID:      tenant.ID,
		ApplicationID: &applicationID,
		EnvironmentID: &environmentID,
		Key:           models.AlertCustom,
		Name:          form.Name,
		Expr:          &form.Expr,
		ForDuration:   form.ForDuration,
		Severity:      form.Severity,
		Enabled:       true,
	}
	if err := model.Create(r, &record); err != nil {
		return web.Fail(err)
	}

	if err := saveRoutes(r, tenant, application.ID, form.ChannelIDs); err != nil {
		return web.Fail(err)
	}

	if err := models.RecordAudit(r, models.CurrentUser(r), &tenant.ID, "alert_rule.created", "alert_rule", &record.ID, map[string]any{
		"application_id": application.ID,
		"environment_id": environment.ID,
		"key":            record.Key,
		"severity":       record.Severity,
	}); err != nil {
		return web.Fail(err)
	}

	if err := actions.RerenderApplication(r, application.ID); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("tenants.settings.alerts", "tenant", tenant.Slug).
		With("status", "Custom rule "+record.Name+" created.")
}

func ruleScope(r *web.Request) (models.Tenant, models.AlertRule, models.Application, models.Environment, error) {
	tenant, err := model.FromRoute[models.Tenant](r, "tenant")
	if err != nil {
		return tenant, models.AlertRule{}, models.Application{}, models.Environment{}, err
	}

	record, err := model.FromRoute[models.AlertRule](r, "rule")
	if err != nil || record.TenantID != tenant.ID || record.EnvironmentID == nil {
		return tenant, record, models.Application{}, models.Environment{}, err
	}

	environment, err := model.Find[models.Environment](r, *record.EnvironmentID)
	if err != nil {
		return tenant, record, models.Application{}, environment, err
	}

	application, err := model.Find[models.Application](r, environment.ApplicationID)
	if err != nil {
		return tenant, record, application, environment, err
	}

	return tenant, record, application, environment, nil
}

func routedChannelIDs(ctx context.Context, applicationID int64) ([]int64, error) {
	routes, err := model.Query[models.AlertRoute]().
		WhereEq("application_id", applicationID).
		OrderBy("channel_id").
		Get(ctx)
	if err != nil {
		return nil, err
	}
	if len(routes) == 0 {
		return nil, nil
	}

	ids := make([]int64, 0, len(routes))
	for _, route := range routes {
		ids = append(ids, route.ChannelID)
	}

	return ids, nil
}

func defaultChannelIDs(channels []models.NotificationChannel) []int64 {
	ids := []int64{}
	for _, channel := range channels {
		if channel.IsDefault {
			ids = append(ids, channel.ID)
		}
	}
	if len(ids) == 0 {
		for _, channel := range channels {
			ids = append(ids, channel.ID)
		}
	}

	return ids
}

func saveRoutes(r *web.Request, tenant models.Tenant, applicationID int64, channelIDs []int64) error {
	if channelIDs == nil {
		return nil
	}

	allowed := map[int64]bool{}
	channels, err := model.Query[models.NotificationChannel]().
		WhereEq("tenant_id", tenant.ID).
		Pluck[int64](r, "id")
	if err != nil {
		return err
	}
	for _, id := range channels {
		allowed[id] = true
	}

	if _, err := db.Table("alert_routes").WhereEq("application_id", applicationID).Delete(r); err != nil {
		return err
	}

	for _, channelID := range channelIDs {
		if !allowed[channelID] {
			return fmt.Errorf("alertrules: channel %d does not belong to the tenant", channelID)
		}

		route := models.AlertRoute{ApplicationID: applicationID, ChannelID: channelID}
		if err := model.Create(r, &route); err != nil {
			return err
		}
	}

	return nil
}

func namesOf(ids []int64, names map[int64]string) []string {
	results := make([]string, 0, len(ids))
	for _, id := range ids {
		if name, ok := names[id]; ok {
			results = append(results, name)
		}
	}

	return results
}
