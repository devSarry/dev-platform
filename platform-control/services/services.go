package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/alerts"
	"app/cluster"
	"app/gitops"
	"app/identity"
	"app/images"
	"app/notify"
	"app/observability"
	"app/provisioning"
	"app/secrets"
	"app/support/platform"
)

type Services struct {
	Identity     identity.Provider
	GitOps       *gitops.GitOps
	Registry     images.Registry
	Status       cluster.StatusReader
	Logs         observability.Logs
	Metrics      observability.Metrics
	Alerts       alerts.Backend
	Notify       notify.Channel
	Secrets      secrets.Store
	Platform     platform.Settings
	Provisioners provisioning.Set
}

func New(env *config.Env, app *laravel.App) Services {
	provider, err := identity.New(env)
	if err != nil {
		panic(err)
	}

	settings, err := platform.SettingsFromEnv(env)
	if err != nil {
		panic(err)
	}

	clusterConfig := cluster.ConfigFromEnv(env)
	logs, err := observability.NewLogs(env.String("LOGS_PROVIDER", "kubernetes"), clusterConfig)
	if err != nil {
		panic(err)
	}

	metrics, err := observability.NewMetrics(
		env.String("METRICS_PROVIDER", "prometheus"),
		env.String("METRICS_URL", "http://prometheus.127.0.0.1.sslip.io:8080"),
	)
	if err != nil {
		panic(err)
	}

	alertBackend, err := alerts.New(alerts.ConfigFromEnv(env))
	if err != nil {
		panic(err)
	}

	git, err := gitops.New(gitops.ConfigFromEnv(env), settings, alertBackend)
	if err != nil {
		panic(err)
	}

	registryConfig := images.ConfigFromEnv(env)
	registryConfig.Host = settings.RegistryHost
	registry, err := images.New(registryConfig)
	if err != nil {
		panic(err)
	}

	provisioners, err := provisioning.New(provisioning.ConfigFromEnv(env))
	if err != nil {
		panic(err)
	}

	secretStore, err := secrets.New(secrets.ConfigFromEnv(env))
	if err != nil {
		panic(err)
	}

	return Services{
		Identity:     provider,
		GitOps:       git,
		Registry:     registry,
		Status:       cluster.New(clusterConfig),
		Logs:         logs,
		Metrics:      metrics,
		Alerts:       alertBackend,
		Notify:       notify.New(notify.ConfigFromEnv(env), secretStore),
		Secrets:      secretStore,
		Platform:     settings,
		Provisioners: provisioners,
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
