package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/cluster"
	"app/gitops"
	"app/identity"
	"app/images"
)

type Services struct {
	Identity identity.Provider
	GitOps   *gitops.GitOps
	Registry images.Registry
	Status   cluster.StatusReader
}

func New(env *config.Env, app *laravel.App) Services {
	provider, err := identity.New(env)
	if err != nil {
		panic(err)
	}

	git, err := gitops.New(gitops.ConfigFromEnv(env))
	if err != nil {
		panic(err)
	}

	registry, err := images.New(images.ConfigFromEnv(env))
	if err != nil {
		panic(err)
	}

	return Services{
		Identity: provider,
		GitOps:   git,
		Registry: registry,
		Status:   cluster.New(cluster.ConfigFromEnv(env)),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
