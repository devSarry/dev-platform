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
