package feature_test

import (
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheLoginPageListsDevelopmentIdentities(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").
		AssertOK().
		AssertInertia("auth/Login").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("identities", 5).
				First("identities", func(identity *webtest.JSON) {
					identity.
						Equals("id", "dev-alice").
						Equals("name", "Alice Owner").
						Equals("email", "alice@dev.local").
						Contains("groups", "plat-payments-owner").
						Etc()
				})
		})
}

func TestSigningInUpsertsTheUserAndRecordsAnAuditEvent(t *testing.T) {
	client := tests.New(t)

	client.Post("/login", url.Values{"id": {"dev-alice"}}).
		AssertRedirect("/").
		AssertAuthenticated()

	user, err := model.Query[models.User]().WhereEq("external_id", "dev-alice").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if user.Name != "Alice Owner" || user.Email != "alice@dev.local" {
		t.Errorf("user is %s <%s>, want Alice Owner <alice@dev.local>", user.Name, user.Email)
	}
	if user.Provider != "static" {
		t.Errorf("provider is %q, want static", user.Provider)
	}
	if want := []string{"plat-platform-admin", "plat-payments-owner", "plat-sandbox-owner"}; !slices.Equal(user.Groups.V, want) {
		t.Errorf("groups are %v, want %v", user.Groups.V, want)
	}

	client.AssertDatabaseHas("audit_events", db.Values{
		"action":            "auth.signed_in",
		"actor_external_id": "dev-alice",
	})

	client.NewBrowser().Post("/login", url.Values{"id": {"dev-alice"}}).AssertRedirect("/")

	client.AssertDatabaseCount("users", 1)
}

func TestUnknownIdentitiesCannotSignIn(t *testing.T) {
	client := tests.New(t)

	client.From("/login").
		Post("/login", url.Values{"id": {"dev-nobody"}}).
		AssertRedirectBackWithErrors("id").
		AssertGuest()
}

func TestTheOIDCRoutesAreUnavailableWithTheStaticProvider(t *testing.T) {
	tests.New(t).Get("/auth/redirect").AssertNotFound()
}

func TestGuestPagesRedirectToLogin(t *testing.T) {
	tests.New(t).Get("/").AssertRedirect("/login")
}

func TestTheDashboardListsTheUsersTenants(t *testing.T) {
	client := tests.New(t)
	client.Seed("platform")

	client.Post("/login", url.Values{"id": {"dev-alice"}}).AssertRedirect("/")

	client.Get("/").
		AssertOK().
		AssertInertia("Dashboard").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("tenants", 2).
				First("tenants", func(tenant *webtest.JSON) {
					tenant.
						Equals("slug", "payments").
						Equals("name", "Payments Team").
						Equals("applications", 1).
						Contains("roles", "owner").
						Etc()
				}).
				Each("tenants", func(tenant *webtest.JSON) {
					tenant.Has("slug").Has("name").Has("roles").Has("applications").Etc()
				})
		}).
		AssertProp("tenants.1.slug", "sandbox")
}

func TestTheDashboardShowsAnEmptyStateForOutsiders(t *testing.T) {
	client := tests.New(t)
	client.Seed("platform")

	client.Post("/login", url.Values{"id": {"dev-eve"}}).AssertRedirect("/")

	client.Get("/").
		AssertOK().
		AssertInertia("Dashboard").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("tenants", 0).Count("nav.tenants", 0)
		})
}

func TestUsersCanSignOut(t *testing.T) {
	client := tests.New(t)

	client.Post("/login", url.Values{"id": {"dev-alice"}}).AssertRedirect("/")

	client.Post("/logout", nil).AssertRedirect("/login").AssertGuest()

	client.Get("/").AssertRedirect("/login")
}

func TestSignInMapsExternalGroupsToLogicalNames(t *testing.T) {
	path := filepath.Join(t.TempDir(), "identities.yaml")
	file := []byte("users:\n" +
		"  - id: dev-mapped\n" +
		"    email: mapped@dev.local\n" +
		"    name: Mapped User\n" +
		"    groups:\n" +
		"      - entra-group-1\n")
	if err := os.WriteFile(path, file, 0o644); err != nil {
		t.Fatal(err)
	}

	client := tests.New(t, laraveltest.Env(map[string]string{"IDENTITY_STATIC_FILE": path}))
	client.Create(factories.GroupMapping, func(mapping *models.GroupMapping) {
		mapping.Provider = models.GroupProviderStatic
		mapping.ExternalID = "entra-group-1"
		mapping.GroupName = "plat-payments-owner"
	})

	client.Post("/login", url.Values{"id": {"dev-mapped"}}).AssertRedirect("/")

	user, err := model.Query[models.User]().WhereEq("external_id", "dev-mapped").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"plat-payments-owner"}; !slices.Equal(user.Groups.V, want) {
		t.Errorf("groups are %v, want %v", user.Groups.V, want)
	}
}
