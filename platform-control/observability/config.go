package observability

import (
	"fmt"

	"app/cluster"
)

// NewLogs selects a Logs adapter from config. The switch is the only place
// that knows which backend is in use.
func NewLogs(provider string, config cluster.Config) (Logs, error) {
	switch provider {
	case "", "kubernetes":
		return NewKubernetesLogs(config), nil
	case "cloudlogging":
		return NewCloudLogging(), nil
	default:
		return nil, fmt.Errorf("observability: unsupported LOGS_PROVIDER %q", provider)
	}
}

// NewMetrics selects a Metrics adapter from config.
func NewMetrics(provider, url string) (Metrics, error) {
	switch provider {
	case "", "prometheus":
		if url == "" {
			return nil, fmt.Errorf("observability: METRICS_URL is required when METRICS_PROVIDER=prometheus")
		}

		return NewPrometheusMetrics(url), nil
	default:
		return nil, fmt.Errorf("observability: unsupported METRICS_PROVIDER %q", provider)
	}
}
