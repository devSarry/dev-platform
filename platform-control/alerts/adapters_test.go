package alerts_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"app/alerts"
	"app/tests"
)

func spec() alerts.Spec {
	return alerts.Spec{
		Tenant:    "a1demo",
		App:       "crashy",
		Env:       "dev",
		Namespace: "a1demo-crashy-dev",
		Tier:      "dev",
		Rules: []alerts.Rule{
			{
				Key:       "crash_loop",
				Name:      "Crash loop",
				Alert:     "CrashLooping",
				Expr:      alerts.BuildExpression("crash_loop", "a1demo-crashy-dev", 3, "10m"),
				Threshold: 3,
				For:       "10m",
				Severity:  "warning",
			},
			{
				Key:       "error_rate",
				Name:      "5xx error rate",
				Alert:     "HighErrorRate",
				Expr:      alerts.BuildExpression("error_rate", "a1demo-crashy-dev", 5, "5m"),
				Threshold: 5,
				For:       "5m",
				Severity:  "critical",
			},
		},
		Channels: []alerts.Channel{
			{Kind: "slack", Name: "Platform alerts", SecretName: "SLACK_WEBHOOK_7"},
			{Kind: "email", Name: "On call", Emails: []string{"team-a1demo@dev.local"}},
		},
	}
}

func TestPrometheusRenderGoldenFiles(t *testing.T) {
	backend, err := alerts.New(alerts.Config{
		Backend:         "prometheus",
		SecretStore:     "platform-secrets",
		SMTP:            "mailpit:1025",
		EmailFrom:       "alerts@dev.local",
		AlertmanagerURL: "http://alertmanager.test",
	})
	if err != nil {
		t.Fatal(err)
	}

	files, err := backend.Render(spec())
	if err != nil {
		t.Fatal(err)
	}

	for name := range map[string]string{
		"apps/crashy/envs/dev/infra/alerts.yaml":        "prometheus/alerts.yaml",
		"apps/crashy/envs/dev/infra/notifications.yaml": "prometheus/notifications.yaml",
	} {
		got, ok := files[name]
		if !ok {
			t.Fatalf("missing %s, got %v", name, files.Paths())
		}
		golden := filepath.Join("testdata", "golden", mapPath(name))
		if os.Getenv("UPDATE_GOLDEN") == "1" {
			if err := os.MkdirAll(filepath.Dir(golden), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(golden, got, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		want, err := os.ReadFile(golden)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != string(want) {
			t.Errorf("%s does not match its golden file:\n--- got ---\n%s\n--- want ---\n%s", name, got, want)
		}
	}
}

func mapPath(name string) string {
	if strings.HasSuffix(name, "alerts.yaml") {
		return "prometheus/alerts.yaml"
	}

	return "prometheus/notifications.yaml"
}

func TestCloudMonitoringRenderGoldenFile(t *testing.T) {
	backend, err := alerts.New(alerts.Config{
		Backend:       "cloudmonitoring",
		SlackRelayURL: "https://alerts.example.com/slack",
	})
	if err != nil {
		t.Fatal(err)
	}

	files, err := backend.Render(spec())
	if err != nil {
		t.Fatal(err)
	}

	path := "tenants/a1demo/alerts/crashy/dev/policies.yaml"
	got, ok := files[path]
	if !ok {
		t.Fatalf("missing %s, got %v", path, files.Paths())
	}
	golden := filepath.Join("testdata", "golden", "cloudmonitoring", "policies.yaml")
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		if err := os.MkdirAll(filepath.Dir(golden), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(golden, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Errorf("%s does not match its golden file:\n--- got ---\n%s\n--- want ---\n%s", path, got, want)
	}
}

func TestCloudMonitoringActiveIsNotImplemented(t *testing.T) {
	backend, err := alerts.New(alerts.Config{Backend: "cloudmonitoring"})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := backend.Active(context.Background(), "a1demo"); err == nil {
		t.Fatal("expected not implemented")
	}
}

func TestPrometheusActiveReadsAlertmanager(t *testing.T) {
	client := tests.New(t).Context()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v2/alerts" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		if filter := r.URL.Query().Get("filter"); filter != `tenant="a1demo"` {
			t.Errorf("filter is %q", filter)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[
			{
				"labels": {"alertname": "CrashLooping", "severity": "critical", "tenant": "a1demo", "app": "crashy", "env": "dev"},
				"annotations": {"summary": "crashy · dev: Crash loop", "description": "Container restarting"},
				"startsAt": "` + time.Now().Add(-3*time.Minute).UTC().Format(time.RFC3339Nano) + `"
			}
		]`))
	}))
	defer server.Close()

	backend, err := alerts.New(alerts.Config{Backend: "prometheus", AlertmanagerURL: server.URL})
	if err != nil {
		t.Fatal(err)
	}

	active, err := backend.Active(client, "a1demo")
	if err != nil {
		t.Fatal(err)
	}
	if len(active) != 1 {
		t.Fatalf("got %d alerts, want 1", len(active))
	}
	if active[0].Title != "crashy · dev: Crash loop" || active[0].App != "crashy" ||
		active[0].Environment != "dev" || active[0].Severity != "critical" {
		t.Errorf("unexpected alert %+v", active[0])
	}
}

func TestBuildExpressionUsesTheSameMetricNamesAsThePortal(t *testing.T) {
	expr := alerts.BuildExpression("error_rate", "team-app-dev", 5, "5m")
	for _, fragment := range []string{
		"http_server_request_duration_seconds_count",
		`namespace="team-app-dev"`,
		`http_response_status_code=~"5.."`,
		"> 5",
	} {
		if !strings.Contains(expr, fragment) {
			t.Errorf("error-rate expression is missing %q: %s", fragment, expr)
		}
	}

	crash := alerts.BuildExpression("crash_loop", "team-app-dev", 3, "10m")
	for _, fragment := range []string{"kube_pod_container_status_restarts_total", "CrashLoopBackOff", "> 3"} {
		if !strings.Contains(crash, fragment) {
			t.Errorf("crash-loop expression is missing %q: %s", fragment, crash)
		}
	}
}
