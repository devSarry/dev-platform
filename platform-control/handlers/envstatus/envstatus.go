package envstatus

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/deployments"
	"app/models"
)

// Store refreshes one environment's status from the cluster and redirects back
// to it.
func Store(r *web.Request) *web.Response {
	tenant, err := model.FromRoute[models.Tenant](r, "tenant")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewTenant(tenant)); err != nil {
		return web.Fail(err)
	}

	application, err := model.Related[models.Application](&tenant, "applications").FromRoute(r, "app")
	if err != nil {
		return web.Fail(err)
	}

	environment, err := model.Related[models.Environment](&application, "environments").FromRoute(r, "env")
	if err != nil {
		return web.Fail(err)
	}

	if err := deployments.CollectEnvironmentStatus(r, environment.ID); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("environments.show", "tenant", tenant.Slug, "app", application.Slug, "env", environment.Name)
}
