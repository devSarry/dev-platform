package deployments

import (
	"context"
	"time"

	"go.laravel.com/model"

	"app/models"
)

// DeploymentView is the portal's rendering of one deployment.
type DeploymentView struct {
	ID               int64      `json:"id"`
	Status           string     `json:"status"`
	StatusMessage    *string    `json:"status_message"`
	ImageRepository  string     `json:"image_repository"`
	ImageDigest      string     `json:"image_digest"`
	ShortDigest      string     `json:"short_digest"`
	SourceRef        *string    `json:"source_ref"`
	CommitSHA        *string    `json:"commit_sha"`
	CommitMessage    *string    `json:"commit_message"`
	Branch           *string    `json:"branch"`
	Trigger          string     `json:"trigger"`
	GitCommit        *string    `json:"git_commit"`
	ConfigGeneration int64      `json:"config_generation"`
	SettingsChanged  bool       `json:"settings_changed"`
	TriggeredByName  string     `json:"triggered_by_name"`
	StartedAt        time.Time  `json:"started_at"`
	FinishedAt       *time.Time `json:"finished_at"`
	CreatedAt        time.Time  `json:"created_at"`
}

// Views converts deployments for the portal.
func Views(application models.Application, deployments []models.Deployment) []DeploymentView {
	views := make([]DeploymentView, 0, len(deployments))
	for _, deployment := range deployments {
		views = append(views, View(application, deployment))
	}

	return views
}

// View converts one deployment for the portal.
func View(application models.Application, deployment models.Deployment) DeploymentView {
	name := ""
	if deployment.TriggeredBy != nil {
		name = deployment.TriggeredBy.Name
	}

	return DeploymentView{
		ID:               deployment.ID,
		Status:           string(deployment.Status),
		StatusMessage:    deployment.StatusMessage,
		ImageRepository:  deployment.ImageRepository,
		ImageDigest:      deployment.ImageDigest,
		ShortDigest:      shortDigest(deployment.ImageDigest),
		SourceRef:        deployment.SourceRef,
		CommitSHA:        deployment.CommitSHA,
		CommitMessage:    deployment.CommitMessage,
		Branch:           deployment.Branch,
		Trigger:          string(deployment.Trigger),
		GitCommit:        deployment.GitCommit,
		ConfigGeneration: deployment.ConfigGeneration,
		SettingsChanged:  application.SettingsVersion > deployment.ConfigGeneration,
		TriggeredByName:  name,
		StartedAt:        deployment.StartedAt,
		FinishedAt:       deployment.FinishedAt,
		CreatedAt:        deployment.CreatedAt,
	}
}

// Latest returns the newest deployments of an environment.
func Latest(ctx context.Context, application models.Application, environmentID int64, limit int) ([]models.Deployment, error) {
	return model.Query[models.Deployment]().
		WhereEq("environment_id", environmentID).
		With("triggered_by").
		OrderByDesc("id").
		Limit(limit).
		Get(ctx)
}

func shortDigest(digest string) string {
	const prefix = "sha256:"
	if len(digest) > len(prefix)+7 {
		return digest[:len(prefix)+7]
	}

	return digest
}
