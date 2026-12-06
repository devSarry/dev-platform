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

func TestEnvironmentNamesDeriveTierAndTriggerDefaults(t *testing.T) {
	client := tests.New(t)
	tenant := client.Create(factories.Tenant, func(tenant *models.Tenant) { tenant.Slug = "payments" })
	application := client.Create(factories.Application.For("tenant", tenant), func(application *models.Application) {
		application.Slug = "payments-api"
	})
	alice := client.Create(factories.User.State(factories.Identity(
		"dev-alice", "alice@dev.local", "Alice Owner", tenant.Group(models.RoleOwner),
	)))
	dispatched := eventtest.New(client)

	client.ActingAs(&alice).
		PostJSON("/tenants/payments/apps/payments-api/envs", map[string]any{"name": "dev"}).
		AssertRedirect("/tenants/payments/apps/payments-api/envs/dev")

	client.ActingAs(&alice).
		PostJSON("/tenants/payments/apps/payments-api/envs", map[string]any{"name": "staging"}).
		AssertRedirect("/tenants/payments/apps/payments-api/envs/staging")

	client.ActingAs(&alice).
		PostJSON("/tenants/payments/apps/payments-api/envs", map[string]any{"name": "pr-12"}).
		AssertRedirect("/tenants/payments/apps/payments-api/envs/pr-12")

	environments, err := model.Query[models.Environment]().
		WhereEq("application_id", application.ID).
		OrderBy("name").
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(environments) != 3 {
		t.Fatalf("created %d environments, want 3", len(environments))
	}

	expected := map[string]struct {
		tier    models.Tier
		trigger models.DeployTrigger
	}{
		"dev":     {models.TierDev, models.DeployAuto},
		"pr-12":   {models.TierPreview, models.DeployAuto},
		"staging": {models.TierStaging, models.DeployCI},
	}
	for _, environment := range environments {
		want := expected[environment.Name]
		if environment.Tier != want.tier {
			t.Errorf("%s tier is %q, want %q", environment.Name, environment.Tier, want.tier)
		}
		if environment.DeployTrigger != want.trigger {
			t.Errorf("%s trigger is %q, want %q", environment.Name, environment.DeployTrigger, want.trigger)
		}
		if environment.Cluster != "local" {
			t.Errorf("%s cluster is %q, want local", environment.Name, environment.Cluster)
		}
		if environment.Status != models.StatusPending {
			t.Errorf("%s status is %q, want pending", environment.Name, environment.Status)
		}
	}

	client.AssertDatabaseCount("audit_events", 3)
	dispatched.AssertDispatchedTimes[events.EnvironmentCreated](3)
}

func TestEnvironmentNamesAreValidatedPerApplication(t *testing.T) {
	client := tests.New(t)
	tenant := client.Create(factories.Tenant, func(tenant *models.Tenant) { tenant.Slug = "payments" })
	application := client.Create(factories.Application.For("tenant", tenant), func(application *models.Application) {
		application.Slug = "payments-api"
	})
	client.Create(factories.Environment.For("application", application))
	alice := client.Create(factories.User.State(factories.Identity(
		"dev-alice", "alice@dev.local", "Alice Owner", tenant.Group(models.RoleOwner),
	)))

	client.ActingAs(&alice).
		PostJSON("/tenants/payments/apps/payments-api/envs", map[string]any{"name": "dev"}).
		AssertUnprocessable().
		AssertInvalid("name")

	client.ActingAs(&alice).
		PostJSON("/tenants/payments/apps/payments-api/envs", map[string]any{"name": "feature"}).
		AssertUnprocessable().
		AssertInvalid("name")
}

func TestOwnersUpdateAndDeleteEnvironments(t *testing.T) {
	client := tests.New(t)
	tenant := client.Create(factories.Tenant, func(tenant *models.Tenant) { tenant.Slug = "payments" })
	application := client.Create(factories.Application.For("tenant", tenant), func(application *models.Application) {
		application.Slug = "payments-api"
	})
	environment := client.Create(factories.Environment.For("application", application), func(environment *models.Environment) {
		environment.Name = "staging"
		environment.Tier = models.TierStaging
		environment.DeployTrigger = models.DeployCI
	})
	alice := client.Create(factories.User.State(factories.Identity(
		"dev-alice", "alice@dev.local", "Alice Owner", tenant.Group(models.RoleOwner),
	)))
	dispatched := eventtest.New(client)

	client.ActingAs(&alice).
		Get("/tenants/payments/apps/payments-api/envs/staging/settings").
		AssertOK().
		AssertInertia("environments/Settings")

	client.ActingAs(&alice).
		PutJSON("/tenants/payments/apps/payments-api/envs/staging", map[string]any{
			"deploy_trigger": "manual",
			"scale_to_zero":  true,
			"env":            []map[string]any{{"key": "FEATURE_FLAG", "value": "on"}},
		}).
		AssertRedirect("/tenants/payments/apps/payments-api/envs/staging")

	updated, err := model.Query[models.Environment]().WhereEq("id", environment.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if updated.DeployTrigger != models.DeployManual {
		t.Errorf("trigger is %q, want manual", updated.DeployTrigger)
	}
	if updated.ScaleToZero == nil || !*updated.ScaleToZero {
		t.Errorf("scale to zero is %v, want true", updated.ScaleToZero)
	}
	if updated.Env.V["FEATURE_FLAG"] != "on" {
		t.Errorf("env is %v, want FEATURE_FLAG=on", updated.Env.V)
	}

	client.AssertDatabaseHas("audit_events", db.Values{
		"action":       "environment.updated",
		"subject_type": "environment",
		"subject_id":   environment.ID,
	})
	dispatched.AssertDispatched(func(updated events.EnvironmentUpdated) bool {
		return updated.EnvironmentID == environment.ID
	})

	client.ActingAs(&alice).
		Delete("/tenants/payments/apps/payments-api/envs/staging").
		AssertRedirect("/tenants/payments/apps/payments-api")
	client.AssertModelMissing(&environment)

	client.AssertDatabaseHas("audit_events", db.Values{
		"action":       "environment.deleted",
		"subject_type": "environment",
		"subject_id":   environment.ID,
	})
	dispatched.AssertDispatched(func(deleted events.EnvironmentDeleted) bool {
		return deleted.TenantID == tenant.ID &&
			deleted.ApplicationID == application.ID &&
			deleted.Name == "staging"
	})
}

func TestViewersCannotChangeEnvironments(t *testing.T) {
	client := tests.New(t)
	tenant := client.Create(factories.Tenant, func(tenant *models.Tenant) { tenant.Slug = "payments" })
	application := client.Create(factories.Application.For("tenant", tenant), func(application *models.Application) {
		application.Slug = "payments-api"
	})
	client.Create(factories.Environment.For("application", application))
	dan := client.Create(factories.User.State(factories.Identity(
		"dev-dan", "dan@dev.local", "Dan Viewer", tenant.Group(models.RoleViewer),
	)))

	client.ActingAs(&dan).Get("/tenants/payments/apps/payments-api/envs/dev").AssertOK()
	client.ActingAs(&dan).
		PostJSON("/tenants/payments/apps/payments-api/envs", map[string]any{"name": "staging"}).
		AssertForbidden()
	client.ActingAs(&dan).
		PutJSON("/tenants/payments/apps/payments-api/envs/dev", map[string]any{"deploy_trigger": "manual"}).
		AssertForbidden()
	client.ActingAs(&dan).
		Delete("/tenants/payments/apps/payments-api/envs/dev").
		AssertForbidden()
}
