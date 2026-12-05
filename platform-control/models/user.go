package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
)

type User struct {
	ID              int64             `json:"id"`
	Name            string            `json:"name"`
	Email           string            `json:"email"`
	EmailVerifiedAt *time.Time        `json:"email_verified_at"`
	Password        *string           `json:"-"`
	RememberToken   *string           `json:"-"`
	ExternalID      *string           `json:"external_id"`
	Provider        string            `json:"provider" db:",default"`
	Groups          db.JSON[[]string] `json:"groups" db:",default"`
	CreatedAt       time.Time         `json:"created_at"`
	UpdatedAt       time.Time         `json:"updated_at"`
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
