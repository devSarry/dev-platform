package observability

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/httpclient"
)

// Knative 1.24's queue-proxy exports OpenTelemetry HTTP metrics through the
// Prometheus exporter (config-observability request-metrics-protocol:
// prometheus). Verified with `curl /metrics` on a queue-proxy pod and with
// Prometheus label queries:
//
//	http_server_request_duration_seconds_count / _bucket
//	  http_response_status_code, kn_service_name, serving_knative_dev_revision,
//	  k8s_namespace_name
//
// The other series we rely on:
//
//	kube_deployment_status_replicas_available   ready instances
//	container_cpu_usage_seconds_total           CPU, container="app"
//	container_memory_working_set_bytes          memory, container="app"
//	kube_pod_labels                             joins pods to their process
//	                                           (label_app_kubernetes_io_component)
//
// The kubelet/cAdvisor and kube-state-metrics series keep the standard
// namespace/deployment/pod/container labels.
const (
	RequestCountMetric   = "http_server_request_duration_seconds_count"
	RequestLatencyMetric = "http_server_request_duration_seconds_bucket"

	// Managed resource exporter metrics. postgres-exporter scrapes the shared
	// local Postgres server and redis-exporter scrapes Valkey; on GCP the same
	// alert expressions map to Cloud SQL and Memorystore through Managed
	// Prometheus naming (see alerts/cloudmonitoring.go).
	PostgresUpMetric            = "pg_up"
	PostgresBackendsMetric      = "pg_stat_database_numbackends"
	PostgresDatabaseSizeMetric  = "pg_database_size_bytes"
	PostgresMaxConnections      = "pg_settings_max_connections"
	RedisUpMetric               = "redis_up"
	RedisConnectedClientsMetric = "redis_connected_clients"
	RedisMemoryUsedMetric       = "redis_memory_used_bytes"
	RedisMaxMemoryMetric        = "redis_config_maxmemory"
)

const (
	requestCountMetric   = RequestCountMetric
	requestLatencyMetric = RequestLatencyMetric
)

// statusClasses are the response code buckets the Requests view displays.
var statusClasses = []struct {
	name  string
	regex string
}{
	{name: "2xx", regex: "2.."},
	{name: "3xx", regex: "3.."},
	{name: "4xx", regex: "4.."},
	{name: "5xx", regex: "5.."},
}

type prometheusMetrics struct {
	baseURL string
}

// NewPrometheusMetrics queries the Prometheus HTTP API. The PromQL only uses
// standard functions (rate, increase, histogram_quantile) so the same queries
// run against Google Managed Prometheus.
func NewPrometheusMetrics(baseURL string) Metrics {
	return &prometheusMetrics{baseURL: strings.TrimRight(baseURL, "/")}
}

func (p *prometheusMetrics) Overview(ctx context.Context, query MetricsQuery) (Overview, error) {
	query = normalizeMetricsQuery(query)
	window := rateWindow(query.Step)

	requests, err := p.rangeQuery(ctx, query, "sum(rate("+requestCountMetric+selector(query)+"["+promDuration(window)+"]))")
	if err != nil {
		return Overview{}, err
	}

	errorRate, err := p.rangeQuery(ctx, query, "100 * sum(rate("+requestCountMetric+selector(query, `http_response_status_code=~"5.."`)+"["+promDuration(window)+"])) / clamp_min(sum(rate("+requestCountMetric+selector(query)+"["+promDuration(window)+"])), 1e-9) or vector(0)")
	if err != nil {
		return Overview{}, err
	}

	p50, err := p.rangeQuery(ctx, query, "histogram_quantile(0.5, sum by (le) (rate("+requestLatencyMetric+selector(query)+"["+promDuration(window)+"])))")
	if err != nil {
		return Overview{}, err
	}

	p95, err := p.rangeQuery(ctx, query, "histogram_quantile(0.95, sum by (le) (rate("+requestLatencyMetric+selector(query)+"["+promDuration(window)+"])))")
	if err != nil {
		return Overview{}, err
	}

	instances, err := p.rangeQuery(ctx, query, instanceQuery(query))
	if err != nil {
		return Overview{}, err
	}

	cpu, err := p.rangeQuery(ctx, query, processQuery("rate(container_cpu_usage_seconds_total", query, "["+promDuration(window)+"])"))
	if err != nil {
		return Overview{}, err
	}

	memory, err := p.rangeQuery(ctx, query, processQuery("container_memory_working_set_bytes", query, ""))
	if err != nil {
		return Overview{}, err
	}

	totals, err := p.totals(ctx, query)
	if err != nil {
		return Overview{}, err
	}

	return Overview{
		Requests:   pointsOf(requests),
		ErrorRate:  pointsOf(errorRate),
		LatencyP50: pointsOf(p50),
		LatencyP95: pointsOf(p95),
		Instances:  pointsOf(instances),
		CPU:        processSeries(cpu),
		Memory:     processSeries(memory),
		Totals:     totals,
	}, nil
}

func (p *prometheusMetrics) Requests(ctx context.Context, query MetricsQuery) (RequestBreakdown, error) {
	query = normalizeMetricsQuery(query)
	window := rateWindow(query.Step)

	classes := make([]Series, 0, len(statusClasses))
	for _, class := range statusClasses {
		results, err := p.rangeQuery(ctx, query, "sum(rate("+requestCountMetric+selector(query, `http_response_status_code=~"`+class.regex+`"`)+"["+promDuration(window)+"]))")
		if err != nil {
			return RequestBreakdown{}, err
		}

		classes = append(classes, Series{Name: class.name, Points: pointsOf(results)})
	}

	rangeSeconds := int64(query.End.Sub(query.Start) / time.Second)
	if rangeSeconds < 1 {
		rangeSeconds = 1
	}

	requests, err := p.instantQuery(ctx, query, "sum by (serving_knative_dev_revision) (increase("+requestCountMetric+selector(query, `serving_knative_dev_revision!=""`)+"["+strconv.FormatInt(rangeSeconds, 10)+"s]))")
	if err != nil {
		return RequestBreakdown{}, err
	}

	errors, err := p.instantQuery(ctx, query, "sum by (serving_knative_dev_revision) (increase("+requestCountMetric+selector(query, `serving_knative_dev_revision!=""`, `http_response_status_code=~"5.."`)+"["+strconv.FormatInt(rangeSeconds, 10)+"s]))")
	if err != nil {
		return RequestBreakdown{}, err
	}

	latency, err := p.instantQuery(ctx, query, "histogram_quantile(0.95, sum by (serving_knative_dev_revision, le) (rate("+requestLatencyMetric+selector(query, `serving_knative_dev_revision!=""`)+"["+promDuration(window)+"])))")
	if err != nil {
		return RequestBreakdown{}, err
	}

	return RequestBreakdown{
		Classes:   classes,
		Revisions: revisionRows(requests, errors, latency),
	}, nil
}

func (p *prometheusMetrics) Summaries(ctx context.Context, namespaces []string, start, end time.Time, step time.Duration) (map[string]Summary, error) {
	namespaces = uniqueNamespaces(namespaces)
	if len(namespaces) == 0 {
		return map[string]Summary{}, nil
	}

	query := normalizeMetricsQuery(MetricsQuery{Start: start, End: end, Step: step})
	window := promDuration(query.Step)
	matcher := namespaceMatcher(namespaces)

	requests, err := p.rangeQuery(ctx, query, "sum by (namespace) (increase("+requestCountMetric+"{"+matcher+"}["+window+"]))")
	if err != nil {
		return nil, err
	}

	errors, err := p.rangeQuery(ctx, query, "sum by (namespace) (increase("+requestCountMetric+"{"+matcher+`,http_response_status_code=~"5.."}`+"["+window+"]))")
	if err != nil {
		return nil, err
	}

	summaries := make(map[string]Summary, len(namespaces))
	add := func(results []promResult, failed bool) {
		for _, result := range results {
			namespace := result.Metric["namespace"]
			if namespace == "" {
				continue
			}

			summary := summaries[namespace]
			points := pointsOf([]promResult{result})
			if failed {
				summary.Errors = sumPoints(points)
			} else {
				summary.Requests = sumPoints(points)
				summary.Points = points
			}
			summaries[namespace] = summary
		}
	}
	add(requests, false)
	add(errors, true)

	for namespace, summary := range summaries {
		if summary.Requests > 0 {
			summary.ErrorRate = math.Min(100, summary.Errors/summary.Requests*100)
		}
		summaries[namespace] = summary
	}

	return summaries, nil
}

// Validate checks that expr is a PromQL expression the server can parse. It
// runs the expression as an instant query without using the result.
func (p *prometheusMetrics) Validate(ctx context.Context, expr string) error {
	if strings.TrimSpace(expr) == "" {
		return fmt.Errorf("observability: the PromQL expression is empty")
	}

	_, err := p.get(ctx, "/api/v1/query", expr)

	return err
}

func (p *prometheusMetrics) totals(ctx context.Context, query MetricsQuery) (Totals, error) {
	rangeSeconds := int64(query.End.Sub(query.Start) / time.Second)
	if rangeSeconds < 1 {
		rangeSeconds = 1
	}

	requests, err := p.instantQuery(ctx, query, "sum(increase("+requestCountMetric+selector(query)+"["+strconv.FormatInt(rangeSeconds, 10)+"s]))")
	if err != nil {
		return Totals{}, err
	}

	errors, err := p.instantQuery(ctx, query, "sum(increase("+requestCountMetric+selector(query, `http_response_status_code=~"5.."`)+"["+strconv.FormatInt(rangeSeconds, 10)+"s]))")
	if err != nil {
		return Totals{}, err
	}

	totals := Totals{Requests: sumValues(requests), Errors: sumValues(errors)}
	if totals.Requests > 0 {
		totals.ErrorRate = math.Min(100, totals.Errors/totals.Requests*100)
	}

	return totals, nil
}

func (p *prometheusMetrics) rangeQuery(ctx context.Context, query MetricsQuery, promql string) ([]promResult, error) {
	response, err := p.get(ctx, "/api/v1/query_range", promql,
		"start", formatTimestamp(query.Start),
		"end", formatTimestamp(query.End),
		"step", strconv.FormatInt(int64(query.Step/time.Second), 10),
	)
	if err != nil {
		return nil, err
	}

	return response.Data.Result, nil
}

func (p *prometheusMetrics) instantQuery(ctx context.Context, query MetricsQuery, promql string) ([]promResult, error) {
	response, err := p.get(ctx, "/api/v1/query", promql, "time", formatTimestamp(query.End))
	if err != nil {
		return nil, err
	}

	return response.Data.Result, nil
}

func (p *prometheusMetrics) get(ctx context.Context, path, promql string, params ...string) (promResponse, error) {
	request := httpclient.QueryParam("query", promql)
	for i := 0; i+1 < len(params); i += 2 {
		request = request.QueryParam(params[i], params[i+1])
	}

	response, err := request.Timeout(15*time.Second).Get(ctx, p.baseURL+path)
	if err != nil {
		return promResponse{}, err
	}

	decoded, err := response.JSON[promResponse]()
	if err != nil {
		return promResponse{}, err
	}
	if decoded.Status != "success" {
		return promResponse{}, fmt.Errorf("observability: prometheus query failed: %s (%s)", decoded.Error, decoded.ErrorType)
	}

	return decoded, nil
}

type promResponse struct {
	Status    string `json:"status"`
	ErrorType string `json:"errorType"`
	Error     string `json:"error"`
	Data      struct {
		Result []promResult `json:"result"`
	} `json:"data"`
}

type promResult struct {
	Metric map[string]string `json:"metric"`
	Value  [2]any            `json:"value"`
	Values [][2]any          `json:"values"`
}

func selector(query MetricsQuery, extra ...string) string {
	matchers := []string{"namespace=" + strconv.Quote(query.Namespace)}
	if query.Service != "" {
		matchers = append(matchers, "serving_knative_dev_service="+strconv.Quote(query.Service))
	}
	matchers = append(matchers, extra...)

	return "{" + strings.Join(matchers, ",") + "}"
}

// namespaceMatcher matches several namespaces in one grouped query. Prometheus
// anchors label regexes to the whole value, so each name only needs its regex
// metacharacters escaped.
func namespaceMatcher(namespaces []string) string {
	escaped := make([]string, 0, len(namespaces))
	for _, namespace := range namespaces {
		escaped = append(escaped, regexp.QuoteMeta(namespace))
	}

	return "namespace=~" + strconv.Quote(strings.Join(escaped, "|"))
}

func uniqueNamespaces(namespaces []string) []string {
	seen := make(map[string]struct{}, len(namespaces))
	unique := make([]string, 0, len(namespaces))
	for _, namespace := range namespaces {
		if namespace == "" {
			continue
		}
		if _, ok := seen[namespace]; ok {
			continue
		}
		seen[namespace] = struct{}{}
		unique = append(unique, namespace)
	}
	sort.Strings(unique)

	return unique
}

func instanceQuery(query MetricsQuery) string {
	matchers := []string{"namespace=" + strconv.Quote(query.Namespace)}
	if query.Service != "" {
		matchers = append(matchers, `deployment=~`+strconv.Quote(regexp.QuoteMeta(query.Service)+"-.*"))
	}

	return "sum(kube_deployment_status_replicas_available{" + strings.Join(matchers, ",") + "}) or vector(0)"
}

func processQuery(function string, query MetricsQuery, suffix string) string {
	matchers := []string{"namespace=" + strconv.Quote(query.Namespace), `container="app"`}
	expression := function + "{" + strings.Join(matchers, ",") + "}" + suffix

	labelMatchers := []string{"namespace=" + strconv.Quote(query.Namespace), `label_app_kubernetes_io_component!=""`}
	if query.Service != "" {
		labelMatchers = append(labelMatchers, "label_serving_knative_dev_service="+strconv.Quote(query.Service))
	}

	return "sum by (label_app_kubernetes_io_component) (" + expression +
		" * on (namespace, pod) group_left (label_app_kubernetes_io_component) kube_pod_labels{" +
		strings.Join(labelMatchers, ",") + "})"
}

func pointsOf(results []promResult) []Point {
	if len(results) == 0 {
		return []Point{}
	}

	points := make([]Point, 0, len(results[0].Values))
	for _, pair := range results[0].Values {
		timestamp, ok := parseTimestamp(pair[0])
		if !ok {
			continue
		}
		value, ok := parseFloat(pair[1])
		if !ok || math.IsNaN(value) || math.IsInf(value, 0) {
			continue
		}
		points = append(points, Point{Time: timestamp, Value: value})
	}

	return points
}

func processSeries(results []promResult) []Series {
	series := make([]Series, 0, len(results))
	for _, result := range results {
		name := result.Metric["label_app_kubernetes_io_component"]
		if name == "" {
			continue
		}
		series = append(series, Series{Name: name, Points: pointsOf([]promResult{result})})
	}
	sort.Slice(series, func(i, j int) bool { return series[i].Name < series[j].Name })

	return series
}

func sumValues(results []promResult) float64 {
	total := 0.0
	for _, result := range results {
		if len(result.Value) != 2 {
			continue
		}
		if value, ok := parseFloat(result.Value[1]); ok && !math.IsNaN(value) {
			total += value
		}
	}

	return total
}

func sumPoints(points []Point) float64 {
	total := 0.0
	for _, point := range points {
		total += point.Value
	}

	return total
}

func revisionRows(requests, errors, latency []promResult) []RevisionRequests {
	rows := map[string]*RevisionRequests{}
	row := func(revision string) *RevisionRequests {
		if rows[revision] == nil {
			rows[revision] = &RevisionRequests{Revision: revision}
		}

		return rows[revision]
	}

	for _, result := range requests {
		if len(result.Value) == 2 {
			row(result.Metric["serving_knative_dev_revision"]).Requests, _ = parseFloat(result.Value[1])
		}
	}
	for _, result := range errors {
		if len(result.Value) == 2 {
			row(result.Metric["serving_knative_dev_revision"]).Errors, _ = parseFloat(result.Value[1])
		}
	}
	for _, result := range latency {
		if len(result.Value) == 2 {
			row(result.Metric["serving_knative_dev_revision"]).Latency95, _ = parseFloat(result.Value[1])
		}
	}

	list := make([]RevisionRequests, 0, len(rows))
	for _, item := range rows {
		if item.Requests > 0 {
			item.ErrorRate = math.Min(100, item.Errors/item.Requests*100)
		}
		list = append(list, *item)
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].Requests == list[j].Requests {
			return list[i].Revision > list[j].Revision
		}

		return list[i].Requests > list[j].Requests
	})

	return list
}

func normalizeMetricsQuery(query MetricsQuery) MetricsQuery {
	if query.Step <= 0 {
		query.Step = 60 * time.Second
	}
	if !query.End.IsZero() && !query.Start.IsZero() && query.Step > query.End.Sub(query.Start) {
		query.Step = query.End.Sub(query.Start)
	}
	if query.Step < time.Second {
		query.Step = time.Second
	}

	return query
}

func rateWindow(step time.Duration) time.Duration {
	window := step * 4
	if window < time.Minute {
		window = time.Minute
	}
	if window > time.Hour {
		window = time.Hour
	}

	return window
}

func promDuration(duration time.Duration) string {
	return strconv.FormatInt(int64(duration/time.Second), 10) + "s"
}

func formatTimestamp(value time.Time) string {
	return strconv.FormatFloat(float64(value.UnixMilli())/1000, 'f', 3, 64)
}

func parseTimestamp(value any) (time.Time, bool) {
	seconds, ok := parseFloat(value)
	if !ok {
		return time.Time{}, false
	}

	whole := int64(seconds)
	nanos := int64((seconds - float64(whole)) * 1e9)

	return time.Unix(whole, nanos).UTC(), true
}

func parseFloat(value any) (float64, bool) {
	switch typed := value.(type) {
	case float64:
		return typed, true
	case string:
		parsed, err := strconv.ParseFloat(typed, 64)
		if err != nil {
			return 0, false
		}

		return parsed, true
	case json.Number:
		parsed, err := typed.Float64()
		if err != nil {
			return 0, false
		}

		return parsed, true
	default:
		return 0, false
	}
}
