package feature_test

import (
	"net/url"
	"testing"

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
