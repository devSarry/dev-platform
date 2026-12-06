package notify

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/httpclient"
)

type slackChannel struct {
	client  *httpclient.Client
	rewrite string
}

func newSlackChannel(cfg Config) *slackChannel {
	return &slackChannel{
		client:  httpclient.New(httpclient.Options{UserAgent: "dev-platform-notifier"}),
		rewrite: cfg.SlackURLRewrite,
	}
}

func (s *slackChannel) Send(ctx context.Context, target Target, message Message) error {
	url := s.rewriteURL(target.WebhookURL)
	body := slackPayload(message)

	response, err := s.client.JSON(body).Timeout(10*time.Second).Post(ctx, url)
	if err != nil {
		return err
	}
	if response.Failed() {
		return fmt.Errorf("notify: slack webhook returned %d: %s", response.Status, response.Text())
	}

	return nil
}

func (s *slackChannel) rewriteURL(url string) string {
	if s.rewrite == "" {
		return url
	}

	from, to, ok := strings.Cut(s.rewrite, "=")
	if !ok || from == "" {
		return url
	}

	return strings.Replace(url, from, to, 1)
}

func slackPayload(message Message) map[string]any {
	blocks := []any{
		map[string]any{
			"type": "header",
			"text": map[string]any{"type": "plain_text", "text": message.Title},
		},
		map[string]any{
			"type": "section",
			"text": map[string]any{"type": "mrkdwn", "text": message.Body},
		},
	}
	if message.URL != "" {
		blocks = append(blocks, map[string]any{
			"type": "actions",
			"elements": []any{map[string]any{
				"type": "button",
				"text": map[string]any{"type": "plain_text", "text": "Open in platform"},
				"url":  message.URL,
			}},
		})
	}

	return map[string]any{
		"text":   message.Title + " — " + message.Body,
		"blocks": blocks,
	}
}
