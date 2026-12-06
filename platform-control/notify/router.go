package notify

import (
	"context"
	"fmt"
	"strings"

	"app/secrets"
)

// Router sends a target to the Slack or email adapter. It reads a Slack
// webhook URL from the secret store only when it needs to post.
type Router struct {
	config Config
	store  secrets.Store
	slack  *slackChannel
	email  *emailChannel
}

func New(cfg Config, store secrets.Store) *Router {
	return &Router{
		config: cfg,
		store:  store,
		slack:  newSlackChannel(cfg),
		email:  &emailChannel{},
	}
}

func (r *Router) Send(ctx context.Context, target Target, message Message) error {
	switch target.Kind {
	case "slack":
		webhook, ok, err := r.store.Value(ctx, target.SecretKey, target.SecretName)
		if err != nil {
			return err
		}
		if !ok || strings.TrimSpace(webhook) == "" {
			return fmt.Errorf("notify: no Slack webhook is stored for %s", target.Name)
		}

		target.WebhookURL = webhook

		return r.slack.Send(ctx, target, message)
	case "email":
		return r.email.Send(ctx, target, message)
	default:
		return fmt.Errorf("notify: unsupported channel kind %q", target.Kind)
	}
}
