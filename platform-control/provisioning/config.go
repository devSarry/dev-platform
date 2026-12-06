package provisioning

import (
	"fmt"
	"strings"

	"go.laravel.com/config"
)

// Config holds the adapter choices and the addresses of the local stand-ins
// and GCP resources. Every field is read from the environment once in
// services.New, so the adapters themselves hold no configuration branches.
type Config struct {
	Database string
	Cache    string
	Bucket   string
	Email    string

	PostgresAdminURL string
	PostgresHost     string
	ValkeyAdminURL   string
	ValkeyHost       string
	GCSURL           string
	GCSHost          string
	GCSProject       string
	MailHost         string
	MailPort         string
	MailDomain       string

	SMTPRelayHost     string
	SMTPRelayPort     string
	SMTPRelayUsername string
	SMTPRelayPassword string
	SMTPRelayDomain   string

	CloudSQLInstance   string
	CloudSQLProject    string
	CloudSQLPrivateIP  string
	CloudSQLRegion     string
	CloudSQLProdTier   string
	MemorystoreProject string
	MemorystoreRegion  string
	MemorystoreZone    string
	MemorystoreVersion string
	MemorystoreSizeGB  int
	MemorystoreHost    string
	GCPProject         string
	GCSLocation        string
}

// ConfigFromEnv reads the provisioner settings from the application environment.
func ConfigFromEnv(env *config.Env) Config {
	gcpProject := env.String("GCP_PROJECT", "")

	return Config{
		Database: env.String("DATABASE_PROVISIONER", "local"),
		Cache:    env.String("CACHE_PROVISIONER", "local"),
		Bucket:   env.String("BUCKET_PROVISIONER", "local"),
		Email:    env.String("EMAIL_PROVIDER", "local"),

		PostgresAdminURL: env.String("RESOURCES_POSTGRES_ADMIN_URL", "postgres://platform:platform@127.0.0.1:5432/postgres?sslmode=disable"),
		PostgresHost:     env.String("RESOURCES_POSTGRES_CLUSTER_HOST", "postgres:5432"),
		ValkeyAdminURL:   env.String("RESOURCES_VALKEY_ADMIN_URL", "redis://127.0.0.1:6379"),
		ValkeyHost:       env.String("RESOURCES_VALKEY_CLUSTER_HOST", "valkey:6379"),
		GCSURL:           env.String("RESOURCES_GCS_URL", "http://127.0.0.1:4443"),
		GCSHost:          env.String("RESOURCES_GCS_CLUSTER_URL", "http://gcs:4443"),
		GCSProject:       env.String("RESOURCES_GCS_PROJECT", "local-sandbox"),
		MailHost:         env.String("RESOURCES_MAIL_HOST", "mailpit"),
		MailPort:         env.String("RESOURCES_MAIL_PORT", "1025"),
		MailDomain:       env.String("RESOURCES_MAIL_DOMAIN", "dev.local"),

		SMTPRelayHost:     env.String("SMTP_RELAY_HOST", ""),
		SMTPRelayPort:     env.String("SMTP_RELAY_PORT", "587"),
		SMTPRelayUsername: env.String("SMTP_RELAY_USERNAME", ""),
		SMTPRelayPassword: env.String("SMTP_RELAY_PASSWORD", ""),
		SMTPRelayDomain:   env.String("SMTP_RELAY_DOMAIN", "dev.local"),

		CloudSQLInstance:   env.String("CLOUDSQL_INSTANCE", "shared-nonprod"),
		CloudSQLProject:    env.String("CLOUDSQL_PROJECT", gcpProject),
		CloudSQLPrivateIP:  env.String("CLOUDSQL_PRIVATE_IP", "10.0.0.2"),
		CloudSQLRegion:     env.String("CLOUDSQL_REGION", "europe-west1"),
		CloudSQLProdTier:   env.String("CLOUDSQL_PROD_TIER", "db-custom-1-3840"),
		MemorystoreProject: env.String("MEMORYSTORE_PROJECT", gcpProject),
		MemorystoreRegion:  env.String("MEMORYSTORE_REGION", "europe-west1"),
		MemorystoreZone:    env.String("MEMORYSTORE_ZONE", "europe-west1-b"),
		MemorystoreVersion: env.String("MEMORYSTORE_VERSION", "REDIS_7_2"),
		MemorystoreSizeGB:  env.Int("MEMORYSTORE_SIZE_GB", 1),
		MemorystoreHost:    env.String("MEMORYSTORE_HOST", "memorystore.internal"),
		GCPProject:         gcpProject,
		GCSLocation:        env.String("GCS_LOCATION", "EU"),
	}
}

// New builds the provisioner set selected by cfg.
func New(cfg Config) (Set, error) {
	database, err := newDatabase(cfg)
	if err != nil {
		return Set{}, err
	}

	cache, err := newCache(cfg)
	if err != nil {
		return Set{}, err
	}

	bucket, err := newBucket(cfg)
	if err != nil {
		return Set{}, err
	}

	email, err := newEmail(cfg)
	if err != nil {
		return Set{}, err
	}

	return Set{Database: database, Cache: cache, Bucket: bucket, Email: email}, nil
}

func newDatabase(cfg Config) (Provisioner, error) {
	switch strings.ToLower(strings.TrimSpace(cfg.Database)) {
	case "", "local":
		return NewLocalDatabase(cfg), nil
	case "cloudsql":
		return NewCloudSQL(cfg), nil
	default:
		return nil, fmt.Errorf("provisioning: unsupported DATABASE_PROVISIONER %q", cfg.Database)
	}
}

func newCache(cfg Config) (Provisioner, error) {
	switch strings.ToLower(strings.TrimSpace(cfg.Cache)) {
	case "", "local":
		return NewLocalCache(cfg), nil
	case "memorystore":
		return NewMemorystore(cfg), nil
	default:
		return nil, fmt.Errorf("provisioning: unsupported CACHE_PROVISIONER %q", cfg.Cache)
	}
}

func newBucket(cfg Config) (Provisioner, error) {
	switch strings.ToLower(strings.TrimSpace(cfg.Bucket)) {
	case "", "local":
		return NewLocalBucket(cfg), nil
	case "gcs":
		return NewCloudBucket(cfg), nil
	default:
		return nil, fmt.Errorf("provisioning: unsupported BUCKET_PROVISIONER %q", cfg.Bucket)
	}
}

func newEmail(cfg Config) (Provisioner, error) {
	switch strings.ToLower(strings.TrimSpace(cfg.Email)) {
	case "", "local":
		return NewLocalEmail(cfg), nil
	case "smtp-relay":
		return NewSMTPRelay(cfg), nil
	default:
		return nil, fmt.Errorf("provisioning: unsupported EMAIL_PROVIDER %q", cfg.Email)
	}
}
