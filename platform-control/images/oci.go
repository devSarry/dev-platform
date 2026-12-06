package images

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"app/renderer"
)

const manifestAccept = "application/vnd.oci.image.index.v1+json, application/vnd.oci.image.manifest.v1+json, application/vnd.docker.distribution.manifest.list.v2+json, application/vnd.docker.distribution.manifest.v2+json"

// OCI resolves tags through an OCI distribution v2 registry.
type OCI struct {
	base   string
	host   string
	client *http.Client
}

// NewOCI builds a registry client for the distribution API at base and the
// image host used inside the cluster.
func NewOCI(base, host string) *OCI {
	return &OCI{
		base:   strings.TrimRight(base, "/"),
		host:   host,
		client: &http.Client{Timeout: 15 * time.Second},
	}
}

// Resolve returns the digest for ref. Digest references pass through without a
// registry request.
func (o *OCI) Resolve(ctx context.Context, ref string) (renderer.Image, error) {
	reference, err := ParseReference(ref, o.host)
	if err != nil {
		return renderer.Image{}, err
	}

	image := renderer.Image{Repository: reference.Repository, Digest: reference.Digest}
	if reference.Digest != "" {
		return image, nil
	}

	digest, err := o.manifestDigest(ctx, reference)
	if err != nil {
		return renderer.Image{}, err
	}
	image.Digest = digest

	return image, nil
}

func (o *OCI) manifestDigest(ctx context.Context, reference Reference) (string, error) {
	repository := strings.TrimPrefix(reference.Repository, reference.Host+"/")
	address := o.base + "/v2/" + repository + "/manifests/" + reference.Tag

	digest, status, err := o.head(ctx, address)
	if err != nil {
		return "", err
	}
	if status == http.StatusMethodNotAllowed {
		digest, status, err = o.get(ctx, address)
		if err != nil {
			return "", err
		}
	}

	switch status {
	case http.StatusOK:
		if digest == "" {
			return "", fmt.Errorf("images: registry did not return a digest for %s", reference.Repository+":"+reference.Tag)
		}

		return digest, nil
	case http.StatusNotFound:
		return "", fmt.Errorf("%w: %s:%s was not found in %s", ErrInvalidReference, reference.Repository, reference.Tag, reference.Host)
	default:
		return "", fmt.Errorf("images: registry returned %d for %s:%s", status, reference.Repository, reference.Tag)
	}
}

func (o *OCI) head(ctx context.Context, address string) (string, int, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodHead, address, nil)
	if err != nil {
		return "", 0, err
	}
	request.Header.Set("Accept", manifestAccept)

	response, err := o.client.Do(request)
	if err != nil {
		return "", 0, fmt.Errorf("images: resolve digest: %w", err)
	}
	defer response.Body.Close()

	return response.Header.Get("Docker-Content-Digest"), response.StatusCode, nil
}

func (o *OCI) get(ctx context.Context, address string) (string, int, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return "", 0, err
	}
	request.Header.Set("Accept", manifestAccept)

	response, err := o.client.Do(request)
	if err != nil {
		return "", 0, fmt.Errorf("images: resolve digest: %w", err)
	}
	defer response.Body.Close()

	return response.Header.Get("Docker-Content-Digest"), response.StatusCode, nil
}
