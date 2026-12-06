package provisioning

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// emulatorBuckets provisions a bucket per environment on fake-gcs-server,
// standing in for one GCS bucket per tier.
type emulatorBuckets struct {
	config Config
	client *http.Client
}

// NewLocalBucket builds the fake-gcs-server adapter.
func NewLocalBucket(config Config) Provisioner {
	return &emulatorBuckets{
		config: config,
		client: &http.Client{Timeout: 15 * time.Second},
	}
}

// Provision creates the environment's bucket when it is missing.
func (b *emulatorBuckets) Provision(ctx context.Context, request Request) (Provisioned, error) {
	namespace, err := request.namespace()
	if err != nil {
		return Provisioned{}, err
	}

	name, err := bucketName(namespace)
	if err != nil {
		return Provisioned{}, err
	}

	if err := b.ensureBucket(ctx, name); err != nil {
		return Provisioned{}, err
	}

	return Provisioned{
		Env: map[string]string{
			"STORAGE_BUCKET":        name,
			"STORAGE_EMULATOR_HOST": strings.TrimRight(b.config.GCSHost, "/"),
			"GOOGLE_CLOUD_PROJECT":  b.config.GCSProject,
		},
		Secrets: map[string]string{},
		Summary: map[string]string{
			"Provider": "fake-gcs-server (local)",
			"Bucket":   name,
			"Endpoint": strings.TrimRight(b.config.GCSHost, "/"),
		},
	}, nil
}

// Rotate re-runs provisioning. Local buckets have no credentials to rotate.
func (b *emulatorBuckets) Rotate(ctx context.Context, request Request) (Provisioned, error) {
	return b.Provision(ctx, request)
}

// Deprovision deletes the bucket's objects, then the bucket itself.
func (b *emulatorBuckets) Deprovision(ctx context.Context, request Request) error {
	namespace, err := request.namespace()
	if err != nil {
		return err
	}

	name, err := bucketName(namespace)
	if err != nil {
		return err
	}

	objects, err := b.objects(ctx, name)
	if err != nil {
		return err
	}
	for _, object := range objects {
		if err := b.delete(ctx, "/storage/v1/b/"+name+"/o/"+url.PathEscape(object), nil); err != nil {
			return fmt.Errorf("provisioning: delete object %s/%s: %w", name, object, err)
		}
	}

	if err := b.delete(ctx, "/storage/v1/b/"+name, nil); err != nil {
		return fmt.Errorf("provisioning: delete bucket %s: %w", name, err)
	}

	return nil
}

func (b *emulatorBuckets) ensureBucket(ctx context.Context, name string) error {
	status, _, err := b.request(ctx, http.MethodGet, "/storage/v1/b/"+name, nil)
	if err != nil {
		return fmt.Errorf("provisioning: inspect bucket %s: %w", name, err)
	}
	if status == http.StatusOK {
		return nil
	}
	if status != http.StatusNotFound {
		return fmt.Errorf("provisioning: inspect bucket %s: unexpected status %d", name, status)
	}

	body, err := json.Marshal(map[string]string{"name": name})
	if err != nil {
		return fmt.Errorf("provisioning: encode bucket request: %w", err)
	}

	query := url.Values{"project": {b.config.GCSProject}}
	status, payload, err := b.request(ctx, http.MethodPost, "/storage/v1/b?"+query.Encode(), bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("provisioning: create bucket %s: %w", name, err)
	}
	if status != http.StatusOK && status != http.StatusCreated && status != http.StatusConflict {
		return fmt.Errorf("provisioning: create bucket %s: status %d: %s", name, status, truncate(payload, 200))
	}

	return nil
}

func (b *emulatorBuckets) objects(ctx context.Context, name string) ([]string, error) {
	var objects []string
	pageToken := ""

	for {
		query := url.Values{"maxResults": {"1000"}}
		if pageToken != "" {
			query.Set("pageToken", pageToken)
		}

		status, payload, err := b.request(ctx, http.MethodGet, "/storage/v1/b/"+name+"/o?"+query.Encode(), nil)
		if err != nil {
			return nil, fmt.Errorf("provisioning: list objects in %s: %w", name, err)
		}
		if status == http.StatusNotFound {
			return nil, nil
		}
		if status != http.StatusOK {
			return nil, fmt.Errorf("provisioning: list objects in %s: status %d", name, status)
		}

		var page struct {
			Items []struct {
				Name string `json:"name"`
			} `json:"items"`
			NextPageToken string `json:"nextPageToken"`
		}
		if err := json.Unmarshal(payload, &page); err != nil {
			return nil, fmt.Errorf("provisioning: decode objects in %s: %w", name, err)
		}

		for _, object := range page.Items {
			objects = append(objects, object.Name)
		}
		if page.NextPageToken == "" {
			return objects, nil
		}
		pageToken = page.NextPageToken
	}
}

func (b *emulatorBuckets) delete(ctx context.Context, path string, body io.Reader) error {
	status, payload, err := b.request(ctx, http.MethodDelete, path, body)
	if err != nil {
		return err
	}
	if status == http.StatusNotFound || status == http.StatusNoContent || status == http.StatusOK {
		return nil
	}

	return fmt.Errorf("status %d: %s", status, truncate(payload, 200))
}

func (b *emulatorBuckets) request(ctx context.Context, method, path string, body io.Reader) (int, []byte, error) {
	address := strings.TrimRight(b.config.GCSURL, "/") + path
	httpRequest, err := http.NewRequestWithContext(ctx, method, address, body)
	if err != nil {
		return 0, nil, err
	}
	if body != nil {
		httpRequest.Header.Set("Content-Type", "application/json")
	}

	response, err := b.client.Do(httpRequest)
	if err != nil {
		return 0, nil, err
	}
	defer response.Body.Close()

	payload, err := io.ReadAll(response.Body)
	if err != nil {
		return 0, nil, err
	}

	return response.StatusCode, payload, nil
}

func truncate(payload []byte, limit int) string {
	if len(payload) <= limit {
		return string(payload)
	}

	return string(payload[:limit])
}
