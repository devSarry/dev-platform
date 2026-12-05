package identity

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"go.laravel.com/config"

	"gopkg.in/yaml.v3"
)

const (
	ProviderStatic = "static"
	ProviderOIDC   = "oidc"
)

// Principal is a signed-in person as an identity provider describes them.
// Groups are logical names such as plat-payments-developer.
type Principal struct {
	ID       string   `json:"id"`
	Email    string   `json:"email"`
	Name     string   `json:"name"`
	Groups   []string `json:"groups"`
	Provider string   `json:"provider"`
}

// Provider names an identity source. Sign-in always goes through SignIn.
type Provider interface {
	Name() string
}

// New builds the configured identity provider.
func New(env *config.Env) (Provider, error) {
	switch name := env.String("IDENTITY_PROVIDER", ProviderStatic); name {
	case ProviderStatic:
		appEnv := config.Environment(env.String("APP_ENV", string(config.Production)))
		if appEnv != config.Local && appEnv != config.Testing {
			return nil, fmt.Errorf("identity: refusing the static provider when APP_ENV is %q; set IDENTITY_PROVIDER=oidc", appEnv)
		}

		return NewStatic(staticFile(env))
	case ProviderOIDC:
		return nil, errors.New("identity: the oidc provider is not implemented yet")
	default:
		return nil, fmt.Errorf("identity: unknown IDENTITY_PROVIDER %q (expected %q or %q)", name, ProviderStatic, ProviderOIDC)
	}
}

func staticFile(env *config.Env) string {
	name := env.String("IDENTITY_STATIC_FILE", "../local-dev/dev-identities.yaml")
	if filepath.IsAbs(name) {
		return name
	}

	return filepath.Join(config.Root(), name)
}

// Static reads development identities from a YAML file.
type Static struct {
	users []Principal
}

func NewStatic(path string) (*Static, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("identity: reading %s: %w", path, err)
	}

	var file struct {
		Users []Principal `yaml:"users"`
	}
	if err := yaml.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("identity: parsing %s: %w", path, err)
	}
	if len(file.Users) == 0 {
		return nil, fmt.Errorf("identity: %s defines no users", path)
	}

	seen := make(map[string]bool, len(file.Users))
	for i := range file.Users {
		user := &file.Users[i]
		if user.ID == "" {
			return nil, fmt.Errorf("identity: %s has a user without an id", path)
		}
		if seen[user.ID] {
			return nil, fmt.Errorf("identity: %s defines %q more than once", path, user.ID)
		}
		seen[user.ID] = true
		if user.Groups == nil {
			user.Groups = []string{}
		}
		user.Provider = ProviderStatic
	}

	return &Static{users: file.Users}, nil
}

func (s *Static) Name() string {
	return ProviderStatic
}

func (s *Static) Users() []Principal {
	return append([]Principal(nil), s.users...)
}

func (s *Static) Find(id string) (Principal, bool) {
	for _, user := range s.users {
		if user.ID == id {
			return user, true
		}
	}

	return Principal{}, false
}
