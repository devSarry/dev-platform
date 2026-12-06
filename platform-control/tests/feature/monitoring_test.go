package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/observability"
	"app/services"
	"app/tests"
)

func TestViewersSeeMonitoringPages(t *testing.T) {
	client := tests.New(t)
	tenant, _, environment := deploymentFixture(t, client)
	viewer := client.Create(factories.User.State(factories.Identity(
		"dev-viewer", "viewer@dev.local", "Vera Viewer", tenant.Group(models.RoleViewer),
	)))

	if err := model.Update(client.Context(), &environment, db.Values{"latest_revision": "payments-api-00001"}); err != nil {
		t.Fatal(err)
	}

	now := time.Now().UTC()
	metrics := observability.NewMetricsFake()
	metrics.OverviewValue = observability.Overview{
		Requests:   []observability.Point{{Time: now, Value: 4.5}},
		LatencyP95: []observability.Point{{Time: now, Value: 0.25}},
		Instances:  []observability.Point{{Time: now, Value: 2}},
		CPU:        []observability.Series{{Name: "web", Points: []observability.Point{{Time: now, Value: 0.2}}}},
		Memory:     []observability.Series{{Name: "web", Points: []observability.Point{{Time: now, Value: 128 * 1024 * 1024}}}},
		Totals:     observability.Totals{Requests: 42, Errors: 2, ErrorRate: 4.8},
	}
	metrics.Breakdown = observability.RequestBreakdown{
		Classes: []observability.Series{{Name: "2xx", Points: []observability.Point{{Time: now, Value: 4}}}},
		Revisions: []observability.RevisionRequests{{
			Revision: "payments-api-00001", Requests: 42, Errors: 2, ErrorRate: 4.8, Latency95: 0.25,
		}},
	}
	logs := observability.NewFake()
	logs.Lines = []observability.LogLine{
		{Time: now.Add(-time.Minute), Pod: "payments-api-00001-deployment-x", Container: "app", Process: "web", Revision: "payments-api-00001", Level: "info", Message: "order accepted"},
		{Time: now, Pod: "payments-api-00001-deployment-x", Container: "app", Process: "web", Revision: "payments-api-00001", Level: "error", Message: "refund failed"},
	}

	services.From(client.Context()).Metrics = metrics
	services.From(client.Context()).Logs = logs

	base := "/tenants/payments/apps/payments-api/envs/dev/monitoring"

	client.ActingAs(&viewer).Get(base).
		AssertOK().
		AssertInertia("environments/Monitoring").
		AssertProp("view", "overview").
		AssertProp("has_data", true).
		AssertProp("overview.totals.requests", 42).
		AssertProp("overview.totals.error_rate", 4.8).
		AssertProp("overview.cpu.0.name", "web").
		AssertProp("processes.0.name", "web")

	if queries := metrics.Queries(); len(queries) != 1 || queries[0].Namespace != "payments-payments-api-dev" ||
		queries[0].Service != "" || queries[0].Step != 30*time.Second {
		t.Fatalf("unexpected metrics query: %+v", metrics.Queries())
	}

	client.ActingAs(&viewer).Get(base+"/requests?range=6h").
		AssertOK().
		AssertInertia("environments/Monitoring").
		AssertProp("view", "requests").
		AssertProp("breakdown.revisions.0.revision", "payments-api-00001").
		AssertProp("breakdown.revisions.0.error_rate", 4.8)

	client.ActingAs(&viewer).Get(base+"/metrics?range=24h").
		AssertOK().
		AssertInertia("environments/Monitoring").
		AssertProp("view", "metrics").
		AssertProp("overview.memory.0.name", "web")

	client.ActingAs(&viewer).Get(base+"/logs?q=refund&level=error&process=web&system=1&range=6h").
		AssertOK().
		AssertInertia("environments/Monitoring").
		AssertProp("view", "logs").
		AssertProp("logs.0.message", "refund failed").
		AssertProp("filters.q", "refund").
		AssertProp("filters.level", "error").
		AssertProp("filters.system", true)

	logQueries := logs.Queries()
	if len(logQueries) != 1 {
		t.Fatalf("got %d log queries, want 1", len(logQueries))
	}
	query := logQueries[0]
	if query.Namespace != "payments-payments-api-dev" || query.Process != "web" || query.Level != "error" ||
		query.Contains != "refund" || !query.IncludeSystem || query.Limit != 500 {
		t.Fatalf("unexpected log query: %+v", query)
	}
	if age := time.Since(query.Since); age < 5*time.Hour || age > 7*time.Hour {
		t.Fatalf("unexpected log window start: %v", query.Since)
	}
}

func TestMonitoringShowsTheEmptyStateBeforeADeployment(t *testing.T) {
	client := tests.New(t)
	tenant, _, _ := deploymentFixture(t, client)
	viewer := client.Create(factories.User.State(factories.Identity(
		"dev-viewer", "viewer@dev.local", "Vera Viewer", tenant.Group(models.RoleViewer),
	)))

	metrics := observability.NewMetricsFake()
	logs := observability.NewFake()
	services.From(client.Context()).Metrics = metrics
	services.From(client.Context()).Logs = logs

	client.ActingAs(&viewer).
		Get("/tenants/payments/apps/payments-api/envs/dev/monitoring").
		AssertOK().
		AssertInertia("environments/Monitoring").
		AssertProp("has_data", false).
		AssertPropMissing("overview")

	client.ActingAs(&viewer).
		Get("/tenants/payments/apps/payments-api/envs/dev/monitoring/logs").
		AssertOK().
		AssertProp("has_data", false).
		AssertPropMissing("logs")

	if len(metrics.Queries()) != 0 || len(logs.Queries()) != 0 {
		t.Fatalf("monitoring queried backends before a deployment: %+v %+v", metrics.Queries(), logs.Queries())
	}
}

func TestOutsidersCannotViewMonitoring(t *testing.T) {
	client := tests.New(t)
	deploymentFixture(t, client)
	outsider := client.Create(factories.User)

	base := "/tenants/payments/apps/payments-api/envs/dev/monitoring"
	for _, path := range []string{base, base + "/requests", base + "/metrics", base + "/logs"} {
		client.ActingAs(&outsider).Get(path).AssertForbidden()
	}
}
