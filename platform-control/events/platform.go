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
	// Notify sends an environment-changed platform notification. Alert and
	// secret re-renders leave it false so they do not page the team.
	Notify bool
}

type EnvironmentDeleted struct {
	TenantID      int64
	ApplicationID int64
	Name          string
}

type DeploymentCreated struct {
	DeploymentID int64
}

type CommandRunCreated struct {
	CommandRunID int64
}

// ResourceRequested asks the queue to provision, rotate or detach a managed
// environment resource.
type ResourceRequested struct {
	ResourceID int64
	Action     string
}
