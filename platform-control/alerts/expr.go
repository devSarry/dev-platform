package alerts

import (
	"fmt"
	"strconv"
	"strings"

	"app/models"
	"app/observability"
)

// BuildExpression returns the PromQL for a built-in rule. Custom rules carry
// their own expression. Names and metric names match observability.Metrics so
// one expression works for the portal charts and for alerting.
func BuildExpression(key, namespace string, threshold float64, forDuration string) string {
	window := durationOrDefault(forDuration, "5m")
	if key == models.AlertCrashLoop {
		window = "10m"
	}
	ns := strconv.Quote(namespace)

	switch key {
	case models.AlertCrashLoop:
		restarts := fmt.Sprintf(
			`max by (namespace, pod) (increase(kube_pod_container_status_restarts_total{namespace=%s}[%s])) > %s`,
			ns, window, formatFloat(threshold),
		)
		waiting := fmt.Sprintf(
			`max by (namespace, pod) (kube_pod_container_status_waiting_reason{namespace=%s,reason="CrashLoopBackOff"}) > 0`,
			ns,
		)

		return restarts + " or " + waiting
	case models.AlertErrorRate:
		return fmt.Sprintf(
			`100 * sum(rate(%s{namespace=%s,http_response_status_code=~"5.."}[%s])) / clamp_min(sum(rate(%s{namespace=%s}[%s])), 1e-9) > %s`,
			observability.RequestCountMetric, ns, window,
			observability.RequestCountMetric, ns, window,
			formatFloat(threshold),
		)
	case models.AlertLatency:
		return fmt.Sprintf(
			`histogram_quantile(0.95, sum by (le) (rate(%s{namespace=%s}[%s]))) > %s`,
			observability.RequestLatencyMetric, ns, window, formatFloat(threshold),
		)
	case models.AlertMemory:
		return fmt.Sprintf(
			`100 * sum(container_memory_working_set_bytes{namespace=%s,container="app"}) / clamp_min(sum(kube_pod_container_resource_limits{namespace=%s,container="app",resource="memory"}), 1) > %s`,
			ns, ns, formatFloat(threshold),
		)
	case models.AlertCPU:
		return fmt.Sprintf(
			`100 * sum(rate(container_cpu_usage_seconds_total{namespace=%s,container="app"}[%s])) / clamp_min(sum(kube_pod_container_resource_limits{namespace=%s,container="app",resource="cpu"}), 1e-9) > %s`,
			ns, window, ns, formatFloat(threshold),
		)
	default:
		return ""
	}
}

// Duration turns a rule's duration into a PromQL range window.
func Duration(forDuration string) string {
	return durationOrDefault(forDuration, "5m")
}

const (
	postgresExporterJob = "postgres-exporter"
	valkeyExporterJob   = "valkey-exporter"
)

// BuildResourceExpression returns the PromQL for a managed-resource alert.
// target is the environment's database name for database rules and its cache
// user (the key prefix) for cache rules. The exporters scrape shared local
// servers, so every environment's database rule selects its own datname; the
// down rules are per exporter target, which means one shared server outage
// alerts for every environment that has a database on it.
func BuildResourceExpression(key, target string, threshold float64, forDuration string) string {
	datname := strconv.Quote(target)

	switch key {
	case models.AlertDatabaseDown:
		return fmt.Sprintf(
			`%s{job=%s} == 0`,
			observability.PostgresUpMetric, strconv.Quote(postgresExporterJob),
		)
	case models.AlertDatabaseConnections:
		return fmt.Sprintf(
			`100 * max(%s{job=%s,datname=%s}) / clamp_min(max(%s{job=%s}), 1) > %s`,
			observability.PostgresBackendsMetric, strconv.Quote(postgresExporterJob), datname,
			observability.PostgresMaxConnections, strconv.Quote(postgresExporterJob),
			formatFloat(threshold),
		)
	case models.AlertDatabaseSize:
		return fmt.Sprintf(
			`%s{job=%s,datname=%s} > %s`,
			observability.PostgresDatabaseSizeMetric, strconv.Quote(postgresExporterJob), datname,
			formatFloat(threshold*1024*1024*1024),
		)
	case models.AlertCacheDown:
		return fmt.Sprintf(
			`%s{job=%s} == 0`,
			observability.RedisUpMetric, strconv.Quote(valkeyExporterJob),
		)
	case models.AlertCacheMemory:
		return fmt.Sprintf(
			`(100 * %s{job=%s} / clamp_min(%s{job=%s}, 1) > %s) and on() (%s{job=%s} > 0)`,
			observability.RedisMemoryUsedMetric, strconv.Quote(valkeyExporterJob),
			observability.RedisMaxMemoryMetric, strconv.Quote(valkeyExporterJob),
			formatFloat(threshold),
			observability.RedisMaxMemoryMetric, strconv.Quote(valkeyExporterJob),
		)
	default:
		return ""
	}
}

func durationOrDefault(value, fallback string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return fallback
	}

	return value
}

func formatFloat(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}
