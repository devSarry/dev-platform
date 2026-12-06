package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/alertrules"
	"app/handlers/applications"
	"app/handlers/appsettings"
	"app/handlers/clustersettings"
	"app/handlers/dashboard"
	"app/handlers/deployments"
	"app/handlers/envcommands"
	"app/handlers/environments"
	"app/handlers/envmonitoring"
	"app/handlers/envresources"
	"app/handlers/envsecrets"
	"app/handlers/envstatus"
	"app/handlers/envvariables"
	"app/handlers/manifests"
	"app/handlers/notifications"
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
		route.Get("/tenants/{tenant:slug}", tenants.Overview).Name("tenants.show")
		route.Get("/tenants/{tenant:slug}/applications", tenants.Applications).Name("tenants.applications")
		route.Get("/tenants/{tenant:slug}/resources", tenants.Resources).Name("tenants.resources")
		route.Get("/tenants/{tenant:slug}/network", tenants.Network).Name("tenants.network")
		route.Get("/tenants/{tenant:slug}/usage", tenants.Usage).Name("tenants.usage")
		route.Get("/tenants/{tenant:slug}/settings", tenants.Settings).Name("tenants.settings")
		route.Put("/tenants/{tenant:slug}/settings", tenants.Update).Name("tenants.settings.update")
		route.Get("/tenants/{tenant:slug}/settings/members", tenants.Members).Name("tenants.settings.members")
		route.Get("/tenants/{tenant:slug}/settings/audit", tenants.Audit).Name("tenants.settings.audit")
		route.Get("/tenants/{tenant:slug}/settings/notifications", notifications.Index).Name("tenants.settings.notifications")
		route.Post("/tenants/{tenant:slug}/settings/notifications", notifications.Store)
		route.Delete("/tenants/{tenant:slug}/settings/notifications/{channel}", notifications.Destroy)
		route.Post("/tenants/{tenant:slug}/settings/notifications/{channel}/test", notifications.Test)
		route.Get("/tenants/{tenant:slug}/settings/alerts", alertrules.Index).Name("tenants.settings.alerts")
		route.Post("/tenants/{tenant:slug}/settings/alerts", alertrules.Store)
		route.Put("/tenants/{tenant:slug}/settings/alerts/{rule}", alertrules.Update)
		route.Redirect("/tenants/{tenant:slug}/members", "/tenants/{tenant:slug}/settings/members")
		route.Redirect("/tenants/{tenant:slug}/audit", "/tenants/{tenant:slug}/settings/audit")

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
		route.Post("/tenants/{tenant:slug}/apps/{app:slug}/envs/{env:name}/resources", envresources.Store)
		route.Put("/tenants/{tenant:slug}/apps/{app:slug}/envs/{env:name}/resources/{resource}", envresources.Update)
		route.Put("/tenants/{tenant:slug}/apps/{app:slug}/envs/{env:name}/settings/cluster", clustersettings.Update)
		route.Post("/tenants/{tenant:slug}/apps/{app:slug}/envs/{env:name}/settings/cluster/processes", clustersettings.StoreProcess)
		route.Delete("/tenants/{tenant:slug}/apps/{app:slug}/envs/{env:name}/resources/{resource}", envresources.Destroy)
		route.Get("/tenants/{tenant:slug}/apps/{app:slug}/envs/{env:name}/settings/deployments", environments.SettingsDeployments)
		route.Get("/tenants/{tenant:slug}/apps/{app:slug}/envs/{env:name}/settings/network", environments.SettingsNetwork)
		route.Get("/tenants/{tenant:slug}/apps/{app:slug}/envs/{env:name}/settings/preview-environments", environments.SettingsPreview)
		route.Get("/tenants/{tenant:slug}/apps/{app:slug}/envs/{env:name}/settings/application", environments.SettingsApplication)
		route.Get("/tenants/{tenant:slug}/apps/{app:slug}/envs/{env:name}/deployments", deployments.Index).Name("environments.deployments")
		route.Post("/tenants/{tenant:slug}/apps/{app:slug}/envs/{env:name}/deployments", deployments.Store).Name("deployments.store")
		route.Get("/tenants/{tenant:slug}/apps/{app:slug}/envs/{env:name}/commands", envcommands.Index).Name("environments.commands")
		route.Post("/tenants/{tenant:slug}/apps/{app:slug}/envs/{env:name}/commands", envcommands.Store)
		route.Get("/tenants/{tenant:slug}/apps/{app:slug}/envs/{env:name}/commands/{command}", envcommands.Show)
		route.Get("/tenants/{tenant:slug}/apps/{app:slug}/envs/{env:name}/monitoring", envmonitoring.Show).Name("environments.monitoring")
		route.Get("/tenants/{tenant:slug}/apps/{app:slug}/envs/{env:name}/monitoring/requests", envmonitoring.Requests).Name("environments.monitoring.requests")
		route.Get("/tenants/{tenant:slug}/apps/{app:slug}/envs/{env:name}/monitoring/metrics", envmonitoring.Metrics).Name("environments.monitoring.metrics")
		route.Get("/tenants/{tenant:slug}/apps/{app:slug}/envs/{env:name}/monitoring/logs", envmonitoring.Logs).Name("environments.monitoring.logs")
		route.Get("/tenants/{tenant:slug}/apps/{app:slug}/envs/{env:name}/monitoring/alerts", envmonitoring.Alerts).Name("environments.monitoring.alerts")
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
