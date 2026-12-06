package alerts

import (
	"context"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type defaultRule struct {
	key       string
	name      string
	alert     string
	threshold float64
	forDur    string
	// resource is set for rules that render only while that resource is
	// attached. Their severity is a warning except where criticalInProd says a
	// prod environment should page.
	resource       models.ResourceKind
	criticalInProd bool
}

// The crash-loop rule measures restarts over a fixed 10m window but holds for
// only 1m, so a team is paged within the plan's five minutes while the "more
// than three restarts in ten minutes" definition still holds.
var defaultRules = []defaultRule{
	{key: models.AlertCrashLoop, name: "Crash loop", alert: "CrashLooping", threshold: 3, forDur: "1m"},
	{key: models.AlertErrorRate, name: "5xx error rate", alert: "HighErrorRate", threshold: 5, forDur: "5m"},
	{key: models.AlertLatency, name: "p95 latency", alert: "HighLatency", threshold: 1, forDur: "10m"},
	{key: models.AlertMemory, name: "Memory saturation", alert: "HighMemory", threshold: 90, forDur: "10m"},
	{key: models.AlertCPU, name: "CPU saturation", alert: "HighCPU", threshold: 90, forDur: "15m"},
}

// resourceDefaultRules are created and rendered only while the environment
// has a ready resource of that kind. The database size threshold is in GiB and
// the connection and memory thresholds are percentages.
var resourceDefaultRules = []defaultRule{
	{key: models.AlertDatabaseDown, name: "Database down", alert: "DatabaseDown", forDur: "2m", resource: models.ResourceDatabase, criticalInProd: true},
	{key: models.AlertDatabaseConnections, name: "Database connections", alert: "DatabaseConnectionsHigh", threshold: 80, forDur: "10m", resource: models.ResourceDatabase},
	{key: models.AlertDatabaseSize, name: "Database size", alert: "DatabaseSizeHigh", threshold: 5, forDur: "5m", resource: models.ResourceDatabase},
	{key: models.AlertCacheDown, name: "Cache down", alert: "CacheDown", forDur: "2m", resource: models.ResourceCache, criticalInProd: true},
	{key: models.AlertCacheMemory, name: "Cache memory", alert: "CacheMemoryHigh", threshold: 90, forDur: "10m", resource: models.ResourceCache},
}

// EnsureDefaults creates the built-in rules an environment is missing. It is
// idempotent and never overwrites edits. Resource rules are created only for
// attached resources; removing the resource removes the rule's source state.
func EnsureDefaults(ctx context.Context, tenantID int64) error {
	applications, err := model.Query[models.Application]().
		WhereEq("tenant_id", tenantID).
		Get(ctx)
	if err != nil {
		return err
	}

	for _, application := range applications {
		environments, err := model.Query[models.Environment]().
			WhereEq("application_id", application.ID).
			Get(ctx)
		if err != nil {
			return err
		}

		for _, environment := range environments {
			attached, err := attachments(ctx, environment.ID)
			if err != nil {
				return err
			}

			rules := append([]defaultRule(nil), defaultRules...)
			for _, rule := range resourceDefaultRules {
				if _, ok := attached[rule.resource]; ok {
					rules = append(rules, rule)
				}
			}

			for _, rule := range rules {
				_, _, err := model.FirstOrCreate[models.AlertRule](ctx,
					db.Values{"environment_id": environment.ID, "key": rule.key},
					db.Values{
						"tenant_id":      tenantID,
						"application_id": application.ID,
						"key":            rule.key,
						"name":           rule.name,
						"threshold":      rule.threshold,
						"for_duration":   rule.forDur,
						"severity":       severityFor(rule, environment),
						"enabled":        true,
					},
				)
				if err != nil {
					return err
				}
			}
		}
	}

	return nil
}

func severityFor(rule defaultRule, environment models.Environment) string {
	if rule.resource != "" {
		if rule.criticalInProd && environment.Tier == models.TierProd {
			return models.SeverityCritical
		}

		return models.SeverityWarning
	}

	if environment.Tier == models.TierProd {
		return models.SeverityCritical
	}

	return models.SeverityWarning
}

// SpecFor builds the render spec for one environment, including its effective
// rules and notification channels.
func SpecFor(ctx context.Context, tenant models.Tenant, application models.Application, environment models.Environment) (Spec, error) {
	rules, err := rulesFor(ctx, tenant, application, environment)
	if err != nil {
		return Spec{}, err
	}

	channels, err := ChannelsFor(ctx, tenant.ID, application.ID)
	if err != nil {
		return Spec{}, err
	}

	return Spec{
		Tenant:    tenant.Slug,
		App:       application.Slug,
		Env:       environment.Name,
		Namespace: namespace(tenant, application, environment),
		Tier:      string(environment.Tier),
		Rules:     rules,
		Channels:  channels,
	}, nil
}

// RulesFor returns the rules the environment currently uses, muted ones
// included, for the settings UI. A resource rule is only visible while its
// resource is attached.
func RulesFor(ctx context.Context, tenant models.Tenant, application models.Application, environment models.Environment) ([]models.AlertRule, error) {
	attached, err := attachments(ctx, environment.ID)
	if err != nil {
		return nil, err
	}

	return scopedRules(ctx, tenant, application, environment, attached)
}

func scopedRules(ctx context.Context, tenant models.Tenant, application models.Application, environment models.Environment, attached map[models.ResourceKind]string) ([]models.AlertRule, error) {
	all, err := model.Query[models.AlertRule]().
		WhereEq("tenant_id", tenant.ID).
		OrderBy("key").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	rules := make([]models.AlertRule, 0, len(all))
	for _, rule := range all {
		if kind, ok := models.ResourceAlertKind(rule.Key); ok {
			if _, attached := attached[kind]; !attached {
				continue
			}
		}

		switch {
		case rule.EnvironmentID != nil && *rule.EnvironmentID == environment.ID:
			rules = append(rules, rule)
		case rule.EnvironmentID == nil && rule.ApplicationID != nil && *rule.ApplicationID == application.ID:
			rules = append(rules, rule)
		case rule.EnvironmentID == nil && rule.ApplicationID == nil:
			rules = append(rules, rule)
		}
	}

	return rules, nil
}

func rulesFor(ctx context.Context, tenant models.Tenant, application models.Application, environment models.Environment) ([]Rule, error) {
	attached, err := attachments(ctx, environment.ID)
	if err != nil {
		return nil, err
	}

	stored, err := scopedRules(ctx, tenant, application, environment, attached)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	results := make([]Rule, 0, len(stored))
	for _, rule := range stored {
		if rule.Muted(now) {
			continue
		}

		item := Rule{
			Key:       rule.Key,
			Name:      rule.Name,
			Alert:     alertName(rule),
			Threshold: rule.Threshold,
			For:       rule.ForDuration,
			Severity:  rule.Severity,
		}

		if kind, ok := models.ResourceAlertKind(rule.Key); ok {
			item.Target = attached[kind]
			item.Expr = BuildResourceExpression(rule.Key, item.Target, rule.Threshold, rule.ForDuration)
		} else {
			item.Expr = BuildExpression(rule.Key, namespace(tenant, application, environment), rule.Threshold, rule.ForDuration)
		}
		if rule.Key == models.AlertCustom && rule.Expr != nil {
			item.Expr = *rule.Expr
		}

		results = append(results, item)
	}

	return results, nil
}

// RemoveResourceDefaults deletes the stored rules for one resource kind once
// the resource is detached. Renders also hide them, but deleting keeps the
// settings rows in step with the deploy repository.
func RemoveResourceDefaults(ctx context.Context, environmentID int64, kind models.ResourceKind) error {
	keys := models.ResourceAlertKeys(kind)
	if len(keys) == 0 {
		return nil
	}

	_, err := db.Table("alert_rules").
		WhereEq("environment_id", environmentID).
		WhereIn("key", keys).
		Delete(ctx)

	return err
}

// attachments maps each ready resource kind to its environment-specific
// target: the Postgres database name or the cache ACL user.
func attachments(ctx context.Context, environmentID int64) (map[models.ResourceKind]string, error) {
	resources, err := model.Query[models.EnvironmentResource]().
		WhereEq("environment_id", environmentID).
		WhereEq("status", string(models.ResourceReady)).
		Get(ctx)
	if err != nil {
		return nil, err
	}

	attached := make(map[models.ResourceKind]string, len(resources))
	for _, resource := range resources {
		switch resource.Kind {
		case models.ResourceDatabase:
			name := resource.Env.V["DB_DATABASE"]
			if name == "" {
				name = resource.Summary.V["Database"]
			}
			attached[resource.Kind] = name
		case models.ResourceCache:
			user := resource.Env.V["REDIS_USERNAME"]
			if user == "" {
				user = strings.TrimSuffix(resource.Env.V["CACHE_PREFIX"], ":")
			}
			attached[resource.Kind] = user
		}
	}

	return attached, nil
}

// ChannelsFor returns the application's routed channels, or the tenant's
// default channels when the application has no override. A tenant that marked
// no channel default falls back to all of its channels.
func ChannelsFor(ctx context.Context, tenantID, applicationID int64) ([]Channel, error) {
	channels, err := model.Query[models.NotificationChannel]().
		WhereEq("tenant_id", tenantID).
		OrderBy("name").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	routes, err := model.Query[models.AlertRoute]().
		WhereEq("application_id", applicationID).
		Get(ctx)
	if err != nil {
		return nil, err
	}

	selected := make(map[int64]bool, len(channels))
	if len(routes) > 0 {
		for _, route := range routes {
			selected[route.ChannelID] = true
		}
	} else {
		hasDefault := false
		for _, channel := range channels {
			if channel.IsDefault {
				hasDefault = true
			}
		}
		for _, channel := range channels {
			if !hasDefault || channel.IsDefault {
				selected[channel.ID] = true
			}
		}
	}

	results := make([]Channel, 0, len(selected))
	for _, channel := range channels {
		if !selected[channel.ID] {
			continue
		}

		item := Channel{Kind: string(channel.Kind), Name: channel.Name, Emails: channel.Emails.V}
		if channel.SecretName != nil {
			item.SecretName = *channel.SecretName
		}
		results = append(results, item)
	}

	return results, nil
}

func namespace(tenant models.Tenant, application models.Application, environment models.Environment) string {
	return tenant.Slug + "-" + application.Slug + "-" + environment.Name
}

var alertNamePattern = regexp.MustCompile(`[^A-Za-z0-9]+`)

func alertName(rule models.AlertRule) string {
	if rule.Key != models.AlertCustom {
		for _, item := range defaultRules {
			if item.key == rule.Key {
				return item.alert
			}
		}
		for _, item := range resourceDefaultRules {
			if item.key == rule.Key {
				return item.alert
			}
		}
	}

	joined := ""
	for _, part := range alertNamePattern.Split(rule.Name, -1) {
		if part == "" {
			continue
		}
		joined += strings.ToUpper(part[:1]) + part[1:]
	}
	if joined == "" {
		joined = "Rule"
	}

	return "Custom" + joined
}
