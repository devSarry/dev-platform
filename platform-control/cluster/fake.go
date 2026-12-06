package cluster

import (
	"context"
	"sync"
)

// Fake is an in-memory StatusReader for tests.
type Fake struct {
	// KustomizationStatuses maps a Kustomization name to its status.
	KustomizationStatuses map[string]KustomizationStatus
	// ServiceStatuses maps a namespace to its Knative Services.
	ServiceStatuses map[string][]ServiceStatus
	// JobStatuses maps a namespace to its command Jobs.
	JobStatuses map[string][]JobStatus
	// ReconcileCalls records the Kustomizations asked to reconcile.
	ReconcileCalls []string
	// ReconcileErr makes RequestReconcile fail.
	ReconcileErr error
	// Err makes reads fail.
	Err error

	mutex sync.Mutex
}

// NewFake builds an empty fake reader.
func NewFake() *Fake {
	return &Fake{
		KustomizationStatuses: map[string]KustomizationStatus{},
		ServiceStatuses:       map[string][]ServiceStatus{},
		JobStatuses:           map[string][]JobStatus{},
	}
}

// Kustomizations returns the configured status for each name.
func (f *Fake) Kustomizations(ctx context.Context, names []string) (map[string]KustomizationStatus, error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	if f.Err != nil {
		return nil, f.Err
	}

	statuses := make(map[string]KustomizationStatus, len(names))
	for _, name := range names {
		status, ok := f.KustomizationStatuses[name]
		if !ok {
			status = KustomizationStatus{Name: name}
		}
		statuses[name] = status
	}

	return statuses, nil
}

// Services returns the configured services for namespace.
func (f *Fake) Services(ctx context.Context, namespace string) ([]ServiceStatus, error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	if f.Err != nil {
		return nil, f.Err
	}

	return append([]ServiceStatus(nil), f.ServiceStatuses[namespace]...), nil
}

// Jobs returns the configured command Jobs for namespace.
func (f *Fake) Jobs(ctx context.Context, namespace, selector string) ([]JobStatus, error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	if f.Err != nil {
		return nil, f.Err
	}

	return append([]JobStatus(nil), f.JobStatuses[namespace]...), nil
}

// RequestReconcile records the Kustomization and returns the configured error.
func (f *Fake) RequestReconcile(ctx context.Context, kustomization string) error {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	if f.ReconcileErr != nil {
		return f.ReconcileErr
	}
	f.ReconcileCalls = append(f.ReconcileCalls, kustomization)

	return nil
}
