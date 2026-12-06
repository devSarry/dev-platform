// Package provisioning creates the managed resources an environment attaches:
// a Postgres database, a Valkey cache, a storage bucket and SMTP settings.
// Callers depend on this port and store the returned secret values through
// secrets.Store; local adapters act on the Compose services and GCP adapters
// render Config Connector manifests for the platform-owned repository.
package provisioning

import (
	"context"
	"strings"

	"app/renderer"
)

// Kind identifies a managed resource type. It also names the manifest file.
type Kind string

const (
	Database Kind = "database"
	Cache    Kind = "cache"
	Bucket   Kind = "bucket"
	Email    Kind = "email"
)

// Request describes the environment a resource belongs to.
type Request struct {
	Tenant      string
	App         string
	Environment string
	Namespace   string
	Tier        string
}

func (r Request) tier() string {
	if r.Tier == "" {
		return "dev"
	}

	return strings.ToLower(r.Tier)
}

// Provisioned is the result of creating or rotating a resource. Secrets are
// values for secrets.Store and must never be logged or written to Git.
type Provisioned struct {
	Env       map[string]string
	Secrets   map[string]string
	Manifests renderer.Files
	Summary   map[string]string
}

// Provisioner manages one kind of resource for an environment. Every method is
// idempotent where it can be: Provision returns working credentials whether or
// not the resource exists, Rotate invalidates the previous credentials, and
// Deprovision removes the data.
type Provisioner interface {
	Provision(ctx context.Context, request Request) (Provisioned, error)
	Rotate(ctx context.Context, request Request) (Provisioned, error)
	Deprovision(ctx context.Context, request Request) error
}

// Set holds one provisioner per resource kind.
type Set struct {
	Database Provisioner
	Cache    Provisioner
	Bucket   Provisioner
	Email    Provisioner
}
