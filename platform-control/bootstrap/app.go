package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

type authUser struct {
	ID       int64    `json:"id"`
	Name     string   `json:"name"`
	Email    string   `json:"email"`
	Groups   []string `json:"groups"`
	Provider string   `json:"provider"`
}

type navTenant struct {
	Slug  string        `json:"slug"`
	Name  string        `json:"name"`
	Roles []models.Role `json:"roles"`
}

func share(r *web.Request) (inertia.Props, error) {
	props := inertia.Props{
		"app.name":     config.From(r).App.Name,
		"flash.status": r.Session().Get("status"),
		"auth.user":    nil,
		"nav.tenants":  []navTenant{},
	}

	user := models.CurrentUser(r)
	if user == nil {
		return props, nil
	}

	groups := user.Groups.V
	if groups == nil {
		groups = []string{}
	}
	props["auth.user"] = authUser{
		ID:       user.ID,
		Name:     user.Name,
		Email:    user.Email,
		Groups:   groups,
		Provider: user.Provider,
	}

	tenants, err := model.Query[models.Tenant]().OrderBy("name").Get(r)
	if err != nil {
		return nil, err
	}

	visible := make([]navTenant, 0, len(tenants))
	for _, tenant := range tenants {
		roles := user.RolesIn(tenant)
		if len(roles) == 0 {
			continue
		}

		visible = append(visible, navTenant{Slug: tenant.Slug, Name: tenant.Name, Roles: roles})
	}
	props["nav.tenants"] = visible

	return props, nil
}
