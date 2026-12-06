package commands

import (
	"context"
	"flag"
	"fmt"

	"go.laravel.com/console"
	"go.laravel.com/model"

	"app/gitops"
	"app/models"
	"app/services"
)

// Sync renders tenants into their deploy repositories and refreshes the
// platform-owned Flux wiring synchronously.
type Sync struct {
	tenant string
}

func (*Sync) Name() string { return "platform:sync" }
func (*Sync) Description() string {
	return "Write rendered tenant manifests to their deploy repositories"
}

func (s *Sync) Flags(flags *flag.FlagSet) {
	flags.StringVar(&s.tenant, "tenant", "", "Sync only the tenant with this `slug`")
}

func (s *Sync) Run(ctx context.Context, c *console.Console) error {
	git := services.From(ctx).GitOps
	if !git.Enabled() {
		c.Warn("GitOps is disabled (GITOPS_ENABLED=false).")

		return nil
	}

	tenants, err := model.Query[models.Tenant]().OrderBy("slug").Get(ctx)
	if err != nil {
		return err
	}
	if s.tenant != "" {
		tenants = selectTenant(tenants, s.tenant)
		if len(tenants) == 0 {
			return fmt.Errorf("tenant %q not found", s.tenant)
		}
	}

	wiring, err := git.SyncPlatformTenants(ctx, "command")
	if err != nil {
		return err
	}
	reportSync(c, wiring)

	for _, tenant := range tenants {
		if err := git.EnsureTenantRepo(ctx, tenant.Slug); err != nil {
			return err
		}
		result, err := git.SyncTenant(ctx, tenant.ID, "command")
		if err != nil {
			return err
		}
		reportSync(c, result)
	}

	return nil
}

func selectTenant(tenants []models.Tenant, slug string) []models.Tenant {
	for _, tenant := range tenants {
		if tenant.Slug == slug {
			return []models.Tenant{tenant}
		}
	}

	return nil
}

func reportSync(c *console.Console, result gitops.Result) {
	if result.Changed {
		c.Successf("Committed %s to %s", result.Commit, result.Repository)

		return
	}

	c.Info(result.Repository + ": no changes")
}
