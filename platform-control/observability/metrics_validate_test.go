package observability_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"app/observability"
	"app/tests"
)

func TestPrometheusValidateRunsTheExpression(t *testing.T) {
	client := tests.New(t)

	var query string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/query" {
			t.Errorf("path is %s", r.URL.Path)
		}
		query = r.URL.Query().Get("query")

		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(query, "broken(") {
			_, _ = w.Write([]byte(`{"status":"error","errorType":"bad_data","error":"parse error"}`))
			return
		}
		_, _ = w.Write([]byte(`{"status":"success","data":{"resultType":"vector","result":[]}}`))
	}))
	defer server.Close()

	metrics := observability.NewPrometheusMetrics(server.URL)
	if err := metrics.Validate(client.Context(), `sum(rate(http_server_request_duration_seconds_count[5m])) > 10`); err != nil {
		t.Fatal(err)
	}
	if query == "" {
		t.Fatal("the expression was not sent to Prometheus")
	}
	if err := metrics.Validate(client.Context(), `broken(`); err == nil {
		t.Fatal("expected invalid PromQL to fail")
	}
	if err := metrics.Validate(client.Context(), "  "); err == nil {
		t.Fatal("expected an empty expression to fail")
	}
}
