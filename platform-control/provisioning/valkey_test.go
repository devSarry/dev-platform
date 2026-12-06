package provisioning

import (
	"context"
	"errors"
	"strings"
	"testing"

	goredis "github.com/redis/go-redis/v9"
)

func TestValkeyProvisionRotateDeprovision(t *testing.T) {
	cfg := testConfig()
	admin := skipUnlessValkey(t, cfg)
	address := redisAddress(t, cfg.ValkeyAdminURL)
	cache := NewLocalCache(cfg)
	ctx, cancel := probeContext()
	defer cancel()

	request := probeRequest("a")
	t.Cleanup(func() { cache.Deprovision(context.Background(), request) })

	provisioned, err := cache.Provision(ctx, request)
	if err != nil {
		t.Fatal(err)
	}
	prefix := provisioned.Env["CACHE_PREFIX"]

	client := redisClient(t, provisioned.Secrets["REDIS_URL"], address)
	if err := client.Set(ctx, prefix+"greeting", "hello", 0).Err(); err != nil {
		t.Fatal(err)
	}
	value, err := client.Get(ctx, prefix+"greeting").Result()
	if err != nil {
		t.Fatal(err)
	}
	if value != "hello" {
		t.Fatalf("value = %q", value)
	}

	second, err := cache.Provision(ctx, request)
	if err != nil {
		t.Fatal(err)
	}
	if second.Secrets["REDIS_PASSWORD"] == provisioned.Secrets["REDIS_PASSWORD"] {
		t.Fatal("Provision did not re-issue the password")
	}
	if err := redisPing(provisioned.Secrets["REDIS_URL"], address); err == nil {
		t.Fatal("the password replaced by Provision still authenticates")
	}

	client = redisClient(t, second.Secrets["REDIS_URL"], address)
	value, err = client.Get(ctx, prefix+"greeting").Result()
	if err != nil {
		t.Fatalf("data was lost after a second Provision: %v", err)
	}
	if value != "hello" {
		t.Fatalf("value = %q", value)
	}

	rotated, err := cache.Rotate(ctx, request)
	if err != nil {
		t.Fatal(err)
	}
	if rotated.Secrets["REDIS_PASSWORD"] == second.Secrets["REDIS_PASSWORD"] {
		t.Fatal("Rotate did not issue a new password")
	}
	if err := redisPing(second.Secrets["REDIS_URL"], address); err == nil {
		t.Fatal("the rotated password still authenticates")
	}

	client = redisClient(t, rotated.Secrets["REDIS_URL"], address)
	if value, err = client.Get(ctx, prefix+"greeting").Result(); err != nil || value != "hello" {
		t.Fatalf("rotated client cannot read data: %v %q", err, value)
	}

	if err := cache.Deprovision(ctx, request); err != nil {
		t.Fatal(err)
	}
	if keys := redisKeys(t, admin, prefix+"*"); len(keys) != 0 {
		t.Fatalf("keys remain after Deprovision: %v", keys)
	}
	if err := admin.Do(ctx, "ACL", "GETUSER", request.Namespace).Err(); !errors.Is(err, goredis.Nil) {
		t.Fatalf("ACL user still exists after Deprovision: %v", err)
	}
	if err := redisPing(rotated.Secrets["REDIS_URL"], address); err == nil {
		t.Fatal("credentials still work after Deprovision")
	}

	if err := cache.Deprovision(ctx, request); err != nil {
		t.Fatalf("Deprovision is not idempotent: %v", err)
	}
}

func TestValkeyEnvironmentsAreIsolated(t *testing.T) {
	cfg := testConfig()
	skipUnlessValkey(t, cfg)
	address := redisAddress(t, cfg.ValkeyAdminURL)
	cache := NewLocalCache(cfg)
	ctx, cancel := probeContext()
	defer cancel()

	first := probeRequest("a")
	second := probeRequest("b")
	t.Cleanup(func() {
		cache.Deprovision(context.Background(), first)
		cache.Deprovision(context.Background(), second)
	})

	firstProvisioned, err := cache.Provision(ctx, first)
	if err != nil {
		t.Fatal(err)
	}
	secondProvisioned, err := cache.Provision(ctx, second)
	if err != nil {
		t.Fatal(err)
	}

	secondClient := redisClient(t, secondProvisioned.Secrets["REDIS_URL"], address)
	if err := secondClient.Set(ctx, secondProvisioned.Env["CACHE_PREFIX"]+"secret", "value", 0).Err(); err != nil {
		t.Fatal(err)
	}

	firstClient := redisClient(t, firstProvisioned.Secrets["REDIS_URL"], address)
	if err := firstClient.Get(ctx, secondProvisioned.Env["CACHE_PREFIX"]+"secret").Err(); err == nil {
		t.Fatal("environment A's cache user read environment B's key")
	} else if !isNoPermission(err) {
		t.Fatalf("expected NOPERM reading another environment's key, got %v", err)
	}
	if err := firstClient.Set(ctx, secondProvisioned.Env["CACHE_PREFIX"]+"attack", "value", 0).Err(); err == nil {
		t.Fatal("environment A's cache user wrote environment B's key")
	} else if !isNoPermission(err) {
		t.Fatalf("expected NOPERM writing another environment's key, got %v", err)
	}
}

func isNoPermission(err error) bool {
	return err != nil && strings.Contains(err.Error(), "NOPERM")
}

func skipUnlessValkey(t *testing.T, cfg Config) *goredis.Client {
	t.Helper()

	options, err := goredis.ParseURL(cfg.ValkeyAdminURL)
	if err != nil {
		t.Fatal(err)
	}

	client := goredis.NewClient(options)
	ctx, cancel := context.WithTimeout(context.Background(), 3*testTimeout())
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		client.Close()
		t.Skipf("valkey is not reachable: %v", err)
	}
	t.Cleanup(func() { client.Close() })

	return client
}

func redisAddress(t *testing.T, rawURL string) string {
	t.Helper()

	options, err := goredis.ParseURL(rawURL)
	if err != nil {
		t.Fatal(err)
	}

	return options.Addr
}

func redisClient(t *testing.T, rawURL, address string) *goredis.Client {
	t.Helper()

	options, err := goredis.ParseURL(rawURL)
	if err != nil {
		t.Fatal(err)
	}
	options.Addr = address

	client := goredis.NewClient(options)
	t.Cleanup(func() { client.Close() })

	return client
}

func redisPing(rawURL, address string) error {
	options, err := goredis.ParseURL(rawURL)
	if err != nil {
		return err
	}
	options.Addr = address

	client := goredis.NewClient(options)
	defer client.Close()

	return client.Ping(context.Background()).Err()
}

func redisKeys(t *testing.T, client *goredis.Client, match string) []string {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), testTimeout())
	defer cancel()

	var keys []string
	iterator := client.Scan(ctx, 0, match, 100).Iterator()
	for iterator.Next(ctx) {
		keys = append(keys, iterator.Val())
	}
	if err := iterator.Err(); err != nil {
		t.Fatal(err)
	}

	return keys
}
