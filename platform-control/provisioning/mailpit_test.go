package provisioning

import (
	"net"
	"testing"
	"time"
)

func TestMailpitProvision(t *testing.T) {
	cfg := testConfig()
	cfg.MailHost = "127.0.0.1"
	cfg.MailPort = "1025"
	cfg.MailDomain = "dev.local"

	conn, err := net.DialTimeout("tcp", "127.0.0.1:1025", 3*time.Second)
	if err != nil {
		t.Skipf("mailpit is not reachable: %v", err)
	}
	conn.Close()

	email := NewLocalEmail(cfg)
	ctx, cancel := probeContext()
	defer cancel()

	request := probeRequest("a")
	provisioned, err := email.Provision(ctx, request)
	if err != nil {
		t.Fatal(err)
	}

	env := provisioned.Env
	if env["MAIL_MAILER"] != "smtp" || env["MAIL_HOST"] != "127.0.0.1" || env["MAIL_PORT"] != "1025" {
		t.Fatalf("mail env = %v", env)
	}
	if env["MAIL_FROM_ADDRESS"] != "check@r2probe.dev.local" {
		t.Fatalf("from = %q", env["MAIL_FROM_ADDRESS"])
	}
	if env["MAIL_ENCRYPTION"] != "null" {
		t.Fatalf("encryption = %q", env["MAIL_ENCRYPTION"])
	}
	if len(provisioned.Secrets) != 0 {
		t.Fatalf("mailpit should not return secrets: %v", provisioned.Secrets)
	}
	if provisioned.Summary["Provider"] != "Mailpit (local)" {
		t.Fatalf("summary = %v", provisioned.Summary)
	}

	rotated, err := email.Rotate(ctx, request)
	if err != nil {
		t.Fatal(err)
	}
	if rotated.Env["MAIL_HOST"] != env["MAIL_HOST"] {
		t.Fatalf("rotate changed the host: %v", rotated.Env)
	}
	if err := email.Deprovision(ctx, request); err != nil {
		t.Fatalf("Deprovision = %v", err)
	}
}
