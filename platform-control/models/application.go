package models

import (
	"time"

	"go.laravel.com/db"

	"app/renderer"
)

type Runtime string

const (
	RuntimeDotnet Runtime = "dotnet"
	RuntimePython Runtime = "python"
	RuntimeNode   Runtime = "node"
	RuntimeGo     Runtime = "go"
	RuntimeOther  Runtime = "other"
)

type Application struct {
	ID              int64                         `json:"id"`
	TenantID        int64                         `json:"tenant_id"`
	Slug            string                        `json:"slug"`
	Name            string                        `json:"name"`
	Runtime         Runtime                       `json:"runtime"`
	RepositoryURL   *string                       `json:"repository_url"`
	Settings        db.JSON[renderer.AppSettings] `json:"settings" db:",default"`
	SettingsVersion int64                         `json:"settings_version" db:",default"`
	CreatedAt       time.Time                     `json:"created_at"`
	UpdatedAt       time.Time                     `json:"updated_at"`

	Tenant            *Tenant       `json:"tenant,omitzero" model:"belongs_to"`
	Environments      []Environment `json:"environments,omitzero" model:"has_many"`
	EnvironmentsCount *int          `json:"environments_count,omitzero" model:"count"`
}
