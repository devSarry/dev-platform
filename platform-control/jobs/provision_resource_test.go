package jobs

import "testing"

func TestRedactCredentialsKeepsPasswordsOutOfFailureMessages(t *testing.T) {
	got := redactCredentials("provisioning: connect postgres://platform:super-secret@postgres:5432/platform: refused")

	if got != "provisioning: connect postgres://platform:***@postgres:5432/platform: refused" {
		t.Fatalf("redacted message is %q", got)
	}
}
