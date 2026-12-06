package feature_test

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/eventtest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/cluster"
	"app/commandruns"
	"app/database/factories"
	"app/events"
	"app/gitops"
	"app/jobs"
	"app/models"
	"app/observability"
	"app/renderer"
	"app/services"
	"app/tests"
)

func TestDevelopersRunACommandInDev(t *testing.T) {
	client := tests.New(t)
	tenant, _, environment, _ := commandFixture(t, client)
	bob := client.Create(factories.User.State(factories.Identity(
		"dev-bob", "bob@dev.local", "Bob Developer", tenant.Group(models.RoleDeveloper),
	)))
	dispatched := eventtest.New(client)

	path := "/tenants/payments/apps/payments-api/envs/dev/commands"
	client.ActingAs(&bob).
		PostJSON(path, map[string]any{
			"command": `python manage.py report --format '{"rows": 2}'`,
			"process": "web",
		}).
		AssertRedirect(path)

	run, err := model.Query[models.CommandRun]().WhereEq("environment_id", environment.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	wantArgs := []string{"python", "manage.py", "report", "--format", `{"rows": 2}`}
	if !slices.Equal(run.Args.V, wantArgs) {
		t.Errorf("args = %#v, want %#v", run.Args.V, wantArgs)
	}
	if run.Status != models.CommandRunPending || run.Process != "web" {
		t.Errorf("unexpected run %+v", run)
	}
	if run.Image != testDigest {
		t.Errorf("image = %q, want the active deployment digest", run.Image)
	}
	if run.TriggeredByUserID == nil || *run.TriggeredByUserID != bob.ID {
		t.Errorf("triggered by = %v", run.TriggeredByUserID)
	}

	client.AssertDatabaseHas("audit_events", db.Values{
		"action":       "command.run",
		"subject_type": "command_run",
		"subject_id":   run.ID,
	})
	dispatched.AssertDispatched(func(e events.CommandRunCreated) bool {
		return e.CommandRunID == run.ID
	})

	client.ActingAs(&bob).
		Get(path).
		AssertOK().
		AssertInertia("environments/Commands").
		AssertProp("commands.0.id", run.ID).
		AssertProp("has_deployment", true).
		AssertProp("can.run", true)
}

func TestViewersCannotRunCommands(t *testing.T) {
	client := tests.New(t)
	tenant, _, _, _ := commandFixture(t, client)
	dan := client.Create(factories.User.State(factories.Identity(
		"dev-dan", "dan@dev.local", "Dan Viewer", tenant.Group(models.RoleViewer),
	)))

	client.ActingAs(&dan).
		PostJSON("/tenants/payments/apps/payments-api/envs/dev/commands", map[string]any{
			"command": "python manage.py migrate",
		}).
		AssertForbidden()

	client.AssertDatabaseCount("command_runs", 0)
}

func TestProdCommandsNeedAProdDeployer(t *testing.T) {
	client := tests.New(t)
	tenant := client.Create(factories.Tenant, func(tenant *models.Tenant) { tenant.Slug = "payments" })
	application := client.Create(factories.Application.For("tenant", tenant), func(application *models.Application) {
		application.Slug = "payments-api"
		application.Settings = db.NewJSON(renderer.AppSettings{
			Name:      "payments-api",
			Runtime:   string(models.RuntimeDotnet),
			Processes: map[string]renderer.Process{"web": {Type: "web", Port: 8080}},
		})
	})
	environment := client.Create(factories.Environment.For("application", application).State(factories.Prod))
	environment.Application = &application
	application.Tenant = &tenant
	client.Create(factories.Deployment.For("environment", environment), func(deployment *models.Deployment) {
		deployment.Status = models.DeploymentLive
	})

	developer := client.Create(factories.User.State(factories.Identity(
		"dev-bob", "bob@dev.local", "Bob Developer", tenant.Group(models.RoleDeveloper),
	)))
	deployer := client.Create(factories.User.State(factories.Identity(
		"dev-alice", "alice@dev.local", "Alice Prod", tenant.Group(models.RoleProdDeployer),
	)))
	path := "/tenants/payments/apps/payments-api/envs/prod/commands"

	client.ActingAs(&developer).
		PostJSON(path, map[string]any{"command": "dotnet PaymentsApi.dll --migrate"}).
		AssertForbidden()

	client.ActingAs(&deployer).
		PostJSON(path, map[string]any{"command": "dotnet PaymentsApi.dll --migrate"}).
		AssertRedirect(path)

	client.AssertDatabaseCount("command_runs", 1)
}

func TestCommandsNeedAnActiveDeployment(t *testing.T) {
	client := tests.New(t)
	tenant := client.Create(factories.Tenant, func(tenant *models.Tenant) { tenant.Slug = "payments" })
	application := client.Create(factories.Application.For("tenant", tenant), func(application *models.Application) {
		application.Slug = "payments-api"
	})
	client.Create(factories.Environment.For("application", application))
	bob := client.Create(factories.User.State(factories.Identity(
		"dev-bob", "bob@dev.local", "Bob Developer", tenant.Group(models.RoleDeveloper),
	)))

	client.ActingAs(&bob).
		PostJSON("/tenants/payments/apps/payments-api/envs/dev/commands", map[string]any{
			"command": "python manage.py migrate",
		}).
		AssertUnprocessable().
		AssertInvalid("command")

	client.AssertDatabaseCount("command_runs", 0)
}

func TestRenderInputKeepsRecentCommandRuns(t *testing.T) {
	client := tests.New(t)
	tenant, _, environment, _ := commandFixture(t, client)

	pending := client.Create(factories.CommandRun.For("environment", environment), func(run *models.CommandRun) {
		run.Status = models.CommandRunPending
	})
	recent := client.Create(factories.CommandRun.For("environment", environment), func(run *models.CommandRun) {
		run.Status = models.CommandRunSucceeded
		finished := time.Now().Add(-30 * time.Minute)
		run.FinishedAt = &finished
	})
	old := client.Create(factories.CommandRun.For("environment", environment), func(run *models.CommandRun) {
		run.Status = models.CommandRunFailed
		finished := time.Now().Add(-2 * time.Hour)
		run.FinishedAt = &finished
	})

	input, err := actions.RenderInput(client.Context(), tenant, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(input.Apps) != 1 || len(input.Apps[0].Environments) != 1 {
		t.Fatalf("unexpected render input %+v", input)
	}

	commands := input.Apps[0].Environments[0].Commands
	if len(commands) != 2 {
		t.Fatalf("rendered %d command runs, want 2", len(commands))
	}
	if commands[0].ID != pending.ID || commands[1].ID != recent.ID {
		t.Errorf("rendered run ids = %d, %d, want %d, %d", commands[0].ID, commands[1].ID, pending.ID, recent.ID)
	}
	for _, command := range commands {
		if command.ID == old.ID {
			t.Errorf("old run %d must drop out of Git", old.ID)
		}
	}
}

func TestCollectorMapsCommandJobStatus(t *testing.T) {
	client := tests.New(t)
	_, application, environment, _ := commandFixture(t, client)
	namespace := environment.Namespace()

	now := time.Now()
	started := now.Add(-30 * time.Second)
	finished := now.Add(-5 * time.Second)
	exit := 1
	zero := 0

	running := client.Create(factories.CommandRun.For("environment", environment), func(run *models.CommandRun) {
		run.Status = models.CommandRunCommitted
	})
	failed := client.Create(factories.CommandRun.For("environment", environment), func(run *models.CommandRun) {
		run.Status = models.CommandRunCommitted
	})
	succeeded := client.Create(factories.CommandRun.For("environment", environment), func(run *models.CommandRun) {
		run.Status = models.CommandRunRunning
		run.StartedAt = &started
	})
	expired := client.Create(factories.CommandRun.For("environment", environment), func(run *models.CommandRun) {
		run.Status = models.CommandRunCommitted
	})
	if _, err := db.Table("command_runs").WhereEq("id", expired.ID).Update(client.Context(), db.Values{
		"created_at": now.Add(-20 * time.Minute),
	}); err != nil {
		t.Fatal(err)
	}

	reader := cluster.NewFake()
	reader.JobStatuses[namespace] = []cluster.JobStatus{
		{
			Name:       application.Slug + "-cmd-" + strconv.FormatInt(running.ID, 10),
			CommandRun: strconv.FormatInt(running.ID, 10),
			Active:     true,
			StartTime:  &started,
		},
		{
			Name:           application.Slug + "-cmd-" + strconv.FormatInt(failed.ID, 10),
			CommandRun:     strconv.FormatInt(failed.ID, 10),
			Failed:         true,
			StartTime:      &started,
			CompletionTime: &finished,
			ExitCode:       &exit,
		},
		{
			Name:           application.Slug + "-cmd-" + strconv.FormatInt(succeeded.ID, 10),
			CommandRun:     strconv.FormatInt(succeeded.ID, 10),
			Succeeded:      true,
			StartTime:      &started,
			CompletionTime: &finished,
			ExitCode:       &zero,
		},
	}
	services.From(client.Context()).Status = reader

	if err := commandruns.CollectEnvironment(client.Context(), environment.ID); err != nil {
		t.Fatal(err)
	}

	assertCommandRun(t, client, running.ID, models.CommandRunRunning, nil)
	assertCommandRun(t, client, failed.ID, models.CommandRunFailed, &exit)
	assertCommandRun(t, client, succeeded.ID, models.CommandRunSucceeded, &zero)

	updated, err := model.Find[models.CommandRun](client.Context(), expired.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != models.CommandRunExpired || updated.FinishedAt == nil {
		t.Errorf("expired run is %+v", updated)
	}

	failedRun, err := model.Find[models.CommandRun](client.Context(), failed.ID)
	if err != nil {
		t.Fatal(err)
	}
	if failedRun.StartedAt == nil || failedRun.FinishedAt == nil {
		t.Errorf("failed run is missing timestamps: %+v", failedRun)
	}
}

func TestCommandSyncCommitsAndRequestsReconcile(t *testing.T) {
	client := tests.New(t)
	_, application, environment, _ := commandFixture(t, client)
	run := client.Create(factories.CommandRun.For("environment", environment), func(run *models.CommandRun) {
		run.Command = "python manage.py migrate"
		run.Args = db.NewJSON([]string{"python", "manage.py", "migrate"})
	})

	root := t.TempDir()
	git := gitops.NewWithHost(
		gitops.Config{Enabled: true},
		gitops.NewFakeHost(root),
		services.From(client.Context()).Platform,
	)
	reader := cluster.NewFake()
	services.From(client.Context()).GitOps = git
	services.From(client.Context()).Status = reader

	client.Attempt(jobs.SyncCommandRun{CommandRunID: run.ID}).AssertSucceeded()

	updated, err := model.Find[models.CommandRun](client.Context(), run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != models.CommandRunCommitted || updated.GitCommit == nil || *updated.GitCommit == "" {
		t.Errorf("run is %+v, want committed with a commit", updated)
	}

	namespace := environment.Namespace()
	if len(reader.ReconcileCalls) != 1 || reader.ReconcileCalls[0] != namespace+"-commands" {
		t.Errorf("reconcile calls = %v, want %q", reader.ReconcileCalls, namespace+"-commands")
	}

	bare := root + "/payments-deploy.git"
	message := strings.TrimSpace(gitOutput(t, bare, "log", "-1", "--pretty=%s"))
	want := "command " + application.Slug + "/dev #" + strconv.FormatInt(run.ID, 10) + ": python manage.py migrate"
	if message != want {
		t.Errorf("commit message = %q, want %q", message, want)
	}

	job := gitOutput(t, bare, "show", "main:apps/payments-api/envs/dev/commands/"+strconv.FormatInt(run.ID, 10)+".yaml")
	for _, want := range []string{"kind: Job", "name: payments-api-cmd-" + strconv.FormatInt(run.ID, 10), "- python", "- manage.py", "- migrate"} {
		if !strings.Contains(job, want) {
			t.Errorf("command Job is missing %q:\n%s", want, job)
		}
	}
	if !strings.Contains(gitOutput(t, bare, "show", "main:clusters/local/"+namespace+".yaml"), "name: "+namespace+"-commands") {
		t.Error("Flux wiring is missing the commands Kustomization")
	}
}

func TestCommandShowReturnsJobOutput(t *testing.T) {
	client := tests.New(t)
	tenant, _, environment, _ := commandFixture(t, client)
	bob := client.Create(factories.User.State(factories.Identity(
		"dev-bob", "bob@dev.local", "Bob Developer", tenant.Group(models.RoleDeveloper),
	)))

	finished := time.Now().Add(-time.Minute)
	run := client.Create(factories.CommandRun.For("environment", environment), func(run *models.CommandRun) {
		run.Status = models.CommandRunSucceeded
		run.StartedAt = &finished
		run.FinishedAt = &finished
	})

	logs := observability.NewFake()
	logs.Lines = []observability.LogLine{{
		Time:      time.Now(),
		Pod:       "payments-api-cmd-" + strconv.FormatInt(run.ID, 10) + "-abcde",
		Container: "app",
		Message:   "report: start",
	}}
	services.From(client.Context()).Logs = logs

	path := "/tenants/payments/apps/payments-api/envs/dev/commands/" + strconv.FormatInt(run.ID, 10)
	client.ActingAs(&bob).GetJSON(path).
		AssertOK().
		AssertJSONPath("available", true).
		AssertJSONPath("lines.0.message", "report: start").
		AssertJSONPath("command.status", "succeeded")

	queries := logs.Queries()
	if len(queries) != 1 || queries[0].Selector != commandruns.CommandLabel+"="+strconv.FormatInt(run.ID, 10) {
		t.Errorf("log selector = %+v", queries)
	}

	services.From(client.Context()).Logs = observability.NewFake()
	client.ActingAs(&bob).GetJSON(path).
		AssertOK().
		AssertJSONPath("available", false).
		AssertJSONPath("message", "Output no longer available — pods are removed 1 hour after completion")
}

func commandFixture(t *testing.T, client *laraveltest.Client) (models.Tenant, models.Application, models.Environment, models.Deployment) {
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
	deployment := client.Create(factories.Deployment.For("environment", environment), func(deployment *models.Deployment) {
		deployment.Status = models.DeploymentLive
	})

	return tenant, application, environment, deployment
}

func assertCommandRun(t *testing.T, client *laraveltest.Client, id int64, status models.CommandRunStatus, exitCode *int) {
	t.Helper()

	run, err := model.Find[models.CommandRun](client.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	if run.Status != status {
		t.Errorf("run %d status = %q, want %q", id, run.Status, status)
	}
	if exitCode != nil && (run.ExitCode == nil || *run.ExitCode != *exitCode) {
		t.Errorf("run %d exit code = %v, want %d", id, run.ExitCode, *exitCode)
	}
}
