// Package images resolves container image references to the digest the
// platform pins in Git. Adapters implement Registry; callers depend only on
// this port.
package images

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/config"

	"app/renderer"
)

// Registry resolves an image reference such as repo:tag or repo@sha256:... to
// a repository and digest.
type Registry interface {
	Resolve(ctx context.Context, ref string) (renderer.Image, error)
}

// ErrInvalidReference reports a reference that cannot be parsed or that names
// a different registry than the one configured for the platform.
var ErrInvalidReference = errors.New("invalid image reference")

// Config holds the settings for the image registry adapter.
type Config struct {
	Provider string
	URL      string
	Host     string
}

// ConfigFromEnv reads the image registry settings from the application
// environment.
func ConfigFromEnv(env *config.Env) Config {
	return Config{
		Provider: env.String("IMAGE_REGISTRY", "oci"),
		URL:      env.String("IMAGE_REGISTRY_URL", "http://127.0.0.1:5001"),
		Host:     env.String("IMAGE_REGISTRY_HOST", "localhost:5001"),
	}
}

// New builds the registry adapter selected by cfg.Provider.
func New(cfg Config) (Registry, error) {
	switch strings.ToLower(cfg.Provider) {
	case "", "oci":
		return NewOCI(cfg.URL, cfg.Host), nil
	default:
		return nil, fmt.Errorf("images: unsupported IMAGE_REGISTRY %q", cfg.Provider)
	}
}

// Reference is a parsed image reference.
type Reference struct {
	Host       string
	Repository string
	Tag        string
	Digest     string
}

// ParseReference parses ref and requires its registry host to match host. A
// reference without a host is assumed to belong to host.
func ParseReference(ref, host string) (Reference, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return Reference{}, fmt.Errorf("%w: image is required", ErrInvalidReference)
	}

	name, digest, hasDigest := strings.Cut(ref, "@")
	if hasDigest && !strings.HasPrefix(digest, "sha256:") {
		return Reference{}, fmt.Errorf("%w: %s must use a sha256 digest", ErrInvalidReference, ref)
	}

	refHost, repository, tag := splitHost(name)
	if refHost != "" && refHost != host {
		return Reference{}, fmt.Errorf("%w: image must come from %s", ErrInvalidReference, host)
	}
	if repository == "" {
		return Reference{}, fmt.Errorf("%w: %s has no repository", ErrInvalidReference, ref)
	}
	if !hasDigest && tag == "" {
		tag = "latest"
	}

	return Reference{
		Host:       host,
		Repository: host + "/" + repository,
		Tag:        tag,
		Digest:     digest,
	}, nil
}

func splitHost(name string) (host, repository, tag string) {
	first, rest, found := strings.Cut(name, "/")
	if found && (strings.ContainsAny(first, ".:") || first == "localhost") {
		host = first
		name = rest
	}

	if index := strings.LastIndex(name, ":"); index > strings.LastIndex(name, "/") {
		tag = name[index+1:]
		name = name[:index]
	}

	return host, name, tag
}

// Fake is an in-memory Registry for tests.
type Fake struct {
	// Digests maps a full reference to the digest Resolve returns.
	Digests map[string]string
	// Err makes Resolve fail for every reference.
	Err error
	// Calls records each resolved reference.
	Calls []string
}

// NewFake builds an empty fake registry.
func NewFake() *Fake {
	return &Fake{Digests: map[string]string{}}
}

// Resolve returns the configured digest for ref.
func (f *Fake) Resolve(ctx context.Context, ref string) (renderer.Image, error) {
	f.Calls = append(f.Calls, ref)
	if f.Err != nil {
		return renderer.Image{}, f.Err
	}

	digest, ok := f.Digests[ref]
	if !ok {
		return renderer.Image{}, fmt.Errorf("%w: %s is not in the fake registry", ErrInvalidReference, ref)
	}

	repository := ref
	if index := strings.LastIndex(ref, "@"); index > 0 {
		repository = ref[:index]
	} else if index := strings.LastIndex(ref, ":"); index > strings.LastIndex(ref, "/") {
		repository = ref[:index]
	}

	return renderer.Image{Repository: repository, Digest: digest}, nil
}
