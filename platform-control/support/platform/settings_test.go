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

func TestComputePresetsAndMonthlyCost(t *testing.T) {
	settings, err := platform.SettingsFromEnv(config.NewEnv(map[string]string{}))
	if err != nil {
		t.Fatal(err)
	}

	preset, ok := settings.Preset("flex-512")
	if !ok || preset.CPU() != "500m" || preset.Memory != "512Mi" {
		t.Fatalf("unexpected flex-512 preset: %+v", preset)
	}
	if label := preset.Label("flex-512"); label != "Flex 512 MiB · 0.5 vCPU" {
		t.Errorf("label is %q", label)
	}
	if cost := settings.MonthlyCost(0.5, 0.5, 3); cost != 15 {
		t.Errorf("monthly cost is %v, want 15", cost)
	}

	overridden, err := platform.SettingsFromEnv(config.NewEnv(map[string]string{
		"PLATFORM_PRICE_PER_VCPU":  "10",
		"PLATFORM_PRICE_PER_GIB":   "4",
		"PLATFORM_COMPUTE_PRESETS": `{"micro-128":{"vcpu":0.125,"memory":"128Mi"}}`,
	}))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := overridden.Preset("micro-128"); !ok {
		t.Error("the extra preset was not loaded")
	}
	if _, ok := overridden.Preset("flex-512"); !ok {
		t.Error("the defaults should remain")
	}
	if cost := overridden.MonthlyCost(0.125, 0.125, 2); cost != 3.5 {
		t.Errorf("overridden monthly cost is %v, want 3.5", cost)
	}
}
