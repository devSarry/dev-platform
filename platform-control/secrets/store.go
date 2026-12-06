// Package secrets stores secret values outside Git. The platform renders only
// secret names into the deploy repository; values live behind the Store port.
package secrets

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/config"

	"app/cluster"
)

// ErrNotImplemented is returned by adapters that are listed but not built yet.
var ErrNotImplemented = errors.New("secrets: provider is not implemented")

// Store sets, rotates and deletes secret values. Handlers never expose a
// value; only trusted adapters (such as the notifier) read one.
type Store interface {
	// Put merges the named values into the entry for key.
	Put(ctx context.Context, key string, values map[string]string) error
	// Delete removes the named values from the entry for key.
	Delete(ctx context.Context, key string, names ...string) error
	// Names reports which names have a value under key and when each was last
	// written. Values never appear here.
	Names(ctx context.Context, key string) (map[string]time.Time, error)
	// Value reads one value for an adapter that must use it, such as the
	// webhook URL a notifier posts to. It is never rendered or shown.
	Value(ctx context.Context, key, name string) (string, bool, error)
}

// Config holds the secret store connection settings.
type Config struct {
	Provider   string
	Namespace  string
	Kubeconfig string
	Context    string
	InCluster  bool
}

// ConfigFromEnv reads the secret store settings from the application
// environment. The Kubernetes adapter shares the cluster connection settings.
func ConfigFromEnv(env *config.Env) Config {
	kube := cluster.ConfigFromEnv(env)

	return Config{
		Provider:   env.String("SECRETS_PROVIDER", "kubernetes"),
		Namespace:  env.String("PLATFORM_SECRET_STORE_NAMESPACE", "platform-secret-store"),
		Kubeconfig: kube.Kubeconfig,
		Context:    kube.Context,
		InCluster:  kube.InCluster,
	}
}

// New selects the adapter for cfg. The local Kubernetes adapter is the stand-in
// for GCP Secret Manager.
func New(cfg Config) (Store, error) {
	switch cfg.Provider {
	case "", "kubernetes":
		return newKube(cfg), nil
	case "memory":
		return NewFake(), nil
	case "gcp-secret-manager":
		return gcpStore{}, nil
	default:
		return nil, errors.New("secrets: unsupported SECRETS_PROVIDER " + cfg.Provider)
	}
}
