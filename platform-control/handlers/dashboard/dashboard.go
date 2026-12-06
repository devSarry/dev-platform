package dashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type tenantSummary struct {
	Slug         string        `json:"slug"`
	Name         string        `json:"name"`
	Roles        []models.Role `json:"roles"`
	Applications int           `json:"applications"`
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	tenants, err := model.Query[models.Tenant]().
		WithCount("applications").
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	summaries := make([]tenantSummary, 0, len(tenants))
	for _, tenant := range tenants {
		if !user.CanViewTenant(tenant) {
			continue
		}
		roles := user.RolesIn(tenant)

		applications := 0
		if tenant.ApplicationsCount != nil {
			applications = *tenant.ApplicationsCount
		}

		summaries = append(summaries, tenantSummary{
			Slug:         tenant.Slug,
			Name:         tenant.Name,
			Roles:        roles,
			Applications: applications,
		})
	}

	if len(summaries) == 1 && !user.IsPlatformAdmin() {
		return web.Redirect("/tenants/" + summaries[0].Slug)
	}

	return inertia.Render("Dashboard", inertia.Props{"tenants": summaries})
}
