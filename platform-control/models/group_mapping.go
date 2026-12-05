package models

type GroupProvider string

const (
	GroupProviderEntra    GroupProvider = "entra"
	GroupProviderKeycloak GroupProvider = "keycloak"
	GroupProviderStatic   GroupProvider = "static"
)

type GroupMapping struct {
	ID         int64         `json:"id"`
	Provider   GroupProvider `json:"provider"`
	ExternalID string        `json:"external_id"`
	GroupName  string        `json:"group_name"`
}
