package provisioning

import (
	"bytes"
	"context"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite the golden files")

func gcpConfig() Config {
	return Config{
		CloudSQLInstance:   "shared-nonprod",
		CloudSQLProject:    "dev-platform-sandbox",
		CloudSQLPrivateIP:  "10.20.0.3",
		CloudSQLRegion:     "europe-west1",
		CloudSQLProdTier:   "db-custom-2-7680",
		MemorystoreProject: "dev-platform-sandbox",
		MemorystoreRegion:  "europe-west1",
		MemorystoreZone:    "europe-west1-b",
		MemorystoreVersion: "REDIS_7_2",
		MemorystoreSizeGB:  1,
		MemorystoreHost:    "memorystore.internal",
		GCPProject:         "dev-platform-sandbox",
		GCSLocation:        "EU",
	}
}

func gcpRequest(environment, tier string) Request {
	return Request{
		Tenant:      "payments",
		App:         "payments-api",
		Environment: environment,
		Namespace:   "payments-api-" + environment,
		Tier:        tier,
	}
}

func TestCloudSQLManifests(t *testing.T) {
	provisioner := NewCloudSQL(gcpConfig())
	request := gcpRequest("dev", "dev")

	provisioned, err := provisioner.Provision(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}

	assertGolden(t, "cloudsql-database.yaml", provisioned.Manifests[manifestPath(request, "payments-api-dev", Database)])
	if len(provisioned.Secrets["DB_PASSWORD"]) != 64 {
		t.Fatalf("password length = %d", len(provisioned.Secrets["DB_PASSWORD"]))
	}
	if provisioned.Env["DB_HOST"] != "10.20.0.3" || provisioned.Env["DB_DATABASE"] != "payments_api_dev" {
		t.Fatalf("env = %v", provisioned.Env)
	}
	if provisioned.Summary["Instance"] != "shared-nonprod" {
		t.Fatalf("summary = %v", provisioned.Summary)
	}
}

func TestCloudSQLProdManifests(t *testing.T) {
	provisioner := NewCloudSQL(gcpConfig())
	request := gcpRequest("prod", "prod")

	provisioned, err := provisioner.Provision(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}

	assertGolden(t, "cloudsql-database-prod.yaml", provisioned.Manifests[manifestPath(request, "payments-api-prod", Database)])
	if provisioned.Summary["Instance"] != "payments-api-prod" {
		t.Fatalf("prod should get a dedicated instance: %v", provisioned.Summary)
	}
}

func TestMemorystoreManifests(t *testing.T) {
	provisioner := NewMemorystore(gcpConfig())
	request := gcpRequest("dev", "dev")

	provisioned, err := provisioner.Provision(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}

	assertGolden(t, "memorystore-cache.yaml", provisioned.Manifests[manifestPath(request, "payments-api-dev", Cache)])
	if provisioned.Env["CACHE_PREFIX"] != "payments-api-dev:" {
		t.Fatalf("env = %v", provisioned.Env)
	}
	if provisioned.Summary["Auth"] == "" {
		t.Fatalf("summary does not explain where the auth string comes from: %v", provisioned.Summary)
	}
}

func TestMemorystoreProdIsHA(t *testing.T) {
	provisioner := NewMemorystore(gcpConfig())
	provisioned, err := provisioner.Provision(context.Background(), gcpRequest("prod", "prod"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(provisioned.Manifests[manifestPath(gcpRequest("prod", "prod"), "payments-api-prod", Cache)], []byte("tier: STANDARD_HA")) {
		t.Fatal("prod Memorystore is not STANDARD_HA")
	}
}

func TestCloudBucketManifests(t *testing.T) {
	provisioner := NewCloudBucket(gcpConfig())
	request := gcpRequest("dev", "dev")

	provisioned, err := provisioner.Provision(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}

	assertGolden(t, "gcs-bucket.yaml", provisioned.Manifests[manifestPath(request, "payments-api-dev", Bucket)])
	if !strings.Contains(provisioned.Summary["Member"], "payments-api-dev@dev-platform-sandbox.iam.gserviceaccount.com") {
		t.Fatalf("member = %q", provisioned.Summary["Member"])
	}
}

func TestSMTPRelaySettings(t *testing.T) {
	cfg := gcpConfig()
	cfg.SMTPRelayHost = "smtp.example.com"
	cfg.SMTPRelayPort = "587"
	cfg.SMTPRelayUsername = "platform-smtp"
	cfg.SMTPRelayPassword = "relay-password"
	cfg.SMTPRelayDomain = "dev.local"

	provisioner := NewSMTPRelay(cfg)
	provisioned, err := provisioner.Provision(context.Background(), gcpRequest("dev", "dev"))
	if err != nil {
		t.Fatal(err)
	}

	if provisioned.Env["MAIL_HOST"] != "smtp.example.com" || provisioned.Env["MAIL_PORT"] != "587" || provisioned.Env["MAIL_ENCRYPTION"] != "tls" {
		t.Fatalf("env = %v", provisioned.Env)
	}
	if provisioned.Secrets["MAIL_USERNAME"] != "platform-smtp" || provisioned.Secrets["MAIL_PASSWORD"] != "relay-password" {
		t.Fatalf("secrets = %v", provisioned.Secrets)
	}
	if len(provisioned.Manifests) != 0 {
		t.Fatalf("smtp relay should not render manifests: %v", provisioned.Manifests)
	}
}

func TestSMTPRelayRequiresCredentials(t *testing.T) {
	provisioner := NewSMTPRelay(Config{SMTPRelayHost: "smtp.example.com"})
	if _, err := provisioner.Provision(context.Background(), gcpRequest("dev", "dev")); err == nil {
		t.Fatal("expected missing relay credentials to fail")
	}
}

func assertGolden(t *testing.T, name string, content []byte) {
	t.Helper()

	if len(content) == 0 {
		t.Fatalf("%s was not rendered", name)
	}

	path := filepath.Join("testdata", name)
	if *update {
		if err := os.WriteFile(path, content, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	expected, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(content, expected) {
		t.Fatalf("%s does not match the golden file:\n%s", name, content)
	}
}
