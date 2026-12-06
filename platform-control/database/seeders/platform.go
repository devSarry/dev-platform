package seeders

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/renderer"
)

func platform(ctx context.Context) error {
	sandbox, err := seedTenant(ctx, "sandbox", "Sandbox Team")
	if err != nil {
		return err
	}

	payments, err := seedTenant(ctx, "payments", "Payments Team")
	if err != nil {
		return err
	}

	paymentsAPI, err := seedPaymentsAPI(ctx, payments)
	if err != nil {
		return err
	}
	if err := seedEnvironment(ctx, paymentsAPI, "dev", models.TierDev); err != nil {
		return err
	}

	helloDjango, err := seedHelloDjango(ctx, sandbox)
	if err != nil {
		return err
	}
	if err := seedEnvironment(ctx, helloDjango, "dev", models.TierDev); err != nil {
		return err
	}

	return seedGroupMappings(ctx, sandbox, payments)
}

func seedTenant(ctx context.Context, slug, name string) (models.Tenant, error) {
	tenant, _, err := model.FirstOrCreate[models.Tenant](ctx,
		db.Values{"slug": slug},
		db.Values{"name": name},
	)

	return tenant, err
}

func seedPaymentsAPI(ctx context.Context, tenant models.Tenant) (models.Application, error) {
	settings := renderer.AppSettings{
		APIVersion: renderer.AppAPIVersion,
		Kind:       renderer.AppKind,
		Name:       "payments-api",
		Runtime:    string(models.RuntimeDotnet),
		Processes: map[string]renderer.Process{
			"web": {Type: "web", Port: 8080, HealthCheck: "/healthz", CPU: "250m", Memory: "256Mi"},
		},
	}

	application, _, err := model.FirstOrCreate[models.Application](ctx,
		db.Values{"tenant_id": tenant.ID, "slug": "payments-api"},
		db.Values{
			"name":     "Payments API",
			"runtime":  models.RuntimeDotnet,
			"settings": db.NewJSON(settings),
		},
	)

	return application, err
}

func seedHelloDjango(ctx context.Context, tenant models.Tenant) (models.Application, error) {
	settings := renderer.AppSettings{
		APIVersion: renderer.AppAPIVersion,
		Kind:       renderer.AppKind,
		Name:       "hello-django",
		Runtime:    string(models.RuntimePython),
		Processes: map[string]renderer.Process{
			"web": {Type: "web", Port: 8080, HealthCheck: "/healthz", CPU: "250m", Memory: "256Mi"},
		},
		Env: renderer.EnvSettings{Plain: map[string]string{"DJANGO_ALLOWED_HOSTS": "*"}},
	}

	application, _, err := model.FirstOrCreate[models.Application](ctx,
		db.Values{"tenant_id": tenant.ID, "slug": "hello-django"},
		db.Values{
			"name":     "Hello Django",
			"runtime":  models.RuntimePython,
			"settings": db.NewJSON(settings),
		},
	)

	return application, err
}

func seedEnvironment(ctx context.Context, application models.Application, name string, tier models.Tier) error {
	_, _, err := model.FirstOrCreate[models.Environment](ctx,
		db.Values{"application_id": application.ID, "name": name},
		db.Values{
			"tier":           tier,
			"cluster":        "local",
			"env":            db.NewJSON(map[string]string{}),
			"deploy_trigger": models.DefaultDeployTrigger(tier),
		},
	)

	return err
}

func seedGroupMappings(ctx context.Context, tenants ...models.Tenant) error {
	for _, tenant := range tenants {
		for _, role := range []models.Role{models.RoleOwner, models.RoleDeveloper, models.RoleProdDeployer, models.RoleViewer} {
			group := tenant.Group(role)

			_, _, err := model.FirstOrCreate[models.GroupMapping](ctx,
				db.Values{"provider": models.GroupProviderStatic, "external_id": group},
				db.Values{"group_name": group},
			)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
