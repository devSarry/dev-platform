package events

type TenantCreated struct {
	TenantID int64
}

type ApplicationCreated struct {
	ApplicationID int64
}

type ApplicationSettingsUpdated struct {
	ApplicationID int64
}

type EnvironmentCreated struct {
	EnvironmentID int64
}

type EnvironmentUpdated struct {
	EnvironmentID int64
}

type EnvironmentDeleted struct {
	TenantID      int64
	ApplicationID int64
	Name          string
}

type DeploymentCreated struct {
	DeploymentID int64
}
