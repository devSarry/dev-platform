package platform_test

import (
	"strings"
	"testing"

	"go.laravel.com/config"

	"app/support/platform"
)

func TestSettingsFromEnvSelectsTheSubjectFormatter(t *testing.T) {
	local, err := platform.SettingsFromEnv(config.NewEnv(map[string]string{
		"RBAC_SUBJECTS": "local",
	}))
	if err != nil {
		t.Fatal(err)
	}
	subject := local.SubjectFormatter()("plat-payments-owner")
	if subject.Kind != "Group" || subject.Name != "plat-payments-owner" {
		t.Fatalf("unexpected local subject %+v", subject)
	}

	workforce, err := platform.SettingsFromEnv(config.NewEnv(map[string]string{
		"RBAC_SUBJECTS":     "workforce",
		"WORKFORCE_POOL_ID": "pool-1",
	}))
	if err != nil {
		t.Fatal(err)
	}
	subject = workforce.SubjectFormatter()("plat-payments-owner")
	if !strings.Contains(subject.Name, "workforcePools/pool-1/group/plat-payments-owner") {
		t.Fatalf("unexpected workforce subject %+v", subject)
	}
}

func TestSettingsFromEnvRejectsInvalidSubjects(t *testing.T) {
	if _, err := platform.SettingsFromEnv(config.NewEnv(map[string]string{
		"RBAC_SUBJECTS": "workforce",
	})); err == nil {
		t.Fatal("expected a missing pool to fail")
	}
	if _, err := platform.SettingsFromEnv(config.NewEnv(map[string]string{
		"RBAC_SUBJECTS": "other",
	})); err == nil {
		t.Fatal("expected an unknown subject format to fail")
	}
}
