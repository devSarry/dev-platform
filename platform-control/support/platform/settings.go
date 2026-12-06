// Package platform holds deployment-wide settings that are not part of the
// framework's own configuration, such as which cluster the control plane
// renders for and how RBAC subjects are spelled.
package platform

import (
	"errors"
	"fmt"
	"strings"
	"time"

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
	CommandTimeout     time.Duration
}

// SettingsFromEnv builds the platform settings from the application
// environment. It is called once in services.New.
func SettingsFromEnv(env *config.Env) (Settings, error) {
	settings := Settings{
		DomainSuffix:       env.String("PLATFORM_DOMAIN_SUFFIX", "127.0.0.1.sslip.io"),
		Cluster:            env.String("GITOPS_CLUSTER", "local"),
		RBACSubjects:       env.String("RBAC_SUBJECTS", "local"),
		WorkforcePoolID:    env.String("WORKFORCE_POOL_ID", ""),
		SecretStoreName:    env.String("PLATFORM_SECRET_STORE", "platform-secrets"),
		RegistryHost:       env.String("IMAGE_REGISTRY_HOST", "localhost:5001"),
		RegistryExampleOrg: env.String("IMAGE_REGISTRY_EXAMPLE_ORG", "sample"),
		CommandTimeout:     env.Value("COMMAND_TIMEOUT", 15*time.Minute, time.ParseDuration),
	}

	switch strings.ToLower(settings.RBACSubjects) {
	case "", "local":
		settings.RBACSubjects = "local"
	case "workforce":
		if settings.WorkforcePoolID == "" {
			return Settings{}, errors.New("platform: WORKFORCE_POOL_ID is required when RBAC_SUBJECTS=workforce")
		}
	default:
		return Settings{}, fmt.Errorf("platform: unsupported RBAC_SUBJECTS %q", settings.RBACSubjects)
	}

	return settings, nil
}

// SubjectFormatter picks the RBAC subject spelling for rendered manifests.
func (s Settings) SubjectFormatter() renderer.SubjectFormatter {
	if s.RBACSubjects == "workforce" {
		return renderer.WorkforceSubjects(s.WorkforcePoolID)
	}

	return renderer.LocalSubjects
}
