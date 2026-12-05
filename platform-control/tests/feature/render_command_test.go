package feature_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"app/tests"
)

func TestRenderCommandWritesDeployTreeAndPreservesOverrides(t *testing.T) {
	input := filepath.Join("..", "..", "renderer", "testdata", "sandbox.json")
	out := t.TempDir()

	overrides := filepath.Join(out, "apps", "hello-django", "components", "overrides", "kustomization.yaml")
	if err := os.MkdirAll(filepath.Dir(overrides), 0o755); err != nil {
		t.Fatal(err)
	}
	custom := "# human-owned overrides\n"
	if err := os.WriteFile(overrides, []byte(custom), 0o644); err != nil {
		t.Fatal(err)
	}

	client := tests.New(t)
	args := []string{"platform:render", "--input", input, "--out", out}
	client.CommandArgs(args).AssertSuccessful().AssertErrorOutputContains("Rendered 10 files for tenant sandbox")

	content, err := os.ReadFile(overrides)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != custom {
		t.Fatalf("overrides file was overwritten:\n%s", content)
	}

	overlay, err := os.ReadFile(filepath.Join(out, "apps", "hello-django", "envs", "dev", "kustomization.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(overlay), "ghcr.io/platform/hello-django") {
		t.Fatalf("env overlay does not pin the image:\n%s", overlay)
	}
	if strings.Contains(string(overlay), "namespace.yaml") {
		t.Fatalf("app overlay must not contain infrastructure resources:\n%s", overlay)
	}

	infra, err := os.ReadFile(filepath.Join(out, "apps", "hello-django", "envs", "dev", "infra", "kustomization.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"namespace.yaml", "rbac.yaml", "policy.yaml", "config.yaml"} {
		if !strings.Contains(string(infra), want) {
			t.Fatalf("infra overlay is missing %s:\n%s", want, infra)
		}
	}

	flux, err := os.ReadFile(filepath.Join(out, "clusters", "local", "sandbox-hello-django-dev.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(flux), "kind: Kustomization") || !strings.Contains(string(flux), "name: sandbox-deploy") {
		t.Fatalf("unexpected Flux Kustomization:\n%s", flux)
	}

	client.CommandArgs(args).AssertSuccessful()
	content, err = os.ReadFile(overrides)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != custom {
		t.Fatalf("overrides file was overwritten on a second render:\n%s", content)
	}
}

func TestRenderCommandRequiresInputAndOutput(t *testing.T) {
	tests.New(t).CommandArgs([]string{"platform:render"}).AssertFailed()
}
