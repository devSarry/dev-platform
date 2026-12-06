// Package platform holds deployment-wide settings that are not part of the
// framework's own configuration, such as which cluster the control plane
// renders for and how RBAC subjects are spelled.
package platform

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/config"

	"app/renderer"
)

type Settings struct {
	DomainSuffix       string
	Cluster            string
	RBACSubjects       string
	WorkforcePoolID    string
	SecretStoreName    string
	RegistryHost       string
	RegistryExampleOrg string
	CommandTimeout     time.Duration
	ComputePresets     map[string]renderer.ComputePreset
	PricePerVCPU       float64
	PricePerGiB        float64
}

// SettingsFromEnv builds the platform settings from the application
// environment. It is called once in services.New.
func SettingsFromEnv(env *config.Env) (Settings, error) {
	settings := Settings{
		DomainSuffix:       env.String("PLATFORM_DOMAIN_SUFFIX", "127.0.0.1.sslip.io"),
		Cluster:            env.String("GITOPS_CLUSTER", "local"),
		RBACSubjects:       env.String("RBAC_SUBJECTS", "local"),
		WorkforcePoolID:    env.String("WORKFORCE_POOL_ID", ""),
		SecretStoreName:    env.String("PLATFORM_SECRET_STORE", "platform-secrets"),
		RegistryHost:       env.String("IMAGE_REGISTRY_HOST", "localhost:5001"),
		RegistryExampleOrg: env.String("IMAGE_REGISTRY_EXAMPLE_ORG", "sample"),
		CommandTimeout:     env.Value("COMMAND_TIMEOUT", 15*time.Minute, time.ParseDuration),
		ComputePresets:     renderer.DefaultComputePresets(),
		PricePerVCPU:       env.Value("PLATFORM_PRICE_PER_VCPU", 8.0, parseFloat),
		PricePerGiB:        env.Value("PLATFORM_PRICE_PER_GIB", 2.0, parseFloat),
	}

	if raw, ok := env.Lookup("PLATFORM_COMPUTE_PRESETS"); ok && strings.TrimSpace(raw) != "" {
		if err := json.Unmarshal([]byte(raw), &settings.ComputePresets); err != nil {
			return Settings{}, fmt.Errorf("platform: PLATFORM_COMPUTE_PRESETS: %w", err)
		}
		for name, preset := range settings.ComputePresets {
			if preset.VCPU <= 0 || preset.Memory == "" {
				return Settings{}, fmt.Errorf("platform: compute preset %q needs a vcpu and memory", name)
			}
		}
	}

	switch strings.ToLower(settings.RBACSubjects) {
	case "", "local":
		settings.RBACSubjects = "local"
	case "workforce":
		if settings.WorkforcePoolID == "" {
			return Settings{}, errors.New("platform: WORKFORCE_POOL_ID is required when RBAC_SUBJECTS=workforce")
		}
	default:
		return Settings{}, fmt.Errorf("platform: unsupported RBAC_SUBJECTS %q", settings.RBACSubjects)
	}

	return settings, nil
}

func parseFloat(value string) (float64, error) {
	return strconv.ParseFloat(value, 64)
}

// SubjectFormatter picks the RBAC subject spelling for rendered manifests.
func (s Settings) SubjectFormatter() renderer.SubjectFormatter {
	if s.RBACSubjects == "workforce" {
		return renderer.WorkforceSubjects(s.WorkforcePoolID)
	}

	return renderer.LocalSubjects
}

// Preset returns a named compute preset.
func (s Settings) Preset(name string) (renderer.ComputePreset, bool) {
	preset, ok := s.ComputePresets[name]

	return preset, ok && name != ""
}

// PresetFor finds the preset that matches an app process's CPU and memory.
func (s Settings) PresetFor(cpu, memory string) (string, renderer.ComputePreset, bool) {
	names := make([]string, 0, len(s.ComputePresets))
	for name := range s.ComputePresets {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		preset := s.ComputePresets[name]
		if preset.CPU() == cpu && preset.Memory == memory {
			return name, preset, true
		}
	}

	return "", renderer.ComputePreset{}, false
}

// MonthlyCost estimates the most a process costs at its maximum instances.
func (s Settings) MonthlyCost(vcpu, gib float64, instances int) float64 {
	if instances < 1 {
		return 0
	}

	return float64(instances) * (vcpu*s.PricePerVCPU + gib*s.PricePerGiB)
}
