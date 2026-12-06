// Package cluster reads deployment and command status from the Kubernetes
// cluster. It never applies workloads: the one write is a Flux reconcile
// annotation on objects the platform's GitOps flow already produced.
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

// JobStatus is one Kubernetes Job's progress.
type JobStatus struct {
	Name           string
	CommandRun     string
	Active         bool
	Succeeded      bool
	Failed         bool
	StartTime      *time.Time
	CompletionTime *time.Time
	ExitCode       *int
}

// StatusReader reads Flux, Knative and Job status. Missing objects are reported
// as not-ready entries, never as errors.
type StatusReader interface {
	Kustomizations(ctx context.Context, names []string) (map[string]KustomizationStatus, error)
	Services(ctx context.Context, namespace string) ([]ServiceStatus, error)
	Jobs(ctx context.Context, namespace, selector string) ([]JobStatus, error)
	// RequestReconcile asks Flux to apply the latest commit now. It writes only
	// the documented reconcile.fluxcd.io/requestedAt annotation on the
	// GitRepository and Kustomization, never a workload.
	RequestReconcile(ctx context.Context, kustomization string) error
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
