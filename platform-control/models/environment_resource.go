package models

import (
	"time"

	"go.laravel.com/db"
)

type ResourceKind string

const (
	ResourceDatabase ResourceKind = "database"
	ResourceCache    ResourceKind = "cache"
	ResourceBucket   ResourceKind = "bucket"
	ResourceEmail    ResourceKind = "email"
)

// ResourceKinds lists every attachable resource in menu order.
func ResourceKinds() []ResourceKind {
	return []ResourceKind{ResourceDatabase, ResourceCache, ResourceBucket, ResourceEmail}
}

// Order returns the menu position of a resource kind.
func (k ResourceKind) Order() int {
	for index, kind := range ResourceKinds() {
		if kind == k {
			return index
		}
	}

	return len(ResourceKinds())
}

type ResourceStatus string

const (
	ResourceProvisioning ResourceStatus = "provisioning"
	ResourceReady        ResourceStatus = "ready"
	ResourceFailed       ResourceStatus = "failed"
	ResourceDetaching    ResourceStatus = "detaching"
)

// EnvironmentResource is a managed resource attached to one environment. Env
// holds non-secret connection variables, SecretNames names values in
// secrets.Store, and Summary holds display values for the portal.
type EnvironmentResource struct {
	ID            int64                      `json:"id"`
	EnvironmentID int64                      `json:"environment_id"`
	Kind          ResourceKind               `json:"kind"`
	Status        ResourceStatus             `json:"status" db:",default"`
	Summary       db.JSON[map[string]string] `json:"summary" db:",default"`
	Env           db.JSON[map[string]string] `json:"env" db:",default"`
	SecretNames   db.JSON[[]string]          `json:"secret_names" db:",default"`
	Error         *string                    `json:"error"`
	CreatedAt     time.Time                  `json:"created_at"`
	UpdatedAt     time.Time                  `json:"updated_at"`

	Environment *Environment `json:"environment,omitzero" model:"belongs_to"`
}
