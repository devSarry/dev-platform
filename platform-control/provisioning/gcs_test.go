package provisioning

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestGSBucketsProvisionRotateDeprovision(t *testing.T) {
	cfg := testConfig()
	skipUnlessGCS(t, cfg)
	buckets := NewLocalBucket(cfg)
	ctx, cancel := probeContext()
	defer cancel()

	request := probeRequest("a")
	t.Cleanup(func() { buckets.Deprovision(context.Background(), request) })

	provisioned, err := buckets.Provision(ctx, request)
	if err != nil {
		t.Fatal(err)
	}
	bucket := provisioned.Env["STORAGE_BUCKET"]
	if provisioned.Env["STORAGE_EMULATOR_HOST"] != "http://gcs:4443" {
		t.Fatalf("emulator host = %q", provisioned.Env["STORAGE_EMULATOR_HOST"])
	}

	upload(t, cfg, bucket, "hello.txt", "hello")
	if body := download(t, cfg, bucket, "hello.txt"); body != "hello" {
		t.Fatalf("body = %q", body)
	}

	if _, err := buckets.Provision(ctx, request); err != nil {
		t.Fatalf("second Provision failed: %v", err)
	}
	if _, err := buckets.Rotate(ctx, request); err != nil {
		t.Fatalf("Rotate failed: %v", err)
	}
	if body := download(t, cfg, bucket, "hello.txt"); body != "hello" {
		t.Fatalf("Rotate lost data: %q", body)
	}

	if err := buckets.Deprovision(ctx, request); err != nil {
		t.Fatal(err)
	}
	if status := bucketStatus(t, cfg, bucket); status != http.StatusNotFound {
		t.Fatalf("bucket status after Deprovision = %d", status)
	}
	if status := objectStatus(t, cfg, bucket, "hello.txt"); status != http.StatusNotFound {
		t.Fatalf("object status after Deprovision = %d", status)
	}

	if err := buckets.Deprovision(ctx, request); err != nil {
		t.Fatalf("Deprovision is not idempotent: %v", err)
	}
}

func TestGSBucketsAreNamedPerEnvironment(t *testing.T) {
	cfg := testConfig()
	skipUnlessGCS(t, cfg)
	buckets := NewLocalBucket(cfg)
	ctx, cancel := probeContext()
	defer cancel()

	first := probeRequest("a")
	second := probeRequest("b")
	t.Cleanup(func() {
		buckets.Deprovision(context.Background(), first)
		buckets.Deprovision(context.Background(), second)
	})

	firstProvisioned, err := buckets.Provision(ctx, first)
	if err != nil {
		t.Fatal(err)
	}
	secondProvisioned, err := buckets.Provision(ctx, second)
	if err != nil {
		t.Fatal(err)
	}

	// fake-gcs-server has no auth, so isolation is the distinct bucket name
	// that each environment's STORAGE_BUCKET points at; there is no IAM to test.
	if firstProvisioned.Env["STORAGE_BUCKET"] == secondProvisioned.Env["STORAGE_BUCKET"] {
		t.Fatal("environments share a bucket")
	}
	if !strings.HasPrefix(firstProvisioned.Env["STORAGE_BUCKET"], first.Namespace) {
		t.Fatalf("bucket = %q, want the environment namespace", firstProvisioned.Env["STORAGE_BUCKET"])
	}
}

func skipUnlessGCS(t *testing.T, cfg Config) {
	t.Helper()

	client := &http.Client{Timeout: 3 * time.Second}
	response, err := client.Get(strings.TrimRight(cfg.GCSURL, "/") + "/storage/v1/b")
	if err != nil {
		t.Skipf("fake-gcs-server is not reachable: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Skipf("fake-gcs-server returned %d", response.StatusCode)
	}
}

func upload(t *testing.T, cfg Config, bucket, name, body string) {
	t.Helper()

	address := strings.TrimRight(cfg.GCSURL, "/") + "/upload/storage/v1/b/" + bucket + "/o?uploadType=media&name=" + name
	response, err := http.Post(address, "text/plain", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("upload returned %d", response.StatusCode)
	}
}

func download(t *testing.T, cfg Config, bucket, name string) string {
	t.Helper()

	address := strings.TrimRight(cfg.GCSURL, "/") + "/storage/v1/b/" + bucket + "/o/" + name + "?alt=media"
	response, err := http.Get(address)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusOK {
		t.Fatalf("download returned %d: %s", response.StatusCode, body)
	}

	return string(body)
}

func bucketStatus(t *testing.T, cfg Config, bucket string) int {
	t.Helper()

	return status(t, strings.TrimRight(cfg.GCSURL, "/")+"/storage/v1/b/"+bucket)
}

func objectStatus(t *testing.T, cfg Config, bucket, name string) int {
	t.Helper()

	return status(t, strings.TrimRight(cfg.GCSURL, "/")+"/storage/v1/b/"+bucket+"/o/"+name)
}

func status(t *testing.T, address string) int {
	t.Helper()

	response, err := http.Get(address)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()

	return response.StatusCode
}
