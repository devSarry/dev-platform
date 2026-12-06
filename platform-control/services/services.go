package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/cluster"
	"app/gitops"
	"app/identity"
	"app/images"
	"app/secrets"
	"app/support/platform"
)

type Services struct {
	Identity identity.Provider
	GitOps   *gitops.GitOps
	Registry images.Registry
	Status   cluster.StatusReader
	Secrets  secrets.Store
	Platform platform.Settings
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

	git, err := gitops.New(gitops.ConfigFromEnv(env), settings)
	if err != nil {
		panic(err)
	}

	registryConfig := images.ConfigFromEnv(env)
	registryConfig.Host = settings.RegistryHost
	registry, err := images.New(registryConfig)
	if err != nil {
		panic(err)
	}

	secretStore, err := secrets.New(secrets.ConfigFromEnv(env))
	if err != nil {
		panic(err)
	}

	return Services{
		Identity: provider,
		GitOps:   git,
		Registry: registry,
		Status:   cluster.New(cluster.ConfigFromEnv(env)),
		Secrets:  secretStore,
		Platform: settings,
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
