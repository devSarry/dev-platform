package observability_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"app/observability"
	"app/tests"
)

func TestPrometheusAdapterBuildsPromQLAndParsesSeries(t *testing.T) {
	client := tests.New(t)

	var mutex sync.Mutex
	queries := []string{}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query().Get("query")
		mutex.Lock()
		queries = append(queries, query)
		mutex.Unlock()

		metric := map[string]string{}
		if strings.Contains(query, "kube_pod_labels") {
			metric["label_app_kubernetes_io_component"] = "web"
		}

		var data map[string]any
		if strings.HasSuffix(r.URL.Path, "/query_range") {
			data = map[string]any{
				"resultType": "matrix",
				"result": []any{map[string]any{
					"metric": metric,
					"values": [][2]any{{1765000000, "1.5"}, {1765000030, "2.5"}},
				}},
			}
		} else {
			value := "100"
			if strings.Contains(query, `5..`) {
				value = "2"
			}
			if strings.Contains(query, "serving_knative_dev_revision") {
				metric["serving_knative_dev_revision"] = "payments-api-00001"
				if strings.Contains(query, "histogram_quantile(0.95") {
					value = "0.25"
				}
			}
			data = map[string]any{
				"resultType": "vector",
				"result": []any{map[string]any{
					"metric": metric,
					"value":  []any{1765000030, value},
				}},
			}
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]any{"status": "success", "data": data}); err != nil {
			t.Errorf("encode response: %v", err)
		}
	}))
	t.Cleanup(server.Close)

	metrics := observability.NewPrometheusMetrics(server.URL)
	query := observability.MetricsQuery{
		Namespace: "payments-payments-api-dev",
		Service:   "payments-api",
		Start:     time.Unix(1765000000, 0),
		End:       time.Unix(1765000060, 0),
		Step:      30 * time.Second,
	}

	overview, err := metrics.Overview(client.Context(), query)
	if err != nil {
		t.Fatal(err)
	}
	if len(overview.Requests) != 2 || overview.Requests[0].Value != 1.5 || overview.Requests[1].Value != 2.5 {
		t.Fatalf("unexpected request series: %+v", overview.Requests)
	}
	if overview.Totals.Requests != 100 || overview.Totals.Errors != 2 || overview.Totals.ErrorRate != 2 {
		t.Fatalf("unexpected totals: %+v", overview.Totals)
	}
	if len(overview.CPU) != 1 || overview.CPU[0].Name != "web" || len(overview.CPU[0].Points) != 2 {
		t.Fatalf("unexpected CPU series: %+v", overview.CPU)
	}

	breakdown, err := metrics.Requests(client.Context(), query)
	if err != nil {
		t.Fatal(err)
	}
	if len(breakdown.Classes) != 4 {
		t.Fatalf("got %d status classes, want 4", len(breakdown.Classes))
	}
	if len(breakdown.Revisions) != 1 {
		t.Fatalf("unexpected revisions: %+v", breakdown.Revisions)
	}
	revision := breakdown.Revisions[0]
	if revision.Revision != "payments-api-00001" || revision.Requests != 100 || revision.Errors != 2 ||
		revision.ErrorRate != 2 || revision.Latency95 != 0.25 {
		t.Fatalf("unexpected revision row: %+v", revision)
	}

	mutex.Lock()
	defer mutex.Unlock()

	for _, generated := range queries {
		if strings.Contains(generated, "http_server_request_duration_seconds") &&
			!strings.Contains(generated, `namespace="payments-payments-api-dev"`) {
			t.Errorf("request query is missing the namespace matcher: %s", generated)
		}
		if (strings.Contains(generated, "container_cpu_usage_seconds_total") ||
			strings.Contains(generated, "container_memory_working_set_bytes") ||
			strings.Contains(generated, "kube_deployment_status_replicas_available")) &&
			!strings.Contains(generated, `namespace="payments-payments-api-dev"`) {
			t.Errorf("resource query is missing the namespace matcher: %s", generated)
		}
	}
	joined := strings.Join(queries, "\n")
	if !strings.Contains(joined, `serving_knative_dev_service="payments-api"`) {
		t.Error("no query contains the service matcher")
	}
	if !strings.Contains(joined, `deployment=~"payments-api-.*"`) {
		t.Error("no instance query filters deployments by service")
	}
	if !strings.Contains(joined, `http_response_status_code=~"5.."`) {
		t.Error("no query filters 5xx responses by status code")
	}
	if !strings.Contains(joined, "histogram_quantile(0.95") {
		t.Error("no query computes the p95 latency")
	}
}
