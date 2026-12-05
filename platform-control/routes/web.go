package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/dashboard"
	"app/handlers/sessions"
	"app/handlers/tenants"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
	})

	route.Post("/logout", sessions.Destroy).Middleware(auth.Authenticate{})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/", dashboard.Show).Name("dashboard")
		route.Get("/tenants/{tenant:slug}", tenants.Show).Name("tenants.show")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
