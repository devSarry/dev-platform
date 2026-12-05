package models

import (
	"time"

	"go.laravel.com/db"
)

type Runtime string

const (
	RuntimeDotnet Runtime = "dotnet"
	RuntimePython Runtime = "python"
	RuntimeNode   Runtime = "node"
	RuntimeGo     Runtime = "go"
	RuntimeOther  Runtime = "other"
)

type ProcessType string

const (
	ProcessWeb     ProcessType = "web"
	ProcessHandler ProcessType = "handler"
	ProcessJob     ProcessType = "job"
	ProcessWorker  ProcessType = "worker"
)

// ApplicationProcess describes one process of an application.
type ApplicationProcess struct {
	Name        string      `json:"name"`
	Type        ProcessType `json:"type"`
	Command     string      `json:"command,omitempty"`
	Port        int         `json:"port,omitempty"`
	HealthCheck string      `json:"healthCheck,omitempty"`
	Schedule    string      `json:"schedule,omitempty"`
}

// ApplicationResources holds the default resource requests of an application.
type ApplicationResources struct {
	CPU    string `json:"cpu,omitempty"`
	Memory string `json:"memory,omitempty"`
}

// ApplicationSettings is the version 1 application settings document.
type ApplicationSettings struct {
	Processes []ApplicationProcess `json:"processes"`
	Resources ApplicationResources `json:"resources"`
	Env       map[string]string    `json:"env"`
}

type Application struct {
	ID              int64                        `json:"id"`
	TenantID        int64                        `json:"tenant_id"`
	Slug            string                       `json:"slug"`
	Name            string                       `json:"name"`
	Runtime         Runtime                      `json:"runtime"`
	RepositoryURL   *string                      `json:"repository_url"`
	Settings        db.JSON[ApplicationSettings] `json:"settings" db:",default"`
	SettingsVersion int64                        `json:"settings_version" db:",default"`
	CreatedAt       time.Time                    `json:"created_at"`
	UpdatedAt       time.Time                    `json:"updated_at"`

	Tenant            *Tenant       `json:"tenant,omitzero" model:"belongs_to"`
	Environments      []Environment `json:"environments,omitzero" model:"has_many"`
	EnvironmentsCount *int          `json:"environments_count,omitzero" model:"count"`
}
