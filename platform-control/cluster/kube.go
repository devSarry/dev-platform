package cluster

import (
	"context"
	"fmt"
	"sync"
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

const reconcileAnnotation = "reconcile.fluxcd.io/requestedAt"

var (
	kustomizationResource = schema.GroupVersionResource{
		Group: "kustomize.toolkit.fluxcd.io", Version: "v1", Resource: "kustomizations",
	}
	gitRepositoryResource = schema.GroupVersionResource{
		Group: "source.toolkit.fluxcd.io", Version: "v1", Resource: "gitrepositories",
	}
	serviceResource = schema.GroupVersionResource{
		Group: "serving.knative.dev", Version: "v1", Resource: "services",
	}
	jobResource = schema.GroupVersionResource{
		Group: "batch", Version: "v1", Resource: "jobs",
	}
	podResource = schema.GroupVersionResource{
		Version: "v1", Resource: "pods",
	}
)

type kubeReader struct {
	config Config

	once   sync.Once
	client dynamic.Interface
	err    error
}

func (k *kubeReader) Kustomizations(ctx context.Context, names []string) (map[string]KustomizationStatus, error) {
	client, err := k.dynamic()
	if err != nil {
		return nil, err
	}

	statuses := make(map[string]KustomizationStatus, len(names))
	for _, name := range names {
		status := KustomizationStatus{Name: name}
		object, err := client.Resource(kustomizationResource).
			Namespace("flux-system").
			Get(ctx, name, metav1.GetOptions{})
		switch {
		case apierrors.IsNotFound(err):
			statuses[name] = status
			continue
		case err != nil:
			return nil, err
		}

		status.Ready, status.Reason, status.Message, status.ObservedAt = readyCondition(object.Object)
		status.LastAppliedRevision = nestedString(object.Object, "status", "lastAppliedRevision")
		statuses[name] = status
	}

	return statuses, nil
}

func (k *kubeReader) Services(ctx context.Context, namespace string) ([]ServiceStatus, error) {
	client, err := k.dynamic()
	if err != nil {
		return nil, err
	}

	list, err := client.Resource(serviceResource).Namespace(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		if apierrors.IsNotFound(err) {
			return []ServiceStatus{}, nil
		}

		return nil, err
	}

	statuses := make([]ServiceStatus, 0, len(list.Items))
	for _, item := range list.Items {
		status := ServiceStatus{Name: item.GetName()}
		status.Ready, status.Reason, status.Message, _ = readyCondition(item.Object)
		status.URL = nestedString(item.Object, "status", "url")
		status.LatestReadyRevision = nestedString(item.Object, "status", "latestReadyRevisionName")
		statuses = append(statuses, status)
	}

	return statuses, nil
}

func (k *kubeReader) Jobs(ctx context.Context, namespace, selector string) ([]JobStatus, error) {
	client, err := k.dynamic()
	if err != nil {
		return nil, err
	}

	jobs, err := client.Resource(jobResource).Namespace(namespace).List(ctx, metav1.ListOptions{LabelSelector: selector})
	if err != nil {
		if apierrors.IsNotFound(err) {
			return []JobStatus{}, nil
		}

		return nil, err
	}
	pods, err := client.Resource(podResource).Namespace(namespace).List(ctx, metav1.ListOptions{LabelSelector: selector})
	if err != nil && !apierrors.IsNotFound(err) {
		return nil, err
	}

	statuses := make([]JobStatus, 0, len(jobs.Items))
	for _, item := range jobs.Items {
		status := JobStatus{
			Name:           item.GetName(),
			CommandRun:     item.GetLabels()["platform.example.com/command-run"],
			StartTime:      nestedTime(item.Object, "status", "startTime"),
			CompletionTime: nestedTime(item.Object, "status", "completionTime"),
		}
		active := nestedInt(item.Object, "status", "active")
		succeeded := nestedInt(item.Object, "status", "succeeded")
		failed := nestedInt(item.Object, "status", "failed")
		status.Active = active > 0 || (succeeded == 0 && failed == 0)
		status.Succeeded = succeeded > 0
		status.Failed = failed > 0

		if pods != nil {
			for _, pod := range pods.Items {
				if pod.GetLabels()["job-name"] != item.GetName() {
					continue
				}
				if exit := containerExitCode(pod.Object); exit != nil {
					status.ExitCode = exit
				}
			}
		}

		statuses = append(statuses, status)
	}

	return statuses, nil
}

// RequestReconcile triggers an immediate Flux apply. Flux documents on-demand
// reconciliation as this annotation on the GitRepository and Kustomization;
// it is a metadata write on Flux objects, not a workload apply.
func (k *kubeReader) RequestReconcile(ctx context.Context, kustomization string) error {
	client, err := k.dynamic()
	if err != nil {
		return err
	}

	object, err := client.Resource(kustomizationResource).
		Namespace("flux-system").
		Get(ctx, kustomization, metav1.GetOptions{})
	if err != nil {
		return fmt.Errorf("cluster: read Kustomization %q: %w", kustomization, err)
	}
	repository := nestedString(object.Object, "spec", "sourceRef", "name")
	if repository == "" {
		return fmt.Errorf("cluster: Kustomization %q has no sourceRef", kustomization)
	}

	requestedAt := time.Now().UTC().Format(time.RFC3339Nano)
	patch := []byte(fmt.Sprintf(`{"metadata":{"annotations":{%q:%q}}}`, reconcileAnnotation, requestedAt))
	for _, target := range []struct {
		resource schema.GroupVersionResource
		name     string
	}{
		{resource: gitRepositoryResource, name: repository},
		{resource: kustomizationResource, name: kustomization},
	} {
		if _, err := client.Resource(target.resource).
			Namespace("flux-system").
			Patch(ctx, target.name, types.MergePatchType, patch, metav1.PatchOptions{}); err != nil {
			return fmt.Errorf("cluster: request reconcile for %q: %w", target.name, err)
		}
	}

	return nil
}

func (k *kubeReader) dynamic() (dynamic.Interface, error) {
	k.once.Do(func() {
		restConfig, err := k.restConfig()
		if err != nil {
			k.err = err
			return
		}

		k.client, k.err = dynamic.NewForConfig(restConfig)
	})

	return k.client, k.err
}

func (k *kubeReader) restConfig() (*rest.Config, error) {
	return k.config.RESTConfig()
}

// RESTConfig builds the Kubernetes client configuration the read-only adapters
// use.
func (c Config) RESTConfig() (*rest.Config, error) {
	if c.InCluster {
		return rest.InClusterConfig()
	}

	rules := clientcmd.NewDefaultClientConfigLoadingRules()
	if c.Kubeconfig != "" {
		rules.ExplicitPath = c.Kubeconfig
	}
	overrides := &clientcmd.ConfigOverrides{CurrentContext: c.Context}

	return clientcmd.NewNonInteractiveDeferredLoadingClientConfig(rules, overrides).ClientConfig()
}

func readyCondition(object map[string]any) (bool, string, string, *time.Time) {
	conditions, _, _ := unstructured.NestedSlice(object, "status", "conditions")
	for _, condition := range conditions {
		entry, ok := condition.(map[string]any)
		if !ok || entry["type"] != "Ready" {
			continue
		}

		ready := entry["status"] == "True"
		reason, _ := entry["reason"].(string)
		message, _ := entry["message"].(string)
		var observedAt *time.Time
		if text, ok := entry["lastTransitionTime"].(string); ok {
			if parsed, err := time.Parse(time.RFC3339, text); err == nil {
				observedAt = &parsed
			}
		}

		return ready, reason, message, observedAt
	}

	return false, "", "", nil
}

func nestedString(object map[string]any, fields ...string) string {
	value, _, _ := unstructured.NestedString(object, fields...)

	return value
}

func nestedInt(object map[string]any, fields ...string) int64 {
	value, _, _ := unstructured.NestedInt64(object, fields...)

	return value
}

func nestedTime(object map[string]any, fields ...string) *time.Time {
	text := nestedString(object, fields...)
	if text == "" {
		return nil
	}
	parsed, err := time.Parse(time.RFC3339, text)
	if err != nil {
		return nil
	}

	return &parsed
}

func containerExitCode(pod map[string]any) *int {
	statuses, _, _ := unstructured.NestedSlice(pod, "status", "containerStatuses")
	for _, entry := range statuses {
		container, ok := entry.(map[string]any)
		if !ok {
			continue
		}
		code, found, _ := unstructured.NestedInt64(container, "state", "terminated", "exitCode")
		if found {
			exit := int(code)

			return &exit
		}
	}

	return nil
}
