package feature_test

import (
	"strings"
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

type renderedFile struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

func TestManifestPreviewRendersTheApplication(t *testing.T) {
	client := tests.New(t)
	tenant := client.Create(factories.Tenant, func(tenant *models.Tenant) {
		tenant.Slug = "payments"
		tenant.Name = "Payments Team"
	})
	alice := client.Create(factories.User.State(factories.Identity(
		"dev-alice", "alice@dev.local", "Alice Owner", tenant.Group(models.RoleOwner),
	)))
	aliceClient := client.ActingAs(&alice)

	aliceClient.PostJSON("/tenants/payments/apps", map[string]any{
		"name": "Payments API", "slug": "payments-api", "runtime": "dotnet",
	}).AssertRedirect("/tenants/payments/apps/payments-api")
	aliceClient.PostJSON("/tenants/payments/apps/payments-api/envs", map[string]any{"name": "dev"}).
		AssertRedirect("/tenants/payments/apps/payments-api/envs/dev")

	page := aliceClient.Get("/tenants/payments/apps/payments-api/manifests").
		AssertOK().
		AssertInertia("manifests/Show").
		AssertProp("application.slug", "payments-api")

	files := page.Prop[[]renderedFile]("files")
	paths := make(map[string]string, len(files))
	for _, file := range files {
		paths[file.Path] = file.Content
	}

	namespace := "apps/payments-api/envs/dev/infra/namespace.yaml"
	if _, ok := paths[namespace]; !ok {
		t.Fatalf("rendered files are missing %s: %v", namespace, keys(paths))
	}
	if !strings.Contains(paths[namespace], "name: payments-payments-api-dev") {
		t.Errorf("namespace file is %q, want namespace payments-payments-api-dev", paths[namespace])
	}

	flux := "clusters/local/payments-payments-api-dev.yaml"
	if _, ok := paths[flux]; !ok {
		t.Fatalf("rendered files are missing %s: %v", flux, keys(paths))
	}

	for path := range paths {
		if !strings.HasPrefix(path, "apps/payments-api/") && !strings.HasPrefix(path, "clusters/local/") {
			t.Errorf("manifest preview leaked unrelated path %q", path)
		}
		if strings.HasPrefix(path, "apps/") && !strings.HasPrefix(path, "apps/payments-api/") {
			t.Errorf("manifest preview included another application's file %q", path)
		}
	}
}

func TestEnvironmentManifestPreviewIsScopedToTheEnvironment(t *testing.T) {
	client := tests.New(t)
	tenant := client.Create(factories.Tenant, func(tenant *models.Tenant) { tenant.Slug = "payments" })
	alice := client.Create(factories.User.State(factories.Identity(
		"dev-alice", "alice@dev.local", "Alice Owner", tenant.Group(models.RoleOwner),
	)))
	aliceClient := client.ActingAs(&alice)

	aliceClient.PostJSON("/tenants/payments/apps", map[string]any{
		"name": "Payments API", "slug": "payments-api", "runtime": "dotnet",
	}).AssertRedirect("/tenants/payments/apps/payments-api")
	aliceClient.PostJSON("/tenants/payments/apps/payments-api/envs", map[string]any{"name": "dev"}).
		AssertRedirect("/tenants/payments/apps/payments-api/envs/dev")

	files := aliceClient.Get("/tenants/payments/apps/payments-api/envs/dev/manifests").
		AssertOK().
		AssertInertia("manifests/Show").
		Prop[[]renderedFile]("files")

	if len(files) == 0 {
		t.Fatal("expected environment manifests")
	}
	for _, file := range files {
		if !strings.HasPrefix(file.Path, "apps/payments-api/envs/dev/") &&
			file.Path != "clusters/local/payments-payments-api-dev.yaml" {
			t.Errorf("environment manifests included %q", file.Path)
		}
	}
}

func keys(values map[string]string) []string {
	out := make([]string, 0, len(values))
	for key := range values {
		out = append(out, key)
	}

	return out
}
