// Package renderer turns the platform's tenant model into deterministic
// Kubernetes and Kustomize manifests. It has no dependency on the web
// framework or the database.
package renderer

import "fmt"

const (
	// AppAPIVersion is the API version of the App settings document.
	AppAPIVersion = "platform.example.com/v1"
	// AppKind is the kind of the App settings document.
	AppKind = "App"
)

// AppSettings is the version 1 application settings document.
type AppSettings struct {
	APIVersion string             `json:"apiVersion,omitempty"`
	Kind       string             `json:"kind,omitempty"`
	Name       string             `json:"name"`
	Runtime    string             `json:"runtime"`
	Processes  map[string]Process `json:"processes"`
	Resources  ResourceRequests   `json:"resources,omitempty"`
	Env        EnvSettings        `json:"env,omitempty"`
}

// ResourceRequests records managed resources requested by an application.
type ResourceRequests struct {
	Database string `json:"database,omitempty"`
}

// EnvSettings separates plain environment variables from secret names. Secret
// values never enter Git.
type EnvSettings struct {
	Plain   map[string]string `json:"plain,omitempty"`
	Secrets []string          `json:"secrets,omitempty"`
}

// Process describes one runnable process of an application.
type Process struct {
	Type        string   `json:"type"`
	Command     string   `json:"command,omitempty"`
	Port        int      `json:"port,omitempty"`
	HealthCheck string   `json:"healthCheck,omitempty"`
	CPU         string   `json:"cpu,omitempty"`
	Memory      string   `json:"memory,omitempty"`
	Scaling     Scaling  `json:"scaling,omitempty"`
	Trigger     *Trigger `json:"trigger,omitempty"`
}

// Scaling carries autoscaling bounds. Target is the Knative concurrency
// target and is ignored by workers.
type Scaling struct {
	MinScale int `json:"minScale,omitempty"`
	MaxScale int `json:"maxScale,omitempty"`
	Target   int `json:"target,omitempty"`
}

// ProcessOverride replaces one app process's compute and scaling in a single
// environment. Zero values keep the app process or tier default.
type ProcessOverride struct {
	Compute               string `json:"compute,omitempty"`
	MinScale              int    `json:"minScale,omitempty"`
	MaxScale              int    `json:"maxScale,omitempty"`
	Target                int    `json:"target,omitempty"`
	ScaleToZero           *bool  `json:"scaleToZero,omitempty"`
	SleepAfterMinutes     int    `json:"sleepAfterMinutes,omitempty"`
	WakeUpIntervalMinutes int    `json:"wakeUpIntervalMinutes,omitempty"`
}

// ClusterSettings is the per-environment cluster configuration document.
type ClusterSettings struct {
	Processes map[string]ProcessOverride `json:"processes,omitempty"`
	Scheduler *bool                      `json:"scheduler,omitempty"`
}

// Trigger describes what starts a handler or job.
type Trigger struct {
	Cron               string `json:"cron,omitempty"`
	Event              string `json:"event,omitempty"`
	PubsubSubscription string `json:"pubsubSubscription,omitempty"`
	PreDeploy          bool   `json:"preDeploy,omitempty"`
}

// Environment is one deployed environment of an application.
type Environment struct {
	Tenant      string            `json:"tenant,omitempty"`
	App         string            `json:"app,omitempty"`
	Name        string            `json:"name"`
	Tier        string            `json:"tier"`
	Cluster     string            `json:"cluster"`
	Env         map[string]string `json:"env,omitempty"`
	Image       *Image            `json:"image,omitempty"`
	Groups      GroupSubjects     `json:"groups,omitempty"`
	ScaleToZero *bool             `json:"scaleToZero,omitempty"`
	// Overrides replace an app process's compute and scaling in this
	// environment only.
	Overrides map[string]ProcessOverride `json:"overrides,omitempty"`
	// Scheduler is false when the environment omits the app's cron triggers.
	Scheduler *bool `json:"scheduler,omitempty"`
	// ResourceEnv is the non-secret connection settings of every ready
	// resource attached to the environment.
	ResourceEnv map[string]string `json:"resourceEnv,omitempty"`
	// ResourceSecrets names values resources store for the environment.
	ResourceSecrets []string `json:"resourceSecrets,omitempty"`
	// SecretsGeneration rolls workloads and forces ESO to resync when secret
	// values change. It does not wait for the next deployment.
	SecretsGeneration int `json:"secretsGeneration,omitempty"`
	// InfraExtras are backend-specific manifests (for example alert rules)
	// written into the environment's infra directory and listed by its
	// Kustomization. Renderer itself stays unaware of their kinds.
	InfraExtras []InfraExtra `json:"infraExtras,omitempty"`
	// Commands are one-off runs rendered as their own Kubernetes Jobs.
	Commands []CommandRun `json:"commands,omitempty"`
}

// CommandRun is one one-off command. Image is the digest of the deployment
// that was active when the run was created.
type CommandRun struct {
	ID    int64    `json:"id"`
	Args  []string `json:"args"`
	Image string   `json:"image"`
}

// InfraExtra is one extra infra-overlay file. Name must be a plain file name.
type InfraExtra struct {
	Name    string `json:"name"`
	Content []byte `json:"-"`
}

// Image pins a container image by digest.
type Image struct {
	Repository string `json:"repository"`
	Digest     string `json:"digest"`
}

// Tenant is the top-level render input.
type Tenant struct {
	Name string      `json:"name"`
	Apps []TenantApp `json:"apps"`
	// ExtraFiles are backend-specific repository files outside the per-app
	// layout, keyed by repository-relative path.
	ExtraFiles Files `json:"extraFiles,omitempty"`
}

// TenantApp pairs an application's settings with its environments.
type TenantApp struct {
	Settings     AppSettings   `json:"settings"`
	Environments []Environment `json:"environments"`
}

// GroupSubjects holds the logical group name for every tenant role.
type GroupSubjects struct {
	Owner        string `json:"owner,omitempty"`
	Developer    string `json:"developer,omitempty"`
	ProdDeployer string `json:"prodDeployer,omitempty"`
	Viewer       string `json:"viewer,omitempty"`
}

// Subject is the authorization subject shape used by RBAC RoleBindings.
type Subject struct {
	Kind     string `json:"kind" yaml:"kind"`
	Name     string `json:"name" yaml:"name"`
	APIGroup string `json:"apiGroup,omitempty" yaml:"apiGroup,omitempty"`
}

// SubjectFormatter maps a logical group name to an RBAC subject.
type SubjectFormatter func(group string) Subject

// Options configures a render.
type Options struct {
	SubjectFormatter SubjectFormatter
	// CommandTimeoutSeconds caps a command Job's runtime. Zero uses 15 minutes.
	CommandTimeoutSeconds int
	// ComputePresets names the compute sizes an environment may select. Nil
	// uses the defaults from DefaultComputePresets.
	ComputePresets map[string]ComputePreset
}

// LocalSubjects renders group subjects for a cluster using local identities.
func LocalSubjects(group string) Subject {
	return Subject{Kind: "Group", Name: group}
}

// WorkforceSubjects renders group subjects for a GCP workforce pool.
func WorkforceSubjects(poolID string) SubjectFormatter {
	return func(group string) Subject {
		return Subject{
			Kind: "Group",
			Name: fmt.Sprintf(
				"principalSet://iam.googleapis.com/locations/global/workforcePools/%s/group/%s",
				poolID, group,
			),
		}
	}
}

// GroupsFor computes the tenant's logical group names.
func GroupsFor(tenant string) GroupSubjects {
	return GroupSubjects{
		Owner:        "plat-" + tenant + "-owner",
		Developer:    "plat-" + tenant + "-developer",
		ProdDeployer: "plat-" + tenant + "-prod-deployer",
		Viewer:       "plat-" + tenant + "-viewer",
	}
}
