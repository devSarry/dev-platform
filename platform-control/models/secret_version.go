package models

import (
	"time"
)

// SecretVersion records that a named secret has a value. The value itself is
// stored by secrets.Store, never here.
type SecretVersion struct {
	ID              int64     `json:"id"`
	EnvironmentID   int64     `json:"environment_id"`
	Name            string    `json:"name"`
	Version         int       `json:"version"`
	UpdatedByUserID *int64    `json:"updated_by_user_id"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	UpdatedBy *User `json:"updated_by,omitzero" model:"belongs_to,foreign_key=updated_by_user_id"`
}
