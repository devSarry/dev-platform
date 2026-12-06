package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/applications"
	"app/handlers/appsettings"
	"app/handlers/dashboard"
	"app/handlers/deployments"
	"app/handlers/environments"
	"app/handlers/envsecrets"
	"app/handlers/envstatus"
	"app/handlers/envvariables"
	"app/handlers/manifests"
	"app/handlers/oidc"
	"app/handlers/sessions"
	"app/handlers/tenants"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)

		route.Get("/auth/redirect", oidc.Create)
		route.Get("/auth/callback", oidc.Show)
	})

	route.Post("/logout", sessions.Destroy).Middleware(auth.Authenticate{})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/", dashboard.Show).Name("dashboard")

		route.Get("/tenants/create", tenants.Create).Name("tenants.create")
		route.Post("/tenants", tenants.Store).Name("tenants.store")
		route.Get("/tenants/{tenant:slug}", tenants.Show).Name("tenants.show")
		route.Get("/tenants/{tenant:slug}/members", tenants.Members).Name("tenants.members")
		route.Get("/tenants/{tenant:slug}/audit", tenants.Audit).Name("tenants.audit")

		route.Get("/tenants/{tenant:slug}/apps/create", applications.Create).Name("applications.create")
		route.Post("/tenants/{tenant:slug}/apps", applications.Store).Name("applications.store")
		route.Get("/tenants/{tenant:slug}/apps/{app:slug}", applications.Show).Name("applications.show")
		route.Delete("/tenants/{tenant:slug}/apps/{app:slug}", applications.Destroy).Name("applications.destroy")

		route.Get("/tenants/{tenant:slug}/apps/{app:slug}/settings/edit", appsettings.Edit).Name("appsettings.edit")
		route.Put("/tenants/{tenant:slug}/apps/{app:slug}/settings", appsettings.Update).Name("appsettings.update")

		route.Get("/tenants/{tenant:slug}/apps/{app:slug}/envs/create", environments.Create).Name("environments.create")
		route.Post("/tenants/{tenant:slug}/apps/{app:slug}/envs", environments.Store).Name("environments.store")
		route.Get("/tenants/{tenant:slug}/apps/{app:slug}/envs/{env:name}", environments.Show).Name("environments.show")
		route.Get("/tenants/{tenant:slug}/apps/{app:slug}/envs/{env:name}/settings", environments.Edit).Name("environments.settings")
		route.Get("/tenants/{tenant:slug}/apps/{app:slug}/envs/{env:name}/settings/variables", envvariables.Index).Name("environments.variables")
		route.Put("/tenants/{tenant:slug}/apps/{app:slug}/envs/{env:name}/settings/variables", envvariables.Update)
		route.Post("/tenants/{tenant:slug}/apps/{app:slug}/envs/{env:name}/settings/secrets", envsecrets.Store)
		route.Put("/tenants/{tenant:slug}/apps/{app:slug}/envs/{env:name}/settings/secrets/{secret}", envsecrets.Update)
		route.Delete("/tenants/{tenant:slug}/apps/{app:slug}/envs/{env:name}/settings/secrets/{secret}", envsecrets.Destroy)
		route.Get("/tenants/{tenant:slug}/apps/{app:slug}/envs/{env:name}/settings/deployments", environments.SettingsDeployments)
		route.Get("/tenants/{tenant:slug}/apps/{app:slug}/envs/{env:name}/settings/network", environments.SettingsNetwork)
		route.Get("/tenants/{tenant:slug}/apps/{app:slug}/envs/{env:name}/settings/preview-environments", environments.SettingsPreview)
		route.Get("/tenants/{tenant:slug}/apps/{app:slug}/envs/{env:name}/settings/application", environments.SettingsApplication)
		route.Get("/tenants/{tenant:slug}/apps/{app:slug}/envs/{env:name}/deployments", deployments.Index).Name("environments.deployments")
		route.Post("/tenants/{tenant:slug}/apps/{app:slug}/envs/{env:name}/deployments", deployments.Store).Name("deployments.store")
		route.Post("/tenants/{tenant:slug}/apps/{app:slug}/envs/{env:name}/status", envstatus.Store).Name("environments.status")
		route.Get("/tenants/{tenant:slug}/apps/{app:slug}/envs/{env:name}/manifests", manifests.ShowEnvironment).Name("environments.manifests")
		route.Put("/tenants/{tenant:slug}/apps/{app:slug}/envs/{env:name}", environments.Update).Name("environments.update")
		route.Delete("/tenants/{tenant:slug}/apps/{app:slug}/envs/{env:name}", environments.Destroy).Name("environments.destroy")

		route.Get("/tenants/{tenant:slug}/apps/{app:slug}/manifests", manifests.Show).Name("manifests.show")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
