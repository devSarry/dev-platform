package actions

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/alerts"
	"app/models"
	"app/renderer"
	"app/support/platform"
)

// RenderOptions returns the render options the deployment needs, such as how
// RBAC group subjects are spelled.
func RenderOptions(settings platform.Settings) renderer.Options {
	return renderer.Options{
		SubjectFormatter:      settings.SubjectFormatter(),
		CommandTimeoutSeconds: int(settings.CommandTimeout.Seconds()),
		ComputePresets:        settings.ComputePresets,
	}
}

// RenderInput builds the renderer's tenant document from the database. An
// environment's active deployment supplies the image the renderer pins by
// digest. The alert backend contributes its own infra files per environment.
func RenderInput(ctx context.Context, tenant models.Tenant, backend alerts.Backend) (renderer.Tenant, error) {
	if backend != nil {
		if err := alerts.EnsureDefaults(ctx, tenant.ID); err != nil {
			return renderer.Tenant{}, err
		}
	}

	applications, err := model.Query[models.Application]().
		WhereEq("tenant_id", tenant.ID).
		OrderBy("name").
		Get(ctx)
	if err != nil {
		return renderer.Tenant{}, err
	}

	now := date.Now(ctx)
	input := renderer.Tenant{Name: tenant.Slug, Apps: make([]renderer.TenantApp, 0, len(applications)), ExtraFiles: renderer.Files{}}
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
				Overrides:         environment.ClusterSettings.V.Processes,
				Scheduler:         environment.ClusterSettings.V.Scheduler,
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

			runs, err := renderableCommandRuns(ctx, environment.ID, now)
			if err != nil {
				return renderer.Tenant{}, err
			}
			for _, run := range runs {
				item.Commands = append(item.Commands, renderer.CommandRun{
					ID:    run.ID,
					Args:  run.Args.V,
					Image: run.Image,
				})
			}

			if err := attachAlerts(ctx, backend, tenant, application, environment, &item, &input); err != nil {
				return renderer.Tenant{}, err
			}

			app.Environments = append(app.Environments, item)
		}

		input.Apps = append(input.Apps, app)
	}

	return input, nil
}

// renderableCommandRuns keeps unfinished runs and ones that finished within
// the last hour in Git. Older runs drop out and Flux prunes their Jobs.
func renderableCommandRuns(ctx context.Context, environmentID int64, now time.Time) ([]models.CommandRun, error) {
	return model.Query[models.CommandRun]().
		WhereEq("environment_id", environmentID).
		WhereGroup(func(query *model.Builder[models.CommandRun]) *model.Builder[models.CommandRun] {
			return query.
				WhereIn("status", []string{
					string(models.CommandRunPending),
					string(models.CommandRunCommitted),
					string(models.CommandRunRunning),
				}).
				OrWhereGe("finished_at", now.Add(-time.Hour))
		}).
		OrderBy("id").
		Get(ctx)
}

func attachAlerts(
	ctx context.Context,
	backend alerts.Backend,
	tenant models.Tenant,
	application models.Application,
	environment models.Environment,
	item *renderer.Environment,
	input *renderer.Tenant,
) error {
	if backend == nil {
		return nil
	}

	spec, err := alerts.SpecFor(ctx, tenant, application, environment)
	if err != nil {
		return err
	}

	files, err := backend.Render(spec)
	if err != nil {
		return err
	}

	infraPrefix := "apps/" + application.Slug + "/envs/" + environment.Name + "/infra/"
	for _, path := range files.Paths() {
		if strings.HasPrefix(path, infraPrefix) {
			item.InfraExtras = append(item.InfraExtras, renderer.InfraExtra{
				Name:    strings.TrimPrefix(path, infraPrefix),
				Content: files[path],
			})
			continue
		}

		if input.ExtraFiles == nil {
			input.ExtraFiles = renderer.Files{}
		}
		input.ExtraFiles[path] = files[path]
	}

	return nil
}
