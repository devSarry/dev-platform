// Package alerts renders alert rules and notification routing into the deploy
// repository and reads the currently firing alerts. Rules are PromQL; adapters
// render them for Prometheus or Cloud Monitoring.
package alerts

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/config"

	"app/renderer"
)

// ErrNotImplemented reports a backend that cannot read active alerts yet.
var ErrNotImplemented = errors.New("alerts: active alerts are not implemented for this backend")

// ActiveAlert is one firing alert as the portal shows it.
type ActiveAlert struct {
	Severity    string    `json:"severity"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	App         string    `json:"app"`
	Environment string    `json:"environment"`
	Since       time.Time `json:"since"`
}

// Rule is one alert rule in backend-neutral form. Target names the resource a
// resource rule inspects (the environment database or cache), and is empty for
// application rules.
type Rule struct {
	Key       string
	Name      string
	Alert     string
	Expr      string
	Target    string
	Threshold float64
	For       string
	Severity  string
}

// Channel is one notification target for one application.
type Channel struct {
	Kind       string
	Name       string
	Emails     []string
	SecretName string
}

// Spec is everything a backend needs to render one environment's alerting.
type Spec struct {
	Tenant    string
	App       string
	Env       string
	Namespace string
	Tier      string
	Rules     []Rule
	Channels  []Channel
}

// Backend renders alerting for an environment and reads active alerts.
type Backend interface {
	// Render returns the repository files for spec. Paths under the
	// environment's infra directory become InfraExtras; other paths are extra
	// repository files.
	Render(spec Spec) (renderer.Files, error)
	Active(ctx context.Context, tenant string) ([]ActiveAlert, error)
}

// Config holds the alert backend connection and rendering settings.
type Config struct {
	Backend         string
	AlertmanagerURL string
	SecretStore     string
	SMTP            string
	EmailFrom       string
	SlackRelayURL   string
}

// ConfigFromEnv reads the alerting settings from the application environment.
func ConfigFromEnv(env *config.Env) Config {
	return Config{
		Backend:         env.String("ALERTS_BACKEND", "prometheus"),
		AlertmanagerURL: env.String("ALERTMANAGER_URL", "http://alertmanager.127.0.0.1.sslip.io:8080"),
		SecretStore:     env.String("PLATFORM_SECRET_STORE", "platform-secrets"),
		SMTP:            env.String("ALERTS_SMTP_SMARTHOST", "mailpit:1025"),
		EmailFrom:       env.String("ALERTS_EMAIL_FROM", "alerts@dev.local"),
		SlackRelayURL:   env.String("ALERTS_SLACK_RELAY_URL", ""),
	}
}

// New selects the adapter for cfg. The switch is the only place that knows
// which backend is in use.
func New(cfg Config) (Backend, error) {
	switch cfg.Backend {
	case "", "prometheus":
		return newPrometheus(cfg), nil
	case "cloudmonitoring":
		return newCloudMonitoring(cfg), nil
	default:
		return nil, errors.New("alerts: unsupported ALERTS_BACKEND " + cfg.Backend)
	}
}
