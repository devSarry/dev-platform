package renderer

import (
	"bytes"
	"os/exec"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestClusterSettingsOverrides(t *testing.T) {
	scaleToZero := true
	image := &Image{
		Repository: "localhost:5001/sample/cluster",
		Digest:     "sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
	}
	tenant := Tenant{
		Name: "cluster",
		Apps: []TenantApp{{
			Settings: AppSettings{
				Name:    "cluster-demo",
				Runtime: "go",
				Processes: map[string]Process{
					"web":    {Type: "web", Port: 8080, HealthCheck: "/healthz"},
					"report": {Type: "job", Trigger: &Trigger{Cron: "0 2 * * *"}},
					"sync":   {Type: "worker"},
				},
			},
			Environments: []Environment{
				{
					Name:    "dev",
					Tier:    "dev",
					Cluster: "local",
					Image:   image,
					Overrides: map[string]ProcessOverride{
						"web": {
							Compute:               "flex-512",
							MinScale:              1,
							MaxScale:              3,
							Target:                50,
							ScaleToZero:           &scaleToZero,
							SleepAfterMinutes:     5,
							WakeUpIntervalMinutes: 2,
						},
						"sync": {Compute: "flex-1g", MinScale: 2, MaxScale: 4},
					},
				},
				{
					Name:    "prod",
					Tier:    "prod",
					Cluster: "local",
					Image:   image,
					Overrides: map[string]ProcessOverride{
						"web": {MinScale: 0},
					},
				},
			},
		}},
	}

	files, err := RenderTenant(tenant, Options{SubjectFormatter: LocalSubjects})
	if err != nil {
		t.Fatal(err)
	}

	patchesFor := func(content []byte, kind, name string) []string {
		t.Helper()
		overlay := kustomizationFile{}
		if err := yaml.Unmarshal(content, &overlay); err != nil {
			t.Fatal(err)
		}
		patches := []string{}
		for _, patch := range overlay.Patches {
			if patch.Target.Kind == kind && patch.Target.Name == name {
				patches = append(patches, patch.Patch)
			}
		}
		if len(patches) == 0 {
			t.Fatalf("no %s/%s patch:\n%s", kind, name, content)
		}

		return patches
	}
	patchFor := func(content []byte, kind, name string) string {
		t.Helper()
		return strings.Join(patchesFor(content, kind, name), "\n")
	}

	dev := files["apps/cluster-demo/envs/dev/kustomization.yaml"]
	web := patchFor(dev, "Service", "cluster-demo")
	for _, want := range []string{
		`autoscaling.knative.dev/min-scale: "1"`,
		`autoscaling.knative.dev/max-scale: "3"`,
		`autoscaling.knative.dev/target: "50"`,
		`autoscaling.knative.dev/scale-to-zero-pod-retention-period: "5m"`,
	} {
		if !strings.Contains(web, want) {
			t.Errorf("web autoscaling patch is missing %q:\n%s", want, web)
		}
	}
	if !strings.Contains(web, `cpu: "500m"`) || !strings.Contains(web, `memory: "512Mi"`) {
		t.Errorf("web compute patch does not use flex-512:\n%s", web)
	}

	sync := patchFor(dev, "HorizontalPodAutoscaler", "cluster-demo-sync")
	for _, want := range []string{"/spec/minReplicas", "value: 2", "/spec/maxReplicas", "value: 4"} {
		if !strings.Contains(sync, want) {
			t.Errorf("worker autoscaler patch is missing %q:\n%s", want, sync)
		}
	}

	keepWarm := string(files["apps/cluster-demo/envs/dev/keepwarm.yaml"])
	for _, want := range []string{
		"name: cluster-demo-keep-warm",
		`*/2 * * * *`,
		"uri: http://cluster-demo.cluster-cluster-demo-dev.svc.cluster.local/healthz",
	} {
		if !strings.Contains(keepWarm, want) {
			t.Errorf("wake-up PingSource is missing %q:\n%s", want, keepWarm)
		}
	}

	prod := patchFor(files["apps/cluster-demo/envs/prod/kustomization.yaml"], "Service", "cluster-demo")
	if !strings.Contains(prod, `autoscaling.knative.dev/min-scale: "1"`) {
		t.Errorf("prod must keep at least one instance:\n%s", prod)
	}

	if _, err := exec.LookPath("kustomize"); err != nil {
		return
	}

	root := t.TempDir()
	writeFiles(t, root, files)
	for path, content := range RenderOverridesScaffold("cluster-demo") {
		files[path] = content
	}
	writeFiles(t, root, RenderOverridesScaffold("cluster-demo"))
	built := buildAndCheck(t, root+"/apps/cluster-demo/envs/dev", image)
	if !bytes.Contains(built, []byte("cluster-demo-report-schedule")) {
		t.Error("the cron PingSource should exist while the scheduler is on")
	}
	if !bytes.Contains(built, []byte("cluster-demo-keep-warm")) {
		t.Error("the built overlay is missing the wake-up PingSource")
	}

	renamed := tenant
	renamed.Apps[0].Environments = []Environment{tenant.Apps[0].Environments[0]}
	renamed.Apps[0].Environments[0].Scheduler = boolPointer(false)
	withoutScheduler, err := RenderTenant(renamed, Options{SubjectFormatter: LocalSubjects})
	if err != nil {
		t.Fatal(err)
	}
	root = t.TempDir()
	writeFiles(t, root, withoutScheduler)
	writeFiles(t, root, RenderOverridesScaffold("cluster-demo"))
	built = buildAndCheck(t, root+"/apps/cluster-demo/envs/dev", image)
	if bytes.Contains(built, []byte("cluster-demo-report-schedule")) {
		t.Error("cron PingSource must be pruned when the scheduler is off")
	}
}
