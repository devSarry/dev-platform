package actions

import (
	"context"

	"go.laravel.com/model"

	"app/models"
	"app/renderer"
	"app/support/platform"
)

// RenderOptions returns the render options the deployment needs, such as how
// RBAC group subjects are spelled.
func RenderOptions(settings platform.Settings) renderer.Options {
	return renderer.Options{SubjectFormatter: settings.SubjectFormatter()}
}

// RenderInput builds the renderer's tenant document from the database. An
// environment's active deployment supplies the image the renderer pins by
// digest.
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
			deployment, err := environment.ActiveDeployment(ctx)
			if err != nil {
				return renderer.Tenant{}, err
			}

			item := renderer.Environment{
				Tenant:            tenant.Slug,
				App:               application.Slug,
				Name:              environment.Name,
				Tier:              string(environment.Tier),
				Cluster:           environment.Cluster,
				Env:               environment.Env.V,
				ScaleToZero:       environment.ScaleToZero,
				SecretsGeneration: environment.SecretsGeneration,
			}
			resources, err := model.Query[models.EnvironmentResource]().
				WhereEq("environment_id", environment.ID).
				WhereEq("status", string(models.ResourceReady)).
				OrderBy("kind").
				Get(ctx)
			if err != nil {
				return renderer.Tenant{}, err
			}
			for _, resource := range resources {
				if item.ResourceEnv == nil {
					item.ResourceEnv = map[string]string{}
				}
				for name, value := range resource.Env.V {
					item.ResourceEnv[name] = value
				}
				item.ResourceSecrets = append(item.ResourceSecrets, resource.SecretNames.V...)
			}
			if deployment != nil {
				item.Image = &renderer.Image{
					Repository: deployment.ImageRepository,
					Digest:     deployment.ImageDigest,
				}
			}

			app.Environments = append(app.Environments, item)
		}

		input.Apps = append(input.Apps, app)
	}

	return input, nil
}
