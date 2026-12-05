package seeders

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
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

	application, err := seedPaymentsAPI(ctx, payments)
	if err != nil {
		return err
	}

	if err := seedEnvironment(ctx, application, "dev", models.TierDev); err != nil {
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
	settings := models.ApplicationSettings{
		Processes: []models.ApplicationProcess{
			{
				Name:        "web",
				Type:        models.ProcessWeb,
				Port:        8080,
				HealthCheck: "/healthz",
			},
		},
		Resources: models.ApplicationResources{CPU: "250m", Memory: "256Mi"},
		Env:       map[string]string{},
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
