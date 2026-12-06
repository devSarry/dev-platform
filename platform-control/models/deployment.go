package models

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

type DeploymentStatus string

const (
	DeploymentPending    DeploymentStatus = "pending"
	DeploymentCommitting DeploymentStatus = "committing"
	DeploymentSyncing    DeploymentStatus = "syncing"
	DeploymentLive       DeploymentStatus = "live"
	DeploymentFailed     DeploymentStatus = "failed"
	DeploymentSuperseded DeploymentStatus = "superseded"
)

type DeploymentTrigger string

const (
	TriggerManual DeploymentTrigger = "manual"
	TriggerAuto   DeploymentTrigger = "auto"
	TriggerCI     DeploymentTrigger = "ci"
)

type Deployment struct {
	ID                int64             `json:"id"`
	EnvironmentID     int64             `json:"environment_id"`
	ImageRepository   string            `json:"image_repository"`
	ImageDigest       string            `json:"image_digest"`
	SourceRef         *string           `json:"source_ref"`
	CommitSHA         *string           `json:"commit_sha"`
	CommitMessage     *string           `json:"commit_message"`
	Branch            *string           `json:"branch"`
	Trigger           DeploymentTrigger `json:"trigger"`
	ConfigGeneration  int64             `json:"config_generation"`
	Status            DeploymentStatus  `json:"status" db:",default"`
	StatusMessage     *string           `json:"status_message"`
	GitCommit         *string           `json:"git_commit"`
	TriggeredByUserID *int64            `json:"triggered_by_user_id"`
	StartedAt         time.Time         `json:"started_at"`
	FinishedAt        *time.Time        `json:"finished_at"`
	CreatedAt         time.Time         `json:"created_at"`
	UpdatedAt         time.Time         `json:"updated_at"`

	Environment *Environment `json:"environment,omitzero" model:"belongs_to"`
	TriggeredBy *User        `json:"triggered_by,omitzero" model:"belongs_to,foreign_key=triggered_by_user_id"`
}

func (d *Deployment) Creating(ctx context.Context) error {
	if d.Status == "" {
		d.Status = DeploymentPending
	}
	if d.Trigger == "" {
		d.Trigger = TriggerManual
	}
	if d.StartedAt.IsZero() {
		d.StartedAt = date.Now(ctx)
	}

	return nil
}

// Active returns the latest deployment that has not failed or been superseded.
func (e Environment) ActiveDeployment(ctx context.Context) (*Deployment, error) {
	deployment, err := model.Query[Deployment]().
		WhereEq("environment_id", e.ID).
		WhereNotIn("status", []string{string(DeploymentFailed), string(DeploymentSuperseded)}).
		OrderByDesc("id").
		First(ctx)
	switch {
	case db.IsNotFound(err):
		return nil, nil
	case err != nil:
		return nil, err
	}

	return &deployment, nil
}
