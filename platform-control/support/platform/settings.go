// Package platform holds deployment-wide settings that are not part of the
// framework's own configuration, such as which cluster the control plane
// renders for and how RBAC subjects are spelled.
package platform

import (
	"go.laravel.com/config"

	"app/renderer"
)

type Settings struct {
	DomainSuffix       string
	Cluster            string
	RBACSubjects       string
	WorkforcePoolID    string
	SecretStoreName    string
	RegistryHost       string
	RegistryExampleOrg string
}

var current = Settings{
	DomainSuffix:       "127.0.0.1.sslip.io",
	Cluster:            "local",
	RBACSubjects:       "local",
	SecretStoreName:    "platform-secrets",
	RegistryHost:       "localhost:5001",
	RegistryExampleOrg: "sample",
}

// Configure reads the platform settings from the application environment.
func Configure(env *config.Env) {
	current = Settings{
		DomainSuffix:       env.String("PLATFORM_DOMAIN_SUFFIX", current.DomainSuffix),
		Cluster:            env.String("GITOPS_CLUSTER", current.Cluster),
		RBACSubjects:       env.String("RBAC_SUBJECTS", current.RBACSubjects),
		WorkforcePoolID:    env.String("WORKFORCE_POOL_ID", current.WorkforcePoolID),
		SecretStoreName:    env.String("PLATFORM_SECRET_STORE", current.SecretStoreName),
		RegistryHost:       env.String("IMAGE_REGISTRY_HOST", current.RegistryHost),
		RegistryExampleOrg: env.String("IMAGE_REGISTRY_EXAMPLE_ORG", current.RegistryExampleOrg),
	}
}

func Current() Settings {
	return current
}

// SubjectFormatter picks the RBAC subject spelling for rendered manifests.
func (s Settings) SubjectFormatter() renderer.SubjectFormatter {
	if s.RBACSubjects == "workforce" && s.WorkforcePoolID != "" {
		return renderer.WorkforceSubjects(s.WorkforcePoolID)
	}

	return renderer.LocalSubjects
}
