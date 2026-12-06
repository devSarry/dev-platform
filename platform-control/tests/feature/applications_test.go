package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/eventtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/events"
	"app/models"
	"app/tests"
)

func TestOwnersCreateApplicationsWithDefaultSettings(t *testing.T) {
	client := tests.New(t)
	tenant := client.Create(factories.Tenant, func(tenant *models.Tenant) {
		tenant.Slug = "payments"
		tenant.Name = "Payments Team"
	})
	alice := client.Create(factories.User.State(factories.Identity(
		"dev-alice", "alice@dev.local", "Alice Owner", tenant.Group(models.RoleOwner),
	)))
	dispatched := eventtest.New(client)

	client.ActingAs(&alice).
		PostJSON("/tenants/payments/apps", map[string]any{
			"name":           "Payments API",
			"slug":           "payments-api",
			"runtime":        "dotnet",
			"repository_url": "https://github.com/acme/payments-api",
		}).
		AssertRedirect("/tenants/payments/apps/payments-api")

	application, err := model.Query[models.Application]().
		WhereEq("tenant_id", tenant.ID).
		WhereEq("slug", "payments-api").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if application.Name != "Payments API" || application.Runtime != models.RuntimeDotnet {
		t.Errorf("application is %+v, want Payments API on dotnet", application)
	}
	if application.RepositoryURL == nil || *application.RepositoryURL != "https://github.com/acme/payments-api" {
		t.Errorf("repository URL is %v, want the submitted URL", application.RepositoryURL)
	}

	settings := application.Settings.V
	if settings.APIVersion != "platform.example.com/v1" || settings.Kind != "App" {
		t.Errorf("settings document is %s %s, want the App settings version", settings.APIVersion, settings.Kind)
	}
	if settings.Name != "payments-api" || settings.Runtime != "dotnet" {
		t.Errorf("settings name/runtime are %q/%q, want payments-api/dotnet", settings.Name, settings.Runtime)
	}
	web, ok := settings.Processes["web"]
	if !ok || web.Type != "web" || web.Port != 8080 || web.HealthCheck != "/healthz" {
		t.Errorf("web process is %+v, want port 8080 and /healthz", web)
	}

	client.AssertDatabaseHas("audit_events", db.Values{
		"action":       "application.created",
		"subject_type": "application",
		"subject_id":   application.ID,
	})
	dispatched.AssertDispatched(func(created events.ApplicationCreated) bool {
		return created.ApplicationID == application.ID
	})
}

func TestPythonApplicationsDefaultToTheHealthEndpoint(t *testing.T) {
	client := tests.New(t)
	tenant := client.Create(factories.Tenant, func(tenant *models.Tenant) { tenant.Slug = "payments" })
	alice := client.Create(factories.User.State(factories.Identity(
		"dev-alice", "alice@dev.local", "Alice Owner", tenant.Group(models.RoleOwner),
	)))

	client.ActingAs(&alice).
		PostJSON("/tenants/payments/apps", map[string]any{
			"name": "Worker API", "slug": "worker-api", "runtime": "python",
		}).
		AssertRedirect("/tenants/payments/apps/worker-api")

	application, err := model.Query[models.Application]().
		WhereEq("tenant_id", tenant.ID).
		WhereEq("slug", "worker-api").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if got := application.Settings.V.Processes["web"].HealthCheck; got != "/healthz" {
		t.Errorf("health check is %q, want /healthz", got)
	}
}

func TestApplicationAccessFollowsTenantRoles(t *testing.T) {
	client := tests.New(t)
	tenant := client.Create(factories.Tenant, func(tenant *models.Tenant) {
		tenant.Slug = "payments"
		tenant.Name = "Payments Team"
	})
	client.Create(factories.Application.For("tenant", tenant), func(application *models.Application) {
		application.Slug = "payments-api"
		application.Name = "Payments API"
	})

	alice := client.Create(factories.User.State(factories.Identity(
		"dev-alice", "alice@dev.local", "Alice Owner", tenant.Group(models.RoleOwner),
	)))
	bob := client.Create(factories.User.State(factories.Identity(
		"dev-bob", "bob@dev.local", "Bob Developer", tenant.Group(models.RoleDeveloper),
	)))
	dan := client.Create(factories.User.State(factories.Identity(
		"dev-dan", "dan@dev.local", "Dan Viewer", tenant.Group(models.RoleViewer),
	)))
	eve := client.Create(factories.User.State(factories.Identity(
		"dev-eve", "eve@dev.local", "Eve Outsider",
	)))

	settings := map[string]any{
		"processes": []map[string]any{{"name": "web", "type": "web", "port": 8080}},
		"env":       []map[string]any{{"key": "LOG_LEVEL", "value": "debug"}},
		"secrets":   []string{"DATABASE_PASSWORD"},
		"database":  "none",
	}

	client.ActingAs(&alice).Get("/tenants/payments/apps/payments-api").
		AssertOK().
		AssertInertia("applications/Show")

	client.ActingAs(&bob).
		PostJSON("/tenants/payments/apps", map[string]any{
			"name": "Bob App", "slug": "bob-app", "runtime": "go",
		}).
		AssertForbidden()

	client.ActingAs(&bob).
		PutJSON("/tenants/payments/apps/payments-api/settings", settings).
		AssertRedirect("/tenants/payments/apps/payments-api")

	client.ActingAs(&dan).
		PutJSON("/tenants/payments/apps/payments-api/settings", settings).
		AssertForbidden()

	client.ActingAs(&eve).
		Get("/tenants/payments/apps/payments-api").
		AssertForbidden()
}

func TestInvalidSettingsAreRejectedAndNothingIsSaved(t *testing.T) {
	client := tests.New(t)
	tenant := client.Create(factories.Tenant, func(tenant *models.Tenant) { tenant.Slug = "payments" })
	application := client.Create(factories.Application.For("tenant", tenant), func(application *models.Application) {
		application.Slug = "payments-api"
		application.SettingsVersion = 1
	})
	alice := client.Create(factories.User.State(factories.Identity(
		"dev-alice", "alice@dev.local", "Alice Owner", tenant.Group(models.RoleOwner),
	)))
	dispatched := eventtest.New(client)

	client.ActingAs(&alice).
		PutJSON("/tenants/payments/apps/payments-api/settings", map[string]any{
			"processes": []map[string]any{{"name": "invoice-handler", "type": "handler", "port": 8081}},
			"env":       []map[string]any{},
			"secrets":   []string{},
			"database":  "none",
		}).
		AssertUnprocessable().
		AssertInvalid("settings")

	client.ActingAs(&alice).
		PutJSON("/tenants/payments/apps/payments-api/settings", map[string]any{
			"processes": []map[string]any{{"name": "Bad Name", "type": "web", "port": 8080}},
			"env":       []map[string]any{},
			"secrets":   []string{},
			"database":  "none",
		}).
		AssertUnprocessable().
		AssertInvalid("processes.0.name")

	saved, err := model.Query[models.Application]().WhereEq("id", application.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if saved.SettingsVersion != 1 {
		t.Errorf("settings version is %d, want 1 after rejected updates", saved.SettingsVersion)
	}
	dispatched.AssertNotDispatched[events.ApplicationSettingsUpdated]()
}

func TestValidSettingsUpdateIncrementsTheVersionAndDispatchesTheEvent(t *testing.T) {
	client := tests.New(t)
	tenant := client.Create(factories.Tenant, func(tenant *models.Tenant) { tenant.Slug = "payments" })
	application := client.Create(factories.Application.For("tenant", tenant), func(application *models.Application) {
		application.Slug = "payments-api"
		application.SettingsVersion = 1
	})
	alice := client.Create(factories.User.State(factories.Identity(
		"dev-alice", "alice@dev.local", "Alice Owner", tenant.Group(models.RoleOwner),
	)))
	dispatched := eventtest.New(client)

	client.ActingAs(&alice).
		PutJSON("/tenants/payments/apps/payments-api/settings", map[string]any{
			"processes": []map[string]any{
				{"name": "web", "type": "web", "port": 8080, "healthCheck": "/healthz", "maxScale": 3},
				{"name": "invoice-handler", "type": "handler", "port": 8081, "trigger_kind": "event", "trigger_value": "invoice.created"},
			},
			"env":      []map[string]any{{"key": "LOG_LEVEL", "value": "debug"}},
			"secrets":  []string{"DATABASE_PASSWORD"},
			"database": "postgres",
		}).
		AssertRedirect("/tenants/payments/apps/payments-api")

	saved, err := model.Query[models.Application]().WhereEq("id", application.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if saved.SettingsVersion != 2 {
		t.Errorf("settings version is %d, want 2", saved.SettingsVersion)
	}
	if saved.Settings.V.Env.Plain["LOG_LEVEL"] != "debug" {
		t.Errorf("plain env is %v, want LOG_LEVEL=debug", saved.Settings.V.Env.Plain)
	}
	if len(saved.Settings.V.Env.Secrets) != 1 || saved.Settings.V.Env.Secrets[0] != "DATABASE_PASSWORD" {
		t.Errorf("secrets are %v, want DATABASE_PASSWORD", saved.Settings.V.Env.Secrets)
	}
	if saved.Settings.V.Resources.Database != "postgres" {
		t.Errorf("database is %q, want postgres", saved.Settings.V.Resources.Database)
	}
	handler := saved.Settings.V.Processes["invoice-handler"]
	if handler.Trigger == nil || handler.Trigger.Event != "invoice.created" {
		t.Errorf("handler trigger is %+v, want an invoice.created event", handler.Trigger)
	}

	client.AssertDatabaseHas("audit_events", db.Values{
		"action":       "application.settings_updated",
		"subject_type": "application",
		"subject_id":   application.ID,
	})
	dispatched.AssertDispatched(func(updated events.ApplicationSettingsUpdated) bool {
		return updated.ApplicationID == application.ID
	})
}

func TestApplicationsWithEnvironmentsCannotBeDeleted(t *testing.T) {
	client := tests.New(t)
	tenant := client.Create(factories.Tenant, func(tenant *models.Tenant) { tenant.Slug = "payments" })
	empty := client.Create(factories.Application.For("tenant", tenant), func(application *models.Application) {
		application.Slug = "empty-app"
	})
	used := client.Create(factories.Application.For("tenant", tenant), func(application *models.Application) {
		application.Slug = "used-app"
	})
	client.Create(factories.Environment.For("application", used))
	alice := client.Create(factories.User.State(factories.Identity(
		"dev-alice", "alice@dev.local", "Alice Owner", tenant.Group(models.RoleOwner),
	)))

	client.ActingAs(&alice).
		Delete("/tenants/payments/apps/empty-app").
		AssertRedirect("/tenants/payments/applications")
	client.AssertModelMissing(&empty)

	client.ActingAs(&alice).
		From("/tenants/payments/apps/used-app").
		Delete("/tenants/payments/apps/used-app").
		AssertRedirectBackWithErrors("application")
	client.AssertModelExists(&used)
}
