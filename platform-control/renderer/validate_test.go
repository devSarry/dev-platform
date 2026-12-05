package renderer

import (
	"strings"
	"testing"
)

func TestAppSettingsValidation(t *testing.T) {
	tests := []struct {
		name     string
		settings AppSettings
		want     string
	}{
		{
			name: "valid web app",
			settings: AppSettings{
				Name:    "payments-api",
				Runtime: "dotnet",
				Processes: map[string]Process{
					"web": {Type: "web", Port: 8080},
				},
			},
		},
		{
			name: "bad app name",
			settings: AppSettings{
				Name:      "Payments_API",
				Runtime:   "dotnet",
				Processes: map[string]Process{"web": {Type: "web"}},
			},
			want: "not a lowercase DNS label",
		},
		{
			name: "unknown runtime",
			settings: AppSettings{
				Name:      "payments-api",
				Runtime:   "ruby",
				Processes: map[string]Process{"web": {Type: "web"}},
			},
			want: "unknown runtime",
		},
		{
			name: "unknown process type",
			settings: AppSettings{
				Name:      "payments-api",
				Runtime:   "dotnet",
				Processes: map[string]Process{"web": {Type: "cron"}},
			},
			want: "unknown type",
		},
		{
			name: "handler without trigger",
			settings: AppSettings{
				Name:      "payments-api",
				Runtime:   "dotnet",
				Processes: map[string]Process{"cleanup": {Type: "handler"}},
			},
			want: "handler requires a trigger",
		},
		{
			name: "handler with pre-deploy trigger",
			settings: AppSettings{
				Name:      "payments-api",
				Runtime:   "dotnet",
				Processes: map[string]Process{"cleanup": {Type: "handler", Trigger: &Trigger{PreDeploy: true}}},
			},
			want: "handler triggers cannot be pre-deploy",
		},
		{
			name: "job without trigger",
			settings: AppSettings{
				Name:      "payments-api",
				Runtime:   "dotnet",
				Processes: map[string]Process{"migrate": {Type: "job"}},
			},
			want: "job requires a trigger",
		},
		{
			name: "job with pubsub trigger",
			settings: AppSettings{
				Name:      "payments-api",
				Runtime:   "dotnet",
				Processes: map[string]Process{"migrate": {Type: "job", Trigger: &Trigger{PubsubSubscription: "x"}}},
			},
			want: "jobs cannot use a pubsubSubscription",
		},
		{
			name: "multiple trigger modes",
			settings: AppSettings{
				Name:      "payments-api",
				Runtime:   "dotnet",
				Processes: map[string]Process{"report": {Type: "job", Trigger: &Trigger{Cron: "0 * * * *", PreDeploy: true}}},
			},
			want: "exactly one mode",
		},
		{
			name: "health check needs a slash",
			settings: AppSettings{
				Name:      "payments-api",
				Runtime:   "dotnet",
				Processes: map[string]Process{"web": {Type: "web", HealthCheck: "health"}},
			},
			want: "must start with /",
		},
		{
			name: "port out of range",
			settings: AppSettings{
				Name:      "payments-api",
				Runtime:   "dotnet",
				Processes: map[string]Process{"web": {Type: "web", Port: 70000}},
			},
			want: "out of range",
		},
		{
			name: "scaling bounds",
			settings: AppSettings{
				Name:      "payments-api",
				Runtime:   "dotnet",
				Processes: map[string]Process{"web": {Type: "web", Scaling: Scaling{MinScale: 4, MaxScale: 2}}},
			},
			want: "exceeds maxScale",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := test.settings.Validate()
			if test.want == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("error = %v, want %q", err, test.want)
			}
		})
	}
}

func TestEnvironmentValidation(t *testing.T) {
	valid := Environment{Tenant: "payments", App: "payments-api", Name: "dev", Tier: "dev", Cluster: "local"}

	if err := valid.Validate(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	badDigest := valid
	badDigest.Image = &Image{Repository: "ghcr.io/platform/payments-api", Digest: "sha256:abc"}
	if err := badDigest.Validate(); err == nil || !strings.Contains(err.Error(), "must match sha256") {
		t.Fatalf("error = %v, want digest error", err)
	}

	badTier := valid
	badTier.Name = "production"
	badTier.Tier = "prod"
	if err := badTier.Validate(); err == nil || !strings.Contains(err.Error(), "requires the environment name") {
		t.Fatalf("error = %v, want name/tier error", err)
	}

	badPreview := valid
	badPreview.Name = "dev"
	badPreview.Tier = "preview"
	if err := badPreview.Validate(); err == nil || !strings.Contains(err.Error(), "pr-<id>") {
		t.Fatalf("error = %v, want preview name error", err)
	}

	tooLong := Environment{Tenant: strings.Repeat("a", 40), App: strings.Repeat("b", 20), Name: "dev", Tier: "dev", Cluster: "local"}
	if err := tooLong.Validate(); err == nil || !strings.Contains(err.Error(), "exceeds 63") {
		t.Fatalf("error = %v, want namespace length error", err)
	}
}

func TestTenantValidationRejectsDuplicateApps(t *testing.T) {
	settings := AppSettings{
		Name:      "payments-api",
		Runtime:   "dotnet",
		Processes: map[string]Process{"web": {Type: "web"}},
	}
	tenant := Tenant{
		Name: "payments",
		Apps: []TenantApp{
			{Settings: settings},
			{Settings: settings},
		},
	}

	if err := tenant.Validate(); err == nil || !strings.Contains(err.Error(), "listed twice") {
		t.Fatalf("error = %v, want duplicate app error", err)
	}
}

func TestRenderRequiresSubjectFormatter(t *testing.T) {
	tenant := Tenant{Name: "sandbox"}
	if _, err := RenderTenant(tenant, Options{}); err == nil {
		t.Fatal("expected an error without a subject formatter")
	}
}
