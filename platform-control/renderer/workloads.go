package renderer

import (
	"sort"
	"strconv"
)

const (
	commandRunLabel       = "platform.example.com/command-run"
	defaultCommandTimeout = 900
)

func renderBase(files Files, tenant string, settings AppSettings) error {
	base := "apps/" + settings.Name + "/base"
	resources := []string{}
	broker := false

	for _, name := range sortedKeys(settings.Processes) {
		process := settings.Processes[name]
		if process.Type == "job" && process.Trigger != nil && process.Trigger.PreDeploy {
			continue
		}

		objects, err := baseObjects(tenant, settings, name, process)
		if err != nil {
			return err
		}
		content, err := document(objects...)
		if err != nil {
			return err
		}
		if err := files.add(base+"/"+name+".yaml", content); err != nil {
			return err
		}
		resources = append(resources, name+".yaml")

		if process.Type == "handler" ||
			(process.Trigger != nil && (process.Trigger.Event != "" || process.Trigger.PubsubSubscription != "")) {
			broker = true
		}
	}

	if broker {
		content, err := document(brokerManifest{
			APIVersion: "eventing.knative.dev/v1",
			Kind:       "Broker",
			Metadata: objectMeta{
				Name:   "default",
				Labels: appLabels(tenant, settings.Name),
			},
		})
		if err != nil {
			return err
		}
		if err := files.add(base+"/broker.yaml", content); err != nil {
			return err
		}
		resources = append(resources, "broker.yaml")
	}

	sort.Strings(resources)
	content, err := document(kustomizationFile{
		APIVersion: "kustomize.config.k8s.io/v1beta1",
		Kind:       "Kustomization",
		Resources:  resources,
	})
	if err != nil {
		return err
	}

	return files.add(base+"/kustomization.yaml", content)
}

func renderPreDeployBase(files Files, tenant string, settings AppSettings) error {
	base := "apps/" + settings.Name + "/predeploy"
	resources := []string{}

	for _, name := range sortedKeys(settings.Processes) {
		process := settings.Processes[name]
		if process.Type != "job" || process.Trigger == nil || !process.Trigger.PreDeploy {
			continue
		}

		content, err := document(preDeployJob(tenant, settings, name, process))
		if err != nil {
			return err
		}
		if err := files.add(base+"/"+name+".yaml", content); err != nil {
			return err
		}
		resources = append(resources, name+".yaml")
	}

	sort.Strings(resources)
	content, err := document(kustomizationFile{
		APIVersion: "kustomize.config.k8s.io/v1beta1",
		Kind:       "Kustomization",
		Resources:  resources,
	})
	if err != nil {
		return err
	}

	return files.add(base+"/kustomization.yaml", content)
}

// renderCommands writes one Job per command run plus an empty Kustomization
// when there are none, so Flux prunes Jobs for runs that dropped out of Git.
func renderCommands(files Files, settings AppSettings, environment Environment, timeoutSeconds int) error {
	directory := "apps/" + settings.Name + "/envs/" + environment.Name + "/commands"
	timeout := timeoutSeconds
	if timeout <= 0 {
		timeout = defaultCommandTimeout
	}

	process := settings.Processes["web"]
	runs := append([]CommandRun(nil), environment.Commands...)
	sort.Slice(runs, func(i, j int) bool { return runs[i].ID < runs[j].ID })

	resources := make([]string, 0, len(runs))
	for _, run := range runs {
		image := environment.Image.Repository + "@" + run.Image
		if run.Image == "" {
			image = environment.Image.Repository + "@" + environment.Image.Digest
		}

		labels := workloadLabels(environment.Tenant, settings.Name, "command")
		labels[commandRunLabel] = strconv.FormatInt(run.ID, 10)
		content, err := document(jobManifest{
			APIVersion: "batch/v1",
			Kind:       "Job",
			Metadata: objectMeta{
				Name:   settings.Name + "-cmd-" + strconv.FormatInt(run.ID, 10),
				Labels: labels,
			},
			Spec: batchJobSpec{
				TTLSecondsAfterFinished: intPointer(3600),
				BackoffLimit:            intPointer(0),
				ActiveDeadlineSeconds:   intPointer(timeout),
				Template: jobSpecTemplate{
					Metadata: templateMeta{Labels: labels},
					Spec: podSpec{
						ServiceAccountName: settings.Name,
						Containers: []container{{
							Name:    "app",
							Image:   image,
							Args:    run.Args,
							EnvFrom: envFrom(settings.Name),
							Resources: resourceRequirements{
								Requests: resourceList{CPU: processCPU(process), Memory: processMemory(process)},
								Limits:   resourceList{Memory: processMemory(process)},
							},
						}},
						RestartPolicy: "Never",
					},
				},
			},
		})
		if err != nil {
			return err
		}

		name := strconv.FormatInt(run.ID, 10) + ".yaml"
		if err := files.add(directory+"/"+name, content); err != nil {
			return err
		}
		resources = append(resources, name)
	}

	content, err := document(kustomizationFile{
		APIVersion: "kustomize.config.k8s.io/v1beta1",
		Kind:       "Kustomization",
		Namespace:  environment.Namespace(),
		Resources:  resources,
	})
	if err != nil {
		return err
	}

	return files.add(directory+"/kustomization.yaml", content)
}

func baseObjects(tenant string, settings AppSettings, name string, process Process) ([]any, error) {
	labels := workloadLabels(tenant, settings.Name, name)

	switch process.Type {
	case "web", "handler":
		service := knativeService(tenant, settings, name, process)
		if process.Type == "web" {
			return []any{service}, nil
		}

		sink := objectReference{
			APIVersion: "serving.knative.dev/v1",
			Kind:       "Service",
			Name:       knativeServiceName(settings.Name, name),
		}
		objects := []any{service}
		return append(objects, triggerObjects(tenant, settings.Name, name, process, sink)...), nil
	case "job":
		sink := objectReference{
			APIVersion: "sinks.knative.dev/v1alpha1",
			Kind:       "JobSink",
			Name:       settings.Name + "-" + name,
		}
		objects := []any{jobSink(tenant, settings, name, process)}
		return append(objects, triggerObjects(tenant, settings.Name, name, process, sink)...), nil
	case "worker":
		return []any{
			workerDeployment(tenant, settings, name, process),
			workerAutoscaler(tenant, settings, name, process, labels),
		}, nil
	}

	return nil, nil
}

func knativeService(tenant string, settings AppSettings, name string, process Process) knativeServiceManifest {
	serviceName := knativeServiceName(settings.Name, name)
	labels := workloadLabels(tenant, settings.Name, name)
	if process.Type == "handler" {
		labels["networking.knative.dev/visibility"] = "cluster-local"
	}

	return knativeServiceManifest{
		APIVersion: "serving.knative.dev/v1",
		Kind:       "Service",
		Metadata: objectMeta{
			Name:   serviceName,
			Labels: labels,
		},
		Spec: knativeServiceSpec{
			Template: knativeRevisionTemplate{
				Metadata: templateMeta{
					Labels: workloadLabels(tenant, settings.Name, name),
				},
				Spec: podSpec{
					ServiceAccountName: settings.Name,
					Containers:         []container{containerFor(settings, name, process, true)},
				},
			},
		},
	}
}

func jobSink(tenant string, settings AppSettings, name string, process Process) jobSinkManifest {
	return jobSinkManifest{
		APIVersion: "sinks.knative.dev/v1alpha1",
		Kind:       "JobSink",
		Metadata: objectMeta{
			Name:   settings.Name + "-" + name,
			Labels: workloadLabels(tenant, settings.Name, name),
		},
		Spec: jobSinkSpec{
			Job: jobSpecWrapper{
				Spec: batchJobSpec{
					Template: jobSpecTemplate{
						Metadata: templateMeta{
							Labels: workloadLabels(tenant, settings.Name, name),
						},
						Spec: podSpec{
							ServiceAccountName: settings.Name,
							Containers:         []container{containerFor(settings, name, process, false)},
							RestartPolicy:      "Never",
						},
					},
				},
			},
		},
	}
}

func preDeployJob(tenant string, settings AppSettings, name string, process Process) jobManifest {
	return jobManifest{
		APIVersion: "batch/v1",
		Kind:       "Job",
		Metadata: objectMeta{
			Name:   settings.Name + "-" + name,
			Labels: workloadLabels(tenant, settings.Name, name),
		},
		Spec: batchJobSpec{
			TTLSecondsAfterFinished: intPointer(3600),
			BackoffLimit:            intPointer(1),
			Template: jobSpecTemplate{
				Metadata: templateMeta{
					Labels: workloadLabels(tenant, settings.Name, name),
				},
				Spec: podSpec{
					ServiceAccountName: settings.Name,
					Containers:         []container{containerFor(settings, name, process, false)},
					RestartPolicy:      "Never",
				},
			},
		},
	}
}

func workerDeployment(tenant string, settings AppSettings, name string, process Process) deploymentManifest {
	labels := workloadLabels(tenant, settings.Name, name)

	return deploymentManifest{
		APIVersion: "apps/v1",
		Kind:       "Deployment",
		Metadata: objectMeta{
			Name:   settings.Name + "-" + name,
			Labels: labels,
		},
		Spec: deploymentSpec{
			Selector: labelSelector{MatchLabels: selectorLabels(settings.Name, name)},
			Template: jobSpecTemplate{
				Metadata: templateMeta{Labels: labels},
				Spec: podSpec{
					ServiceAccountName: settings.Name,
					Containers:         []container{containerFor(settings, name, process, false)},
				},
			},
		},
	}
}

func workerAutoscaler(tenant string, settings AppSettings, name string, process Process, labels map[string]string) hpaManifest {
	minimum := process.Scaling.MinScale
	if minimum < 1 {
		minimum = 1
	}
	maximum := process.Scaling.MaxScale
	if maximum < 1 {
		maximum = 3
	}

	return hpaManifest{
		APIVersion: "autoscaling/v2",
		Kind:       "HorizontalPodAutoscaler",
		Metadata: objectMeta{
			Name:   settings.Name + "-" + name,
			Labels: labels,
		},
		Spec: hpaSpec{
			ScaleTargetRef: crossVersionObjectReference{
				APIVersion: "apps/v1",
				Kind:       "Deployment",
				Name:       settings.Name + "-" + name,
			},
			MinReplicas: minimum,
			MaxReplicas: maximum,
			Metrics: []metricSpec{{
				Type: "Resource",
				Resource: resourceMetricSource{
					Name: "cpu",
					Target: metricTarget{
						Type:               "Utilization",
						AverageUtilization: 80,
					},
				},
			}},
		},
	}
}

func triggerObjects(tenant, app, name string, process Process, sink objectReference) []any {
	trigger := process.Trigger
	labels := workloadLabels(tenant, app, name)
	metadata := objectMeta{Labels: labels}

	if trigger.Cron != "" {
		metadata.Name = app + "-" + name + "-schedule"
		return []any{pingSourceManifest{
			APIVersion: "sources.knative.dev/v1",
			Kind:       "PingSource",
			Metadata:   metadata,
			Spec: pingSourceSpec{
				Schedule: trigger.Cron,
				Sink:     destination{Ref: &sink},
			},
		}}
	}

	metadata.Name = app + "-" + name
	attributes := map[string]string{}
	switch {
	case trigger.Event != "":
		attributes["type"] = trigger.Event
	case trigger.PubsubSubscription != "":
		attributes["type"] = "google.cloud.pubsub.topic.v1.messagePublished"
		attributes["subscription"] = trigger.PubsubSubscription
	}

	return []any{triggerManifest{
		APIVersion: "eventing.knative.dev/v1",
		Kind:       "Trigger",
		Metadata:   metadata,
		Spec: triggerSpec{
			Broker:     "default",
			Filter:     &triggerFilter{Attributes: attributes},
			Subscriber: subscriber{Ref: &sink},
		},
	}}
}

func appLabels(tenant, app string) map[string]string {
	return map[string]string{
		"app.kubernetes.io/name":      app,
		"app.kubernetes.io/part-of":   tenant,
		"platform.example.com/tenant": tenant,
		"platform.example.com/app":    app,
	}
}
