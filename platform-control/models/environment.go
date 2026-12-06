package models

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/db"

	"app/renderer"
)

type Tier string

const (
	TierPreview Tier = "preview"
	TierDev     Tier = "dev"
	TierStaging Tier = "staging"
	TierProd    Tier = "prod"
)

type DeployTrigger string

const (
	DeployAuto   DeployTrigger = "auto"
	DeployCI     DeployTrigger = "ci"
	DeployManual DeployTrigger = "manual"
)

type EnvironmentStatus string

const (
	StatusPending      EnvironmentStatus = "pending"
	StatusProvisioning EnvironmentStatus = "provisioning"
	StatusReady        EnvironmentStatus = "ready"
	StatusFailed       EnvironmentStatus = "failed"
	StatusUnknown      EnvironmentStatus = "unknown"
)

type Environment struct {
	ID                int64                             `json:"id"`
	ApplicationID     int64                             `json:"application_id"`
	Name              string                            `json:"name"`
	Tier              Tier                              `json:"tier"`
	Cluster           string                            `json:"cluster" db:",default"`
	Env               db.JSON[map[string]string]        `json:"env" db:",default"`
	ScaleToZero       *bool                             `json:"scale_to_zero"`
	ClusterSettings   db.JSON[renderer.ClusterSettings] `json:"cluster_settings" db:",default"`
	DeployTrigger     DeployTrigger                     `json:"deploy_trigger"`
	Status            EnvironmentStatus                 `json:"status" db:",default"`
	StatusMessage     *string                           `json:"status_message"`
	URL               *string                           `json:"url" db:"url"`
	LatestRevision    *string                           `json:"latest_revision"`
	SecretsGeneration int                               `json:"secrets_generation" db:",default"`
	StatusCheckedAt   *time.Time                        `json:"status_checked_at"`
	CreatedAt         time.Time                         `json:"created_at"`
	UpdatedAt         time.Time                         `json:"updated_at"`

	Application *Application          `json:"application,omitzero" model:"belongs_to"`
	Resources   []EnvironmentResource `json:"resources,omitzero" model:"has_many"`
}

// Namespace returns the Kubernetes namespace for the environment. Load the
// environment with "application.tenant" before calling it.
func (e Environment) Namespace() string {
	if e.Application == nil || e.Application.Tenant == nil {
		panic("models: Environment.Namespace requires the application and its tenant to be loaded")
	}

	return e.Application.Tenant.Slug + "-" + e.Application.Slug + "-" + e.Name
}

// TierFor derives an environment's tier from its name.
func TierFor(name string) Tier {
	if strings.HasPrefix(name, "pr-") {
		return TierPreview
	}

	return Tier(name)
}

// DefaultDeployTrigger returns the deploy trigger an environment tier starts with.
func DefaultDeployTrigger(tier Tier) DeployTrigger {
	switch tier {
	case TierStaging:
		return DeployCI
	case TierProd:
		return DeployManual
	default:
		return DeployAuto
	}
}

func (e *Environment) Creating(ctx context.Context) error {
	if e.Tier == "" {
		e.Tier = TierFor(e.Name)
	}
	if e.DeployTrigger == "" {
		e.DeployTrigger = DefaultDeployTrigger(e.Tier)
	}
	if e.Cluster == "" {
		e.Cluster = "local"
	}
	if e.Status == "" {
		e.Status = StatusPending
	}

	return nil
}
