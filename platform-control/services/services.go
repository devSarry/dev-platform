package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/gitops"
	"app/identity"
)

type Services struct {
	Identity identity.Provider
	GitOps   *gitops.GitOps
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

	return Services{
		Identity: provider,
		GitOps:   git,
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
