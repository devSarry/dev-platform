package gitops

import (
	"context"

	"go.laravel.com/model"

	"app/models"
	"app/renderer"
)

// renderInput converts the tenant's database records into the renderer's input.
// Environments have no image until deployments land, so only their
// infrastructure overlays render.
func renderInput(ctx context.Context, tenant models.Tenant, cluster string) (renderer.Tenant, error) {
	applications, err := model.Query[models.Application]().
		WhereEq("tenant_id", tenant.ID).
		OrderBy("slug").
		Get(ctx)
	if err != nil {
		return renderer.Tenant{}, err
	}

	input := renderer.Tenant{Name: tenant.Slug}

	for _, application := range applications {
		environments, err := model.Query[models.Environment]().
			WhereEq("application_id", application.ID).
			OrderBy("name").
			Get(ctx)
		if err != nil {
			return renderer.Tenant{}, err
		}

		tenantApp := renderer.TenantApp{Settings: application.Settings.V}
		for _, environment := range environments {
			tenantApp.Environments = append(tenantApp.Environments, renderer.Environment{
				Name:        environment.Name,
				Tier:        string(environment.Tier),
				Cluster:     cluster,
				Env:         environment.Env.V,
				ScaleToZero: environment.ScaleToZero,
			})
		}

		input.Apps = append(input.Apps, tenantApp)
	}

	return input, nil
}
