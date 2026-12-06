package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

// Role is a logical role a user holds within a tenant.
type Role string

const (
	RoleOwner        Role = "owner"
	RoleDeveloper    Role = "developer"
	RoleProdDeployer Role = "prod-deployer"
	RoleViewer       Role = "viewer"
)

var roles = []Role{RoleOwner, RoleDeveloper, RoleProdDeployer, RoleViewer}

// PlatformAdminGroup is the logical group for platform administrators.
const PlatformAdminGroup = "plat-platform-admin"

// AllRoles returns every tenant role in a stable order.
func AllRoles() []Role {
	return append([]Role(nil), roles...)
}

type Tenant struct {
	ID          int64     `json:"id"`
	Slug        string    `json:"slug"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Applications      []Application `json:"applications,omitzero" model:"has_many"`
	ApplicationsCount *int          `json:"applications_count,omitzero" model:"count"`
}

// Group returns the logical group name that grants role in the tenant.
func (t Tenant) Group(role Role) string {
	return "plat-" + t.Slug + "-" + string(role)
}

func (u *User) HasGroup(group string) bool {
	for _, g := range u.Groups.V {
		if g == group {
			return true
		}
	}

	return false
}

func (u *User) HasRole(t Tenant, role Role) bool {
	return u.HasGroup(t.Group(role))
}

// RolesIn returns the tenant's roles the user holds, in a stable order.
func (u *User) RolesIn(t Tenant) []Role {
	held := []Role{}
	for _, role := range roles {
		if u.HasRole(t, role) {
			held = append(held, role)
		}
	}

	return held
}

// CanViewTenant lets platform admins see every tenant read-only, since tenant
// membership is granted through Saviynt-governed groups, not by creating it.
func (u *User) CanViewTenant(t Tenant) bool {
	return u.IsPlatformAdmin() || len(u.RolesIn(t)) > 0
}

func (u *User) CanManageApplications(t Tenant) bool {
	return u.HasRole(t, RoleOwner)
}

func (u *User) CanManageTenant(t Tenant) bool {
	return u.HasRole(t, RoleOwner)
}

func (u *User) CanManageEnvironments(t Tenant) bool {
	return u.HasRole(t, RoleOwner)
}

func (u *User) CanDeployTo(t Tenant, e Environment) bool {
	if e.Tier == TierProd {
		return u.HasRole(t, RoleProdDeployer)
	}

	return u.HasRole(t, RoleOwner) || u.HasRole(t, RoleDeveloper)
}

// CanRunCommands lets owners and developers run commands outside prod. Prod
// commands need the owner or prod-deployer role, like deployments.
func (u *User) CanRunCommands(t Tenant, e Environment) bool {
	if e.Tier == TierProd {
		return u.HasRole(t, RoleOwner) || u.HasRole(t, RoleProdDeployer)
	}

	return u.HasRole(t, RoleOwner) || u.HasRole(t, RoleDeveloper)
}

func (u *User) CanEditOverrides(t Tenant) bool {
	return u.HasRole(t, RoleOwner) || u.HasRole(t, RoleDeveloper)
}

func (u *User) CanEditApplicationSettings(t Tenant) bool {
	return u.HasRole(t, RoleOwner) || u.HasRole(t, RoleDeveloper)
}

// CanManageSecrets lets owners and developers change secrets outside prod.
// Prod secrets need the owner or prod-deployer role, like deployments.
func (u *User) CanManageSecrets(t Tenant, e Environment) bool {
	if e.Tier == TierProd {
		return u.HasRole(t, RoleOwner) || u.HasRole(t, RoleProdDeployer)
	}

	return u.HasRole(t, RoleOwner) || u.HasRole(t, RoleDeveloper)
}

// CanManageClusterSettings follows the same rule as secrets: owners and
// developers outside prod, owners and prod-deployers in prod.
func (u *User) CanManageClusterSettings(t Tenant, e Environment) bool {
	return u.CanManageSecrets(t, e)
}

func (u *User) IsPlatformAdmin() bool {
	return u.HasGroup(PlatformAdminGroup)
}

func ViewTenant(t Tenant) auth.Ability[User] {
	return func(_ context.Context, u *User) error {
		return auth.Allow(u.CanViewTenant(t))
	}
}

func ManageApplications(t Tenant) auth.Ability[User] {
	return func(_ context.Context, u *User) error {
		return auth.Allow(u.CanManageApplications(t))
	}
}

func ManageTenant(t Tenant) auth.Ability[User] {
	return func(_ context.Context, u *User) error {
		return auth.Allow(u.CanManageTenant(t))
	}
}

func ManageEnvironments(t Tenant) auth.Ability[User] {
	return func(_ context.Context, u *User) error {
		return auth.Allow(u.CanManageEnvironments(t))
	}
}

func DeployToEnvironment(t Tenant, e Environment) auth.Ability[User] {
	return func(_ context.Context, u *User) error {
		return auth.Allow(u.CanDeployTo(t, e))
	}
}

func RunCommands(t Tenant, e Environment) auth.Ability[User] {
	return func(_ context.Context, u *User) error {
		return auth.Allow(u.CanRunCommands(t, e))
	}
}

func EditOverrides(t Tenant) auth.Ability[User] {
	return func(_ context.Context, u *User) error {
		return auth.Allow(u.CanEditOverrides(t))
	}
}

func EditApplicationSettings(t Tenant) auth.Ability[User] {
	return func(_ context.Context, u *User) error {
		return auth.Allow(u.CanEditApplicationSettings(t))
	}
}

func ManageEnvironmentSecrets(t Tenant, e Environment) auth.Ability[User] {
	return func(_ context.Context, u *User) error {
		return auth.Allow(u.CanManageSecrets(t, e))
	}
}

func ManageClusterSettings(t Tenant, e Environment) auth.Ability[User] {
	return func(_ context.Context, u *User) error {
		return auth.Allow(u.CanManageClusterSettings(t, e))
	}
}

func CreateTenant() auth.Ability[User] {
	return func(_ context.Context, u *User) error {
		return auth.Allow(u != nil && u.IsPlatformAdmin())
	}
}
