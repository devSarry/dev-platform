package gitops

import (
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/config"

	"app/renderer"
)

// Config holds the settings the platform uses to write tenant deploy
// repositories to the configured Git host.
type Config struct {
	Enabled        bool
	Provider       string
	APIURL         string
	Org            string
	Cluster        string
	Username       string
	Password       string
	ClusterBaseURL string
	AuthorName     string
	AuthorEmail    string
	Subjects       string
	WorkforcePool  string
}

// ConfigFromEnv reads the GitOps settings from the application environment.
func ConfigFromEnv(env *config.Env) Config {
	return Config{
		Enabled:        env.Bool("GITOPS_ENABLED", true),
		Provider:       env.String("GIT_PROVIDER", "forgejo"),
		APIURL:         env.String("GIT_API_URL", "http://127.0.0.1:3000"),
		Org:            env.String("GIT_ORG", "platform"),
		Cluster:        env.String("GITOPS_CLUSTER", "local"),
		Username:       env.String("GIT_USERNAME", "platform-bot"),
		Password:       env.String("GIT_PASSWORD", ""),
		ClusterBaseURL: env.String("GIT_CLUSTER_BASE_URL", "http://forgejo:3000"),
		AuthorName:     env.String("GIT_AUTHOR_NAME", "Platform Bot"),
		AuthorEmail:    env.String("GIT_AUTHOR_EMAIL", "platform-bot@dev.local"),
		Subjects:       env.String("RBAC_SUBJECTS", "local"),
		WorkforcePool:  env.String("WORKFORCE_POOL_ID", ""),
	}
}

func (c Config) subjectFormatter() (renderer.SubjectFormatter, error) {
	switch strings.ToLower(c.Subjects) {
	case "", "local":
		return renderer.LocalSubjects, nil
	case "workforce":
		if c.WorkforcePool == "" {
			return nil, errors.New("gitops: WORKFORCE_POOL_ID is required when RBAC_SUBJECTS=workforce")
		}

		return renderer.WorkforceSubjects(c.WorkforcePool), nil
	default:
		return nil, fmt.Errorf("gitops: unsupported RBAC_SUBJECTS %q", c.Subjects)
	}
}
