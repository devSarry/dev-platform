package provisioning

import (
	"context"
)

// localEmail returns the Mailpit SMTP settings for an environment. Mailpit has
// no provisioning call: every environment shares the catcher.
type localEmail struct {
	config Config
}

// NewLocalEmail builds the Mailpit adapter.
func NewLocalEmail(config Config) Provisioner {
	return &localEmail{config: config}
}

// Provision returns the environment's SMTP settings.
func (e *localEmail) Provision(ctx context.Context, request Request) (Provisioned, error) {
	from, err := emailAddress(request.Tenant, request.App, e.config.MailDomain)
	if err != nil {
		return Provisioned{}, err
	}

	host, port, err := splitHostPort(e.config.MailHost, "1025")
	if err != nil {
		return Provisioned{}, err
	}
	if e.config.MailPort != "" {
		port = e.config.MailPort
	}

	return Provisioned{
		Env: map[string]string{
			"MAIL_MAILER":       "smtp",
			"MAIL_HOST":         host,
			"MAIL_PORT":         port,
			"MAIL_FROM_ADDRESS": from,
			"MAIL_ENCRYPTION":   "null",
		},
		Secrets: map[string]string{},
		Summary: map[string]string{
			"Provider": "Mailpit (local)",
			"Host":     host + ":" + port,
			"From":     from,
		},
	}, nil
}

// Rotate re-runs provisioning. Mailpit has no credentials to rotate.
func (e *localEmail) Rotate(ctx context.Context, request Request) (Provisioned, error) {
	return e.Provision(ctx, request)
}

// Deprovision is a no-op: email settings own no data.
func (e *localEmail) Deprovision(ctx context.Context, request Request) error {
	return nil
}
