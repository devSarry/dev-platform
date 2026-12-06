package notify

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"mime"
	"net/smtp"
	"strings"

	"go.laravel.com/mail"
)

// SMTPTransport delivers through a plain SMTP server such as Mailpit. Laravel's
// built-in mailers are provider APIs (Resend, SES); this is our local and
// organisation-relay transport, registered as the "smtp" mailer.
type SMTPTransport struct {
	Addr string
}

func NewSMTPTransport(addr string) SMTPTransport {
	return SMTPTransport{Addr: addr}
}

func (t SMTPTransport) Send(ctx context.Context, email *mail.Email) error {
	if t.Addr == "" {
		return errors.New("notify: the SMTP transport has no address")
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	from := email.From.Email
	to := make([]string, 0, len(email.To)+len(email.CC)+len(email.BCC))
	for _, address := range append(append(append([]mail.Address{}, email.To...), email.CC...), email.BCC...) {
		to = append(to, address.Email)
	}
	if len(to) == 0 {
		return errors.New("notify: the email has no recipients")
	}

	body, err := smtpMessage(email, from, to)
	if err != nil {
		return err
	}

	return smtp.SendMail(t.Addr, nil, from, to, body)
}

func smtpMessage(email *mail.Email, from string, to []string) ([]byte, error) {
	var buffer bytes.Buffer

	buffer.WriteString("From: " + from + "\r\n")
	buffer.WriteString("To: " + strings.Join(to, ", ") + "\r\n")
	buffer.WriteString("Subject: " + mime.BEncoding.Encode("utf-8", email.Subject) + "\r\n")
	buffer.WriteString("MIME-Version: 1.0\r\n")
	buffer.WriteString("Content-Type: text/plain; charset=utf-8\r\n")
	buffer.WriteString("\r\n")
	buffer.WriteString(email.Text)
	if email.HTML != "" && email.Text == "" {
		buffer.WriteString(email.HTML)
	}

	_, err := buffer.WriteString("\r\n")
	if err != nil {
		return nil, fmt.Errorf("notify: build email: %w", err)
	}

	return buffer.Bytes(), nil
}
