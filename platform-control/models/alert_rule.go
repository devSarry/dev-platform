package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

// AlertKeys are the built-in rules every environment starts with. A custom
// rule uses KeyCustom and carries its own PromQL expression.
const (
	AlertCrashLoop = "crash_loop"
	AlertErrorRate = "error_rate"
	AlertLatency   = "latency_p95"
	AlertMemory    = "memory"
	AlertCPU       = "cpu"
	AlertCustom    = "custom"

	// Resource alerts exist only while the matching resource is attached.
	AlertDatabaseDown        = "database_down"
	AlertDatabaseConnections = "database_connections"
	AlertDatabaseSize        = "database_size"
	AlertCacheDown           = "cache_down"
	AlertCacheMemory         = "cache_memory"

	SeverityCritical = "critical"
	SeverityWarning  = "warning"
)

type AlertRule struct {
	ID            int64      `json:"id"`
	TenantID      int64      `json:"tenant_id"`
	ApplicationID *int64     `json:"application_id"`
	EnvironmentID *int64     `json:"environment_id"`
	Key           string     `json:"key"`
	Name          string     `json:"name"`
	Expr          *string    `json:"expr"`
	Threshold     float64    `json:"threshold" db:",default"`
	ForDuration   string     `json:"for_duration" db:",default"`
	Severity      string     `json:"severity" db:",default"`
	Enabled       bool       `json:"enabled" db:",default"`
	MutedUntil    *time.Time `json:"muted_until"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// Muted reports whether the rule is disabled or muted at now.
func (r AlertRule) Muted(now time.Time) bool {
	return !r.Enabled || (r.MutedUntil != nil && r.MutedUntil.After(now))
}

// ResourceAlertKind returns the attached resource an alert key belongs to.
func ResourceAlertKind(key string) (ResourceKind, bool) {
	switch key {
	case AlertDatabaseDown, AlertDatabaseConnections, AlertDatabaseSize:
		return ResourceDatabase, true
	case AlertCacheDown, AlertCacheMemory:
		return ResourceCache, true
	default:
		return "", false
	}
}

// ResourceAlertKeys lists the alert keys that belong to one resource kind.
func ResourceAlertKeys(kind ResourceKind) []string {
	switch kind {
	case ResourceDatabase:
		return []string{AlertDatabaseDown, AlertDatabaseConnections, AlertDatabaseSize}
	case ResourceCache:
		return []string{AlertCacheDown, AlertCacheMemory}
	default:
		return nil
	}
}

type AlertRoute struct {
	ID            int64     `json:"id"`
	ApplicationID int64     `json:"application_id"`
	ChannelID     int64     `json:"channel_id"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// CanManageAlertRules lets owners change prod rules and owners or developers
// change every other tier, like deployments and secrets.
func (u *User) CanManageAlertRules(t Tenant, e Environment) bool {
	if e.Tier == TierProd {
		return u.HasRole(t, RoleOwner)
	}

	return u.HasRole(t, RoleOwner) || u.HasRole(t, RoleDeveloper)
}

// CanManageRulesAnywhere reports whether the user can edit at least one
// environment's rules.
func (u *User) CanManageRulesAnywhere(t Tenant) bool {
	return u.HasRole(t, RoleOwner) || u.HasRole(t, RoleDeveloper)
}

func ManageAlertRules(t Tenant, e Environment) auth.Ability[User] {
	return func(_ context.Context, u *User) error {
		return auth.Allow(u.CanManageAlertRules(t, e))
	}
}
