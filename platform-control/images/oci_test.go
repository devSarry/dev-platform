package images_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"app/images"
)

const digest = "sha256:61531b862b6af1f59b66b4cbbddbc854d4886cf1477d2cb5fa1192938494224e"

func TestOCIResolvesTagToDigest(t *testing.T) {
	var requests int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if r.Method != http.MethodHead {
			t.Errorf("method is %s, want HEAD", r.Method)
		}
		if r.URL.Path != "/v2/sample/payments-api/manifests/7df7c95" {
			t.Errorf("path is %s", r.URL.Path)
		}
		if accept := r.Header.Get("Accept"); !strings.Contains(accept, "vnd.oci.image.manifest.v1+json") {
			t.Errorf("Accept is %q", accept)
		}
		w.Header().Set("Docker-Content-Digest", digest)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	image, err := images.NewOCI(server.URL, "localhost:5001").Resolve(context.Background(), "localhost:5001/sample/payments-api:7df7c95")
	if err != nil {
		t.Fatal(err)
	}
	if image.Repository != "localhost:5001/sample/payments-api" {
		t.Errorf("repository is %q", image.Repository)
	}
	if image.Digest != digest {
		t.Errorf("digest is %q", image.Digest)
	}
	if requests != 1 {
		t.Errorf("made %d requests", requests)
	}
}

func TestOCIPassesDigestReferencesThrough(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("digest references must not hit the registry")
	}))
	defer server.Close()

	ref := "localhost:5001/sample/payments-api@" + digest
	image, err := images.NewOCI(server.URL, "localhost:5001").Resolve(context.Background(), ref)
	if err != nil {
		t.Fatal(err)
	}
	if image.Digest != digest || image.Repository != "localhost:5001/sample/payments-api" {
		t.Fatalf("unexpected image %+v", image)
	}
}

func TestOCIRejectsAnotherRegistryHost(t *testing.T) {
	_, err := images.NewOCI("http://127.0.0.1:5001", "localhost:5001").
		Resolve(context.Background(), "ghcr.io/platform/payments-api:latest")
	if err == nil {
		t.Fatal("expected a host validation error")
	}
	if !errors.Is(err, images.ErrInvalidReference) {
		t.Fatalf("error is %v, want ErrInvalidReference", err)
	}
	if !strings.Contains(err.Error(), "image must come from localhost:5001") {
		t.Fatalf("unexpected message %q", err.Error())
	}
}

func TestOCIReportsMissingTags(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	defer server.Close()

	_, err := images.NewOCI(server.URL, "localhost:5001").
		Resolve(context.Background(), "localhost:5001/sample/payments-api:missing")
	if err == nil {
		t.Fatal("expected a not-found error")
	}
	if !errors.Is(err, images.ErrInvalidReference) {
		t.Fatalf("error is %v, want ErrInvalidReference", err)
	}
}
