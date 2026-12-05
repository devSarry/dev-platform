package feature_test

import (
	"slices"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestFactoriesCreateThePlatformDomain(t *testing.T) {
	client := tests.New(t)
	tenant := client.Create(factories.Tenant, func(tenant *models.Tenant) {
		tenant.Slug = "payments"
		tenant.Name = "Payments Team"
	})
	application := client.Create(factories.Application.For("tenant", tenant), func(application *models.Application) {
		application.Slug = "payments-api"
	})
	environment := client.Create(factories.Environment.For("application", application))

	if environment.DeployTrigger != models.DeployAuto {
		t.Errorf("deploy trigger is %q, want %q", environment.DeployTrigger, models.DeployAuto)
	}
	if environment.Status != models.StatusPending {
		t.Errorf("status is %q, want %q", environment.Status, models.StatusPending)
	}
	if environment.Cluster != "local" {
		t.Errorf("cluster is %q, want local", environment.Cluster)
	}
	if _, ok := application.Settings.V.Processes["web"]; !ok || len(application.Settings.V.Processes) != 1 {
		t.Errorf("settings processes are %+v, want one web process", application.Settings.V.Processes)
	}

	loaded, err := model.Query[models.Environment]().
		With("application.tenant").
		WhereEq("id", environment.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if got, want := loaded.Namespace(), "payments-payments-api-dev"; got != want {
		t.Errorf("namespace is %q, want %q", got, want)
	}
}

func TestEnvironmentNamesAndTriggersFollowTheirTier(t *testing.T) {
	tiers := map[string]models.Tier{
		"dev":     models.TierDev,
		"staging": models.TierStaging,
		"prod":    models.TierProd,
		"pr-42":   models.TierPreview,
	}
	for name, want := range tiers {
		if got := models.TierFor(name); got != want {
			t.Errorf("TierFor(%q) is %q, want %q", name, got, want)
		}
	}

	triggers := map[models.Tier]models.DeployTrigger{
		models.TierPreview: models.DeployAuto,
		models.TierDev:     models.DeployAuto,
		models.TierStaging: models.DeployCI,
		models.TierProd:    models.DeployManual,
	}
	for tier, want := range triggers {
		if got := models.DefaultDeployTrigger(tier); got != want {
			t.Errorf("DefaultDeployTrigger(%q) is %q, want %q", tier, got, want)
		}
	}
}

func TestTenantRolesAndAbilities(t *testing.T) {
	client := tests.New(t)
	payments := client.Create(factories.Tenant, func(tenant *models.Tenant) {
		tenant.Slug = "payments"
		tenant.Name = "Payments Team"
	})
	application := client.Create(factories.Application.For("tenant", payments))
	dev := client.Create(factories.Environment.For("application", application))
	prod := client.Create(factories.Environment.For("application", application).State(factories.Prod))

	alice := client.Create(factories.User.State(factories.Identity(
		"dev-alice", "alice@dev.local", "Alice Owner",
		payments.Group(models.RoleOwner),
	)))
	bob := client.Create(factories.User.State(factories.Identity(
		"dev-bob", "bob@dev.local", "Bob Developer",
		payments.Group(models.RoleDeveloper),
	)))
	carol := client.Create(factories.User.State(factories.Identity(
		"dev-carol", "carol@dev.local", "Carol Approver",
		payments.Group(models.RoleDeveloper), payments.Group(models.RoleProdDeployer),
	)))
	dan := client.Create(factories.User.State(factories.Identity(
		"dev-dan", "dan@dev.local", "Dan Viewer",
		payments.Group(models.RoleViewer),
	)))
	eve := client.Create(factories.User.State(factories.Identity(
		"dev-eve", "eve@dev.local", "Eve Outsider",
	)))

	cases := []struct {
		name        string
		user        *models.User
		roles       []models.Role
		view        bool
		manage      bool
		deployDev   bool
		deployProd  bool
		editOverlay bool
	}{
		{"alice", &alice, []models.Role{models.RoleOwner}, true, true, true, false, true},
		{"bob", &bob, []models.Role{models.RoleDeveloper}, true, false, true, false, true},
		{"carol", &carol, []models.Role{models.RoleDeveloper, models.RoleProdDeployer}, true, false, true, true, true},
		{"dan", &dan, []models.Role{models.RoleViewer}, true, false, false, false, false},
		{"eve", &eve, nil, false, false, false, false, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.user.RolesIn(payments); !slices.Equal(got, tc.roles) {
				t.Errorf("RolesIn is %v, want %v", got, tc.roles)
			}
			if got := tc.user.CanViewTenant(payments); got != tc.view {
				t.Errorf("CanViewTenant is %v, want %v", got, tc.view)
			}
			if got := tc.user.CanManageApplications(payments); got != tc.manage {
				t.Errorf("CanManageApplications is %v, want %v", got, tc.manage)
			}
			if got := tc.user.CanManageEnvironments(payments); got != tc.manage {
				t.Errorf("CanManageEnvironments is %v, want %v", got, tc.manage)
			}
			if got := tc.user.CanDeployTo(payments, dev); got != tc.deployDev {
				t.Errorf("CanDeployTo(dev) is %v, want %v", got, tc.deployDev)
			}
			if got := tc.user.CanDeployTo(payments, prod); got != tc.deployProd {
				t.Errorf("CanDeployTo(prod) is %v, want %v", got, tc.deployProd)
			}
			if got := tc.user.CanEditOverrides(payments); got != tc.editOverlay {
				t.Errorf("CanEditOverrides is %v, want %v", got, tc.editOverlay)
			}

			allowed, err := auth.Allows(client.Context(), tc.user, models.ViewTenant(payments))
			if err != nil {
				t.Fatal(err)
			}
			if allowed != tc.view {
				t.Errorf("ViewTenant ability is %v, want %v", allowed, tc.view)
			}
		})
	}

	if !alice.HasGroup(payments.Group(models.RoleOwner)) {
		t.Error("alice should hold the payments owner group")
	}
	if alice.HasGroup("plat-sandbox-owner") {
		t.Error("alice should not hold the sandbox owner group")
	}
}

func TestRecordAuditWritesAnEvent(t *testing.T) {
	client := tests.New(t)
	payments := client.Create(factories.Tenant, func(tenant *models.Tenant) {
		tenant.Slug = "payments"
		tenant.Name = "Payments Team"
	})
	alice := client.Create(factories.User.State(factories.Identity(
		"dev-alice", "alice@dev.local", "Alice Owner",
		payments.Group(models.RoleOwner),
	)))

	err := models.RecordAudit(client.Context(), &alice, &payments.ID, "tenant.created", "tenant", &payments.ID, map[string]any{
		"name": payments.Name,
	})
	if err != nil {
		t.Fatal(err)
	}

	event, err := model.Query[models.AuditEvent]().
		WhereEq("action", "tenant.created").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if event.ActorUserID == nil || *event.ActorUserID != alice.ID {
		t.Errorf("actor user ID is %v, want %d", event.ActorUserID, alice.ID)
	}
	if event.ActorExternalID != "dev-alice" {
		t.Errorf("actor external ID is %q, want dev-alice", event.ActorExternalID)
	}
	if event.ActorEmail != alice.Email {
		t.Errorf("actor email is %q, want %q", event.ActorEmail, alice.Email)
	}
	if event.TenantID == nil || *event.TenantID != payments.ID {
		t.Errorf("tenant ID is %v, want %d", event.TenantID, payments.ID)
	}
	if event.SubjectID == nil || *event.SubjectID != payments.ID {
		t.Errorf("subject ID is %v, want %d", event.SubjectID, payments.ID)
	}
	if event.SubjectType != "tenant" {
		t.Errorf("subject type is %q, want tenant", event.SubjectType)
	}
	if event.Metadata.V["name"] != payments.Name {
		t.Errorf("metadata is %v, want the tenant name", event.Metadata.V)
	}
	if event.CreatedAt.IsZero() {
		t.Error("expected an audit event timestamp")
	}
}

func TestPlatformSeederCreatesTheDemoTenants(t *testing.T) {
	client := tests.New(t)

	client.Seed("platform")

	tenants, err := model.Query[models.Tenant]().OrderBy("slug").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(tenants) != 2 {
		t.Fatalf("seeded %d tenants, want 2", len(tenants))
	}
	if tenants[0].Slug != "payments" || tenants[0].Name != "Payments Team" {
		t.Errorf("first tenant is %+v, want payments / Payments Team", tenants[0])
	}
	if tenants[1].Slug != "sandbox" || tenants[1].Name != "Sandbox Team" {
		t.Errorf("second tenant is %+v, want sandbox / Sandbox Team", tenants[1])
	}

	application, err := model.Query[models.Application]().
		WhereEq("slug", "payments-api").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if application.Runtime != models.RuntimeDotnet {
		t.Errorf("application runtime is %q, want dotnet", application.Runtime)
	}
	if len(application.Settings.V.Processes) != 1 {
		t.Fatalf("application has %d processes, want 1", len(application.Settings.V.Processes))
	}
	web := application.Settings.V.Processes["web"]
	if web.Type != "web" || web.Port != 8080 || web.HealthCheck != "/healthz" {
		t.Errorf("web process is %+v, want port 8080 and health check /healthz", web)
	}

	environment, err := model.Query[models.Environment]().
		With("application.tenant").
		WhereEq("application_id", application.ID).
		WhereEq("name", "dev").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if got, want := environment.Namespace(), "payments-payments-api-dev"; got != want {
		t.Errorf("seeded namespace is %q, want %q", got, want)
	}
	if environment.DeployTrigger != models.DeployAuto {
		t.Errorf("seeded dev deploy trigger is %q, want auto", environment.DeployTrigger)
	}

	mappings, err := model.Query[models.GroupMapping]().Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if mappings != 8 {
		t.Errorf("seeded %d group mappings, want 8", mappings)
	}
}
