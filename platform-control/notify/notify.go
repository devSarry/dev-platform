// Package notify delivers platform messages — deployment outcomes,
// environment changes and test sends — to a tenant's Slack or email channels.
package notify

import (
	"context"

	"go.laravel.com/config"
)

// Target is one resolved notification destination.
type Target struct {
	Kind       string
	Name       string
	Emails     []string
	SecretKey  string
	SecretName string
	// WebhookURL is filled in by Router just before the Slack adapter posts.
	WebhookURL string
}

// Message is a plain-language notification.
type Message struct {
	Title    string
	Body     string
	URL      string
	Severity string
}

// Channel sends a message to one target. Slack and email adapters implement
// it; Router picks by target kind and Fake records sends in tests.
type Channel interface {
	Send(ctx context.Context, target Target, message Message) error
}

// Config holds the notifier's local settings.
type Config struct {
	// SlackURLRewrite rewrites a webhook URL prefix, such as
	// "http://webhook-catcher:8080=http://127.0.0.1:8090", so a webhook URL
	// that Alertmanager reaches inside the cluster also works from the host
	// when the control plane sends a test message.
	SlackURLRewrite string
}

func ConfigFromEnv(env *config.Env) Config {
	return Config{
		SlackURLRewrite: env.String("NOTIFY_SLACK_URL_REWRITE", ""),
	}
}
