package models

import (
	"context"
	"time"

	"go.laravel.com/db"
)

type CommandRunStatus string

const (
	CommandRunPending   CommandRunStatus = "pending"
	CommandRunCommitted CommandRunStatus = "committed"
	CommandRunRunning   CommandRunStatus = "running"
	CommandRunSucceeded CommandRunStatus = "succeeded"
	CommandRunFailed    CommandRunStatus = "failed"
	CommandRunExpired   CommandRunStatus = "expired"
)

// CommandRun is one one-off command rendered as a Kubernetes Job. The image is
// the digest of the active deployment when the run was created.
type CommandRun struct {
	ID                int64             `json:"id"`
	EnvironmentID     int64             `json:"environment_id"`
	Command           string            `json:"command"`
	Args              db.JSON[[]string] `json:"args" db:",default"`
	Process           string            `json:"process" db:",default"`
	Image             string            `json:"image"`
	Status            CommandRunStatus  `json:"status" db:",default"`
	ExitCode          *int              `json:"exit_code"`
	StartedAt         *time.Time        `json:"started_at"`
	FinishedAt        *time.Time        `json:"finished_at"`
	GitCommit         *string           `json:"git_commit"`
	TriggeredByUserID *int64            `json:"triggered_by_user_id"`
	CreatedAt         time.Time         `json:"created_at"`
	UpdatedAt         time.Time         `json:"updated_at"`
	Environment       *Environment      `json:"environment,omitzero" model:"belongs_to"`
	TriggeredBy       *User             `json:"triggered_by,omitzero" model:"belongs_to,foreign_key=triggered_by_user_id"`
}

func (r *CommandRun) Creating(ctx context.Context) error {
	if r.Status == "" {
		r.Status = CommandRunPending
	}
	if r.Process == "" {
		r.Process = "web"
	}

	return nil
}

// Finished reports whether no further Job status can change the run.
func (r CommandRun) Finished() bool {
	switch r.Status {
	case CommandRunSucceeded, CommandRunFailed, CommandRunExpired:
		return true
	default:
		return false
	}
}
