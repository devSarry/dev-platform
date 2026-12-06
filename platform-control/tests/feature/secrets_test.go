package feature_test

import (
	"encoding/json"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/eventtest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/events"
	"app/models"
	"app/renderer"
	"app/secrets"
	"app/services"
	"app/tests"
)

func TestDevelopersSetRotateAndDeleteSecretValues(t *testing.T) {
	client := tests.New(t)
	tenant, application, environment := secretsFixture(t, client, []string{"GREETING"})
	bob := client.Create(factories.User.State(factories.Identity(
		"dev-bob", "bob@dev.local", "Bob Developer", tenant.Group(models.RoleDeveloper),
	)))
	store := secrets.NewFake()
	services.From(client.Context()).Secrets = store
	dispatched := eventtest.New(client)

	client.ActingAs(&bob).
		PutJSON("/tenants/payments/apps/payments-api/envs/dev/settings/secrets/GREETING", map[string]any{
			"value": "from-secret-1",
		}).
		AssertRedirect("/tenants/payments/apps/payments-api/envs/dev/settings/variables").
		AssertSessionWhere[string]("status", func(status string) bool {
		return !strings.Contains(status, "from-secret-1")
	})

	if got, ok := store.SeedValue("payments-payments-api-dev", "GREETING"); !ok || got != "from-secret-1" {
		t.Fatalf("stored value is %q (present %v), want from-secret-1", got, ok)
	}

	version, err := model.Query[models.SecretVersion]().
		WhereEq("environment_id", environment.ID).
		WhereEq("name", "GREETING").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if version.Version != 1 {
		t.Errorf("version is %d, want 1", version.Version)
	}
	if version.UpdatedByUserID == nil || *version.UpdatedByUserID != bob.ID {
		t.Errorf("updated by is %v, want bob", version.UpdatedByUserID)
	}

	updated, err := model.Find[models.Environment](client.Context(), environment.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.SecretsGeneration != 1 {
		t.Errorf("secrets generation is %d, want 1", updated.SecretsGeneration)
	}

	client.AssertDatabaseHas("audit_events", db.Values{"action": "secret.set", "subject_type": "secret"})
	dispatched.AssertDispatched(func(event events.EnvironmentUpdated) bool {
		return event.EnvironmentID == environment.ID
	})

	client.ActingAs(&bob).
		Get("/tenants/payments/apps/payments-api/envs/dev").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.First("secret_statuses", func(secret *webtest.JSON) {
				secret.Equals("name", "GREETING").Equals("set", true).Etc()
			})
		})

	client.ActingAs(&bob).
		PutJSON("/tenants/payments/apps/payments-api/envs/dev/settings/secrets/GREETING", map[string]any{
			"value": "from-secret-2",
		}).
		AssertRedirect("/tenants/payments/apps/payments-api/envs/dev/settings/variables").
		AssertSessionWhere[string]("status", func(status string) bool {
		return !strings.Contains(status, "from-secret-2")
	})

	if got, _ := store.SeedValue("payments-payments-api-dev", "GREETING"); got != "from-secret-2" {
		t.Fatalf("rotated value is %q, want from-secret-2", got)
	}

	version, err = model.Query[models.SecretVersion]().
		WhereEq("environment_id", environment.ID).
		WhereEq("name", "GREETING").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if version.Version != 2 {
		t.Errorf("version is %d, want 2", version.Version)
	}

	updated, err = model.Find[models.Environment](client.Context(), environment.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.SecretsGeneration != 2 {
		t.Errorf("secrets generation is %d, want 2", updated.SecretsGeneration)
	}
	client.AssertDatabaseHas("audit_events", db.Values{"action": "secret.rotated", "subject_type": "secret"})

	client.ActingAs(&bob).
		Delete("/tenants/payments/apps/payments-api/envs/dev/settings/secrets/GREETING").
		AssertRedirect("/tenants/payments/apps/payments-api/envs/dev/settings/variables")

	if _, ok := store.SeedValue("payments-payments-api-dev", "GREETING"); ok {
		t.Error("the value should be deleted")
	}

	updated, err = model.Find[models.Environment](client.Context(), environment.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.SecretsGeneration != 3 {
		t.Errorf("secrets generation is %d, want 3", updated.SecretsGeneration)
	}

	client.AssertDatabaseHas("audit_events", db.Values{"action": "secret.deleted", "subject_type": "secret"})

	client.ActingAs(&bob).
		Get("/tenants/payments/apps/payments-api/envs/dev").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.First("secret_statuses", func(secret *webtest.JSON) {
				secret.Equals("name", "GREETING").Equals("set", false).Etc()
			})
		})

	assertNoSecretValueInAudit(t, client, "from-secret-1", "from-secret-2")
	assertNoSecretValueInApplicationSettings(t, client, application.ID, "from-secret-1", "from-secret-2")
}

func TestAddingASecretNameUpdatesApplicationSettings(t *testing.T) {
	client := tests.New(t)
	tenant, application, _ := secretsFixture(t, client, nil)
	bob := client.Create(factories.User.State(factories.Identity(
		"dev-bob", "bob@dev.local", "Bob Developer", tenant.Group(models.RoleDeveloper),
	)))
	store := secrets.NewFake()
	services.From(client.Context()).Secrets = store

	client.ActingAs(&bob).
		PostJSON("/tenants/payments/apps/payments-api/envs/dev/settings/secrets", map[string]any{
			"name":  "STRIPE_API_KEY",
			"value": "sk_live_123",
		}).
		AssertRedirect("/tenants/payments/apps/payments-api/envs/dev/settings/variables")

	updated, err := model.Find[models.Application](client.Context(), application.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(updated.Settings.V.Env.Secrets) != 1 || updated.Settings.V.Env.Secrets[0] != "STRIPE_API_KEY" {
		t.Errorf("secrets are %v, want STRIPE_API_KEY", updated.Settings.V.Env.Secrets)
	}
	if updated.SettingsVersion != application.SettingsVersion+1 {
		t.Errorf("settings version is %d, want %d", updated.SettingsVersion, application.SettingsVersion+1)
	}
	if got, ok := store.SeedValue("payments-payments-api-dev", "STRIPE_API_KEY"); !ok || got != "sk_live_123" {
		t.Errorf("stored value is %q (present %v)", got, ok)
	}

	client.AssertDatabaseHas("audit_events", db.Values{"action": "secret.set", "subject_type": "secret"})
	client.AssertDatabaseHas("audit_events", db.Values{"action": "application.settings_updated"})
}

func TestInvalidSecretFormsNeverFlashTheValue(t *testing.T) {
	client := tests.New(t)
	tenant, _, _ := secretsFixture(t, client, nil)
	bob := client.Create(factories.User.State(factories.Identity(
		"dev-bob", "bob@dev.local", "Bob Developer", tenant.Group(models.RoleDeveloper),
	)))
	services.From(client.Context()).Secrets = secrets.NewFake()

	client.ActingAs(&bob).
		From("/tenants/payments/apps/payments-api/envs/dev/settings/variables").
		Post("/tenants/payments/apps/payments-api/envs/dev/settings/secrets", url.Values{
			"name":  {"not a valid name"},
			"value": {"sk_live_leak"},
		}).
		AssertRedirectBackWithErrors("name").
		AssertSessionHasInput("name", "not a valid name").
		AssertSessionMissingInput("value")
}

func TestSecretsPageShowsMissingNames(t *testing.T) {
	client := tests.New(t)
	tenant, _, _ := secretsFixture(t, client, []string{"GREETING", "OTHER"})
	services.From(client.Context()).Secrets = secrets.NewFake()
	bob := client.Create(factories.User.State(factories.Identity(
		"dev-bob", "bob@dev.local", "Bob Developer", tenant.Group(models.RoleDeveloper),
	)))

	client.ActingAs(&bob).
		Get("/tenants/payments/apps/payments-api/envs/dev/settings/variables").
		AssertOK().
		AssertInertia("environments/Settings").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("secrets", 2).
				First("secrets", func(secret *webtest.JSON) {
					secret.Equals("name", "GREETING").Equals("set", false).Etc()
				})
		})
}

func TestViewersCannotChangeSecrets(t *testing.T) {
	client := tests.New(t)
	tenant, _, _ := secretsFixture(t, client, []string{"GREETING"})
	services.From(client.Context()).Secrets = secrets.NewFake()
	dan := client.Create(factories.User.State(factories.Identity(
		"dev-dan", "dan@dev.local", "Dan Viewer", tenant.Group(models.RoleViewer),
	)))

	client.ActingAs(&dan).
		Get("/tenants/payments/apps/payments-api/envs/dev/settings/variables").
		AssertOK()
	client.ActingAs(&dan).
		PutJSON("/tenants/payments/apps/payments-api/envs/dev/settings/secrets/GREETING", map[string]any{"value": "x"}).
		AssertForbidden()
	client.ActingAs(&dan).
		PostJSON("/tenants/payments/apps/payments-api/envs/dev/settings/secrets", map[string]any{"name": "OTHER", "value": "x"}).
		AssertForbidden()
	client.ActingAs(&dan).
		Delete("/tenants/payments/apps/payments-api/envs/dev/settings/secrets/GREETING").
		AssertForbidden()
}

func TestProdSecretsNeedTheProdDeployerRole(t *testing.T) {
	client := tests.New(t)
	tenant := client.Create(factories.Tenant, func(tenant *models.Tenant) { tenant.Slug = "payments" })
	application := client.Create(factories.Application.For("tenant", tenant), func(application *models.Application) {
		application.Slug = "payments-api"
		application.Settings = db.NewJSON(settingsWithSecrets("payments-api", "GREETING"))
	})
	client.Create(factories.Environment.For("application", application).State(factories.Prod))
	services.From(client.Context()).Secrets = secrets.NewFake()

	bob := client.Create(factories.User.State(factories.Identity(
		"dev-bob", "bob@dev.local", "Bob Developer", tenant.Group(models.RoleDeveloper),
	)))
	carol := client.Create(factories.User.State(factories.Identity(
		"dev-carol", "carol@dev.local", "Carol Approver",
		tenant.Group(models.RoleDeveloper), tenant.Group(models.RoleProdDeployer),
	)))

	client.ActingAs(&bob).
		PutJSON("/tenants/payments/apps/payments-api/envs/prod/settings/secrets/GREETING", map[string]any{"value": "x"}).
		AssertForbidden()

	client.ActingAs(&carol).
		PutJSON("/tenants/payments/apps/payments-api/envs/prod/settings/secrets/GREETING", map[string]any{"value": "prod-value"}).
		AssertRedirect("/tenants/payments/apps/payments-api/envs/prod/settings/variables")
}

func TestSavingEnvironmentVariables(t *testing.T) {
	client := tests.New(t)
	tenant, _, environment := secretsFixture(t, client, nil)
	bob := client.Create(factories.User.State(factories.Identity(
		"dev-bob", "bob@dev.local", "Bob Developer", tenant.Group(models.RoleDeveloper),
	)))
	dispatched := eventtest.New(client)

	client.ActingAs(&bob).
		PutJSON("/tenants/payments/apps/payments-api/envs/dev/settings/variables", map[string]any{
			"env": []map[string]any{{"key": "DJANGO_ALLOWED_HOSTS", "value": "*"}},
		}).
		AssertRedirect("/tenants/payments/apps/payments-api/envs/dev/settings/variables")

	updated, err := model.Find[models.Environment](client.Context(), environment.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Env.V["DJANGO_ALLOWED_HOSTS"] != "*" {
		t.Errorf("env is %v, want DJANGO_ALLOWED_HOSTS=*", updated.Env.V)
	}

	dispatched.AssertDispatched(func(event events.EnvironmentUpdated) bool {
		return event.EnvironmentID == environment.ID
	})
}

func secretsFixture(t *testing.T, client *laraveltest.Client, names []string) (models.Tenant, models.Application, models.Environment) {
	t.Helper()

	tenant := client.Create(factories.Tenant, func(tenant *models.Tenant) {
		tenant.Slug = "payments"
		tenant.Name = "Payments Team"
	})
	application := client.Create(factories.Application.For("tenant", tenant), func(application *models.Application) {
		application.Slug = "payments-api"
		application.Name = "Payments API"
		application.Settings = db.NewJSON(settingsWithSecrets("payments-api", names...))
	})
	environment := client.Create(factories.Environment.For("application", application))

	return tenant, application, environment
}

func settingsWithSecrets(slug string, names ...string) renderer.AppSettings {
	return renderer.AppSettings{
		APIVersion: renderer.AppAPIVersion,
		Kind:       renderer.AppKind,
		Name:       slug,
		Runtime:    string(models.RuntimeDotnet),
		Processes: map[string]renderer.Process{
			"web": {Type: "web", Port: 8080, HealthCheck: "/healthz"},
		},
		Env: renderer.EnvSettings{Secrets: names},
	}
}

func assertNoSecretValueInAudit(t *testing.T, client *laraveltest.Client, values ...string) {
	t.Helper()

	auditEvents, err := model.Query[models.AuditEvent]().Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, event := range auditEvents {
		text := marshalForTest(event.Metadata.V)
		for _, value := range values {
			if strings.Contains(text, value) {
				t.Errorf("audit event %q metadata contains a secret value", event.Action)
			}
		}
	}
}

func assertNoSecretValueInApplicationSettings(t *testing.T, client *laraveltest.Client, applicationID int64, values ...string) {
	t.Helper()

	application, err := model.Find[models.Application](client.Context(), applicationID)
	if err != nil {
		t.Fatal(err)
	}
	text := marshalForTest(application.Settings.V)
	for _, value := range values {
		if strings.Contains(text, value) {
			t.Errorf("application settings contain a secret value")
		}
	}
}

func marshalForTest(value any) string {
	content, _ := json.Marshal(value)
	return string(content)
}
