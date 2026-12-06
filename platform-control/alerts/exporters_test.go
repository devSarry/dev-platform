package alerts_test

import (
	"context"
	"os"
	"testing"
	"time"

	"app/alerts"
	"app/models"
	"app/observability"
	"app/tests"
)

// The local Prometheus stack scrapes postgres-exporter and redis-exporter, so
// every rendered expression must parse against the real server. Skip when the
// cluster is not running; `make local-e2e` runs it with the stack up.
func TestResourceExpressionsValidateAgainstLivePrometheus(t *testing.T) {
	url := os.Getenv("METRICS_URL")
	if url == "" {
		url = "http://prometheus.127.0.0.1.sslip.io:8080"
	}

	ctx, cancel := context.WithTimeout(tests.New(t).Context(), 15*time.Second)
	defer cancel()

	metrics := observability.NewPrometheusMetrics(url)
	if err := metrics.Validate(ctx, "vector(1)"); err != nil {
		t.Skipf("prometheus is not reachable at %s: %v", url, err)
	}

	for _, test := range []struct {
		key       string
		target    string
		threshold float64
	}{
		{models.AlertDatabaseDown, "a2demo_dbapp_dev", 0},
		{models.AlertDatabaseConnections, "a2demo_dbapp_dev", 80},
		{models.AlertDatabaseSize, "a2demo_dbapp_dev", 5},
		{models.AlertCacheDown, "a2demo-dbapp-dev", 0},
		{models.AlertCacheMemory, "a2demo-dbapp-dev", 90},
	} {
		expr := alerts.BuildResourceExpression(test.key, test.target, test.threshold, "5m")
		if err := metrics.Validate(ctx, expr); err != nil {
			t.Errorf("%s does not validate against Prometheus: %v\n%s", test.key, err, expr)
		}
	}
}
