package provisioning

import (
	"context"
	"errors"
	"strings"
	"testing"

	"go.laravel.com/config"
)

func TestNamespaceValidation(t *testing.T) {
	valid := []string{"payments-api-dev", "a1-b2-c3", "pr-12"}
	for _, namespace := range valid {
		if err := validateName(namespace, 63); err != nil {
			t.Errorf("validateName(%q) = %v, want nil", namespace, err)
		}
	}

	invalid := []string{"", "Payments-api-dev", "-payments", "payments-", "payments_api", "ab", strings.Repeat("a", 64)}
	for _, namespace := range invalid {
		if err := validateName(namespace, 63); err == nil {
			t.Errorf("validateName(%q) = nil, want an error", namespace)
		}
	}
}

func TestIdentifierReplacesHyphens(t *testing.T) {
	name, err := identifier("payments-api-dev")
	if err != nil {
		t.Fatal(err)
	}
	if name != "payments_api_dev" {
		t.Fatalf("identifier = %q", name)
	}

	if _, err := identifier(strings.Repeat("a", 63) + "-dev"); err == nil {
		t.Fatal("expected an identifier longer than 63 characters to fail")
	}
}

func TestBucketNames(t *testing.T) {
	if _, err := bucketName("payments-api-dev"); err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"ab", "-bucket", "bucket-", "Bucket", strings.Repeat("a", 64)} {
		if _, err := bucketName(name); err == nil {
			t.Errorf("bucketName(%q) = nil error, want an error", name)
		}
	}
}

func TestEmailAddress(t *testing.T) {
	address, err := emailAddress("payments", "api", "dev.local")
	if err != nil {
		t.Fatal(err)
	}
	if address != "api@payments.dev.local" {
		t.Fatalf("address = %q", address)
	}

	if _, err := emailAddress("Payments", "api", "dev.local"); err == nil {
		t.Fatal("expected an invalid tenant to fail")
	}
}

func TestRequestNamespace(t *testing.T) {
	derived, err := Request{Tenant: "payments", App: "api", Environment: "dev"}.namespace()
	if err != nil {
		t.Fatal(err)
	}
	if derived != "payments-api-dev" {
		t.Fatalf("namespace = %q", derived)
	}

	explicit, err := Request{Tenant: "payments", App: "api", Environment: "dev", Namespace: "custom-ns"}.namespace()
	if err != nil {
		t.Fatal(err)
	}
	if explicit != "custom-ns" {
		t.Fatalf("namespace = %q", explicit)
	}

	if _, err := (Request{Namespace: "Payments"}).namespace(); err == nil {
		t.Fatal("expected an invalid namespace to fail")
	}
}

func TestPasswordIsRandom(t *testing.T) {
	first, err := newPassword()
	if err != nil {
		t.Fatal(err)
	}
	second, err := newPassword()
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != 64 || first == second {
		t.Fatalf("passwords are not 32 random bytes: %q %q", first, second)
	}
}

func TestSplitHostPort(t *testing.T) {
	host, port, err := splitHostPort("postgres:5432", "5432")
	if err != nil {
		t.Fatal(err)
	}
	if host != "postgres" || port != "5432" {
		t.Fatalf("split = %q %q", host, port)
	}

	host, port, err = splitHostPort("postgres", "5432")
	if err != nil {
		t.Fatal(err)
	}
	if host != "postgres" || port != "5432" {
		t.Fatalf("split with default = %q %q", host, port)
	}
}

func TestNewSelectsAdapters(t *testing.T) {
	set, err := New(ConfigFromEnv(config.NewEnv(nil)))
	if err != nil {
		t.Fatal(err)
	}

	if _, ok := set.Database.(*localDatabase); !ok {
		t.Errorf("default database adapter is %T", set.Database)
	}
	if _, ok := set.Cache.(*localCache); !ok {
		t.Errorf("default cache adapter is %T", set.Cache)
	}
	if _, ok := set.Bucket.(*emulatorBuckets); !ok {
		t.Errorf("default bucket adapter is %T", set.Bucket)
	}
	if _, ok := set.Email.(*localEmail); !ok {
		t.Errorf("default email adapter is %T", set.Email)
	}
}

func TestNewSelectsGCPAdapters(t *testing.T) {
	set, err := New(Config{
		Database: "cloudsql",
		Cache:    "memorystore",
		Bucket:   "gcs",
		Email:    "smtp-relay",
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, ok := set.Database.(*cloudSQL); !ok {
		t.Errorf("database adapter is %T", set.Database)
	}
	if _, ok := set.Cache.(*cloudCache); !ok {
		t.Errorf("cache adapter is %T", set.Cache)
	}
	if _, ok := set.Bucket.(*cloudBucket); !ok {
		t.Errorf("bucket adapter is %T", set.Bucket)
	}
	if _, ok := set.Email.(*smtpRelay); !ok {
		t.Errorf("email adapter is %T", set.Email)
	}
}

func TestNewRejectsUnknownAdapters(t *testing.T) {
	if _, err := New(Config{Database: "sqlite"}); err == nil || !strings.Contains(err.Error(), "DATABASE_PROVISIONER") {
		t.Fatalf("error = %v", err)
	}

	if _, err := New(Config{Cache: "memcached"}); err == nil || !strings.Contains(err.Error(), "CACHE_PROVISIONER") {
		t.Fatalf("error = %v", err)
	}

	if _, err := New(Config{Bucket: "s3"}); err == nil || !strings.Contains(err.Error(), "BUCKET_PROVISIONER") {
		t.Fatalf("error = %v", err)
	}

	if _, err := New(Config{Email: "sendgrid"}); err == nil || !strings.Contains(err.Error(), "EMAIL_PROVIDER") {
		t.Fatalf("error = %v", err)
	}
}

func TestConfigDefaults(t *testing.T) {
	cfg := ConfigFromEnv(config.NewEnv(nil))

	if cfg.PostgresHost != "postgres:5432" || cfg.ValkeyHost != "valkey:6379" || cfg.GCSHost != "http://gcs:4443" {
		t.Fatalf("cluster addresses = %q %q %q", cfg.PostgresHost, cfg.ValkeyHost, cfg.GCSHost)
	}
	if cfg.MailHost != "mailpit" || cfg.MailPort != "1025" {
		t.Fatalf("mail = %q:%q", cfg.MailHost, cfg.MailPort)
	}
	if cfg.MemorystoreSizeGB != 1 {
		t.Fatalf("memorystore size = %d", cfg.MemorystoreSizeGB)
	}
}

func TestFakeRecordsCalls(t *testing.T) {
	fake := NewFake(Database)
	request := Request{Tenant: "payments", App: "api", Environment: "dev", Namespace: "payments-api-dev"}

	first, err := fake.Provision(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	second, err := fake.Provision(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	if first.Secrets["DATABASE_PASSWORD"] != second.Secrets["DATABASE_PASSWORD"] {
		t.Fatal("Provision is not idempotent")
	}

	rotated, err := fake.Rotate(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	if rotated.Secrets["DATABASE_PASSWORD"] == first.Secrets["DATABASE_PASSWORD"] {
		t.Fatal("Rotate did not change the secret")
	}

	if err := fake.Deprovision(context.Background(), request); err != nil {
		t.Fatal(err)
	}
	reprovisioned, err := fake.Provision(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	if reprovisioned.Secrets["DATABASE_PASSWORD"] == rotated.Secrets["DATABASE_PASSWORD"] {
		t.Fatal("Deprovision did not clear the stored credentials")
	}

	calls := fake.Calls()
	if len(calls) != 5 {
		t.Fatalf("calls = %d, want 5", len(calls))
	}
	if calls[0].Kind != Database || calls[0].Action != "provision" || calls[0].Request.Namespace != "payments-api-dev" {
		t.Fatalf("first call = %+v", calls[0])
	}
}

func TestFakeReturnsErrors(t *testing.T) {
	fake := NewFake(Cache)
	fake.Err = errors.New("boom")

	if _, err := fake.Provision(context.Background(), Request{Namespace: "payments-api-dev"}); !errors.Is(err, fake.Err) {
		t.Fatalf("error = %v", err)
	}
	if err := fake.Deprovision(context.Background(), Request{Namespace: "payments-api-dev"}); !errors.Is(err, fake.Err) {
		t.Fatalf("error = %v", err)
	}
}
