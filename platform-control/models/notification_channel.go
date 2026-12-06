package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
)

// ChannelKind is how a notification channel delivers a message.
type ChannelKind string

const (
	ChannelSlack ChannelKind = "slack"
	ChannelEmail ChannelKind = "email"
)

// NotificationCategories mirrors Laravel Cloud's per-channel scopes.
// Deployments is "all", "failures" or "off"; the rest are "on" or "off".
type NotificationCategories struct {
	Deployments        string `json:"deployments"`
	Alerts             string `json:"alerts"`
	EnvironmentChanges string `json:"environment_changes"`
	ResourceChanges    string `json:"resource_changes"`
}

// DefaultNotificationCategories notifies on everything except successful and
// failed deployments, which default to every deployment.
func DefaultNotificationCategories() NotificationCategories {
	return NotificationCategories{
		Deployments:        "all",
		Alerts:             "on",
		EnvironmentChanges: "on",
		ResourceChanges:    "on",
	}
}

// Normalized fills empty choices with the defaults and rejects unknown values.
func (c NotificationCategories) Normalized() NotificationCategories {
	if c.Deployments != "all" && c.Deployments != "failures" && c.Deployments != "off" {
		c.Deployments = "all"
	}
	for _, value := range []*string{&c.Alerts, &c.EnvironmentChanges, &c.ResourceChanges} {
		if *value != "on" && *value != "off" {
			*value = "on"
		}
	}

	return c
}

type NotificationChannel struct {
	ID         int64                           `json:"id"`
	TenantID   int64                           `json:"tenant_id"`
	Kind       ChannelKind                     `json:"kind"`
	Name       string                          `json:"name"`
	Emails     db.JSON[[]string]               `json:"emails" db:",default"`
	SecretName *string                         `json:"secret_name"`
	IsDefault  bool                            `json:"is_default" db:",default"`
	Categories db.JSON[NotificationCategories] `json:"categories" db:",default"`
	CreatedAt  time.Time                       `json:"created_at"`
	UpdatedAt  time.Time                       `json:"updated_at"`

	Tenant *Tenant `json:"tenant,omitzero" model:"belongs_to"`
}

func NewNotificationChannel(tenantID int64, kind ChannelKind, name string) NotificationChannel {
	return NotificationChannel{
		TenantID:   tenantID,
		Kind:       kind,
		Name:       name,
		Emails:     db.NewJSON([]string{}),
		Categories: db.NewJSON(DefaultNotificationCategories()),
	}
}

// CanManageNotificationChannels lets tenant owners manage channels; every
// member can view them.
func (u *User) CanManageNotificationChannels(t Tenant) bool {
	return u.HasRole(t, RoleOwner)
}

func ManageNotificationChannels(t Tenant) auth.Ability[User] {
	return func(_ context.Context, u *User) error {
		return auth.Allow(u.CanManageNotificationChannels(t))
	}
}
