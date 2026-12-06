package bootstrap

import (
	"strings"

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
	"app/notify"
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

		// Secret values must never reach the session as old input...
		Errors: web.Errors{DontFlash: []string{"value", "webhook_url"}},

		Register: func(registrar *laravel.Registrar) error {
			registrar.Mailer("smtp", notify.NewSMTPTransport(
				registrar.Env().String("MAIL_SMTP_HOST", "127.0.0.1:1025"),
			))

			return nil
		},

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

type navApp struct {
	Slug    string `json:"slug"`
	Name    string `json:"name"`
	Runtime string `json:"runtime"`
}

type navEnv struct {
	Name string `json:"name"`
	Tier string `json:"tier"`
}

func share(r *web.Request) (inertia.Props, error) {
	props := inertia.Props{
		"app.name":     config.From(r).App.Name,
		"flash.status": r.Session().Get("status"),
		"flash.error":  r.Session().Get("error"),
		"auth.user":    nil,
		"nav.tenants":  []navTenant{},
		"nav.tenant":   nil,
		"nav.apps":     []navApp{},
		"nav.app":      nil,
		"nav.envs":     []navEnv{},
		"nav.env":      nil,
		"platform": map[string]string{
			"domainSuffix": services.From(r).Platform.DomainSuffix,
			"cluster":      services.From(r).Platform.Cluster,
			"secretStore":  services.From(r).Platform.SecretStoreName,
		},
	}

	user := models.CurrentUser(r)
	if user == nil {
		return props, nil
	}

	canCreateTenant, err := auth.Can(r, models.CreateTenant())
	if err != nil {
		return nil, err
	}
	props["auth.can.createTenant"] = canCreateTenant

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
		if !user.CanViewTenant(tenant) {
			continue
		}
		roles := user.RolesIn(tenant)

		visible = append(visible, navTenant{Slug: tenant.Slug, Name: tenant.Name, Roles: roles})
	}
	props["nav.tenants"] = visible

	if err := loadNavigation(r, user, tenants, props); err != nil {
		return nil, err
	}

	return props, nil
}

func loadNavigation(r *web.Request, user *models.User, tenants []models.Tenant, props inertia.Props) error {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 2 || parts[0] != "tenants" {
		return nil
	}

	var tenant *models.Tenant
	for i := range tenants {
		if tenants[i].Slug == parts[1] {
			tenant = &tenants[i]
			break
		}
	}
	if tenant == nil {
		return nil
	}

	props["nav.tenant"] = navTenant{Slug: tenant.Slug, Name: tenant.Name, Roles: user.RolesIn(*tenant)}
	props["auth.can.createApplication"] = user.CanManageApplications(*tenant)

	applications, err := model.Query[models.Application]().
		WhereEq("tenant_id", tenant.ID).
		OrderBy("name").
		Get(r)
	if err != nil {
		return err
	}

	apps := make([]navApp, 0, len(applications))
	for _, application := range applications {
		apps = append(apps, navApp{Slug: application.Slug, Name: application.Name, Runtime: string(application.Runtime)})
	}
	props["nav.apps"] = apps

	if len(parts) < 4 || parts[2] != "apps" {
		return nil
	}

	var application *models.Application
	for i := range applications {
		if applications[i].Slug == parts[3] {
			application = &applications[i]
			break
		}
	}
	if application == nil {
		return nil
	}

	props["nav.app"] = navApp{Slug: application.Slug, Name: application.Name, Runtime: string(application.Runtime)}
	props["auth.can.createEnvironment"] = user.CanManageEnvironments(*tenant)

	environments, err := model.Query[models.Environment]().
		WhereEq("application_id", application.ID).
		OrderBy("name").
		Get(r)
	if err != nil {
		return err
	}

	envs := make([]navEnv, 0, len(environments))
	for _, environment := range environments {
		envs = append(envs, navEnv{Name: environment.Name, Tier: string(environment.Tier)})
	}
	props["nav.envs"] = envs

	if len(parts) >= 6 && parts[4] == "envs" {
		for _, environment := range environments {
			if environment.Name == parts[5] {
				props["nav.env"] = navEnv{Name: environment.Name, Tier: string(environment.Tier)}
				break
			}
		}
	}

	return nil
}
