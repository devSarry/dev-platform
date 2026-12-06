package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/eventtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/events"
	"app/models"
	"app/tests"
)

func TestTenantPagesFollowMembership(t *testing.T) {
	client := tests.New(t)
	client.Seed("platform")

	client.Post("/login", url.Values{"id": {"dev-dan"}}).AssertRedirect("/")

	client.Get("/tenants/payments").
		AssertOK().
		AssertInertia("tenants/Show").
		AssertProp("tenant.slug", "payments").
		AssertProp("tenant.name", "Payments Team").
		AssertProp("applications.0.name", "Payments API").
		AssertProp("applications.0.runtime", "dotnet").
		AssertProp("applications.0.environments", 1)

	client.Get("/tenants/nope").AssertNotFound().AssertInertia("Error")

	eve := client.NewBrowser()
	eve.Post("/login", url.Values{"id": {"dev-eve"}}).AssertRedirect("/")

	eve.Get("/tenants/payments").AssertForbidden().AssertInertia("Error")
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

	client.ActingAs(&admin).Get("/tenants/acme").AssertOK().AssertInertia("tenants/Show")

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

func TestTenantMembersAndAuditPagesRenderReadOnlyData(t *testing.T) {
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
		Get("/tenants/payments/members").
		AssertOK().
		AssertInertia("tenants/Members").
		AssertProp("roles.0.role", "owner").
		AssertProp("roles.0.group", "plat-payments-owner").
		AssertProp("roles.0.users.0.email", "alice@dev.local")

	client.ActingAs(&alice).
		Get("/tenants/payments/audit").
		AssertOK().
		AssertInertia("tenants/Audit").
		AssertProp("events.0.actor_email", "alice@dev.local").
		AssertProp("events.0.action", "application.created")
}
