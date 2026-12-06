package feature_test

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/eventtest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/cluster"
	"app/database/factories"
	"app/deployments"
	"app/events"
	"app/gitops"
	"app/images"
	"app/jobs"
	"app/models"
	"app/renderer"
	"app/services"
	"app/tests"
)

const testDigest = "sha256:61531b862b6af1f59b66b4cbbddbc854d4886cf1477d2cb5fa1192938494224e"

func TestDevelopersDeployAnImageToDev(t *testing.T) {
	client := tests.New(t)
	tenant, application, environment := deploymentFixture(t, client)
	bob := client.Create(factories.User.State(factories.Identity(
		"dev-bob", "bob@dev.local", "Bob Developer", tenant.Group(models.RoleDeveloper),
	)))
	registry := images.NewFake()
	registry.Digests["localhost:5001/sample/payments-api:7df7c95"] = testDigest
	services.From(client.Context()).Registry = registry
	dispatched := eventtest.New(client)

	client.ActingAs(&bob).
		PostJSON("/tenants/payments/apps/payments-api/envs/dev/deployments", map[string]any{
			"image":          "localhost:5001/sample/payments-api:7df7c95",
			"commit_sha":     "7df7c95",
			"commit_message": "Add refunds endpoint",
			"branch":         "main",
		}).
		AssertRedirect("/tenants/payments/apps/payments-api/envs/dev")

	deployment, err := model.Query[models.Deployment]().WhereEq("environment_id", environment.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if deployment.Status != models.DeploymentPending {
		t.Errorf("status is %q, want pending", deployment.Status)
	}
	if deployment.ImageRepository != "localhost:5001/sample/payments-api" || deployment.ImageDigest != testDigest {
		t.Errorf("unexpected image %+v", deployment)
	}
	if deployment.SourceRef == nil || *deployment.SourceRef != "localhost:5001/sample/payments-api:7df7c95" {
		t.Errorf("source ref is %v", deployment.SourceRef)
	}
	if deployment.Trigger != models.TriggerManual || deployment.TriggeredByUserID == nil || *deployment.TriggeredByUserID != bob.ID {
		t.Errorf("unexpected trigger %+v", deployment)
	}
	if deployment.ConfigGeneration != application.SettingsVersion {
		t.Errorf("config generation is %d, want %d", deployment.ConfigGeneration, application.SettingsVersion)
	}

	client.AssertDatabaseHas("audit_events", db.Values{
		"action":       "deployment.created",
		"subject_type": "deployment",
		"subject_id":   deployment.ID,
	})
	dispatched.AssertDispatched(func(e events.DeploymentCreated) bool {
		return e.DeploymentID == deployment.ID
	})

	client.ActingAs(&bob).
		Get("/tenants/payments/apps/payments-api/envs/dev").
		AssertOK().
		AssertInertia("environments/Show")
}

func TestViewersCannotDeploy(t *testing.T) {
	client := tests.New(t)
	tenant, _, _ := deploymentFixture(t, client)
	dan := client.Create(factories.User.State(factories.Identity(
		"dev-dan", "dan@dev.local", "Dan Viewer", tenant.Group(models.RoleViewer),
	)))
	registry := images.NewFake()
	registry.Digests["localhost:5001/sample/payments-api:7df7c95"] = testDigest
	services.From(client.Context()).Registry = registry

	client.ActingAs(&dan).
		PostJSON("/tenants/payments/apps/payments-api/envs/dev/deployments", map[string]any{
			"image": "localhost:5001/sample/payments-api:7df7c95",
		}).
		AssertForbidden()
}

func TestProdManualDeploysAreRefused(t *testing.T) {
	client := tests.New(t)
	tenant := client.Create(factories.Tenant, func(tenant *models.Tenant) { tenant.Slug = "payments" })
	application := client.Create(factories.Application.For("tenant", tenant), func(application *models.Application) {
		application.Slug = "payments-api"
	})
	client.Create(factories.Environment.For("application", application).State(factories.Prod))
	alice := client.Create(factories.User.State(factories.Identity(
		"dev-alice", "alice@dev.local", "Alice Prod", tenant.Group(models.RoleProdDeployer),
	)))
	registry := images.NewFake()
	registry.Digests["localhost:5001/sample/payments-api:7df7c95"] = testDigest
	services.From(client.Context()).Registry = registry

	client.ActingAs(&alice).
		PostJSON("/tenants/payments/apps/payments-api/envs/prod/deployments", map[string]any{
			"image": "localhost:5001/sample/payments-api:7df7c95",
		}).
		AssertUnprocessable().
		AssertInvalid("image")
}

func TestANewerDeploymentSupersedesAnOlderPendingOne(t *testing.T) {
	client := tests.New(t)
	tenant, _, environment := deploymentFixture(t, client)
	bob := client.Create(factories.User.State(factories.Identity(
		"dev-bob", "bob@dev.local", "Bob Developer", tenant.Group(models.RoleDeveloper),
	)))
	registry := images.NewFake()
	registry.Digests["localhost:5001/sample/payments-api:7df7c95"] = testDigest
	registry.Digests["localhost:5001/sample/payments-api:781741b"] = testDigest
	services.From(client.Context()).Registry = registry
	eventtest.New(client)

	client.ActingAs(&bob).
		PostJSON("/tenants/payments/apps/payments-api/envs/dev/deployments", map[string]any{
			"image": "localhost:5001/sample/payments-api:7df7c95",
		}).
		AssertRedirect("/tenants/payments/apps/payments-api/envs/dev")
	client.ActingAs(&bob).
		PostJSON("/tenants/payments/apps/payments-api/envs/dev/deployments", map[string]any{
			"image": "localhost:5001/sample/payments-api:781741b",
		}).
		AssertRedirect("/tenants/payments/apps/payments-api/envs/dev")

	deployments, err := model.Query[models.Deployment]().
		WhereEq("environment_id", environment.ID).
		OrderBy("id").
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(deployments) != 2 {
		t.Fatalf("created %d deployments, want 2", len(deployments))
	}
	if deployments[0].Status != models.DeploymentSuperseded {
		t.Errorf("older deployment status is %q, want superseded", deployments[0].Status)
	}
	if deployments[1].Status != models.DeploymentPending {
		t.Errorf("newer deployment status is %q, want pending", deployments[1].Status)
	}
}

func TestDeployJobCommitsTheImageByDigest(t *testing.T) {
	client := tests.New(t)
	tenant, _, environment := deploymentFixture(t, client)
	deployment := client.Create(factories.Deployment.For("environment", environment), func(deployment *models.Deployment) {
		deployment.ImageRepository = "localhost:5001/sample/payments-api"
		deployment.ImageDigest = testDigest
		deployment.Status = models.DeploymentPending
	})

	root := t.TempDir()
	git, err := gitops.NewWithHost(
		gitops.Config{Enabled: true, Cluster: "local", Subjects: "local"},
		gitops.NewFakeHost(root),
	)
	if err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).GitOps = git

	client.Attempt(jobs.Deploy{DeploymentID: deployment.ID}).AssertSucceeded()

	updated, err := model.Find[models.Deployment](client.Context(), deployment.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != models.DeploymentSyncing {
		message := ""
		if updated.StatusMessage != nil {
			message = *updated.StatusMessage
		}
		t.Errorf("status is %q, want syncing: %s", updated.Status, message)
	}
	if updated.GitCommit == nil || *updated.GitCommit == "" {
		t.Fatal("expected the deploy repository commit to be recorded")
	}

	bare := filepath.Join(root, "payments-deploy.git")
	overlay := bareShow(t, bare, "apps/payments-api/envs/dev/kustomization.yaml")
	for _, want := range []string{
		"newName: localhost:5001/sample/payments-api",
		"digest: " + testDigest,
	} {
		if !strings.Contains(overlay, want) {
			t.Fatalf("dev overlay is missing %q:\n%s", want, overlay)
		}
	}

	message := strings.TrimSpace(gitOutput(t, bare, "log", "-1", "--pretty=%s"))
	if message != "deploy payments-api/dev 61531b862b6a" {
		t.Errorf("commit message is %q", message)
	}

	env, err := model.Find[models.Environment](client.Context(), environment.ID)
	if err != nil {
		t.Fatal(err)
	}
	if env.Status != models.StatusProvisioning {
		t.Errorf("environment status is %q, want provisioning", env.Status)
	}
	if tenant.Slug != "payments" {
		t.Errorf("tenant slug is %q", tenant.Slug)
	}
}

func TestDeployJobRecordsGitOpsDisabled(t *testing.T) {
	client := tests.New(t)
	_, _, environment := deploymentFixture(t, client)
	deployment := client.Create(factories.Deployment.For("environment", environment))

	client.Attempt(jobs.Deploy{DeploymentID: deployment.ID}).AssertSucceeded()

	updated, err := model.Find[models.Deployment](client.Context(), deployment.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != models.DeploymentSyncing {
		t.Errorf("status is %q, want syncing", updated.Status)
	}
	if updated.StatusMessage == nil || *updated.StatusMessage != "GitOps disabled" {
		t.Errorf("message is %v, want GitOps disabled", updated.StatusMessage)
	}
}

func TestCollectorMarksSyncedDeploymentsLive(t *testing.T) {
	client := tests.New(t)
	_, application, environment := deploymentFixture(t, client)
	deployment := client.Create(factories.Deployment.For("environment", environment), func(deployment *models.Deployment) {
		deployment.Status = models.DeploymentSyncing
		deployment.GitCommit = new("078cc7e088b1c2908033488db090ccc0142ad2da")
	})

	namespace := environment.Namespace()
	reader := cluster.NewFake()
	reader.KustomizationStatuses[namespace+"-infra"] = cluster.KustomizationStatus{Name: namespace + "-infra", Ready: true}
	reader.KustomizationStatuses[namespace] = cluster.KustomizationStatus{
		Name:                namespace,
		Ready:               true,
		LastAppliedRevision: "main@sha1:078cc7e088b1c2908033488db090ccc0142ad2da",
	}
	reader.ServiceStatuses[namespace] = []cluster.ServiceStatus{{
		Name:                application.Slug,
		Ready:               true,
		URL:                 "http://payments-api.payments-payments-api-dev.127.0.0.1.sslip.io",
		LatestReadyRevision: "payments-api-00002",
	}}
	services.From(client.Context()).Status = reader

	if err := deployments.CollectEnvironmentStatus(client.Context(), environment.ID); err != nil {
		t.Fatal(err)
	}

	updated, err := model.Find[models.Deployment](client.Context(), deployment.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != models.DeploymentLive || updated.FinishedAt == nil {
		t.Errorf("deployment is %+v, want live with finished_at", updated)
	}

	env, err := model.Find[models.Environment](client.Context(), environment.ID)
	if err != nil {
		t.Fatal(err)
	}
	if env.Status != models.StatusReady {
		t.Errorf("environment status is %q, want ready", env.Status)
	}
	if env.URL == nil || *env.URL != "http://payments-api.payments-payments-api-dev.127.0.0.1.sslip.io" {
		t.Errorf("environment URL is %v", env.URL)
	}
	if env.LatestRevision == nil || *env.LatestRevision != "payments-api-00002" {
		t.Errorf("environment revision is %v", env.LatestRevision)
	}
}

func TestCollectorFailsDeploymentsWithAPlainMessage(t *testing.T) {
	client := tests.New(t)
	_, application, environment := deploymentFixture(t, client)
	deployment := client.Create(factories.Deployment.For("environment", environment), func(deployment *models.Deployment) {
		deployment.Status = models.DeploymentSyncing
		deployment.GitCommit = new("078cc7e088b1c2908033488db090ccc0142ad2da")
	})

	namespace := environment.Namespace()
	reader := cluster.NewFake()
	reader.KustomizationStatuses[namespace+"-infra"] = cluster.KustomizationStatus{Name: namespace + "-infra", Ready: true}
	reader.KustomizationStatuses[namespace] = cluster.KustomizationStatus{
		Name:    namespace,
		Ready:   false,
		Reason:  "ReconciliationFailed",
		Message: "kustomize build failed",
	}
	reader.ServiceStatuses[namespace] = []cluster.ServiceStatus{{
		Name:                application.Slug,
		Ready:               false,
		Reason:              "RevisionFailed",
		Message:             "Unable to fetch image",
		LatestReadyRevision: "",
	}}
	services.From(client.Context()).Status = reader

	if err := deployments.CollectEnvironmentStatus(client.Context(), environment.ID); err != nil {
		t.Fatal(err)
	}

	updated, err := model.Find[models.Deployment](client.Context(), deployment.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != models.DeploymentFailed {
		t.Errorf("deployment status is %q, want failed", updated.Status)
	}
	if updated.StatusMessage == nil || !strings.Contains(*updated.StatusMessage, "kustomize build failed") {
		t.Errorf("deployment message is %v", updated.StatusMessage)
	}

	env, err := model.Find[models.Environment](client.Context(), environment.ID)
	if err != nil {
		t.Fatal(err)
	}
	if env.Status != models.StatusFailed {
		t.Errorf("environment status is %q, want failed", env.Status)
	}
	if env.StatusMessage == nil || !strings.Contains(*env.StatusMessage, "Image could not be pulled") {
		t.Errorf("environment message is %v", env.StatusMessage)
	}
}

func TestCollectorMovesPendingEnvironmentsThroughProvisioning(t *testing.T) {
	client := tests.New(t)
	_, application, environment := deploymentFixture(t, client)
	namespace := environment.Namespace()
	reader := cluster.NewFake()
	reader.KustomizationStatuses[namespace+"-infra"] = cluster.KustomizationStatus{Name: namespace + "-infra", Ready: true}
	services.From(client.Context()).Status = reader

	if err := deployments.CollectEnvironmentStatus(client.Context(), environment.ID); err != nil {
		t.Fatal(err)
	}
	pending, err := model.Find[models.Environment](client.Context(), environment.ID)
	if err != nil {
		t.Fatal(err)
	}
	if pending.Status != models.StatusPending {
		t.Errorf("environment without a deployment is %q, want pending", pending.Status)
	}

	client.Create(factories.Deployment.For("environment", environment), func(deployment *models.Deployment) {
		deployment.Status = models.DeploymentSyncing
		deployment.GitCommit = new("078cc7e088b1c2908033488db090ccc0142ad2da")
	})
	reader.KustomizationStatuses[namespace] = cluster.KustomizationStatus{Name: namespace, Ready: false, Reason: "Progressing"}
	reader.ServiceStatuses[namespace] = []cluster.ServiceStatus{{Name: application.Slug, Ready: false}}

	if err := deployments.CollectEnvironmentStatus(client.Context(), environment.ID); err != nil {
		t.Fatal(err)
	}
	provisioning, err := model.Find[models.Environment](client.Context(), environment.ID)
	if err != nil {
		t.Fatal(err)
	}
	if provisioning.Status != models.StatusProvisioning {
		t.Errorf("waiting environment is %q, want provisioning", provisioning.Status)
	}
}

func deploymentFixture(t *testing.T, client *laraveltest.Client) (models.Tenant, models.Application, models.Environment) {
	t.Helper()

	tenant := client.Create(factories.Tenant, func(tenant *models.Tenant) { tenant.Slug = "payments" })
	application := client.Create(factories.Application.For("tenant", tenant), func(application *models.Application) {
		application.Slug = "payments-api"
		application.Name = "Payments API"
		application.Settings = db.NewJSON(renderer.AppSettings{
			Name:    "payments-api",
			Runtime: string(models.RuntimeDotnet),
			Processes: map[string]renderer.Process{
				"web": {Type: "web", Port: 8080, HealthCheck: "/healthz"},
			},
		})
	})
	environment := client.Create(factories.Environment.For("application", application))
	environment.Application = &application
	application.Tenant = &tenant

	return tenant, application, environment
}

func gitOutput(t *testing.T, bare string, args ...string) string {
	t.Helper()

	command := append([]string{"--git-dir", bare}, args...)
	output, err := exec.Command("git", command...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, output)
	}

	return string(output)
}
