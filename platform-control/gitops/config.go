package gitops

import "go.laravel.com/config"

// Config holds the settings the platform uses to write tenant deploy
// repositories to the configured Git host.
type Config struct {
	Enabled        bool
	Provider       string
	APIURL         string
	Org            string
	Username       string
	Password       string
	ClusterBaseURL string
	AuthorName     string
	AuthorEmail    string
}

// ConfigFromEnv reads the GitOps settings from the application environment.
func ConfigFromEnv(env *config.Env) Config {
	return Config{
		Enabled:        env.Bool("GITOPS_ENABLED", true),
		Provider:       env.String("GIT_PROVIDER", "forgejo"),
		APIURL:         env.String("GIT_API_URL", "http://127.0.0.1:3000"),
		Org:            env.String("GIT_ORG", "platform"),
		Username:       env.String("GIT_USERNAME", "platform-bot"),
		Password:       env.String("GIT_PASSWORD", ""),
		ClusterBaseURL: env.String("GIT_CLUSTER_BASE_URL", "http://forgejo:3000"),
		AuthorName:     env.String("GIT_AUTHOR_NAME", "Platform Bot"),
		AuthorEmail:    env.String("GIT_AUTHOR_EMAIL", "platform-bot@dev.local"),
	}
}
