package feature_test

import (
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/eventtest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/alerts"
	"app/cluster"
	"app/database/factories"
	"app/deployments"
	"app/events"
	"app/models"
	"app/notify"
	"app/observability"
	"app/secrets"
	"app/services"
	"app/tests"
)

func TestOwnersAddSlackChannelsWithoutStoringTheWebhookInData(t *testing.T) {
	client := tests.New(t)
	tenant, _, _ := secretsFixture(t, client, nil)
	alice := client.Create(factories.User.State(factories.Identity(
		"dev-alice", "alice@dev.local", "Alice Owner", tenant.Group(models.RoleOwner),
	)))
	store := secrets.NewFake()
	services.From(client.Context()).Secrets = store

	client.ActingAs(&alice).
		PostJSON("/tenants/payments/settings/notifications", map[string]any{
			"kind":        "slack",
			"name":        "Platform alerts",
			"webhook_url": "http://webhook-catcher:8080/slack-a1demo",
			"is_default":  true,
			"categories": map[string]any{
				"deployments":         "failures",
				"alerts":              true,
				"environment_changes": true,
				"resource_changes":    false,
			},
		}).
		AssertRedirect("/tenants/payments/settings/notifications")

	channel, err := model.Query[models.NotificationChannel]().
		WhereEq("tenant_id", tenant.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if channel.Kind != models.ChannelSlack || channel.SecretName == nil ||
		!strings.HasPrefix(*channel.SecretName, "SLACK_WEBHOOK_") {
		t.Fatalf("unexpected channel %+v", channel)
	}
	if channel.Categories.V.Deployments != "failures" || channel.Categories.V.ResourceChanges != "off" {
		t.Errorf("categories are %+v", channel.Categories.V)
	}

	if got, ok := store.SeedValue("payments-notifications", *channel.SecretName); !ok || got != "http://webhook-catcher:8080/slack-a1demo" {
		t.Errorf("stored webhook is %q (present %v)", got, ok)
	}

	client.AssertDatabaseHas("audit_events", db.Values{"action": "notification_channel.created"})
	assertWebhookNeverInData(t, client, "http://webhook-catcher:8080/slack-a1demo")
}

func TestChannelFormsNeverFlashTheWebhookURL(t *testing.T) {
	client := tests.New(t)
	tenant, _, _ := secretsFixture(t, client, nil)
	alice := client.Create(factories.User.State(factories.Identity(
		"dev-alice", "alice@dev.local", "Alice Owner", tenant.Group(models.RoleOwner),
	)))
	services.From(client.Context()).Secrets = secrets.NewFake()

	client.ActingAs(&alice).
		From("/tenants/payments/settings/notifications").
		Post("/tenants/payments/settings/notifications", url.Values{
			"kind":        {"slack"},
			"name":        {"Platform alerts"},
			"webhook_url": {"sk_live_webhook_leak"},
		}).
		AssertSessionMissingInput("webhook_url")
}

func TestViewersCannotManageChannels(t *testing.T) {
	client := tests.New(t)
	tenant, _, _ := secretsFixture(t, client, nil)
	viewer := client.Create(factories.User.State(factories.Identity(
		"dev-vic", "vic@dev.local", "Vic Viewer", tenant.Group(models.RoleViewer),
	)))

	client.ActingAs(&viewer).
		Get("/tenants/payments/settings/notifications").
		AssertOK().
		AssertInertia("tenants/Notifications").
		AssertProp("can.manageChannels", false)

	client.ActingAs(&viewer).
		PostJSON("/tenants/payments/settings/notifications", map[string]any{
			"kind": "email", "name": "Team", "emails": []string{"team@dev.local"},
		}).
		AssertForbidden()
}

func TestUpdatingARuleReRendersAndMutedRulesStopRendering(t *testing.T) {
	client := tests.New(t)
	tenant, application, environment := secretsFixture(t, client, nil)
	bob := client.Create(factories.User.State(factories.Identity(
		"dev-bob", "bob@dev.local", "Bob Developer", tenant.Group(models.RoleDeveloper),
	)))
	dispatched := eventtest.New(client)

	if err := alerts.EnsureDefaults(client.Context(), tenant.ID); err != nil {
		t.Fatal(err)
	}

	rule, err := model.Query[models.AlertRule]().
		WhereEq("environment_id", environment.ID).
		WhereEq("key", models.AlertErrorRate).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&bob).
		PutJSON("/tenants/payments/settings/alerts/"+itoa(rule.ID), map[string]any{
			"threshold":    10.0,
			"for_duration": "10m",
			"severity":     "critical",
			"enabled":      true,
			"mute_for":     "",
			"channel_ids":  []int64{},
		}).
		AssertRedirect("/tenants/payments/settings/alerts")

	updated, err := model.Find[models.AlertRule](client.Context(), rule.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Threshold != 10 || updated.Severity != "critical" || updated.ForDuration != "10m" {
		t.Errorf("unexpected rule %+v", updated)
	}
	client.AssertDatabaseHas("audit_events", db.Values{"action": "alert_rule.updated", "subject_type": "alert_rule"})
	dispatched.AssertDispatched(func(e events.EnvironmentUpdated) bool {
		return e.EnvironmentID == environment.ID
	})

	muted := time.Now().Add(time.Hour)
	if err := model.Update(client.Context(), &updated, db.Values{"muted_until": muted}); err != nil {
		t.Fatal(err)
	}

	spec, err := alerts.SpecFor(client.Context(), tenant, application, environment)
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range spec.Rules {
		if item.Key == models.AlertErrorRate {
			t.Fatal("a muted rule must not render")
		}
	}
}

func TestCustomRulesWithInvalidPromQLAreRejected(t *testing.T) {
	client := tests.New(t)
	tenant, _, _ := secretsFixture(t, client, nil)
	bob := client.Create(factories.User.State(factories.Identity(
		"dev-bob", "bob@dev.local", "Bob Developer", tenant.Group(models.RoleDeveloper),
	)))
	metrics := observability.NewMetricsFake()
	metrics.ValidateErr = errorString("parse error")
	services.From(client.Context()).Metrics = metrics

	client.ActingAs(&bob).
		PostJSON("/tenants/payments/settings/alerts", map[string]any{
			"application_slug": "payments-api",
			"environment_name": "dev",
			"name":             "Queue backlog",
			"expr":             "broken(",
			"for_duration":     "5m",
			"severity":         "warning",
		}).
		AssertRedirect("/tenants/payments/settings/alerts")

	if validated := metrics.Validated(); len(validated) != 1 || validated[0] != "broken(" {
		t.Fatalf("validated expressions are %v", validated)
	}

	count, err := model.Query[models.AlertRule]().
		WhereEq("tenant_id", tenant.ID).
		WhereEq("key", models.AlertCustom).
		Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Errorf("created %d custom rules, want 0", count)
	}
}

func TestTenantOverviewShowsActiveAlerts(t *testing.T) {
	client := tests.New(t)
	tenant, application, environment := secretsFixture(t, client, nil)
	viewer := client.Create(factories.User.State(factories.Identity(
		"dev-vic", "vic@dev.local", "Vic Viewer", tenant.Group(models.RoleViewer),
	)))
	fake := alerts.NewFake()
	fake.ActiveValue = []alerts.ActiveAlert{{
		Severity:    "critical",
		Title:       "payments-api · dev: Crash loop",
		App:         application.Slug,
		Environment: environment.Name,
		Since:       time.Now().Add(-3 * time.Minute),
	}}
	services.From(client.Context()).Alerts = fake

	client.ActingAs(&viewer).
		Get("/tenants/payments").
		AssertOK().
		AssertInertia("tenants/Overview").
		AssertProp("alerts.0.severity", "critical").
		AssertProp("alerts.0.environment", "payments-api · dev")
}

func TestAlertBackendErrorsDoNotBreakTheOverview(t *testing.T) {
	client := tests.New(t)
	_, _, _ = secretsFixture(t, client, nil)
	viewer := client.Create(factories.User.State(factories.Identity(
		"dev-vic", "vic@dev.local", "Vic Viewer", "plat-payments-viewer",
	)))
	fake := alerts.NewFake()
	fake.ActiveErr = errorString("alertmanager down")
	services.From(client.Context()).Alerts = fake

	client.ActingAs(&viewer).
		Get("/tenants/payments").
		AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("alerts", 0)
			props.Equals("alerts_error", "alertmanager down")
		})
}

func TestFailedDeploymentsNotifyFailuresOnlyChannels(t *testing.T) {
	client := tests.New(t)
	tenant, application, environment := deploymentFixture(t, client)
	environment.Application = &application
	application.Tenant = &tenant

	failures := models.NewNotificationChannel(tenant.ID, models.ChannelEmail, "Failures only")
	failures.Emails = db.NewJSON([]string{"failures@dev.local"})
	failures.Categories = db.NewJSON(models.NotificationCategories{
		Deployments: "failures", Alerts: "on", EnvironmentChanges: "off", ResourceChanges: "off",
	})
	if err := model.Create(client.Context(), &failures); err != nil {
		t.Fatal(err)
	}

	off := models.NewNotificationChannel(tenant.ID, models.ChannelEmail, "Off")
	off.Emails = db.NewJSON([]string{"off@dev.local"})
	off.Categories = db.NewJSON(models.NotificationCategories{Deployments: "off", Alerts: "off", EnvironmentChanges: "off", ResourceChanges: "off"})
	if err := model.Create(client.Context(), &off); err != nil {
		t.Fatal(err)
	}

	deployment := client.Create(factories.Deployment.For("environment", environment), func(deployment *models.Deployment) {
		deployment.Status = models.DeploymentSyncing
		deployment.GitCommit = new("abc1234")
	})

	status := cluster.NewFake()
	status.KustomizationStatuses[environment.Namespace()+"-infra"] = cluster.KustomizationStatus{
		Name: environment.Namespace() + "-infra", Ready: true, LastAppliedRevision: "main@abc1234",
	}
	status.KustomizationStatuses[environment.Namespace()] = cluster.KustomizationStatus{
		Name: environment.Namespace(), Ready: false, Reason: "RevisionFailed", Message: "Image could not be pulled",
	}
	services.From(client.Context()).Status = status

	sent := notify.NewFake()
	services.From(client.Context()).Notify = sent

	if err := deployments.CollectEnvironmentStatus(client.Context(), environment.ID); err != nil {
		t.Fatal(err)
	}

	updated, err := model.Find[models.Deployment](client.Context(), deployment.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != models.DeploymentFailed {
		t.Fatalf("deployment status is %q, want failed", updated.Status)
	}

	messages := sent.Sent()
	if len(messages) != 1 {
		t.Fatalf("sent %d notifications, want 1: %+v", len(messages), messages)
	}
	if messages[0].Target.Name != failures.Name {
		t.Errorf("notified %q, want %q", messages[0].Target.Name, failures.Name)
	}
	if !strings.Contains(messages[0].Message.Body, "Image could not be pulled") {
		t.Errorf("message body is %q", messages[0].Message.Body)
	}
}

func assertWebhookNeverInData(t *testing.T, client *laraveltest.Client, webhook string) {
	t.Helper()

	channels, err := model.Query[models.NotificationChannel]().Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, channel := range channels {
		if strings.Contains(marshalForTest(channel), webhook) {
			t.Errorf("notification channel %q contains the webhook URL", channel.Name)
		}
	}

	auditEvents, err := model.Query[models.AuditEvent]().Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, event := range auditEvents {
		if strings.Contains(marshalForTest(event.Metadata.V), webhook) {
			t.Errorf("audit event %q contains the webhook URL", event.Action)
		}
	}
}

func errorString(message string) error {
	return &testError{message: message}
}

type testError struct{ message string }

func (e *testError) Error() string { return e.message }

func itoa(value int64) string {
	return strconv.FormatInt(value, 10)
}

func TestResourceAlertRulesExistOnlyWhileTheResourceIsAttached(t *testing.T) {
	client := tests.New(t)
	tenant, application, environment := secretsFixture(t, client, nil)

	database := client.Create(factories.EnvironmentResource.For("environment", environment), func(resource *models.EnvironmentResource) {
		resource.Env = db.NewJSON(map[string]string{"DB_DATABASE": "payments_payments_api_dev"})
	})
	cache := client.Create(factories.EnvironmentResource.For("environment", environment), func(resource *models.EnvironmentResource) {
		resource.Kind = models.ResourceCache
		resource.Env = db.NewJSON(map[string]string{"REDIS_USERNAME": "payments-payments-api-dev"})
	})

	if err := alerts.EnsureDefaults(client.Context(), tenant.ID); err != nil {
		t.Fatal(err)
	}

	spec, err := alerts.SpecFor(client.Context(), tenant, application, environment)
	if err != nil {
		t.Fatal(err)
	}
	rules := rulesByKey(spec.Rules)

	down, ok := rules[models.AlertDatabaseDown]
	if !ok || down.Target != "payments_payments_api_dev" || down.Severity != models.SeverityWarning {
		t.Fatalf("database_down rule is %+v (present %v)", down, ok)
	}
	if !strings.Contains(down.Expr, `datname="payments_payments_api_dev"`) && !strings.Contains(down.Expr, "pg_up") {
		t.Errorf("database_down expression is %q", down.Expr)
	}
	if connections := rules[models.AlertDatabaseConnections]; !strings.Contains(connections.Expr, `datname="payments_payments_api_dev"`) {
		t.Errorf("database_connections expression is %q", connections.Expr)
	}
	if memory := rules[models.AlertCacheMemory]; !strings.Contains(memory.Expr, "redis_config_maxmemory") {
		t.Errorf("cache_memory expression is %q", memory.Expr)
	}

	if err := model.Delete(client.Context(), &cache); err != nil {
		t.Fatal(err)
	}
	if err := model.Delete(client.Context(), &database); err != nil {
		t.Fatal(err)
	}

	if err := alerts.EnsureDefaults(client.Context(), tenant.ID); err != nil {
		t.Fatal(err)
	}

	stored, err := alerts.RulesFor(client.Context(), tenant, application, environment)
	if err != nil {
		t.Fatal(err)
	}
	for _, rule := range stored {
		if _, ok := models.ResourceAlertKind(rule.Key); ok {
			t.Errorf("detached resource rule %q is still visible", rule.Key)
		}
	}

	spec, err = alerts.SpecFor(client.Context(), tenant, application, environment)
	if err != nil {
		t.Fatal(err)
	}
	for _, rule := range spec.Rules {
		if _, ok := models.ResourceAlertKind(rule.Key); ok {
			t.Errorf("detached resource rule %q is still rendered", rule.Key)
		}
	}
}

func TestProdDatabaseDownIsCriticalAndOtherResourceRulesStayWarnings(t *testing.T) {
	client := tests.New(t)
	tenant, application, _ := secretsFixture(t, client, nil)

	prod := client.Create(factories.Environment.For("application", application).State(factories.Prod))
	client.Create(factories.EnvironmentResource.For("environment", prod), func(resource *models.EnvironmentResource) {
		resource.Env = db.NewJSON(map[string]string{"DB_DATABASE": "payments_payments_api_prod"})
	})

	if err := alerts.EnsureDefaults(client.Context(), tenant.ID); err != nil {
		t.Fatal(err)
	}

	spec, err := alerts.SpecFor(client.Context(), tenant, application, prod)
	if err != nil {
		t.Fatal(err)
	}
	rules := rulesByKey(spec.Rules)
	if rules[models.AlertDatabaseDown].Severity != models.SeverityCritical {
		t.Errorf("prod database_down severity is %q", rules[models.AlertDatabaseDown].Severity)
	}
	if rules[models.AlertDatabaseConnections].Severity != models.SeverityWarning {
		t.Errorf("prod database_connections severity is %q", rules[models.AlertDatabaseConnections].Severity)
	}
	if _, ok := rules[models.AlertCacheDown]; ok {
		t.Error("cache rules must not render without a cache")
	}
}

func rulesByKey(rules []alerts.Rule) map[string]alerts.Rule {
	indexed := make(map[string]alerts.Rule, len(rules))
	for _, rule := range rules {
		indexed[rule.Key] = rule
	}

	return indexed
}
