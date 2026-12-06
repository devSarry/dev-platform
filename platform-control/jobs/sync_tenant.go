package jobs

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/models"
	"app/services"
)

// SyncTenant renders a tenant into its deploy repository and refreshes the
// platform-owned Flux wiring.
type SyncTenant struct {
	TenantID int64
	Reason   string
}

func (SyncTenant) JobOptions() queue.Options {
	return queue.Options{
		RetryFor:  10 * time.Minute,
		MaxErrors: 5,
		Timeout:   2 * time.Minute,
	}
}

func (j SyncTenant) Middleware() []queue.Middleware {
	return []queue.Middleware{syncTenantLock(j.TenantID)}
}

func (j SyncTenant) Handle(ctx context.Context) error {
	git := services.From(ctx).GitOps
	if !git.Enabled() {
		slog.InfoContext(ctx, "gitops: disabled, skipping tenant sync", "tenant_id", j.TenantID)

		return nil
	}

	tenant, err := model.Find[models.Tenant](ctx, j.TenantID)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return queue.Delete()
	case err != nil:
		return err
	}

	if err := git.EnsureTenantRepo(ctx, tenant.Slug); err != nil {
		return err
	}
	if _, err := git.SyncPlatformTenants(ctx, j.Reason); err != nil {
		return err
	}
	_, err = git.SyncTenant(ctx, tenant.ID, j.Reason)

	return err
}

func syncTenantLock(tenantID int64) queue.Middleware {
	return func(ctx context.Context, next func(ctx context.Context) error) error {
		lock := cache.Lock(fmt.Sprintf("gitops:sync-tenant:%d", tenantID), 5*time.Minute)

		acquired, err := lock.Acquire(ctx)
		if err != nil {
			return err
		}
		if !acquired {
			return queue.Release(2 * time.Second)
		}
		defer func() {
			_, _ = lock.Release(ctx)
		}()

		return next(ctx)
	}
}
