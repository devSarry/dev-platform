// Package gitops writes the platform's rendered manifests into the tenant
// deploy repositories and the platform-owned wiring repository.
package gitops

import (
	"context"
	"errors"

	"app/alerts"
	"app/support/platform"
)

// ErrDisabled reports a sync attempted while GITOPS_ENABLED is false.
var ErrDisabled = errors.New("gitops: disabled")

const platformTenantsRepo = "platform-tenants"

// GitOps coordinates rendering with the configured deploy-repository host.
type GitOps struct {
	config   Config
	host     Host
	settings platform.Settings
	alerts   alerts.Backend
}

// New builds the GitOps service from cfg, selecting the host adapter.
func New(cfg Config, settings platform.Settings, backend alerts.Backend) (*GitOps, error) {
	host, err := NewHost(cfg)
	if err != nil {
		return nil, err
	}

	return NewWithHost(cfg, host, settings, backend), nil
}

// NewWithHost builds the GitOps service with an explicit host, such as
// FakeHost in tests. The alert backend is optional; tests that only exercise
// the workload manifests leave it nil.
func NewWithHost(cfg Config, host Host, settings platform.Settings, backends ...alerts.Backend) *GitOps {
	var backend alerts.Backend
	if len(backends) > 0 {
		backend = backends[0]
	}

	return &GitOps{config: cfg, host: host, settings: settings, alerts: backend}
}

// Enabled reports whether GitOps is turned on.
func (g *GitOps) Enabled() bool {
	return g.config.Enabled
}

// EnsureTenantRepo creates the tenant's deploy repository when it is missing.
func (g *GitOps) EnsureTenantRepo(ctx context.Context, slug string) error {
	return g.EnsureRepo(ctx, tenantRepo(slug))
}

// EnsureRepo creates name in the configured organization when it is missing.
func (g *GitOps) EnsureRepo(ctx context.Context, name string) error {
	_, err := g.host.EnsureRepository(ctx, name)

	return err
}

func tenantRepo(slug string) string {
	return slug + "-deploy"
}
