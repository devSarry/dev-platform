// Package gitops writes the platform's rendered manifests into the tenant
// deploy repositories and the platform-owned wiring repository.
package gitops

import (
	"context"
	"errors"

	"app/renderer"
)

// ErrDisabled reports a sync attempted while GITOPS_ENABLED is false.
var ErrDisabled = errors.New("gitops: disabled")

const platformTenantsRepo = "platform-tenants"

// GitOps coordinates rendering with the configured deploy-repository host.
type GitOps struct {
	config    Config
	host      Host
	formatter renderer.SubjectFormatter
}

// New builds the GitOps service from cfg, selecting the host adapter.
func New(cfg Config) (*GitOps, error) {
	host, err := NewHost(cfg)
	if err != nil {
		return nil, err
	}

	return NewWithHost(cfg, host)
}

// NewWithHost builds the GitOps service with an explicit host, such as
// FakeHost in tests.
func NewWithHost(cfg Config, host Host) (*GitOps, error) {
	formatter, err := cfg.subjectFormatter()
	if err != nil {
		return nil, err
	}

	return &GitOps{config: cfg, host: host, formatter: formatter}, nil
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
