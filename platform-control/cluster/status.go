// Package cluster reads deployment status from the Kubernetes cluster. The
// platform never writes to the cluster; adapters implement the read-only
// StatusReader port.
package cluster

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.laravel.com/config"
)

// KustomizationStatus is a Flux Kustomization's readiness.
type KustomizationStatus struct {
	Name                string
	Ready               bool
	Reason              string
	Message             string
	LastAppliedRevision string
	ObservedAt          *time.Time
}

// ServiceStatus is a Knative Service's readiness.
type ServiceStatus struct {
	Name                string
	Ready               bool
	URL                 string
	LatestReadyRevision string
	Reason              string
	Message             string
}

// StatusReader reads Flux and Knative status. Missing objects are reported as
// not-ready entries, never as errors.
type StatusReader interface {
	Kustomizations(ctx context.Context, names []string) (map[string]KustomizationStatus, error)
	Services(ctx context.Context, namespace string) ([]ServiceStatus, error)
}

// Config holds the cluster connection settings.
type Config struct {
	Kubeconfig string
	Context    string
	InCluster  bool
}

// ConfigFromEnv reads the cluster settings from the application environment.
func ConfigFromEnv(env *config.Env) Config {
	kubeconfig := env.String("CLUSTER_KUBECONFIG", "~/.kube/config")
	if strings.HasPrefix(kubeconfig, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			kubeconfig = filepath.Join(home, kubeconfig[2:])
		}
	}

	return Config{
		Kubeconfig: kubeconfig,
		Context:    env.String("CLUSTER_KUBECONTEXT", "kind-dev-platform"),
		InCluster:  env.Bool("CLUSTER_IN_CLUSTER", false),
	}
}

// New builds a StatusReader for cfg. The connection is made lazily so the
// control plane still starts when the cluster is unavailable.
func New(cfg Config) StatusReader {
	return &kubeReader{config: cfg}
}
