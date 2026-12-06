package feature_test

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/gitops"
	"app/jobs"
	"app/models"
	"app/notify"
	"app/provisioning"
	"app/renderer"
	"app/secrets"
	"app/services"
	"app/tests"
)

func TestOwnerAttachesADatabaseAndTheJobStoresItsCredentials(t *testing.T) {
	client := tests.New(t)
	tenant, _, environment := resourceFixture(t, client)
	alice := client.Create(factories.User.State(factories.Identity(
		"dev-alice", "alice@dev.local", "Alice Owner", tenant.Group(models.RoleOwner),
	)))
	dan := client.Create(factories.User.State(factories.Identity(
		"dev-dan", "dan@dev.local", "Dan Viewer", tenant.Group(models.RoleViewer),
	)))

	database := provisioning.NewFake(provisioning.Database)
	services.From(client.Context()).Provisioners = database.Set()
	store := secrets.NewFake()
	services.From(client.Context()).Secrets = store
	notifications := notify.NewFake()
	services.From(client.Context()).Notify = notifications
	resourceChangesChannel(t, client, tenant)

	root := t.TempDir()
	services.From(client.Context()).GitOps = gitops.NewWithHost(
		gitops.Config{Enabled: true},
		gitops.NewFakeHost(root),
		services.From(client.Context()).Platform,
	)

	queued := queuetest.New(client)

	client.ActingAs(&alice).
		PostJSON("/tenants/payments/apps/payments-api/envs/dev/resources", map[string]any{"kind": "database"}).
		AssertRedirect("/tenants/payments/apps/payments-api/envs/dev")

	resource := onlyResource(t, client, environment.ID)
	if resource.Status != models.ResourceProvisioning {
		t.Errorf("status is %q, want provisioning", resource.Status)
	}
	client.AssertDatabaseHas("audit_events", db.Values{"action": "resource.attached"})
	queued.AssertPushed(func(job queuetest.Job[jobs.ProvisionResource]) bool {
		return job.Job.ResourceID == resource.ID && job.Job.Action == jobs.ResourceProvision
	})

	client.Attempt(jobs.ProvisionResource{ResourceID: resource.ID, Action: jobs.ResourceProvision}).AssertSucceeded()

	resource = onlyResource(t, client, environment.ID)
	if resource.Status != models.ResourceReady {
		t.Fatalf("status is %q, want ready (error %v)", resource.Status, resource.Error)
	}
	if resource.Summary.V["Fake"] != "true" {
		t.Errorf("summary is %v, want the provisioner summary", resource.Summary.V)
	}
	if resource.Env.V["FAKE_KIND"] != "database" {
		t.Errorf("resource env is %v, want FAKE_KIND=database", resource.Env.V)
	}
	if len(resource.SecretNames.V) != 1 || resource.SecretNames.V[0] != "DATABASE_PASSWORD" {
		t.Errorf("secret names are %v, want DATABASE_PASSWORD", resource.SecretNames.V)
	}

	stored, ok := storedValue(t, store, "payments-payments-api-dev", "DATABASE_PASSWORD")
	if !ok || !strings.HasSuffix(stored, "-password") {
		t.Fatalf("stored value is %q (present %v)", stored, ok)
	}

	updated, err := model.Find[models.Environment](client.Context(), environment.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.SecretsGeneration != 1 {
		t.Errorf("secrets generation is %d, want 1", updated.SecretsGeneration)
	}

	sent := notifications.Sent()
	if len(sent) != 1 || sent[0].Message.Title != "Database attached to payments-api · dev" {
		t.Fatalf("notifications are %+v, want one database-attached message", sent)
	}
	queued.AssertPushed(func(job queuetest.Job[jobs.SyncTenant]) bool {
		return job.Job.TenantID == tenant.ID
	})

	client.Attempt(jobs.SyncTenant{TenantID: tenant.ID, Reason: "resource-attached"}).AssertSucceeded()

	config := bareShow(t, filepath.Join(root, "payments-deploy.git"), "apps/payments-api/envs/dev/infra/config.yaml")
	for _, want := range []string{"FAKE_HOST:", "FAKE_KIND: database", "property: DATABASE_PASSWORD", "force-sync: \"1\""} {
		if !strings.Contains(config, want) {
			t.Fatalf("rendered config is missing %q:\n%s", want, config)
		}
	}
	if strings.Contains(config, stored) {
		t.Fatalf("the rendered repo contains the secret value:\n%s", config)
	}

	client.ActingAs(&alice).
		PostJSON("/tenants/payments/apps/payments-api/envs/dev/resources", map[string]any{"kind": "database"}).
		AssertUnprocessable().
		AssertInvalid("kind")

	client.ActingAs(&dan).
		PostJSON("/tenants/payments/apps/payments-api/envs/dev/resources", map[string]any{"kind": "cache"}).
		AssertForbidden()

	client.ActingAs(&dan).
		Delete("/tenants/payments/apps/payments-api/envs/dev/resources/1").
		AssertForbidden()
}

func TestDevelopersRotateCredentialsOutsideProd(t *testing.T) {
	client := tests.New(t)
	tenant, application, environment := resourceFixture(t, client)
	_, _, prod := prodResourceFixture(t, client, tenant, application)

	bob := client.Create(factories.User.State(factories.Identity(
		"dev-bob", "bob@dev.local", "Bob Developer", tenant.Group(models.RoleDeveloper),
	)))
	carol := client.Create(factories.User.State(factories.Identity(
		"dev-carol", "carol@dev.local", "Carol Prod",
		tenant.Group(models.RoleDeveloper), tenant.Group(models.RoleProdDeployer),
	)))

	database := provisioning.NewFake(provisioning.Database)
	services.From(client.Context()).Provisioners = database.Set()
	store := secrets.NewFake()
	services.From(client.Context()).Secrets = store
	notifications := notify.NewFake()
	services.From(client.Context()).Notify = notifications
	resourceChangesChannel(t, client, tenant)

	devResource := client.Create(factories.EnvironmentResource.For("environment", environment))
	prodResource := client.Create(factories.EnvironmentResource.For("environment", prod))
	queued := queuetest.New(client)

	client.ActingAs(&bob).
		PutJSON("/tenants/payments/apps/payments-api/envs/dev/resources/"+itoa(devResource.ID), map[string]any{}).
		AssertRedirect("/tenants/payments/apps/payments-api/envs/dev")

	queued.AssertPushed(func(job queuetest.Job[jobs.ProvisionResource]) bool {
		return job.Job.ResourceID == devResource.ID && job.Job.Action == jobs.ResourceRotate
	})
	client.Attempt(jobs.ProvisionResource{ResourceID: devResource.ID, Action: jobs.ResourceRotate}).AssertSucceeded()

	stored, ok := storedValue(t, store, "payments-payments-api-dev", "DATABASE_PASSWORD")
	if !ok || !strings.HasSuffix(stored, "-rotated") {
		t.Fatalf("rotated value is %q (present %v)", stored, ok)
	}
	client.AssertDatabaseHas("audit_events", db.Values{"action": "resource.rotated"})
	if sent := notifications.Sent(); len(sent) != 1 || sent[0].Message.Title != "Database credentials rotated" {
		t.Fatalf("notifications are %+v, want one rotation message", sent)
	}

	client.ActingAs(&bob).
		PutJSON("/tenants/payments/apps/payments-api/envs/prod/resources/"+itoa(prodResource.ID), map[string]any{}).
		AssertForbidden()

	client.ActingAs(&carol).
		PutJSON("/tenants/payments/apps/payments-api/envs/prod/resources/"+itoa(prodResource.ID), map[string]any{}).
		AssertRedirect("/tenants/payments/apps/payments-api/envs/prod")
	queued.AssertPushed(func(job queuetest.Job[jobs.ProvisionResource]) bool {
		return job.Job.ResourceID == prodResource.ID && job.Job.Action == jobs.ResourceRotate
	})
}

func TestDetachingRemovesCredentialsRowAndRendersTheEnvironmentWithoutThem(t *testing.T) {
	client := tests.New(t)
	tenant, _, environment := resourceFixture(t, client)
	alice := client.Create(factories.User.State(factories.Identity(
		"dev-alice", "alice@dev.local", "Alice Owner", tenant.Group(models.RoleOwner),
	)))

	database := provisioning.NewFake(provisioning.Database)
	services.From(client.Context()).Provisioners = database.Set()
	store := secrets.NewFake()
	store.Seed("payments-payments-api-dev", map[string]string{
		"DATABASE_URL": "postgres://user:super-secret@postgres/db",
		"DB_PASSWORD":  "super-secret",
	})
	services.From(client.Context()).Secrets = store
	notifications := notify.NewFake()
	services.From(client.Context()).Notify = notifications
	resourceChangesChannel(t, client, tenant)

	root := t.TempDir()
	services.From(client.Context()).GitOps = gitops.NewWithHost(
		gitops.Config{Enabled: true},
		gitops.NewFakeHost(root),
		services.From(client.Context()).Platform,
	)

	resource := client.Create(factories.EnvironmentResource.For("environment", environment), func(resource *models.EnvironmentResource) {
		resource.Env = db.NewJSON(map[string]string{"FAKE_HOST": "payments-payments-api-dev"})
		resource.SecretNames = db.NewJSON([]string{"DATABASE_URL", "DB_PASSWORD"})
	})
	queued := queuetest.New(client)

	client.ActingAs(&alice).
		Delete("/tenants/payments/apps/payments-api/envs/dev/resources/" + itoa(resource.ID)).
		AssertRedirect("/tenants/payments/apps/payments-api/envs/dev")

	detaching, err := model.Find[models.EnvironmentResource](client.Context(), resource.ID)
	if err != nil {
		t.Fatal(err)
	}
	if detaching.Status != models.ResourceDetaching {
		t.Errorf("status is %q, want detaching", detaching.Status)
	}
	client.AssertDatabaseHas("audit_events", db.Values{"action": "resource.detached"})
	queued.AssertPushed(func(job queuetest.Job[jobs.ProvisionResource]) bool {
		return job.Job.ResourceID == resource.ID && job.Job.Action == jobs.ResourceDetach
	})

	client.Attempt(jobs.ProvisionResource{ResourceID: resource.ID, Action: jobs.ResourceDetach}).AssertSucceeded()

	client.AssertDatabaseMissing("environment_resources", db.Values{"id": resource.ID})
	for _, name := range []string{"DATABASE_URL", "DB_PASSWORD"} {
		if _, ok := storedValue(t, store, "payments-payments-api-dev", name); ok {
			t.Errorf("secret %s should be deleted", name)
		}
	}

	updated, err := model.Find[models.Environment](client.Context(), environment.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.SecretsGeneration != 1 {
		t.Errorf("secrets generation is %d, want 1", updated.SecretsGeneration)
	}

	if sent := notifications.Sent(); len(sent) != 1 || sent[0].Message.Title != "Database detached from payments-api · dev" {
		t.Fatalf("notifications are %+v, want one detach message", sent)
	}

	client.Attempt(jobs.SyncTenant{TenantID: tenant.ID, Reason: "resource-detached"}).AssertSucceeded()

	config := bareShow(t, filepath.Join(root, "payments-deploy.git"), "apps/payments-api/envs/dev/infra/config.yaml")
	for _, unwanted := range []string{"DB_PASSWORD", "super-secret", "FAKE_HOST"} {
		if strings.Contains(config, unwanted) {
			t.Fatalf("rendered config still contains %q:\n%s", unwanted, config)
		}
	}
}

func TestFailedProvisioningMarksTheResourceFailed(t *testing.T) {
	client := tests.New(t)
	tenant, _, environment := resourceFixture(t, client)
	alice := client.Create(factories.User.State(factories.Identity(
		"dev-alice", "alice@dev.local", "Alice Owner", tenant.Group(models.RoleOwner),
	)))

	database := provisioning.NewFake(provisioning.Database)
	services.From(client.Context()).Provisioners = database.Set()
	store := secrets.NewFake()
	services.From(client.Context()).Secrets = store
	notifications := notify.NewFake()
	services.From(client.Context()).Notify = notifications
	resourceChangesChannel(t, client, tenant)
	database.Err = errors.New("database is unavailable")
	queuetest.New(client)

	client.ActingAs(&alice).
		PostJSON("/tenants/payments/apps/payments-api/envs/dev/resources", map[string]any{"kind": "database"}).
		AssertRedirect("/tenants/payments/apps/payments-api/envs/dev")

	resource := onlyResource(t, client, environment.ID)
	client.Attempt(jobs.ProvisionResource{ResourceID: resource.ID, Action: jobs.ResourceProvision}).AssertFailed()

	resource = onlyResource(t, client, environment.ID)
	if resource.Status != models.ResourceFailed {
		t.Errorf("status is %q, want failed", resource.Status)
	}
	if resource.Error == nil || !strings.Contains(*resource.Error, "database is unavailable") {
		t.Errorf("error is %v", resource.Error)
	}
	if _, ok := storedValue(t, store, "payments-payments-api-dev", "DATABASE_PASSWORD"); ok {
		t.Error("a failed provision must not store credentials")
	}

	sent := notifications.Sent()
	if len(sent) != 1 || !strings.Contains(sent[0].Message.Title, "Database provisioning failed: database is unavailable") {
		t.Fatalf("notifications are %+v, want a provisioning-failure message", sent)
	}
	if strings.Contains(sent[0].Message.Title+sent[0].Message.Body, "super-secret") {
		t.Errorf("notification leaks a secret value: %+v", sent[0])
	}
}

func TestProvisionerManifestsAreCommittedToThePlatformRepository(t *testing.T) {
	client := tests.New(t)
	tenant, _, environment := resourceFixture(t, client)
	alice := client.Create(factories.User.State(factories.Identity(
		"dev-alice", "alice@dev.local", "Alice Owner", tenant.Group(models.RoleOwner),
	)))

	path := "tenants/payments/resources/payments-payments-api-dev/database.yaml"
	database := provisioning.NewFake(provisioning.Database)
	database.Manifests = renderer.Files{
		path: []byte("# Generated by the platform. Do not edit.\napiVersion: sql.cnrm.cloud.google.com/v1beta1\nkind: SQLInstance\n"),
	}
	services.From(client.Context()).Provisioners = database.Set()
	services.From(client.Context()).Secrets = secrets.NewFake()

	root := t.TempDir()
	services.From(client.Context()).GitOps = gitops.NewWithHost(
		gitops.Config{Enabled: true},
		gitops.NewFakeHost(root),
		services.From(client.Context()).Platform,
	)

	client.ActingAs(&alice).
		PostJSON("/tenants/payments/apps/payments-api/envs/dev/resources", map[string]any{"kind": "database"}).
		AssertRedirect("/tenants/payments/apps/payments-api/envs/dev")

	resource := onlyResource(t, client, environment.ID)
	client.Attempt(jobs.ProvisionResource{ResourceID: resource.ID, Action: jobs.ResourceProvision}).AssertSucceeded()

	manifest := bareShow(t, filepath.Join(root, "platform-tenants.git"), path)
	if !strings.Contains(manifest, "kind: SQLInstance") {
		t.Fatalf("platform resource manifest was not committed:\n%s", manifest)
	}

	// The tenant sync must not prune the platform-owned resource manifest.
	client.Attempt(jobs.SyncTenant{TenantID: tenant.ID, Reason: "test"}).AssertSucceeded()
	manifest = bareShow(t, filepath.Join(root, "platform-tenants.git"), path)
	if !strings.Contains(manifest, "kind: SQLInstance") {
		t.Fatalf("the platform resource manifest was pruned:\n%s", manifest)
	}
}

func TestEnvironmentAndTenantPagesListResourcesWithoutSecretValues(t *testing.T) {
	client := tests.New(t)
	tenant, _, environment := resourceFixture(t, client)
	dan := client.Create(factories.User.State(factories.Identity(
		"dev-dan", "dan@dev.local", "Dan Viewer", tenant.Group(models.RoleViewer),
	)))

	client.Create(factories.EnvironmentResource.For("environment", environment), func(resource *models.EnvironmentResource) {
		resource.Kind = models.ResourceDatabase
		resource.Summary = db.NewJSON(map[string]string{"Engine": "Postgres 17", "Database": "payments_payments_api_dev"})
		resource.SecretNames = db.NewJSON([]string{"DB_PASSWORD", "DATABASE_URL"})
	})
	client.Create(factories.EnvironmentResource.For("environment", environment), func(resource *models.EnvironmentResource) {
		resource.Kind = models.ResourceCache
		resource.Summary = db.NewJSON(map[string]string{"Engine": "Valkey 8", "Prefix": "payments-payments-api-dev:"})
		resource.SecretNames = db.NewJSON([]string{"REDIS_PASSWORD", "REDIS_URL"})
	})

	client.ActingAs(&dan).
		Get("/tenants/payments/apps/payments-api/envs/dev").
		AssertOK().
		AssertInertia("environments/Show").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("resources", 2).
				Equals("can.manage", false).
				Equals("can.rotate_resources", false).
				First("resources", func(resource *webtest.JSON) {
					resource.Equals("kind", "database").
						Equals("status", "ready").
						Equals("secret_names.0", "DATABASE_URL").
						Etc()
				})
		})

	client.ActingAs(&dan).
		Get("/tenants/payments/resources").
		AssertOK().
		AssertInertia("tenants/Resources").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("resources", 2).
				First("resources", func(resource *webtest.JSON) {
					resource.Equals("kind", "database").
						Equals("application_slug", "payments-api").
						Equals("environment", "dev").
						Equals("path", "/tenants/payments/apps/payments-api/envs/dev").
						Etc()
				})
		})
}

func resourceFixture(t *testing.T, client *laraveltest.Client) (models.Tenant, models.Application, models.Environment) {
	t.Helper()

	tenant := client.Create(factories.Tenant, func(tenant *models.Tenant) {
		tenant.Slug = "payments"
		tenant.Name = "Payments Team"
	})
	application := client.Create(factories.Application.For("tenant", tenant), func(application *models.Application) {
		application.Slug = "payments-api"
		application.Name = "Payments API"
		application.Settings = db.NewJSON(renderer.AppSettings{
			APIVersion: renderer.AppAPIVersion,
			Kind:       renderer.AppKind,
			Name:       "payments-api",
			Runtime:    string(models.RuntimeDotnet),
			Processes: map[string]renderer.Process{
				"web": {Type: "web", Port: 8080, HealthCheck: "/healthz"},
			},
		})
	})
	environment := client.Create(factories.Environment.For("application", application))

	return tenant, application, environment
}

func prodResourceFixture(t *testing.T, client *laraveltest.Client, tenant models.Tenant, application models.Application) (models.Tenant, models.Application, models.Environment) {
	t.Helper()

	environment := client.Create(factories.Environment.For("application", application).State(factories.Prod))

	return tenant, application, environment
}

func onlyResource(t *testing.T, client *laraveltest.Client, environmentID int64) models.EnvironmentResource {
	t.Helper()

	resource, err := model.Query[models.EnvironmentResource]().
		WhereEq("environment_id", environmentID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return resource
}

func TestEnvironmentsWithAttachedResourcesCannotBeDeleted(t *testing.T) {
	client := tests.New(t)
	tenant, _, environment := resourceFixture(t, client)
	resource := client.Create(factories.EnvironmentResource.For("environment", environment))
	alice := client.Create(factories.User.State(factories.Identity(
		"dev-alice", "alice@dev.local", "Alice Owner", tenant.Group(models.RoleOwner),
	)))
	path := "/tenants/payments/apps/payments-api/envs/" + environment.Name

	client.ActingAs(&alice).
		From(path).
		Delete(path).
		AssertRedirectBackWithErrors("environment")
	client.AssertModelExists(&environment)

	if err := model.Delete(client.Context(), &resource); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&alice).
		Delete(path).
		AssertRedirect("/tenants/payments/apps/payments-api")
	client.AssertModelMissing(&environment)
}

func resourceChangesChannel(t *testing.T, client *laraveltest.Client, tenant models.Tenant) {
	t.Helper()

	channel := models.NewNotificationChannel(tenant.ID, models.ChannelEmail, "Resource changes")
	channel.Emails = db.NewJSON([]string{"ops@dev.local"})
	channel.Categories = db.NewJSON(models.NotificationCategories{
		Deployments: "off", Alerts: "off", EnvironmentChanges: "off", ResourceChanges: "on",
	})
	if err := model.Create(client.Context(), &channel); err != nil {
		t.Fatal(err)
	}
}

func storedValue(t *testing.T, store *secrets.Fake, key, name string) (string, bool) {
	t.Helper()

	value, ok, err := store.Value(context.Background(), key, name)
	if err != nil {
		t.Fatal(err)
	}

	return value, ok
}
