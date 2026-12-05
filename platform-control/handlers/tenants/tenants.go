package tenants

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type tenantView struct {
	Slug        string  `json:"slug"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

type applicationSummary struct {
	Slug         string         `json:"slug"`
	Name         string         `json:"name"`
	Runtime      models.Runtime `json:"runtime"`
	Environments int            `json:"environments"`
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	tenant, err := model.FromRoute[models.Tenant](r, "tenant")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewTenant(tenant)); err != nil {
		return web.Fail(err)
	}

	applications, err := model.Query[models.Application]().
		WithCount("environments").
		WhereEq("tenant_id", tenant.ID).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	summaries := make([]applicationSummary, 0, len(applications))
	for _, application := range applications {
		environments := 0
		if application.EnvironmentsCount != nil {
			environments = *application.EnvironmentsCount
		}

		summaries = append(summaries, applicationSummary{
			Slug:         application.Slug,
			Name:         application.Name,
			Runtime:      application.Runtime,
			Environments: environments,
		})
	}

	return inertia.Render("tenants/Show", inertia.Props{
		"tenant": tenantView{
			Slug:        tenant.Slug,
			Name:        tenant.Name,
			Description: tenant.Description,
		},
		"roles":        user.RolesIn(tenant),
		"applications": summaries,
	})
}
