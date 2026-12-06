package feature_test

import (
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
	"app/tests"
)

func TestDevelopersUpdateClusterSettings(t *testing.T) {
	client := tests.New(t)
	tenant, application, environment := clusterFixture(t, client, models.TierDev)
	bob := client.Create(factories.User.State(factories.Identity(
		"dev-bob", "bob@dev.local", "Bob Developer", tenant.Group(models.RoleDeveloper),
	)))
	dispatched := eventtest.New(client)

	client.ActingAs(&bob).
		PutJSON("/tenants/payments/apps/payments-api/envs/dev/settings/cluster", map[string]any{
			"process":                  "web",
			"compute":                  "flex-512",
			"min":                      1,
			"max":                      3,
			"target":                   50,
			"scale_to_zero":            true,
			"sleep_after_minutes":      5,
			"wake_up_interval_minutes": 2,
			"scheduler":                false,
		}).
		AssertRedirect("/tenants/payments/apps/payments-api/envs/dev")

	updated, err := model.Find[models.Environment](client.Context(), environment.ID)
	if err != nil {
		t.Fatal(err)
	}
	override := updated.ClusterSettings.V.Processes["web"]
	if override.Compute != "flex-512" || override.MinScale != 1 || override.MaxScale != 3 || override.Target != 50 {
		t.Errorf("unexpected override: %+v", override)
	}
	if override.ScaleToZero == nil || !*override.ScaleToZero {
		t.Error("scale to zero should be enabled")
	}
	if override.SleepAfterMinutes != 5 || override.WakeUpIntervalMinutes != 2 {
		t.Errorf("unexpected retention: %+v", override)
	}
	if updated.ClusterSettings.V.Scheduler == nil || *updated.ClusterSettings.V.Scheduler {
		t.Error("the scheduler should be disabled")
	}
	if updated.ApplicationID != application.ID {
		t.Error("the environment belongs to the wrong application")
	}

	client.AssertDatabaseHas("audit_events", db.Values{
		"action":       "cluster_settings.updated",
		"subject_type": "environment",
	})
	dispatched.AssertDispatched(func(event events.EnvironmentUpdated) bool {
		return event.EnvironmentID == environment.ID
	})
}

func TestOwnersUpdateClusterSettings(t *testing.T) {
	client := tests.New(t)
	tenant, _, environment := clusterFixture(t, client, models.TierDev)
	alice := client.Create(factories.User.State(factories.Identity(
		"dev-alice", "alice@dev.local", "Alice Owner", tenant.Group(models.RoleOwner),
	)))

	client.ActingAs(&alice).
		PutJSON("/tenants/payments/apps/payments-api/envs/dev/settings/cluster", map[string]any{
			"process":       "web",
			"compute":       "pro-2g",
			"min":           1,
			"max":           2,
			"scale_to_zero": false,
		}).
		AssertRedirect("/tenants/payments/apps/payments-api/envs/dev")

	updated, err := model.Find[models.Environment](client.Context(), environment.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.ClusterSettings.V.Processes["web"].Compute != "pro-2g" {
		t.Errorf("compute is %q, want pro-2g", updated.ClusterSettings.V.Processes["web"].Compute)
	}
}

func TestClusterSettingsRejectUnknownPresets(t *testing.T) {
	client := tests.New(t)
	tenant, _, _ := clusterFixture(t, client, models.TierDev)
	bob := client.Create(factories.User.State(factories.Identity(
		"dev-bob", "bob@dev.local", "Bob Developer", tenant.Group(models.RoleDeveloper),
	)))

	client.ActingAs(&bob).
		PutJSON("/tenants/payments/apps/payments-api/envs/dev/settings/cluster", map[string]any{
			"process":       "web",
			"compute":       "mega-9",
			"min":           0,
			"max":           2,
			"scale_to_zero": true,
		}).
		AssertUnprocessable().
		AssertInvalid("compute")
}

func TestProdClusterSettingsKeepAnInstance(t *testing.T) {
	client := tests.New(t)
	tenant, _, environment := clusterFixture(t, client, models.TierProd)
	alice := client.Create(factories.User.State(factories.Identity(
		"dev-alice", "alice@dev.local", "Alice Owner", tenant.Group(models.RoleOwner),
	)))

	client.ActingAs(&alice).
		PutJSON("/tenants/payments/apps/payments-api/envs/prod/settings/cluster", map[string]any{
			"process":       "web",
			"compute":       "flex-1g",
			"min":           0,
			"max":           2,
			"scale_to_zero": false,
		}).
		AssertUnprocessable().
		AssertInvalid("min")

	client.ActingAs(&alice).
		PutJSON("/tenants/payments/apps/payments-api/envs/prod/settings/cluster", map[string]any{
			"process":       "web",
			"compute":       "flex-1g",
			"min":           1,
			"max":           2,
			"scale_to_zero": true,
		}).
		AssertUnprocessable().
		AssertInvalid("scale_to_zero")

	client.ActingAs(&alice).
		PutJSON("/tenants/payments/apps/payments-api/envs/prod/settings/cluster", map[string]any{
			"process":       "web",
			"compute":       "flex-1g",
			"min":           1,
			"max":           4,
			"scale_to_zero": false,
		}).
		AssertRedirect("/tenants/payments/apps/payments-api/envs/prod")

	updated, err := model.Find[models.Environment](client.Context(), environment.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.ClusterSettings.V.Processes["web"].MaxScale != 4 {
		t.Errorf("max scale is %d, want 4", updated.ClusterSettings.V.Processes["web"].MaxScale)
	}
}

func TestViewersCannotChangeClusterSettings(t *testing.T) {
	client := tests.New(t)
	tenant, _, _ := clusterFixture(t, client, models.TierDev)
	dan := client.Create(factories.User.State(factories.Identity(
		"dev-dan", "dan@dev.local", "Dan Viewer", tenant.Group(models.RoleViewer),
	)))

	client.ActingAs(&dan).
		PutJSON("/tenants/payments/apps/payments-api/envs/dev/settings/cluster", map[string]any{
			"process": "web",
			"compute": "flex-256",
			"min":     0,
			"max":     1,
		}).
		AssertForbidden()

	client.ActingAs(&dan).
		PostJSON("/tenants/payments/apps/payments-api/envs/dev/settings/cluster/processes", map[string]any{
			"name": "queue",
			"type": "worker",
		}).
		AssertForbidden()
}

func TestEnvironmentShowCarriesClusterCostEstimate(t *testing.T) {
	client := tests.New(t)
	tenant, _, _ := clusterFixture(t, client, models.TierDev)
	bob := client.Create(factories.User.State(factories.Identity(
		"dev-bob", "bob@dev.local", "Bob Developer", tenant.Group(models.RoleDeveloper),
	)))

	client.ActingAs(&bob).
		PutJSON("/tenants/payments/apps/payments-api/envs/dev/settings/cluster", map[string]any{
			"process":       "web",
			"compute":       "flex-512",
			"min":           1,
			"max":           3,
			"scale_to_zero": true,
		}).
		AssertRedirect("/tenants/payments/apps/payments-api/envs/dev")

	client.ActingAs(&bob).
		Get("/tenants/payments/apps/payments-api/envs/dev").
		AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("cluster.presets", 4).
				Equals("cluster.price_per_vcpu", 8.0).
				First("cluster.processes", func(process *webtest.JSON) {
					process.
						Equals("name", "web").
						Equals("compute_label", "Flex 512 MiB · 0.5 vCPU").
						Equals("min", 1).
						Equals("max", 3).
						Equals("monthly_cost", 15.0).
						Etc()
				})
		})
}

func TestAddingBackgroundProcesses(t *testing.T) {
	client := tests.New(t)
	tenant, application, _ := clusterFixture(t, client, models.TierDev)
	bob := client.Create(factories.User.State(factories.Identity(
		"dev-bob", "bob@dev.local", "Bob Developer", tenant.Group(models.RoleDeveloper),
	)))

	client.ActingAs(&bob).
		PostJSON("/tenants/payments/apps/payments-api/envs/dev/settings/cluster/processes", map[string]any{
			"name": "queue",
			"type": "worker",
		}).
		AssertRedirect("/tenants/payments/apps/payments-api/envs/dev")

	updated, err := model.Find[models.Application](client.Context(), application.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Settings.V.Processes["queue"].Type != "worker" {
		t.Errorf("the queue worker was not added: %+v", updated.Settings.V.Processes)
	}
	if updated.SettingsVersion != application.SettingsVersion+1 {
		t.Errorf("settings version is %d, want %d", updated.SettingsVersion, application.SettingsVersion+1)
	}
	client.AssertDatabaseHas("audit_events", db.Values{"action": "application.settings_updated"})

	client.ActingAs(&bob).
		PostJSON("/tenants/payments/apps/payments-api/envs/dev/settings/cluster/processes", map[string]any{
			"name": "Bad Name",
			"type": "worker",
		}).
		AssertUnprocessable().
		AssertInvalid("name")

	client.ActingAs(&bob).
		PostJSON("/tenants/payments/apps/payments-api/envs/dev/settings/cluster/processes", map[string]any{
			"name": "listener",
			"type": "handler",
		}).
		AssertUnprocessable().
		AssertInvalid("trigger_kind")
}

func clusterFixture(t *testing.T, client *laraveltest.Client, tier models.Tier) (models.Tenant, models.Application, models.Environment) {
	t.Helper()

	tenant := client.Create(factories.Tenant, func(tenant *models.Tenant) {
		tenant.Slug = "payments"
		tenant.Name = "Payments Team"
	})
	application := client.Create(factories.Application.For("tenant", tenant), func(application *models.Application) {
		application.Slug = "payments-api"
		application.Name = "Payments API"
		application.Settings = db.NewJSON(renderer.AppSettings{
			APIVersion: renderer.AppAPIVersion,
			Kind:       renderer.AppKind,
			Name:       "payments-api",
			Runtime:    string(models.RuntimePython),
			Processes: map[string]renderer.Process{
				"web": {Type: "web", Port: 8080, HealthCheck: "/healthz"},
			},
		})
	})

	var environment models.Environment
	if tier == models.TierProd {
		environment = client.Create(factories.Environment.For("application", application).State(factories.Prod))
	} else {
		environment = client.Create(factories.Environment.For("application", application))
	}

	return tenant, application, environment
}
