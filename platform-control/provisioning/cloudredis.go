package provisioning

import (
	"context"
	"errors"

	"app/renderer"
)

// cloudCache renders a Memorystore instance per environment, shared by the
// environment's processes.
type cloudCache struct {
	config Config
}

// NewMemorystore builds the render-only Memorystore adapter.
func NewMemorystore(config Config) Provisioner {
	return &cloudCache{config: config}
}

// Provision renders the RedisInstance manifest with AUTH enabled.
func (c *cloudCache) Provision(ctx context.Context, request Request) (Provisioned, error) {
	namespace, err := request.namespace()
	if err != nil {
		return Provisioned{}, err
	}
	if c.config.MemorystoreProject == "" {
		return Provisioned{}, errors.New("provisioning: MEMORYSTORE_PROJECT or GCP_PROJECT is required")
	}

	tier := "BASIC"
	if request.tier() == "prod" {
		tier = "STANDARD_HA"
	}

	content, err := document(redisInstanceManifest{
		APIVersion: "redis.cnrm.cloud.google.com/v1beta1",
		Kind:       "RedisInstance",
		Metadata: manifestMeta{
			Name:        namespace,
			Labels:      resourceLabels(request),
			Annotations: projectAnnotations(c.config.MemorystoreProject),
		},
		Spec: redisInstanceSpec{
			DisplayName:  namespace,
			Region:       c.config.MemorystoreRegion,
			Tier:         tier,
			MemorySizeGB: c.config.MemorystoreSizeGB,
			RedisVersion: c.config.MemorystoreVersion,
			AuthEnabled:  true,
			LocationID:   c.config.MemorystoreZone,
		},
	})
	if err != nil {
		return Provisioned{}, err
	}

	return Provisioned{
		Env: map[string]string{
			"CACHE_PREFIX": namespace + ":",
			"REDIS_HOST":   c.config.MemorystoreHost,
			"REDIS_PORT":   "6379",
		},
		Secrets: map[string]string{},
		Manifests: renderer.Files{
			manifestPath(request, namespace, Cache): content,
		},
		Summary: map[string]string{
			"Engine":  "Memorystore Redis",
			"Tier":    tier,
			"Host":    c.config.MemorystoreHost,
			"Prefix":  namespace + ":",
			"Auth":    "AUTH string from RedisInstance status.observedState.authString",
			"Project": c.config.MemorystoreProject,
		},
	}, nil
}

// Rotate re-renders the instance. Memorystore rotates AUTH through the
// instance's own auth string, which is synced to Secret Manager.
func (c *cloudCache) Rotate(ctx context.Context, request Request) (Provisioned, error) {
	return c.Provision(ctx, request)
}

// Deprovision is a no-op: removing the manifest from Git deletes the instance.
func (c *cloudCache) Deprovision(ctx context.Context, request Request) error {
	return nil
}

type redisInstanceManifest struct {
	APIVersion string            `yaml:"apiVersion"`
	Kind       string            `yaml:"kind"`
	Metadata   manifestMeta      `yaml:"metadata"`
	Spec       redisInstanceSpec `yaml:"spec"`
}

type redisInstanceSpec struct {
	DisplayName  string `yaml:"displayName,omitempty"`
	Region       string `yaml:"region"`
	Tier         string `yaml:"tier"`
	MemorySizeGB int    `yaml:"memorySizeGb"`
	RedisVersion string `yaml:"redisVersion,omitempty"`
	AuthEnabled  bool   `yaml:"authEnabled"`
	LocationID   string `yaml:"locationId,omitempty"`
}
