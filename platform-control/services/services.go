package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/identity"
)

type Services struct {
	Identity identity.Provider
}

func New(env *config.Env, app *laravel.App) Services {
	provider, err := identity.New(env)
	if err != nil {
		panic(err)
	}

	return Services{Identity: provider}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
