package models

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

type AuditEvent struct {
	ID              int64                   `json:"id"`
	ActorUserID     *int64                  `json:"actor_user_id"`
	ActorExternalID string                  `json:"actor_external_id"`
	ActorEmail      string                  `json:"actor_email"`
	TenantID        *int64                  `json:"tenant_id"`
	Action          string                  `json:"action"`
	SubjectType     string                  `json:"subject_type"`
	SubjectID       *int64                  `json:"subject_id"`
	Metadata        db.JSON[map[string]any] `json:"metadata" db:",default"`
	CreatedAt       time.Time               `json:"created_at"`
}

// RecordAudit writes an audit event for what actor did to a subject.
func RecordAudit(ctx context.Context, actor *User, tenantID *int64, action, subjectType string, subjectID *int64, metadata map[string]any) error {
	if metadata == nil {
		metadata = map[string]any{}
	}

	event := AuditEvent{
		TenantID:    tenantID,
		Action:      action,
		SubjectType: subjectType,
		SubjectID:   subjectID,
		Metadata:    db.NewJSON(metadata),
	}

	if actor != nil {
		event.ActorUserID = &actor.ID
		event.ActorEmail = actor.Email
		if actor.ExternalID != nil {
			event.ActorExternalID = *actor.ExternalID
		}
	}

	return model.Create(ctx, &event)
}
