package renderer

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// Files is an in-memory view of a rendered deploy repository. The keys are
// slash-separated paths relative to the repository root; Paths sorts them.
type Files map[string][]byte

// Paths returns every file path in sorted order.
func (f Files) Paths() []string {
	paths := make([]string, 0, len(f))
	for path := range f {
		paths = append(paths, path)
	}
	sort.Strings(paths)

	return paths
}

func (f Files) add(path string, content []byte) error {
	if _, exists := f[path]; exists {
		return fmt.Errorf("renderer: duplicate output path %q", path)
	}
	f[path] = content

	return nil
}

// RenderTenant renders every application and environment of a tenant.
func RenderTenant(tenant Tenant, opts Options) (Files, error) {
	if opts.SubjectFormatter == nil {
		return nil, errors.New("renderer: a subject formatter is required")
	}
	if err := tenant.Validate(); err != nil {
		return nil, err
	}

	files := Files{}
	clusterFiles := map[string][]string{}

	for _, tenantApp := range tenant.Apps {
		settings := tenantApp.Settings

		if err := renderBase(files, tenant.Name, settings); err != nil {
			return nil, err
		}
		if hasPreDeploy(settings) {
			if err := renderPreDeployBase(files, tenant.Name, settings); err != nil {
				return nil, err
			}
		}

		for _, environment := range tenantApp.Environments {
			environment.Tenant = tenant.Name
			environment.App = settings.Name
			environment.Groups = GroupsFor(tenant.Name)

			if err := renderEnvironment(files, tenant.Name, settings, environment, opts.SubjectFormatter); err != nil {
				return nil, err
			}

			namespace := environment.Namespace()
			clusterFiles[environment.Cluster] = append(clusterFiles[environment.Cluster], namespace+".yaml")
			if hasPreDeploy(settings) && environment.Image != nil {
				clusterFiles[environment.Cluster] = append(clusterFiles[environment.Cluster], namespace+"-predeploy.yaml")
				if err := renderPreDeployFlux(files, tenant.Name, settings.Name, environment, namespace); err != nil {
					return nil, err
				}
			}
			if err := renderFlux(files, tenant.Name, settings.Name, environment, namespace, hasPreDeploy(settings) && environment.Image != nil); err != nil {
				return nil, err
			}
		}
	}

	for _, cluster := range sortedKeys(clusterFiles) {
		resources := clusterFiles[cluster]
		sort.Strings(resources)
		manifest := kustomizationFile{
			APIVersion: "kustomize.config.k8s.io/v1beta1",
			Kind:       "Kustomization",
			Resources:  resources,
		}
		content, err := document(manifest)
		if err != nil {
			return nil, err
		}
		if err := files.add("clusters/"+cluster+"/kustomization.yaml", content); err != nil {
			return nil, err
		}
	}

	return files, nil
}

// RenderOverridesScaffold returns the human-owned Kustomize component that is
// created once per application and never overwritten by the platform.
func RenderOverridesScaffold(app string) Files {
	content, err := marshal(componentManifest{
		APIVersion: "kustomize.config.k8s.io/v1alpha1",
		Kind:       "Component",
		Patches:    []any{},
	})
	if err != nil {
		panic(err)
	}

	return Files{
		"apps/" + app + "/components/overrides/kustomization.yaml": append([]byte(overridesHeader), content...),
	}
}

func renderPreDeployFlux(files Files, tenant, app string, environment Environment, namespace string) error {
	manifest := fluxKustomizationManifest{
		APIVersion: "kustomize.toolkit.fluxcd.io/v1",
		Kind:       "Kustomization",
		Metadata: objectMeta{
			Name:      namespace + "-predeploy",
			Namespace: "flux-system",
		},
		Spec: fluxKustomizationSpec{
			Interval: "1m",
			Path:     "./apps/" + app + "/envs/" + environment.Name + "/predeploy",
			Prune:    true,
			Wait:     true,
			Timeout:  "5m",
			Force:    true,
			SourceRef: fluxSourceRef{
				Kind: "GitRepository",
				Name: tenant + "-deploy",
			},
		},
	}

	content, err := document(manifest)
	if err != nil {
		return err
	}

	return files.add("clusters/"+environment.Cluster+"/"+namespace+"-predeploy.yaml", content)
}

func renderFlux(files Files, tenant, app string, environment Environment, namespace string, dependsOnPreDeploy bool) error {
	spec := fluxKustomizationSpec{
		Interval: "1m",
		Path:     "./apps/" + app + "/envs/" + environment.Name,
		Prune:    true,
		Wait:     true,
		Timeout:  "5m",
		SourceRef: fluxSourceRef{
			Kind: "GitRepository",
			Name: tenant + "-deploy",
		},
	}
	if dependsOnPreDeploy {
		spec.DependsOn = []fluxDependsOn{{Name: namespace + "-predeploy"}}
	}

	manifest := fluxKustomizationManifest{
		APIVersion: "kustomize.toolkit.fluxcd.io/v1",
		Kind:       "Kustomization",
		Metadata: objectMeta{
			Name:      namespace,
			Namespace: "flux-system",
		},
		Spec: spec,
	}

	content, err := document(manifest)
	if err != nil {
		return err
	}

	return files.add("clusters/"+environment.Cluster+"/"+namespace+".yaml", content)
}

func hasPreDeploy(settings AppSettings) bool {
	for _, process := range settings.Processes {
		if process.Type == "job" && process.Trigger != nil && process.Trigger.PreDeploy {
			return true
		}
	}

	return false
}

func knativeServiceName(app, process string) string {
	if process == "web" {
		return app
	}

	return app + "-" + process
}

func workloadLabels(tenant, app, process string) map[string]string {
	return map[string]string{
		"app.kubernetes.io/name":      app,
		"app.kubernetes.io/component": process,
		"app.kubernetes.io/part-of":   tenant,
		"platform.example.com/tenant": tenant,
		"platform.example.com/app":    app,
	}
}

func selectorLabels(app, process string) map[string]string {
	return map[string]string{
		"app.kubernetes.io/name":      app,
		"app.kubernetes.io/component": process,
	}
}

func processPort(process Process) int {
	if process.Port != 0 {
		return process.Port
	}

	return 8080
}

func processCPU(process Process) string {
	if process.CPU != "" {
		return process.CPU
	}

	return "100m"
}

func processMemory(process Process) string {
	if process.Memory != "" {
		return process.Memory
	}

	return "128Mi"
}

func containerFor(settings AppSettings, name string, process Process, withPort bool) container {
	result := container{
		Name:    "app",
		Image:   settings.Name,
		Args:    strings.Fields(process.Command),
		EnvFrom: envFrom(settings.Name),
		Resources: resourceRequirements{
			Requests: resourceList{CPU: processCPU(process), Memory: processMemory(process)},
			Limits:   resourceList{Memory: processMemory(process)},
		},
	}

	if withPort {
		port := processPort(process)
		result.Ports = []containerPort{{ContainerPort: port}}
		if process.HealthCheck != "" {
			result.ReadinessProbe = &probe{HTTPGet: httpGetAction{Path: process.HealthCheck, Port: port}}
		}
	}

	return result
}

func envFrom(app string) []envFromSource {
	return []envFromSource{
		{ConfigMapRef: &configMapEnvSource{Name: app + "-env"}},
		{SecretRef: &secretEnvSource{Name: app + "-secrets", Optional: boolPointer(true)}},
	}
}

func knativeAnnotations(process Process, tier string, scaleToZero *bool) map[string]string {
	minimum := 0
	switch tier {
	case "preview", "dev":
		minimum = 0
	case "staging":
		minimum = 1
		if scaleToZero != nil && *scaleToZero {
			minimum = 0
		}
	case "prod":
		minimum = 1
	}

	maximum := 3
	if tier == "prod" {
		maximum = 10
	}
	if process.Scaling.MaxScale > 0 {
		maximum = process.Scaling.MaxScale
	}

	annotations := map[string]string{
		"autoscaling.knative.dev/min-scale": strconv.Itoa(minimum),
		"autoscaling.knative.dev/max-scale": strconv.Itoa(maximum),
	}
	if process.Scaling.Target > 0 {
		annotations["autoscaling.knative.dev/target"] = strconv.Itoa(process.Scaling.Target)
	}
	if tier == "preview" {
		annotations["autoscaling.knative.dev/scale-to-zero-pod-retention-period"] = "0s"
		annotations["autoscaling.knative.dev/window"] = "30s"
	}

	return annotations
}

func autoscalingPatch(service string, annotations map[string]string) kustomizationPatch {
	lines := []string{
		"- op: add",
		"  path: /spec/template/metadata/annotations",
		"  value:",
	}
	for _, key := range sortedKeys(annotations) {
		lines = append(lines, "    "+key+": "+strconv.Quote(annotations[key]))
	}

	return kustomizationPatch{
		Target: patchTarget{
			Group:   "serving.knative.dev",
			Version: "v1",
			Kind:    "Service",
			Name:    service,
		},
		Patch: strings.Join(lines, "\n"),
	}
}
