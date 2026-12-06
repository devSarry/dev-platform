package feature_test

import (
	"errors"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/eventtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/events"
	"app/models"
	"app/observability"
	"app/services"
	"app/tests"
)

func TestTenantPagesFollowMembership(t *testing.T) {
	client := tests.New(t)
	client.Seed("platform")

	metrics := observability.NewMetricsFake()
	services.From(client.Context()).Metrics = metrics

	client.Post("/login", url.Values{"id": {"dev-dan"}}).AssertRedirect("/")

	client.Get("/tenants/payments").
		AssertOK().
		AssertInertia("tenants/Overview").
		AssertProp("tenant.slug", "payments").
		AssertProp("tenant.name", "Payments Team").
		AssertProp("environments.0.name", "dev").
		AssertProp("environments.0.application_name", "Payments API").
		AssertProp("environments.0.application_runtime", "dotnet")

	client.Get("/tenants/payments/applications").
		AssertOK().
		AssertInertia("tenants/Applications").
		AssertProp("applications.0.name", "Payments API").
		AssertProp("applications.0.runtime", "dotnet").
		AssertProp("applications.0.environments", 1)

	client.Get("/tenants/payments/network").
		AssertOK().
		AssertInertia("tenants/Network").
		AssertProp("environments.0.application_name", "Payments API")

	client.Get("/tenants/payments/resources").AssertOK().AssertInertia("tenants/Resources")
	client.Get("/tenants/payments/usage").AssertOK().AssertInertia("tenants/Usage")
	client.Get("/tenants/payments/settings").AssertOK().AssertInertia("tenants/Settings")

	client.Get("/tenants/nope").AssertNotFound().AssertInertia("Error")

	eve := client.NewBrowser()
	eve.Post("/login", url.Values{"id": {"dev-eve"}}).AssertRedirect("/")

	eve.Get("/tenants/payments").AssertForbidden().AssertInertia("Error")
	eve.Get("/tenants/payments/applications").AssertForbidden().AssertInertia("Error")
}

func TestTenantOverviewListsEnvironmentsWithRequestsAndDeployments(t *testing.T) {
	client := tests.New(t)

	tenant := client.Create(factories.Tenant, func(tenant *models.Tenant) {
		tenant.Slug = "payments"
		tenant.Name = "Payments Team"
	})
	application := client.Create(factories.Application.For("tenant", tenant), func(application *models.Application) {
		application.Slug = "payments-api"
		application.Name = "Payments API"
	})
	dev := client.Create(factories.Environment.For("application", application))
	client.Create(factories.Environment.For("application", application), func(environment *models.Environment) {
		environment.Name = "staging"
		environment.Tier = models.TierStaging
	})
	owner := client.Create(factories.User.State(factories.Identity(
		"dev-alice", "alice@dev.local", "Alice Owner", tenant.Group(models.RoleOwner),
	)))

	deployedAt := time.Now().UTC().Add(-13 * time.Hour)
	client.Create(
		factories.Deployment.For("environment", dev).For("triggered_by", owner),
		func(deployment *models.Deployment) {
			deployment.Status = models.DeploymentLive
			deployment.CommitMessage = new("Ship the new checkout")
			deployment.CommitSHA = new("abcdef1234567890")
			deployment.Branch = new("main")
			deployment.StartedAt = deployedAt
			deployment.CreatedAt = deployedAt
		},
	)

	now := time.Now().UTC()
	metrics := observability.NewMetricsFake()
	metrics.SummariesValue = map[string]observability.Summary{
		"payments-payments-api-dev": {
			Requests:  1284,
			Errors:    9,
			ErrorRate: 0.7,
			Points: []observability.Point{
				{Time: now.Add(-50 * time.Minute), Value: 2},
				{Time: now.Add(-25 * time.Minute), Value: 6},
				{Time: now, Value: 4},
			},
		},
		"payments-payments-api-staging": {Requests: 0, Points: []observability.Point{}},
	}
	services.From(client.Context()).Metrics = metrics

	client.ActingAs(&owner).
		Get("/tenants/payments").
		AssertOK().
		AssertInertia("tenants/Overview").
		AssertProp("tenant.slug", "payments").
		AssertProp("environments.0.name", "dev").
		AssertProp("environments.0.url", nil).
		AssertProp("environments.0.requests.requests", 1284).
		AssertProp("environments.0.requests.error_rate", 0.7).
		AssertProp("environments.0.deployment.status", "live").
		AssertProp("environments.0.deployment.commit_message", "Ship the new checkout").
		AssertProp("environments.0.deployment.branch", "main").
		AssertProp("environments.0.deployment.triggered_by_name", "Alice Owner").
		AssertProp("environments.1.name", "staging").
		AssertProp("environments.1.requests.requests", 0).
		AssertProp("environments.1.deployment", nil).
		AssertProp("alerts", []any{}).
		AssertProp("metrics_error", "").
		AssertProp("can.manageApplications", true)

	queries := metrics.SummaryQueries()
	if len(queries) != 1 {
		t.Fatalf("got %d metrics queries, want one batched lookup: %+v", len(queries), queries)
	}
	if len(queries[0].Namespaces) != 2 ||
		queries[0].Namespaces[0] != "payments-payments-api-dev" ||
		queries[0].Namespaces[1] != "payments-payments-api-staging" {
		t.Fatalf("unexpected namespaces: %+v", queries[0].Namespaces)
	}
	if queries[0].Step != 25*time.Minute {
		t.Fatalf("step is %s, want 24 points over 10h", queries[0].Step)
	}
	if span := queries[0].End.Sub(queries[0].Start); span != 10*time.Hour {
		t.Fatalf("window is %s, want 10h", span)
	}
}

func TestTenantOverviewSurvivesMetricsFailures(t *testing.T) {
	client := tests.New(t)
	tenant, _, _ := deploymentFixture(t, client)
	owner := client.Create(factories.User.State(factories.Identity(
		"dev-alice", "alice@dev.local", "Alice Owner", tenant.Group(models.RoleOwner),
	)))

	metrics := observability.NewMetricsFake()
	metrics.Err = errors.New("prometheus is down")
	services.From(client.Context()).Metrics = metrics

	client.ActingAs(&owner).
		Get("/tenants/payments").
		AssertOK().
		AssertInertia("tenants/Overview").
		AssertProp("environments.0.requests", nil).
		AssertProp("metrics_error", "prometheus is down")
}

func TestOutsidersCannotViewTenantOverview(t *testing.T) {
	client := tests.New(t)
	deploymentFixture(t, client)
	outsider := client.Create(factories.User)
	services.From(client.Context()).Metrics = observability.NewMetricsFake()

	client.ActingAs(&outsider).Get("/tenants/payments").AssertForbidden().AssertInertia("Error")
}

func TestPlatformAdminsCreateTenants(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Identity(
		"dev-admin", "admin@dev.local", "Ada Admin", models.PlatformAdminGroup,
	)))
	dispatched := eventtest.New(client)

	client.ActingAs(&admin).
		Get("/tenants/create").
		AssertOK().
		AssertInertia("tenants/Create")

	client.ActingAs(&admin).
		Post("/tenants", url.Values{
			"slug":        {"acme"},
			"name":        {"Acme Team"},
			"description": {"Acme deploys everything."},
		}).
		AssertRedirect("/tenants/acme")

	client.ActingAs(&admin).Get("/tenants/acme").AssertOK().AssertInertia("tenants/Overview")

	tenant, err := model.Query[models.Tenant]().WhereEq("slug", "acme").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if tenant.Name != "Acme Team" || tenant.Description == nil || *tenant.Description != "Acme deploys everything." {
		t.Errorf("tenant is %+v, want the submitted name and description", tenant)
	}

	for _, role := range models.AllRoles() {
		group := "plat-acme-" + string(role)
		client.AssertDatabaseHas("group_mappings", db.Values{
			"provider":    "static",
			"external_id": group,
			"group_name":  group,
		})
	}

	client.AssertDatabaseHas("audit_events", db.Values{
		"action":       "tenant.created",
		"subject_type": "tenant",
		"subject_id":   tenant.ID,
	})

	dispatched.AssertDispatched(func(created events.TenantCreated) bool {
		return created.TenantID == tenant.ID
	})
}

func TestCreatingTenantsRequiresAPlatformAdmin(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User.State(factories.Identity(
		"dev-alice", "alice@dev.local", "Alice Owner", "plat-payments-owner",
	)))

	client.ActingAs(&owner).Get("/tenants/create").AssertForbidden()
	client.ActingAs(&owner).
		Post("/tenants", url.Values{"slug": {"acme"}, "name": {"Acme"}}).
		AssertForbidden()

	client.AssertDatabaseCount("tenants", 0)
}

func TestTenantSlugsMustBeUniqueDNSLabels(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Identity(
		"dev-admin", "admin@dev.local", "Ada Admin", models.PlatformAdminGroup,
	)))
	client.Create(factories.Tenant, func(tenant *models.Tenant) { tenant.Slug = "acme" })

	client.ActingAs(&admin).
		From("/tenants/create").
		Post("/tenants", url.Values{"slug": {"acme"}, "name": {"Acme"}}).
		AssertRedirectBackWithErrors("slug")

	client.ActingAs(&admin).
		From("/tenants/create").
		Post("/tenants", url.Values{"slug": {"Acme Team"}, "name": {"Acme"}}).
		AssertRedirectBackWithErrors("slug")

	client.AssertDatabaseCount("tenants", 1)
}

func TestTenantSettingsEditTheTenantForOwners(t *testing.T) {
	client := tests.New(t)
	tenant := client.Create(factories.Tenant, func(tenant *models.Tenant) {
		tenant.Slug = "payments"
		tenant.Name = "Payments Team"
		tenant.Description = new("Old description")
	})
	owner := client.Create(factories.User.State(factories.Identity(
		"dev-alice", "alice@dev.local", "Alice Owner", tenant.Group(models.RoleOwner),
	)))
	viewer := client.Create(factories.User.State(factories.Identity(
		"dev-dan", "dan@dev.local", "Dan Viewer", tenant.Group(models.RoleViewer),
	)))

	client.ActingAs(&owner).
		Get("/tenants/payments/settings").
		AssertOK().
		AssertInertia("tenants/Settings").
		AssertProp("tenant.name", "Payments Team").
		AssertProp("can.manageTenant", true)

	client.ActingAs(&owner).
		Put("/tenants/payments/settings", url.Values{
			"name":        {"Payments Platform"},
			"description": {"Money moves here."},
		}).
		AssertRedirect("/tenants/payments/settings")

	tenant, err := model.Query[models.Tenant]().WhereEq("slug", "payments").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if tenant.Name != "Payments Platform" || tenant.Description == nil || *tenant.Description != "Money moves here." {
		t.Fatalf("tenant is %+v, want the saved name and description", tenant)
	}

	client.AssertDatabaseHas("audit_events", db.Values{"action": "tenant.updated"})

	client.ActingAs(&viewer).
		Get("/tenants/payments/settings").
		AssertOK().
		AssertProp("can.manageTenant", false)

	client.ActingAs(&viewer).
		From("/tenants/payments/settings").
		Put("/tenants/payments/settings", url.Values{"name": {"Hijacked"}}).
		AssertForbidden()
}

func TestTenantSettingsSubPagesAndLegacyRedirects(t *testing.T) {
	client := tests.New(t)
	tenant := client.Create(factories.Tenant, func(tenant *models.Tenant) {
		tenant.Slug = "payments"
		tenant.Name = "Payments Team"
	})
	alice := client.Create(factories.User.State(factories.Identity(
		"dev-alice", "alice@dev.local", "Alice Owner", tenant.Group(models.RoleOwner),
	)))

	if err := models.RecordAudit(client.Context(), &alice, &tenant.ID, "application.created", "application", nil, map[string]any{
		"slug": "payments-api",
	}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&alice).
		WithoutRedirects().
		Get("/tenants/payments/members").
		AssertRedirect("/tenants/payments/settings/members")

	client.ActingAs(&alice).
		WithoutRedirects().
		Get("/tenants/payments/audit").
		AssertRedirect("/tenants/payments/settings/audit")

	client.ActingAs(&alice).
		Get("/tenants/payments/settings/members").
		AssertOK().
		AssertInertia("tenants/Members").
		AssertProp("roles.0.role", "owner").
		AssertProp("roles.0.group", "plat-payments-owner").
		AssertProp("roles.0.users.0.email", "alice@dev.local")

	client.ActingAs(&alice).
		Get("/tenants/payments/settings/audit").
		AssertOK().
		AssertInertia("tenants/Audit").
		AssertProp("events.0.actor_email", "alice@dev.local").
		AssertProp("events.0.action", "application.created")
}

func TestDashboardLandsSingleTenantUsersInTheirTenant(t *testing.T) {
	client := tests.New(t)
	tenant := client.Create(factories.Tenant, func(tenant *models.Tenant) {
		tenant.Slug = "payments"
		tenant.Name = "Payments Team"
	})
	viewer := client.Create(factories.User.State(factories.Identity(
		"dev-dan", "dan@dev.local", "Dan Viewer", tenant.Group(models.RoleViewer),
	)))

	client.ActingAs(&viewer).Get("/").AssertRedirect("/tenants/payments")

	client.Create(factories.Tenant, func(tenant *models.Tenant) {
		tenant.Slug = "sandbox"
		tenant.Name = "Sandbox Team"
	})
	if err := model.Update(client.Context(), &viewer, db.Values{
		"groups": db.NewJSON([]string{tenant.Group(models.RoleViewer), "plat-sandbox-viewer"}),
	}); err != nil {
		t.Fatal(err)
	}

	viewer, err := model.Query[models.User]().WhereEq("id", viewer.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&viewer).
		Get("/").
		AssertOK().
		AssertInertia("Dashboard").
		AssertProp("tenants.0.slug", "payments").
		AssertProp("tenants.1.slug", "sandbox")
}

func TestPlatformAdminsKeepTheTenantGrid(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Identity(
		"dev-admin", "admin@dev.local", "Ada Admin", models.PlatformAdminGroup,
	)))
	client.Create(factories.Tenant, func(tenant *models.Tenant) {
		tenant.Slug = "payments"
		tenant.Name = "Payments Team"
	})

	client.ActingAs(&admin).
		Get("/").
		AssertOK().
		AssertInertia("Dashboard").
		AssertProp("tenants.0.slug", "payments")
}
