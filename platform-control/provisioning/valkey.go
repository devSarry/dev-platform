package provisioning

import (
	"context"
	"fmt"
	"strings"

	goredis "github.com/redis/go-redis/v9"
)

// localCache provisions a Valkey ACL user and key prefix per environment on
// the shared local server, standing in for one Memorystore instance per tier.
type localCache struct {
	config Config
}

// NewLocalCache builds the Valkey adapter that acts on the Compose service.
func NewLocalCache(config Config) Provisioner {
	return &localCache{config: config}
}

// Provision creates or refreshes the environment's ACL user.
func (c *localCache) Provision(ctx context.Context, request Request) (Provisioned, error) {
	namespace, err := request.namespace()
	if err != nil {
		return Provisioned{}, err
	}

	password, err := newPassword()
	if err != nil {
		return Provisioned{}, err
	}

	client, err := c.client()
	if err != nil {
		return Provisioned{}, err
	}
	defer client.Close()

	if err := setACLUser(ctx, client, namespace, password); err != nil {
		return Provisioned{}, err
	}

	engine, err := valkeyEngine(ctx, client)
	if err != nil {
		return Provisioned{}, err
	}

	return c.provisioned(namespace, password, engine)
}

// Rotate issues a new password for the environment's ACL user.
func (c *localCache) Rotate(ctx context.Context, request Request) (Provisioned, error) {
	return c.Provision(ctx, request)
}

// Deprovision deletes the environment's keys, then its ACL user.
func (c *localCache) Deprovision(ctx context.Context, request Request) error {
	namespace, err := request.namespace()
	if err != nil {
		return err
	}

	client, err := c.client()
	if err != nil {
		return err
	}
	defer client.Close()

	if err := deletePrefix(ctx, client, namespace+":*"); err != nil {
		return err
	}

	if err := client.Do(ctx, "ACL", "DELUSER", namespace).Err(); err != nil {
		return fmt.Errorf("provisioning: delete cache user %s: %w", namespace, err)
	}

	return nil
}

func (c *localCache) client() (*goredis.Client, error) {
	options, err := goredis.ParseURL(c.config.ValkeyAdminURL)
	if err != nil {
		return nil, fmt.Errorf("provisioning: parse RESOURCES_VALKEY_ADMIN_URL: %w", err)
	}

	return goredis.NewClient(options), nil
}

func setACLUser(ctx context.Context, client *goredis.Client, namespace, password string) error {
	prefix := namespace + ":*"
	err := client.Do(ctx, "ACL", "SETUSER", namespace,
		"reset", "on",
		">"+password,
		"resetkeys", "resetchannels",
		"~"+prefix, "%R~"+prefix, "%W~"+prefix,
		"&"+prefix,
		"+@all", "-@admin", "-@dangerous",
	).Err()
	if err != nil {
		return fmt.Errorf("provisioning: configure cache user %s: %w", namespace, err)
	}

	return nil
}

func deletePrefix(ctx context.Context, client *goredis.Client, match string) error {
	iterator := client.Scan(ctx, 0, match, 500).Iterator()
	batch := make([]string, 0, 500)

	for iterator.Next(ctx) {
		batch = append(batch, iterator.Val())
		if len(batch) == cap(batch) {
			if err := client.Del(ctx, batch...).Err(); err != nil {
				return fmt.Errorf("provisioning: delete cache keys: %w", err)
			}
			batch = batch[:0]
		}
	}
	if err := iterator.Err(); err != nil {
		return fmt.Errorf("provisioning: scan cache keys: %w", err)
	}

	if len(batch) > 0 {
		if err := client.Del(ctx, batch...).Err(); err != nil {
			return fmt.Errorf("provisioning: delete cache keys: %w", err)
		}
	}

	return nil
}

func valkeyEngine(ctx context.Context, client *goredis.Client) (string, error) {
	info, err := client.Info(ctx, "server").Result()
	if err != nil {
		return "", fmt.Errorf("provisioning: read valkey version: %w", err)
	}

	for _, line := range strings.Split(info, "\n") {
		if version, found := strings.CutPrefix(line, "valkey_version:"); found {
			return "Valkey " + strings.TrimSpace(version), nil
		}
	}

	return "Valkey", nil
}

func (c *localCache) provisioned(namespace, password, engine string) (Provisioned, error) {
	host, port, err := splitHostPort(c.config.ValkeyHost, "6379")
	if err != nil {
		return Provisioned{}, err
	}
	hostPort, err := joinHostPort(c.config.ValkeyHost, "6379")
	if err != nil {
		return Provisioned{}, err
	}
	redisURL, err := serviceURL("redis", namespace, password, hostPort, "6379")
	if err != nil {
		return Provisioned{}, err
	}

	return Provisioned{
		Env: map[string]string{
			"CACHE_PREFIX":   namespace + ":",
			"REDIS_HOST":     host,
			"REDIS_PORT":     port,
			"REDIS_USERNAME": namespace,
		},
		Secrets: map[string]string{
			"REDIS_PASSWORD": password,
			"REDIS_URL":      redisURL,
		},
		Summary: map[string]string{
			"Engine":   engine,
			"Host":     hostPort,
			"Prefix":   namespace + ":",
			"Username": namespace,
		},
	}, nil
}
