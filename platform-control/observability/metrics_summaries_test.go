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

func TestPrometheusSummariesGroupEnvironmentsIntoOneQueryPerMetric(t *testing.T) {
	client := tests.New(t)

	var mutex sync.Mutex
	var paths, queries []string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mutex.Lock()
		paths = append(paths, r.URL.Path)
		queries = append(queries, r.URL.Query().Get("query"))
		mutex.Unlock()

		failed := strings.Contains(r.URL.Query().Get("query"), `http_response_status_code=~"5.."`)
		first := [2]any{1765000000, "10"}
		second := [2]any{1765001500, "20"}
		if failed {
			first = [2]any{1765000000, "1"}
			second = [2]any{1765001500, "2"}
		}

		otherFirst := [2]any{1765000000, "5"}
		otherSecond := [2]any{1765001500, "5"}
		if failed {
			otherFirst = [2]any{1765000000, "0"}
			otherSecond = [2]any{1765001500, "1"}
		}

		data := map[string]any{
			"resultType": "matrix",
			"result": []any{
				map[string]any{
					"metric": map[string]string{"namespace": "payments.payments-api.dev"},
					"values": [][2]any{first, second},
				},
				map[string]any{
					"metric": map[string]string{"namespace": "sandbox-hello-django-dev"},
					"values": [][2]any{otherFirst, otherSecond},
				},
			},
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]any{"status": "success", "data": data}); err != nil {
			t.Errorf("encode response: %v", err)
		}
	}))
	t.Cleanup(server.Close)

	metrics := observability.NewPrometheusMetrics(server.URL)
	start, end := time.Unix(1765000000, 0), time.Unix(1765003000, 0)

	summaries, err := metrics.Summaries(client.Context(),
		[]string{"sandbox-hello-django-dev", "payments.payments-api.dev", "sandbox-hello-django-dev"},
		start, end, 25*time.Minute,
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(summaries) != 2 {
		t.Fatalf("got %d summaries, want 2: %+v", len(summaries), summaries)
	}

	payments := summaries["payments.payments-api.dev"]
	if payments.Requests != 30 || payments.Errors != 3 || payments.ErrorRate != 10 {
		t.Fatalf("unexpected payments summary: %+v", payments)
	}
	if len(payments.Points) != 2 || payments.Points[0].Value != 10 || payments.Points[1].Value != 20 {
		t.Fatalf("unexpected payments sparkline: %+v", payments.Points)
	}

	sandbox := summaries["sandbox-hello-django-dev"]
	if sandbox.Requests != 10 || sandbox.Errors != 1 || sandbox.ErrorRate != 10 {
		t.Fatalf("unexpected sandbox summary: %+v", sandbox)
	}

	mutex.Lock()
	defer mutex.Unlock()

	if len(queries) != 2 {
		t.Fatalf("got %d Prometheus queries, want one per metric: %v", len(queries), queries)
	}

	for i, query := range queries {
		if paths[i] != "/api/v1/query_range" {
			t.Errorf("query %d hit %q, want the range API", i, paths[i])
		}
		if !strings.Contains(query, "sum by (namespace)") {
			t.Errorf("query %d does not group results by namespace: %s", i, query)
		}
		if !strings.Contains(query, `namespace=~"payments\\.payments-api\\.dev|sandbox-hello-django-dev"`) {
			t.Errorf("query %d does not escape the namespace regex: %s", i, query)
		}
		if !strings.Contains(query, `[1500s]`) {
			t.Errorf("query %d does not use the range step as its window: %s", i, query)
		}
	}

	if !strings.Contains(queries[0], "http_server_request_duration_seconds_count") ||
		strings.Contains(queries[0], `http_response_status_code=~"5.."`) {
		t.Errorf("first query is not the request total: %s", queries[0])
	}
	if !strings.Contains(queries[1], `http_response_status_code=~"5.."`) {
		t.Errorf("second query is not the error total: %s", queries[1])
	}
}

func TestPrometheusSummariesSkipsEmptyNamespaceLists(t *testing.T) {
	metrics := observability.NewPrometheusMetrics("http://127.0.0.1:1")

	summaries, err := metrics.Summaries(tests.New(t).Context(), nil,
		time.Unix(1765000000, 0), time.Unix(1765003000, 0), 25*time.Minute,
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(summaries) != 0 {
		t.Fatalf("got %d summaries, want none", len(summaries))
	}
}
