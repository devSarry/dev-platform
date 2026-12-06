package secrets

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

const (
	managedByLabel      = "platform.example.com/managed-by"
	managedByValue      = "platform-control"
	updatedAtAnnotation = "platform.example.com/updated-at"
)

type kubeStore struct {
	config Config

	once   sync.Once
	client kubernetes.Interface
	err    error
}

func newKube(cfg Config) *kubeStore {
	return &kubeStore{config: cfg}
}

// newKubeWithClient builds a store around an existing clientset, which tests
// and callers that already own a client use.
func newKubeWithClient(cfg Config, client kubernetes.Interface) *kubeStore {
	store := newKube(cfg)
	store.client = client
	store.once.Do(func() {})

	return store
}

func (s *kubeStore) Put(ctx context.Context, key string, values map[string]string) error {
	if len(values) == 0 {
		return nil
	}

	client, err := s.clientset()
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	secret, err := client.CoreV1().Secrets(s.config.Namespace).Get(ctx, key, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		data := make(map[string][]byte, len(values))
		times := make(map[string]time.Time, len(values))
		for name, value := range values {
			data[name] = []byte(value)
			times[name] = now
		}

		_, err = client.CoreV1().Secrets(s.config.Namespace).Create(ctx, &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{
				Name:        key,
				Namespace:   s.config.Namespace,
				Labels:      map[string]string{managedByLabel: managedByValue},
				Annotations: map[string]string{updatedAtAnnotation: encodeTimes(times)},
			},
			Data: data,
			Type: corev1.SecretTypeOpaque,
		}, metav1.CreateOptions{})

		return err
	}
	if err != nil {
		return err
	}

	if secret.Data == nil {
		secret.Data = map[string][]byte{}
	}
	if secret.Labels == nil {
		secret.Labels = map[string]string{}
	}
	if secret.Annotations == nil {
		secret.Annotations = map[string]string{}
	}
	secret.Labels[managedByLabel] = managedByValue

	times := decodeTimes(secret.Annotations[updatedAtAnnotation])
	for name, value := range values {
		secret.Data[name] = []byte(value)
		times[name] = now
	}
	secret.Annotations[updatedAtAnnotation] = encodeTimes(times)

	_, err = client.CoreV1().Secrets(s.config.Namespace).Update(ctx, secret, metav1.UpdateOptions{})

	return err
}

func (s *kubeStore) Delete(ctx context.Context, key string, names ...string) error {
	if len(names) == 0 {
		return nil
	}

	client, err := s.clientset()
	if err != nil {
		return err
	}

	secret, err := client.CoreV1().Secrets(s.config.Namespace).Get(ctx, key, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}

	times := decodeTimes(secret.Annotations[updatedAtAnnotation])
	for _, name := range names {
		delete(secret.Data, name)
		delete(times, name)
	}

	if len(secret.Data) == 0 {
		err = client.CoreV1().Secrets(s.config.Namespace).Delete(ctx, key, metav1.DeleteOptions{})
		if apierrors.IsNotFound(err) {
			return nil
		}

		return err
	}

	if secret.Annotations == nil {
		secret.Annotations = map[string]string{}
	}
	secret.Annotations[updatedAtAnnotation] = encodeTimes(times)
	_, err = client.CoreV1().Secrets(s.config.Namespace).Update(ctx, secret, metav1.UpdateOptions{})

	return err
}

func (s *kubeStore) Names(ctx context.Context, key string) (map[string]time.Time, error) {
	client, err := s.clientset()
	if err != nil {
		return nil, err
	}

	secret, err := client.CoreV1().Secrets(s.config.Namespace).Get(ctx, key, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		return map[string]time.Time{}, nil
	}
	if err != nil {
		return nil, err
	}

	times := decodeTimes(secret.Annotations[updatedAtAnnotation])
	names := make(map[string]time.Time, len(secret.Data))
	for name := range secret.Data {
		updated, ok := times[name]
		if !ok {
			updated = secret.CreationTimestamp.Time
		}
		names[name] = updated
	}

	return names, nil
}

func (s *kubeStore) Value(ctx context.Context, key, name string) (string, bool, error) {
	client, err := s.clientset()
	if err != nil {
		return "", false, err
	}

	secret, err := client.CoreV1().Secrets(s.config.Namespace).Get(ctx, key, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}

	value, ok := secret.Data[name]

	return string(value), ok, nil
}

func (s *kubeStore) clientset() (kubernetes.Interface, error) {
	s.once.Do(func() {
		restConfig, err := s.restConfig()
		if err != nil {
			s.err = err
			return
		}

		s.client, s.err = kubernetes.NewForConfig(restConfig)
	})

	return s.client, s.err
}

func (s *kubeStore) restConfig() (*rest.Config, error) {
	if s.config.InCluster {
		return rest.InClusterConfig()
	}

	rules := clientcmd.NewDefaultClientConfigLoadingRules()
	if s.config.Kubeconfig != "" {
		rules.ExplicitPath = s.config.Kubeconfig
	}
	overrides := &clientcmd.ConfigOverrides{CurrentContext: s.config.Context}

	return clientcmd.NewNonInteractiveDeferredLoadingClientConfig(rules, overrides).ClientConfig()
}

func encodeTimes(times map[string]time.Time) string {
	encoded := make(map[string]string, len(times))
	for name, updated := range times {
		encoded[name] = updated.UTC().Format(time.RFC3339Nano)
	}

	content, err := json.Marshal(encoded)
	if err != nil {
		return "{}"
	}

	return string(content)
}

func decodeTimes(value string) map[string]time.Time {
	decoded := map[string]string{}
	if err := json.Unmarshal([]byte(value), &decoded); err != nil {
		return map[string]time.Time{}
	}

	times := make(map[string]time.Time, len(decoded))
	for name, text := range decoded {
		if parsed, err := time.Parse(time.RFC3339Nano, text); err == nil {
			times[name] = parsed
		}
	}

	return times
}
