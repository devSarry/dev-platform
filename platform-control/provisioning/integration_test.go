package provisioning

import (
	"context"
	"strconv"
	"sync/atomic"
	"time"

	"go.laravel.com/config"
)

func testConfig() Config {
	return ConfigFromEnv(config.NewEnv(nil))
}

var probeCounter atomic.Int64

// probeRequest builds a unique, valid environment for an integration test.
func probeRequest(label string) Request {
	suffix := strconv.FormatInt(time.Now().UnixNano()%1_000_000, 10) + strconv.FormatInt(probeCounter.Add(1), 10)
	environment := label + "-" + suffix

	return Request{
		Tenant:      "r2probe",
		App:         "check",
		Environment: environment,
		Namespace:   "r2probe-check-" + environment,
		Tier:        "dev",
	}
}

func probeContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 30*time.Second)
}

func testTimeout() time.Duration {
	return 10 * time.Second
}
