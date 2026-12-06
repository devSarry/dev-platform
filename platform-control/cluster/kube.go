package cluster

import (
	"context"
	"sync"
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

var (
	kustomizationResource = schema.GroupVersionResource{
		Group: "kustomize.toolkit.fluxcd.io", Version: "v1", Resource: "kustomizations",
	}
	serviceResource = schema.GroupVersionResource{
		Group: "serving.knative.dev", Version: "v1", Resource: "services",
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
