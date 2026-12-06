package feature_test

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/events"
	"app/gitops"
	"app/jobs"
	"app/models"
	"app/renderer"
	"app/services"
	"app/tests"
)

func TestApplicationSettingsUpdatedQueuesATenantSync(t *testing.T) {
	client := tests.New(t)
	tenant := client.Create(factories.Tenant, func(tenant *models.Tenant) {
		tenant.Slug = "payments"
	})
	application := client.Create(factories.Application.For("tenant", tenant))
	queued := queuetest.New(client)

	err := event.Dispatch(client.Context(), events.ApplicationSettingsUpdated{ApplicationID: application.ID})
	if err != nil {
		t.Fatal(err)
	}

	queued.AssertPushed(func(job queuetest.Job[jobs.SyncTenant]) bool {
		return job.Job.TenantID == tenant.ID && job.Job.Reason == "application-settings-updated"
	})
}

func TestEnvironmentDeletedQueuesATenantSync(t *testing.T) {
	client := tests.New(t)
	tenant := client.Create(factories.Tenant, func(tenant *models.Tenant) {
		tenant.Slug = "payments"
	})
	application := client.Create(factories.Application.For("tenant", tenant))
	queued := queuetest.New(client)

	err := event.Dispatch(client.Context(), events.EnvironmentDeleted{
		TenantID:      tenant.ID,
		ApplicationID: application.ID,
		Name:          "dev",
	})
	if err != nil {
		t.Fatal(err)
	}

	queued.AssertPushed(func(job queuetest.Job[jobs.SyncTenant]) bool {
		return job.Job.TenantID == tenant.ID && job.Job.Reason == "environment-deleted"
	})
}

func TestSyncTenantJobSkipsWhenGitOpsIsDisabled(t *testing.T) {
	client := tests.New(t)

	client.Attempt(jobs.SyncTenant{TenantID: 42, Reason: "test"}).AssertSucceeded()
}

func TestSyncCommandReportsDisabledGitOps(t *testing.T) {
	tests.New(t).Command("platform:sync").
		AssertSuccessful().
		AssertErrorOutputContains("GitOps is disabled")
}

func TestSyncTenantJobWritesTheDeployRepository(t *testing.T) {
	client := tests.New(t)
	tenant := client.Create(factories.Tenant, func(tenant *models.Tenant) {
		tenant.Slug = "sandbox"
	})
	application := client.Create(factories.Application.For("tenant", tenant), func(application *models.Application) {
		application.Slug = "echo"
		application.Name = "Echo"
		application.Settings = db.NewJSON(renderer.AppSettings{
			APIVersion: renderer.AppAPIVersion,
			Kind:       renderer.AppKind,
			Name:       "echo",
			Runtime:    "dotnet",
			Processes: map[string]renderer.Process{
				"web": {Type: "web", Port: 8080},
			},
		})
	})
	environment := client.Create(factories.Environment.For("application", application))

	root := t.TempDir()
	git := gitops.NewWithHost(
		gitops.Config{Enabled: true},
		gitops.NewFakeHost(root),
		services.From(client.Context()).Platform,
	)
	services.From(client.Context()).GitOps = git

	client.Attempt(jobs.SyncTenant{TenantID: tenant.ID, Reason: "test"}).AssertSucceeded()

	flux := bareShow(t, filepath.Join(root, "sandbox-deploy.git"), "clusters/local/sandbox-echo-dev.yaml")
	if !strings.Contains(flux, "name: sandbox-echo-dev-infra") {
		t.Fatalf("unexpected deploy-repository Flux Kustomization:\n%s", flux)
	}

	wiring := bareShow(t, filepath.Join(root, "platform-tenants.git"), "clusters/local/sandbox.yaml")
	for _, want := range []string{
		"name: tenant-sandbox",
		"url: http://git.example/platform/sandbox-deploy.git",
	} {
		if !strings.Contains(wiring, want) {
			t.Fatalf("platform-tenants wiring is missing %q:\n%s", want, wiring)
		}
	}

	updated, err := model.Find[models.Environment](client.Context(), environment.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != models.StatusProvisioning {
		t.Errorf("environment status is %q, want provisioning", updated.Status)
	}
	if updated.StatusMessage == nil || !strings.HasPrefix(*updated.StatusMessage, "Committed ") {
		t.Errorf("environment status message is %v", updated.StatusMessage)
	}
}

func TestSyncKeepsTheClusterPathWhenTheLastEnvironmentIsRemoved(t *testing.T) {
	client := tests.New(t)
	tenant := client.Create(factories.Tenant, func(tenant *models.Tenant) {
		tenant.Slug = "r1demo"
	})
	client.Create(factories.Application.For("tenant", tenant), func(application *models.Application) {
		application.Slug = "greeter"
		application.Settings = db.NewJSON(renderer.AppSettings{
			APIVersion: renderer.AppAPIVersion,
			Kind:       renderer.AppKind,
			Name:       "greeter",
			Runtime:    "python",
			Processes: map[string]renderer.Process{
				"web": {Type: "web", Port: 8080},
			},
		})
	})

	root := t.TempDir()
	git := gitops.NewWithHost(
		gitops.Config{Enabled: true},
		gitops.NewFakeHost(root),
		services.From(client.Context()).Platform,
	)
	services.From(client.Context()).GitOps = git

	client.Attempt(jobs.SyncTenant{TenantID: tenant.ID, Reason: "test"}).AssertSucceeded()

	content := bareShow(t, filepath.Join(root, "r1demo-deploy.git"), "clusters/local/kustomization.yaml")
	if !strings.Contains(content, "resources: []") {
		t.Fatalf("empty cluster Kustomization should keep Flux's path present:\n%s", content)
	}
}

func bareShow(t *testing.T, bare, path string) string {
	t.Helper()

	output, err := exec.Command("git", "--git-dir", bare, "show", "HEAD:"+path).CombinedOutput()
	if err != nil {
		t.Fatalf("git show %s: %v\n%s", path, err, output)
	}

	return string(output)
}
