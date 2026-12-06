package alerts

import (
	"context"
	"net/url"
	"strings"

	"app/renderer"
)

// cloudMonitoringBackend renders Config Connector resources. Cloud
// Monitoring's Slack channel type expects a Slack app token and channel name,
// not the incoming webhook URL a team pastes in. We therefore render Slack as a
// webhook-type channel that points at the platform relay, carrying the channel
// id in the query string; the relay (ALERTS_SLACK_RELAY_URL) forwards to the
// tenant's webhook that stays in secrets.Store and never in Git. Email uses the
// native email channel type.
type cloudMonitoringBackend struct {
	config Config
}

func newCloudMonitoring(cfg Config) *cloudMonitoringBackend {
	return &cloudMonitoringBackend{config: cfg}
}

func (c *cloudMonitoringBackend) Render(spec Spec) (renderer.Files, error) {
	directory := "tenants/" + spec.Tenant + "/alerts/" + spec.App + "/" + spec.Env
	objects := []any{}

	channelNames := []string{}
	for _, channel := range spec.Channels {
		switch channel.Kind {
		case "email":
			for _, address := range channel.Emails {
				name := resourceName(spec, channel.Name+"-"+strings.Split(address, "@")[0])
				objects = append(objects, notificationChannel(name, "email", channel.Name, map[string]string{
					"email_address": address,
				}))
				channelNames = append(channelNames, name)
			}
		case "slack":
			if c.config.SlackRelayURL == "" {
				continue
			}
			name := resourceName(spec, channel.Name)
			objects = append(objects, notificationChannel(name, "webhook", channel.Name, map[string]string{
				"url": c.config.SlackRelayURL + "?channel=" + url.QueryEscape(channel.Name),
			}))
			channelNames = append(channelNames, name)
		}
	}

	for _, rule := range spec.Rules {
		objects = append(objects, alertPolicy(spec, rule, channelNames))
	}

	content, err := yamlDocument(objects...)
	if err != nil {
		return nil, err
	}

	return renderer.Files{directory + "/policies.yaml": content}, nil
}

func (c *cloudMonitoringBackend) Active(ctx context.Context, tenant string) ([]ActiveAlert, error) {
	return nil, ErrNotImplemented
}

func notificationChannel(name, kind, displayName string, labels map[string]string) monitoringNotificationChannelManifest {
	return monitoringNotificationChannelManifest{
		APIVersion: "monitoring.cnrm.cloud.google.com/v1beta1",
		Kind:       "MonitoringNotificationChannel",
		Metadata:   objectMeta{Name: name},
		Spec: monitoringNotificationChannelSpec{
			Type:        kind,
			DisplayName: displayName,
			Labels:      labels,
		},
	}
}

func alertPolicy(spec Spec, rule Rule, channelNames []string) monitoringAlertPolicyManifest {
	refs := make([]monitoringChannelRef, 0, len(channelNames))
	for _, name := range channelNames {
		refs = append(refs, monitoringChannelRef{Name: name})
	}

	return monitoringAlertPolicyManifest{
		APIVersion: "monitoring.cnrm.cloud.google.com/v1beta1",
		Kind:       "MonitoringAlertPolicy",
		Metadata:   objectMeta{Name: strings.ToLower(spec.App + "-" + spec.Env + "-" + rule.Alert)},
		Spec: monitoringAlertPolicySpec{
			DisplayName:          spec.App + " · " + spec.Env + " · " + rule.Name,
			Combiner:             "OR",
			NotificationChannels: refs,
			Conditions: []monitoringCondition{{
				DisplayName: rule.Alert,
				ConditionPrometheusQueryLanguage: monitoringPromQL{
					Query:    rule.Expr,
					Duration: Duration(rule.For),
				},
			}},
			AlertStrategy: monitoringAlertStrategy{AutoClose: "30m"},
		},
	}
}

func resourceName(spec Spec, name string) string {
	plain := strings.ToLower(alertNamePattern.ReplaceAllString(name, "-"))
	return strings.Trim(spec.Tenant+"-"+spec.App+"-"+spec.Env+"-"+plain, "-")
}

type monitoringNotificationChannelManifest struct {
	APIVersion string                            `yaml:"apiVersion"`
	Kind       string                            `yaml:"kind"`
	Metadata   objectMeta                        `yaml:"metadata"`
	Spec       monitoringNotificationChannelSpec `yaml:"spec"`
}

type monitoringNotificationChannelSpec struct {
	Type        string            `yaml:"type"`
	DisplayName string            `yaml:"displayName"`
	Labels      map[string]string `yaml:"labels"`
}

type monitoringAlertPolicyManifest struct {
	APIVersion string                    `yaml:"apiVersion"`
	Kind       string                    `yaml:"kind"`
	Metadata   objectMeta                `yaml:"metadata"`
	Spec       monitoringAlertPolicySpec `yaml:"spec"`
}

type monitoringAlertPolicySpec struct {
	DisplayName          string                  `yaml:"displayName"`
	Combiner             string                  `yaml:"combiner"`
	Conditions           []monitoringCondition   `yaml:"conditions"`
	AlertStrategy        monitoringAlertStrategy `yaml:"alertStrategy"`
	NotificationChannels []monitoringChannelRef  `yaml:"notificationChannels,omitempty"`
}

type monitoringCondition struct {
	DisplayName                      string           `yaml:"displayName"`
	ConditionPrometheusQueryLanguage monitoringPromQL `yaml:"conditionPrometheusQueryLanguage"`
}

type monitoringPromQL struct {
	Query    string `yaml:"query"`
	Duration string `yaml:"duration"`
}

type monitoringAlertStrategy struct {
	AutoClose string `yaml:"autoClose"`
}

type monitoringChannelRef struct {
	Name string `yaml:"name"`
}
