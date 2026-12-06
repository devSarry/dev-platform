package gitops

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"go.laravel.com/httpclient"
)

// NewHost builds the deploy-repository host named by GIT_PROVIDER.
func NewHost(cfg Config) (Host, error) {
	switch strings.ToLower(cfg.Provider) {
	case "", "forgejo":
		return newForgejo(cfg), nil
	default:
		return nil, fmt.Errorf("gitops: unsupported GIT_PROVIDER %q", cfg.Provider)
	}
}

type forgejo struct {
	config Config
	http   *httpclient.Client
}

func newForgejo(cfg Config) *forgejo {
	return &forgejo{config: cfg, http: httpclient.New(httpclient.Options{})}
}

// EnsureRepository creates the repository when it is missing. Forgejo answers
// 409 Conflict for a repository that already exists.
func (f *forgejo) EnsureRepository(ctx context.Context, name string) (Repository, error) {
	if strings.TrimSpace(f.config.APIURL) != "" {
		endpoint := strings.TrimRight(f.config.APIURL, "/") + "/api/v1/orgs/" + f.config.Org + "/repos"
		res, err := f.http.
			BasicAuth(f.config.Username, f.config.Password).
			JSON(map[string]any{
				"name":           name,
				"auto_init":      true,
				"default_branch": "main",
				"private":        false,
			}).
			Post(ctx, endpoint)
		if err != nil {
			return Repository{}, fmt.Errorf("gitops: ensure repository %s: %w", f.config.Org+"/"+name, err)
		}
		if res.Status != http.StatusConflict && !res.Successful() {
			return Repository{}, fmt.Errorf("gitops: ensure repository %s: unexpected status %d", f.config.Org+"/"+name, res.Status)
		}
	}

	return f.repository(name), nil
}

func (f *forgejo) repository(name string) Repository {
	push := strings.TrimRight(f.config.APIURL, "/") + "/" + f.config.Org + "/" + name + ".git"
	cluster := strings.TrimRight(f.config.ClusterBaseURL, "/") + "/" + f.config.Org + "/" + name + ".git"

	return Repository{
		Name:        name,
		PushURL:     withCredentials(push, f.config.Username, f.config.Password),
		ClusterURL:  cluster,
		authorName:  f.config.AuthorName,
		authorEmail: f.config.AuthorEmail,
	}
}

func withCredentials(raw, username, password string) string {
	parsed, err := url.Parse(raw)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || username == "" {
		return raw
	}
	parsed.User = url.UserPassword(username, password)

	return parsed.String()
}
