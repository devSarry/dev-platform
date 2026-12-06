package alerts

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"app/models"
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
		query, render := cloudQuery(rule)
		if !render {
			continue
		}
		objects = append(objects, alertPolicy(spec, rule, query, channelNames))
	}

	content, err := yamlDocument(objects...)
	if err != nil {
		return nil, err
	}
	if hasResourceRules(spec.Rules) {
		content = append([]byte(cloudResourceNotes), content...)
	}

	return renderer.Files{directory + "/policies.yaml": content}, nil
}

// cloudResourceNotes documents how the local exporter rules map to Google
// Cloud metrics. Cloud Monitoring renders through Managed Prometheus, whose
// metric names are UTF-8 and therefore selected through __name__.
const cloudResourceNotes = `# Managed resource rule mapping notes:
# - database rules use Cloud SQL for Postgres metrics exported to Managed
#   Prometheus as prometheus.googleapis.com/cloudsql_googleapis_com_database_*.
#   The local expression selects one environment database by datname; here the
#   filter is database_id, which Cloud SQL fills with project:instance:database.
# - cache_down uses absent() on the Memorystore uptime series. Cloud Monitoring
#   exposes no up gauge for Memorystore, so a missing series is the equivalent
#   signal.
# - cache_memory is not rendered on GCP: Memorystore publishes used memory but
#   no maxmemory setting to compare it against.
`

func hasResourceRules(rules []Rule) bool {
	for _, rule := range rules {
		if rule.Target != "" {
			return true
		}
	}

	return false
}

// cloudQuery translates a resource rule to its Managed Prometheus equivalent.
// Application rules already use metric names that exist in Managed Prometheus.
func cloudQuery(rule Rule) (string, bool) {
	switch rule.Key {
	case models.AlertDatabaseDown:
		return managedMetric("cloudsql_googleapis_com_database_up", "database_id", rule.Target) + " == 0", true
	case models.AlertDatabaseConnections:
		return fmt.Sprintf(
			"100 * max(%s) / clamp_min(max(%s), 1) > %s",
			managedMetric("cloudsql_googleapis_com_database_postgresql_num_backends", "database_id", rule.Target),
			managedMetric("cloudsql_googleapis_com_database_postgresql_settings_max_connections", "", ""),
			formatFloat(rule.Threshold),
		), true
	case models.AlertDatabaseSize:
		return fmt.Sprintf(
			"%s > %s",
			managedMetric("cloudsql_googleapis_com_database_disk_bytes_used", "database_id", rule.Target),
			formatFloat(rule.Threshold*1024*1024*1024),
		), true
	case models.AlertCacheDown:
		return "absent(" + managedMetric("redis_googleapis_com_instance_uptime", "instance_id", rule.Target) + ")", true
	case models.AlertCacheMemory:
		return "", false
	default:
		return rule.Expr, true
	}
}

func managedMetric(name, label, value string) string {
	matchers := []string{`__name__="prometheus.googleapis.com/` + name + `/gauge"`}
	if label != "" {
		matchers = append(matchers, label+"="+strconv.Quote(value))
	}

	return "{" + strings.Join(matchers, ",") + "}"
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

func alertPolicy(spec Spec, rule Rule, query string, channelNames []string) monitoringAlertPolicyManifest {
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
					Query:    query,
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
