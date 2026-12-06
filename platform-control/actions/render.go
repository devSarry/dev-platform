package actions

import (
	"context"

	"go.laravel.com/model"

	"app/models"
	"app/renderer"
	"app/support/platform"
)

// RenderOptions returns the render options the current deployment needs, such
// as how RBAC group subjects are spelled.
func RenderOptions(context.Context) renderer.Options {
	return renderer.Options{SubjectFormatter: platform.Current().SubjectFormatter()}
}

// RenderInput builds the renderer's tenant document from the database. Images
// stay empty until deployments exist; the rendered output is the desired state.
func RenderInput(ctx context.Context, tenant models.Tenant) (renderer.Tenant, error) {
	applications, err := model.Query[models.Application]().
		WhereEq("tenant_id", tenant.ID).
		OrderBy("name").
		Get(ctx)
	if err != nil {
		return renderer.Tenant{}, err
	}

	input := renderer.Tenant{Name: tenant.Slug, Apps: make([]renderer.TenantApp, 0, len(applications))}
	for _, application := range applications {
		environments, err := model.Query[models.Environment]().
			WhereEq("application_id", application.ID).
			OrderBy("name").
			Get(ctx)
		if err != nil {
			return renderer.Tenant{}, err
		}

		app := renderer.TenantApp{
			Settings:     application.Settings.V,
			Environments: make([]renderer.Environment, 0, len(environments)),
		}
		for _, environment := range environments {
			app.Environments = append(app.Environments, renderer.Environment{
				Tenant:      tenant.Slug,
				App:         application.Slug,
				Name:        environment.Name,
				Tier:        string(environment.Tier),
				Cluster:     environment.Cluster,
				Env:         environment.Env.V,
				ScaleToZero: environment.ScaleToZero,
			})
		}

		input.Apps = append(input.Apps, app)
	}

	return input, nil
}
