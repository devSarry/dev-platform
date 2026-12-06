package renderer

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

var (
	dnsLabelPattern = regexp.MustCompile(`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`)
	digestPattern   = regexp.MustCompile(`^sha256:[a-f0-9]{64}$`)
	previewPattern  = regexp.MustCompile(`^pr-[a-z0-9]+$`)
)

var (
	knownRuntimes = map[string]bool{
		"dotnet": true,
		"python": true,
		"node":   true,
		"go":     true,
		"other":  true,
	}

	knownProcessTypes = map[string]bool{
		"web":     true,
		"handler": true,
		"job":     true,
		"worker":  true,
	}

	knownTiers = map[string]bool{
		"preview": true,
		"dev":     true,
		"staging": true,
		"prod":    true,
	}
)

// Validate checks the application settings for structural mistakes.
func (s AppSettings) Validate() error {
	if s.APIVersion != "" && s.APIVersion != AppAPIVersion {
		return fmt.Errorf("app %q: unsupported apiVersion %q", s.Name, s.APIVersion)
	}
	if s.Kind != "" && s.Kind != AppKind {
		return fmt.Errorf("app %q: unsupported kind %q", s.Name, s.Kind)
	}
	if err := validateDNSLabel("app name", s.Name); err != nil {
		return err
	}
	if !knownRuntimes[s.Runtime] {
		return fmt.Errorf("app %q: unknown runtime %q", s.Name, s.Runtime)
	}
	if len(s.Processes) == 0 {
		return fmt.Errorf("app %q: at least one process is required", s.Name)
	}

	for _, name := range sortedKeys(s.Processes) {
		process := s.Processes[name]
		if err := validateDNSLabel("process name", name); err != nil {
			return fmt.Errorf("app %q: %w", s.Name, err)
		}
		if err := process.validate(name); err != nil {
			return fmt.Errorf("app %q: %w", s.Name, err)
		}
	}

	for i, secret := range s.Env.Secrets {
		if strings.TrimSpace(secret) == "" {
			return fmt.Errorf("app %q: secret name at index %d is empty", s.Name, i)
		}
	}

	return nil
}

func (p Process) validate(name string) error {
	if !knownProcessTypes[p.Type] {
		return fmt.Errorf("process %q: unknown type %q", name, p.Type)
	}
	if p.Port < 0 || p.Port > 65535 {
		return fmt.Errorf("process %q: port %d is out of range", name, p.Port)
	}
	if p.HealthCheck != "" && !strings.HasPrefix(p.HealthCheck, "/") {
		return fmt.Errorf("process %q: health check path %q must start with /", name, p.HealthCheck)
	}
	if p.Scaling.MinScale < 0 || p.Scaling.MaxScale < 0 || p.Scaling.Target < 0 {
		return fmt.Errorf("process %q: scaling values must not be negative", name)
	}
	if p.Scaling.MaxScale > 0 && p.Scaling.MinScale > p.Scaling.MaxScale {
		return fmt.Errorf("process %q: minScale %d exceeds maxScale %d", name, p.Scaling.MinScale, p.Scaling.MaxScale)
	}

	switch p.Type {
	case "handler":
		if p.Trigger == nil {
			return fmt.Errorf("process %q: handler requires a trigger", name)
		}
		if p.Trigger.PreDeploy {
			return fmt.Errorf("process %q: handler triggers cannot be pre-deploy", name)
		}
		return p.Trigger.validate(name, false)
	case "job":
		if p.Trigger == nil {
			return fmt.Errorf("process %q: job requires a trigger", name)
		}
		return p.Trigger.validate(name, true)
	}

	return nil
}

func (t *Trigger) validate(name string, allowPreDeploy bool) error {
	modes := 0
	if t.Cron != "" {
		modes++
	}
	if t.Event != "" {
		modes++
	}
	if t.PubsubSubscription != "" {
		modes++
	}
	if t.PreDeploy {
		modes++
	}

	if modes == 0 {
		return fmt.Errorf("process %q: trigger requires cron, event, or pubsubSubscription", name)
	}
	if modes > 1 {
		return fmt.Errorf("process %q: trigger must set exactly one mode", name)
	}
	if t.PreDeploy && !allowPreDeploy {
		return fmt.Errorf("process %q: pre-deploy trigger is only valid for jobs", name)
	}
	if t.PubsubSubscription != "" && allowPreDeploy {
		return fmt.Errorf("process %q: jobs cannot use a pubsubSubscription trigger", name)
	}

	return nil
}

// Validate checks an environment's naming, tier, and image reference.
func (e Environment) Validate() error {
	if strings.TrimSpace(e.Tenant) == "" {
		return errors.New("environment: tenant is required")
	}
	if strings.TrimSpace(e.App) == "" {
		return errors.New("environment: app is required")
	}
	if err := validateEnvName(e.Name, e.Tier); err != nil {
		return err
	}
	if err := validateDNSLabel("cluster", e.Cluster); err != nil {
		return err
	}

	namespace := e.Namespace()
	if len(namespace) > 63 {
		return fmt.Errorf("environment %q: namespace %q exceeds 63 characters", e.Name, namespace)
	}

	if e.Image != nil {
		if strings.TrimSpace(e.Image.Repository) == "" {
			return fmt.Errorf("environment %q: image repository is required", e.Name)
		}
		if !digestPattern.MatchString(e.Image.Digest) {
			return fmt.Errorf("environment %q: image digest %q must match sha256:<64 hex>", e.Name, e.Image.Digest)
		}
	}

	if len(e.Commands) > 0 && e.Image == nil {
		return fmt.Errorf("environment %q: command runs require a deployed image", e.Name)
	}
	for _, run := range e.Commands {
		if run.ID <= 0 {
			return fmt.Errorf("environment %q: command run id must be positive", e.Name)
		}
		if len(run.Args) == 0 {
			return fmt.Errorf("environment %q: command run %d has no arguments", e.Name, run.ID)
		}
		if run.Image != "" && !digestPattern.MatchString(run.Image) {
			return fmt.Errorf("environment %q: command run %d image digest %q must match sha256:<64 hex>", e.Name, run.ID, run.Image)
		}
	}

	for _, name := range sortedKeys(e.Overrides) {
		if err := validateDNSLabel("process name", name); err != nil {
			return fmt.Errorf("environment %q: %w", e.Name, err)
		}
		if err := e.Overrides[name].validate(name); err != nil {
			return fmt.Errorf("environment %q: %w", e.Name, err)
		}
	}

	return nil
}

func (o ProcessOverride) validate(name string) error {
	if o.MinScale < 0 || o.MaxScale < 0 || o.Target < 0 {
		return fmt.Errorf("process %q: scaling overrides must not be negative", name)
	}
	if o.MaxScale > 0 && o.MinScale > o.MaxScale {
		return fmt.Errorf("process %q: minScale %d exceeds maxScale %d", name, o.MinScale, o.MaxScale)
	}
	if o.SleepAfterMinutes < 0 || o.SleepAfterMinutes > 1440 {
		return fmt.Errorf("process %q: sleepAfterMinutes %d is out of range", name, o.SleepAfterMinutes)
	}
	if o.WakeUpIntervalMinutes < 0 || o.WakeUpIntervalMinutes > 1440 {
		return fmt.Errorf("process %q: wakeUpIntervalMinutes %d is out of range", name, o.WakeUpIntervalMinutes)
	}

	return nil
}

// Validate checks the whole tenant before rendering.
func (t Tenant) Validate() error {
	if err := validateDNSLabel("tenant name", t.Name); err != nil {
		return err
	}

	apps := map[string]bool{}
	for _, app := range t.Apps {
		if err := app.Settings.Validate(); err != nil {
			return err
		}
		if apps[app.Settings.Name] {
			return fmt.Errorf("tenant %q: app %q is listed twice", t.Name, app.Settings.Name)
		}
		apps[app.Settings.Name] = true

		environments := map[string]bool{}
		for _, env := range app.Environments {
			env.Tenant = t.Name
			env.App = app.Settings.Name
			if err := env.Validate(); err != nil {
				return fmt.Errorf("app %q: %w", app.Settings.Name, err)
			}
			if environments[env.Name] {
				return fmt.Errorf("app %q: environment %q is listed twice", app.Settings.Name, env.Name)
			}
			environments[env.Name] = true
		}
	}

	return nil
}

func validateEnvName(name, tier string) error {
	if !knownTiers[tier] {
		return fmt.Errorf("environment %q: unknown tier %q", name, tier)
	}

	switch tier {
	case "preview":
		if !previewPattern.MatchString(name) {
			return fmt.Errorf("environment %q: preview environments must be named pr-<id>", name)
		}
	default:
		if name != tier {
			return fmt.Errorf("environment %q: tier %q requires the environment name %q", name, tier, tier)
		}
	}

	return nil
}

func validateDNSLabel(field, value string) error {
	if value == "" {
		return fmt.Errorf("%s is required", field)
	}
	if len(value) > 63 {
		return fmt.Errorf("%s %q exceeds 63 characters", field, value)
	}
	if !dnsLabelPattern.MatchString(value) {
		return fmt.Errorf("%s %q is not a lowercase DNS label", field, value)
	}

	return nil
}
