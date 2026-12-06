package notify

import (
	"context"
	"strings"

	"go.laravel.com/mail"
)

type emailChannel struct{}

func (e *emailChannel) Send(ctx context.Context, target Target, message Message) error {
	if len(target.Emails) == 0 {
		return nil
	}

	recipients := make([]mail.Recipient, 0, len(target.Emails))
	for _, address := range target.Emails {
		recipients = append(recipients, mail.Addr(address))
	}

	text := message.Body
	if message.URL != "" {
		text += "\n\n" + message.URL
	}

	return mail.To(recipients...).Send(ctx, mail.Message{
		Subject: message.Title,
		Text:    strings.TrimSpace(text),
	})
}
