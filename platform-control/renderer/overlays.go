package renderer

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	secretsGenerationAnnotation = "platform.example.com/secrets-generation"
	forceSyncAnnotation         = "force-sync"
)

func renderEnvironment(files Files, tenant string, settings AppSettings, environment Environment, opts Options) error {
	directory := "apps/" + settings.Name + "/envs/" + environment.Name
	namespace := environment.Namespace()
	infraDirectory := directory + "/infra"

	namespaceContent, err := document(namespaceManifest{
		APIVersion: "v1",
		Kind:       "Namespace",
		Metadata: objectMeta{
			Name: namespace,
			Labels: map[string]string{
				"platform.example.com/tenant": tenant,
				"platform.example.com/app":    settings.Name,
				"platform.example.com/env":    environment.Name,
				"platform.example.com/tier":   environment.Tier,
			},
		},
	})
	if err != nil {
		return err
	}
	if err := files.add(infraDirectory+"/namespace.yaml", namespaceContent); err != nil {
		return err
	}

	rbacContent, err := document(roleBindingObjects(tenant, environment, opts.SubjectFormatter)...)
	if err != nil {
		return err
	}
	if err := files.add(infraDirectory+"/rbac.yaml", rbacContent); err != nil {
		return err
	}

	policyContent, err := document(
		resourceQuota(settings.Name, environment.Tier),
		limitRange(settings.Name, environment.Tier),
		defaultDenyNetworkPolicy(settings.Name),
	)
	if err != nil {
		return err
	}
	if err := files.add(infraDirectory+"/policy.yaml", policyContent); err != nil {
		return err
	}

	configContent, err := configObjects(tenant, settings, environment)
	if err != nil {
		return err
	}
	if err := files.add(infraDirectory+"/config.yaml", configContent); err != nil {
		return err
	}

	extraNames := make([]string, 0, len(environment.InfraExtras))
	for _, extra := range environment.InfraExtras {
		if err := validateExtraName(extra.Name); err != nil {
			return err
		}
		if err := files.add(infraDirectory+"/"+extra.Name, extra.Content); err != nil {
			return err
		}
		extraNames = append(extraNames, extra.Name)
	}

	infra, err := infraOverlay(namespace, extraNames)
	if err != nil {
		return err
	}
	if err := files.add(infraDirectory+"/kustomization.yaml", infra); err != nil {
		return err
	}

	if environment.Image == nil {
		return nil
	}

	overlay, err := appOverlay(files, settings, environment, namespace, opts.ComputePresets)
	if err != nil {
		return err
	}
	if err := files.add(directory+"/kustomization.yaml", overlay); err != nil {
		return err
	}

	if hasPreDeploy(settings) {
		preDeploy, err := preDeployOverlay(settings, environment, namespace, opts.ComputePresets)
		if err != nil {
			return err
		}
		if err := files.add(directory+"/predeploy/kustomization.yaml", preDeploy); err != nil {
			return err
		}
	}

	return renderCommands(files, settings, environment, opts.CommandTimeoutSeconds)
}

func infraOverlay(namespace string, extras []string) ([]byte, error) {
	resources := append([]string{"namespace.yaml", "rbac.yaml", "policy.yaml", "config.yaml"}, extras...)

	return document(kustomizationFile{
		APIVersion: "kustomize.config.k8s.io/v1beta1",
		Kind:       "Kustomization",
		Namespace:  namespace,
		Resources:  resources,
	})
}

func validateExtraName(name string) error {
	if name == "" || strings.ContainsAny(name, `/\`) || name == "." || name == ".." {
		return fmt.Errorf("renderer: invalid infra extra file name %q", name)
	}

	return nil
}

func roleBindingObjects(tenant string, environment Environment, formatter SubjectFormatter) []any {
	type binding struct {
		group string
		role  string
	}

	bindings := []binding{
		{group: environment.Groups.Owner, role: "edit"},
	}
	if environment.Tier == "prod" {
		bindings = append(bindings,
			binding{group: environment.Groups.Developer, role: "view"},
			binding{group: environment.Groups.Viewer, role: "view"},
			binding{group: environment.Groups.ProdDeployer, role: "edit"},
		)
	} else {
		bindings = append(bindings,
			binding{group: environment.Groups.Developer, role: "edit"},
			binding{group: environment.Groups.Viewer, role: "view"},
		)
	}

	objects := make([]any, 0, len(bindings)+1)
	objects = append(objects, serviceAccountManifest{
		APIVersion: "v1",
		Kind:       "ServiceAccount",
		Metadata: objectMeta{
			Name:   environment.App,
			Labels: appLabels(tenant, environment.App),
		},
	})

	for _, item := range bindings {
		objects = append(objects, roleBindingManifest{
			APIVersion: "rbac.authorization.k8s.io/v1",
			Kind:       "RoleBinding",
			Metadata: objectMeta{
				Name:   item.group,
				Labels: appLabels(tenant, environment.App),
			},
			RoleRef: roleRef{
				APIGroup: "rbac.authorization.k8s.io",
				Kind:     "ClusterRole",
				Name:     item.role,
			},
			Subjects: []Subject{formatter(item.group)},
		})
	}

	return objects
}

func resourceQuota(app, tier string) resourceQuotaManifest {
	hard := map[string]string{
		"requests.cpu":    "2",
		"requests.memory": "4Gi",
		"limits.memory":   "8Gi",
		"pods":            "20",
	}
	if tier == "preview" {
		hard = map[string]string{
			"requests.cpu":    "1",
			"requests.memory": "2Gi",
			"limits.memory":   "4Gi",
			"pods":            "10",
		}
	}

	return resourceQuotaManifest{
		APIVersion: "v1",
		Kind:       "ResourceQuota",
		Metadata:   objectMeta{Name: app + "-quota"},
		Spec:       quotaSpec{Hard: hard},
	}
}

func limitRange(app, tier string) limitRangeManifest {
	memory := "256Mi"
	if tier == "preview" {
		memory = "128Mi"
	}

	return limitRangeManifest{
		APIVersion: "v1",
		Kind:       "LimitRange",
		Metadata:   objectMeta{Name: app + "-defaults"},
		Spec: limitRangeSpec{
			Limits: []limitRangeItem{{
				Type:           "Container",
				Default:        resourceList{Memory: memory},
				DefaultRequest: resourceList{CPU: "25m", Memory: "64Mi"},
			}},
		},
	}
}

func defaultDenyNetworkPolicy(app string) networkPolicyManifest {
	namespacePeer := func(namespace string) networkPolicyPeer {
		return networkPolicyPeer{
			NamespaceSelector: &labelSelector{
				MatchLabels: map[string]string{"kubernetes.io/metadata.name": namespace},
			},
		}
	}

	return networkPolicyManifest{
		APIVersion: "networking.k8s.io/v1",
		Kind:       "NetworkPolicy",
		Metadata:   objectMeta{Name: app + "-default-deny"},
		Spec: networkPolicySpec{
			PodSelector: labelSelector{},
			PolicyTypes: []string{"Ingress"},
			Ingress: []networkPolicyIngressRule{{
				From: []networkPolicyPeer{
					namespacePeer("knative-serving"),
					namespacePeer("envoy-gateway-system"),
					namespacePeer("knative-eventing"),
					namespacePeer("observability"),
					{PodSelector: &labelSelector{}},
				},
			}},
		},
	}
}

func configObjects(tenant string, settings AppSettings, environment Environment) ([]byte, error) {
	data := map[string]string{}
	for key, value := range settings.Env.Plain {
		data[key] = value
	}
	for key, value := range environment.Env {
		data[key] = value
	}
	for key, value := range environment.ResourceEnv {
		data[key] = value
	}
	data["PLATFORM_TENANT"] = tenant
	data["PLATFORM_APP"] = settings.Name
	data["PLATFORM_ENV"] = environment.Name

	objects := []any{configMapManifest{
		APIVersion: "v1",
		Kind:       "ConfigMap",
		Metadata: objectMeta{
			Name:   settings.Name + "-env",
			Labels: appLabels(tenant, settings.Name),
		},
		Data: data,
	}}

	secrets := sortedStrings(append(append([]string(nil), settings.Env.Secrets...), environment.ResourceSecrets...))
	if len(secrets) > 0 {
		entries := make([]externalSecretData, 0, len(secrets))
		for _, secret := range secrets {
			entries = append(entries, externalSecretData{
				SecretKey: secret,
				RemoteRef: remoteRef{
					Key:      environment.Namespace(),
					Property: secret,
				},
			})
		}

		metadata := objectMeta{
			Name:   settings.Name + "-secrets",
			Labels: appLabels(tenant, settings.Name),
		}
		if environment.SecretsGeneration > 0 {
			metadata.Annotations = map[string]string{
				forceSyncAnnotation: strconv.Itoa(environment.SecretsGeneration),
			}
		}

		objects = append(objects, externalSecretManifest{
			APIVersion: "external-secrets.io/v1",
			Kind:       "ExternalSecret",
			Metadata:   metadata,
			Spec: externalSecretSpec{
				RefreshInterval: "1m",
				SecretStoreRef: secretStoreRef{
					Name: "platform-secrets",
					Kind: "ClusterSecretStore",
				},
				Target: externalSecretTarget{
					Name:           settings.Name + "-secrets",
					CreationPolicy: "Owner",
				},
				Data: entries,
			},
		})
	}

	return document(objects...)
}

func appOverlay(files Files, settings AppSettings, environment Environment, namespace string, presets map[string]ComputePreset) ([]byte, error) {
	overlay := kustomizationFile{
		APIVersion: "kustomize.config.k8s.io/v1beta1",
		Kind:       "Kustomization",
		Namespace:  namespace,
		Resources:  []string{"../../base"},
		Components: []string{"../../components/overrides"},
		Images: []kustomizationImage{{
			Name:    settings.Name,
			NewName: environment.Image.Repository,
			Digest:  environment.Image.Digest,
		}},
	}
	scheduler := environment.Scheduler == nil || *environment.Scheduler

	for _, name := range sortedKeys(settings.Processes) {
		process := settings.Processes[name]
		override := environment.Overrides[name]
		effective := applyOverride(process, override, presets)
		if !scheduler && process.Trigger != nil && process.Trigger.Cron != "" {
			overlay.Patches = append(overlay.Patches, deletePingSourcePatch(settings.Name+"-"+name+"-schedule"))
		}

		switch effective.Type {
		case "web", "handler":
			annotations := knativeAnnotations(effective, environment.Tier, environment.ScaleToZero, override)
			if environment.SecretsGeneration > 0 {
				annotations[secretsGenerationAnnotation] = strconv.Itoa(environment.SecretsGeneration)
			}
			overlay.Patches = append(overlay.Patches, autoscalingPatch(knativeServiceName(settings.Name, name), annotations))
			if patch, ok := resourcesPatch(patchTarget{
				Group: "serving.knative.dev", Version: "v1", Kind: "Service", Name: knativeServiceName(settings.Name, name),
			}, process, effective, "/spec/template/spec/containers/0/resources"); ok {
				overlay.Patches = append(overlay.Patches, patch)
			}
		case "worker":
			if patch, ok := resourcesPatch(patchTarget{
				Group: "apps", Version: "v1", Kind: "Deployment", Name: settings.Name + "-" + name,
			}, process, effective, "/spec/template/spec/containers/0/resources"); ok {
				overlay.Patches = append(overlay.Patches, patch)
			}
			if patch, ok := hpaPatch(settings.Name+"-"+name, override); ok {
				overlay.Patches = append(overlay.Patches, patch)
			}
			if environment.SecretsGeneration == 0 {
				continue
			}
			overlay.Patches = append(overlay.Patches, templateAnnotationPatch(
				patchTarget{Group: "apps", Version: "v1", Kind: "Deployment", Name: settings.Name + "-" + name},
				"/spec/template/metadata/annotations",
				environment.SecretsGeneration,
			))
		case "job":
			if patch, ok := resourcesPatch(patchTarget{
				Group: "sinks.knative.dev", Version: "v1alpha1", Kind: "JobSink", Name: settings.Name + "-" + name,
			}, process, effective, "/spec/job/spec/template/spec/containers/0/resources"); ok {
				overlay.Patches = append(overlay.Patches, patch)
			}
			if environment.SecretsGeneration == 0 || (process.Trigger != nil && process.Trigger.PreDeploy) {
				continue
			}
			overlay.Patches = append(overlay.Patches, templateAnnotationPatch(
				patchTarget{Group: "sinks.knative.dev", Version: "v1alpha1", Kind: "JobSink", Name: settings.Name + "-" + name},
				"/spec/job/spec/template/metadata/annotations",
				environment.SecretsGeneration,
			))
		}
	}

	if web, ok := settings.Processes["web"]; ok {
		override := environment.Overrides["web"]
		if override.WakeUpIntervalMinutes > 0 {
			content, err := keepWarmPingSource(settings, web, environment, namespace, override.WakeUpIntervalMinutes)
			if err != nil {
				return nil, err
			}
			if err := files.add("apps/"+settings.Name+"/envs/"+environment.Name+"/keepwarm.yaml", content); err != nil {
				return nil, err
			}
			overlay.Resources = append(overlay.Resources, "keepwarm.yaml")
		}
	}

	return document(overlay)
}

func resourcesPatch(target patchTarget, process, effective Process, path string) (kustomizationPatch, bool) {
	if processCPU(process) == processCPU(effective) && processMemory(process) == processMemory(effective) {
		return kustomizationPatch{}, false
	}

	return kustomizationPatch{
		Target: target,
		Patch: strings.Join([]string{
			"- op: add",
			"  path: " + path,
			"  value:",
			"    requests:",
			"      cpu: " + strconv.Quote(processCPU(effective)),
			"      memory: " + strconv.Quote(processMemory(effective)),
			"    limits:",
			"      memory: " + strconv.Quote(processMemory(effective)),
		}, "\n"),
	}, true
}

func hpaPatch(name string, override ProcessOverride) (kustomizationPatch, bool) {
	lines := []string{}
	if override.MinScale > 0 {
		lines = append(lines, "- op: replace", "  path: /spec/minReplicas", "  value: "+strconv.Itoa(override.MinScale))
	}
	if override.MaxScale > 0 {
		lines = append(lines, "- op: replace", "  path: /spec/maxReplicas", "  value: "+strconv.Itoa(override.MaxScale))
	}
	if len(lines) == 0 {
		return kustomizationPatch{}, false
	}

	return kustomizationPatch{
		Target: patchTarget{Group: "autoscaling", Version: "v2", Kind: "HorizontalPodAutoscaler", Name: name},
		Patch:  strings.Join(lines, "\n"),
	}, true
}

func deletePingSourcePatch(name string) kustomizationPatch {
	return kustomizationPatch{
		Target: patchTarget{Group: "sources.knative.dev", Version: "v1", Kind: "PingSource", Name: name},
		Patch: strings.Join([]string{
			"$patch: delete",
			"apiVersion: sources.knative.dev/v1",
			"kind: PingSource",
			"metadata:",
			"  name: " + name,
		}, "\n"),
	}
}

func keepWarmPingSource(settings AppSettings, web Process, environment Environment, namespace string, minutes int) ([]byte, error) {
	path := web.HealthCheck
	if path == "" {
		path = "/"
	}

	return document(pingSourceManifest{
		APIVersion: "sources.knative.dev/v1",
		Kind:       "PingSource",
		Metadata: objectMeta{
			Name:   settings.Name + "-keep-warm",
			Labels: workloadLabels(environment.Tenant, settings.Name, "web"),
		},
		Spec: pingSourceSpec{
			Schedule:    "*/" + strconv.Itoa(minutes) + " * * * *",
			ContentType: "application/json",
			Data:        "{}",
			Sink: destination{
				URI: "http://" + settings.Name + "." + namespace + ".svc.cluster.local" + path,
			},
		},
	})
}

func templateAnnotationPatch(target patchTarget, path string, generation int) kustomizationPatch {
	return kustomizationPatch{
		Target: target,
		Patch: strings.Join([]string{
			"- op: add",
			"  path: " + path,
			"  value:",
			"    " + secretsGenerationAnnotation + ": " + strconv.Quote(strconv.Itoa(generation)),
		}, "\n"),
	}
}

func preDeployOverlay(settings AppSettings, environment Environment, namespace string, presets map[string]ComputePreset) ([]byte, error) {
	overlay := kustomizationFile{
		APIVersion: "kustomize.config.k8s.io/v1beta1",
		Kind:       "Kustomization",
		Namespace:  namespace,
		Resources:  []string{"../../../predeploy"},
		Images: []kustomizationImage{{
			Name:    settings.Name,
			NewName: environment.Image.Repository,
			Digest:  environment.Image.Digest,
		}},
		NameSuffix: "-" + digestSuffix(environment.Image.Digest),
	}

	for _, name := range sortedKeys(settings.Processes) {
		process := settings.Processes[name]
		if process.Type != "job" || process.Trigger == nil || !process.Trigger.PreDeploy {
			continue
		}
		effective := applyOverride(process, environment.Overrides[name], presets)
		if patch, ok := resourcesPatch(patchTarget{
			Group: "batch", Version: "v1", Kind: "Job", Name: settings.Name + "-" + name,
		}, process, effective, "/spec/template/spec/containers/0/resources"); ok {
			overlay.Patches = append(overlay.Patches, patch)
		}
	}

	return document(overlay)
}

func digestSuffix(digest string) string {
	hex := strings.TrimPrefix(digest, "sha256:")
	if len(hex) > 8 {
		return hex[:8]
	}

	return hex
}
