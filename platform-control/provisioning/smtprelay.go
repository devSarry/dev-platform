package provisioning

import (
	"context"
	"errors"
	"fmt"
)

// smtpRelay returns the organisation SMTP relay settings for an environment.
type smtpRelay struct {
	config Config
}

// NewSMTPRelay builds the render-free SMTP relay adapter.
func NewSMTPRelay(config Config) Provisioner {
	return &smtpRelay{config: config}
}

// Provision returns the relay settings and the relay credentials.
func (r *smtpRelay) Provision(ctx context.Context, request Request) (Provisioned, error) {
	if r.config.SMTPRelayHost == "" {
		return Provisioned{}, errors.New("provisioning: SMTP_RELAY_HOST is required")
	}
	if r.config.SMTPRelayUsername == "" || r.config.SMTPRelayPassword == "" {
		return Provisioned{}, errors.New("provisioning: SMTP_RELAY_USERNAME and SMTP_RELAY_PASSWORD are required")
	}

	from, err := emailAddress(request.Tenant, request.App, r.config.SMTPRelayDomain)
	if err != nil {
		return Provisioned{}, err
	}

	host, port, err := splitHostPort(r.config.SMTPRelayHost, "587")
	if err != nil {
		return Provisioned{}, err
	}
	if r.config.SMTPRelayPort != "" {
		port = r.config.SMTPRelayPort
	}

	return Provisioned{
		Env: map[string]string{
			"MAIL_MAILER":       "smtp",
			"MAIL_HOST":         host,
			"MAIL_PORT":         port,
			"MAIL_FROM_ADDRESS": from,
			"MAIL_ENCRYPTION":   "tls",
		},
		Secrets: map[string]string{
			"MAIL_USERNAME": r.config.SMTPRelayUsername,
			"MAIL_PASSWORD": r.config.SMTPRelayPassword,
		},
		Summary: map[string]string{
			"Provider": "SMTP relay",
			"Host":     fmt.Sprintf("%s:%s", host, port),
			"From":     from,
		},
	}, nil
}

// Rotate re-runs provisioning from the configured relay credentials.
func (r *smtpRelay) Rotate(ctx context.Context, request Request) (Provisioned, error) {
	return r.Provision(ctx, request)
}

// Deprovision is a no-op: the relay is shared and owns no environment data.
func (r *smtpRelay) Deprovision(ctx context.Context, request Request) error {
	return nil
}
