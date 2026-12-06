// Package observability reads application logs and metrics. The platform never
// writes to the observability backend; adapters implement the read-only Logs
// and Metrics ports.
package observability

import (
	"context"
	"time"
)

// LogQuery describes a log search within one environment namespace.
type LogQuery struct {
	Namespace     string
	Process       string
	Selector      string
	Since         time.Time
	Until         time.Time
	Contains      string
	Level         string
	Limit         int
	IncludeSystem bool
}

// LogLine is a single container log line.
type LogLine struct {
	Time      time.Time `json:"time"`
	Pod       string    `json:"pod"`
	Container string    `json:"container"`
	Process   string    `json:"process"`
	Revision  string    `json:"revision"`
	Level     string    `json:"level"`
	Message   string    `json:"message"`
}

// Logs searches an environment's logs. Implementations return the newest
// lines that match the query, oldest first.
type Logs interface {
	Query(ctx context.Context, query LogQuery) ([]LogLine, error)
}

// MetricsQuery describes a metrics window for one environment.
type MetricsQuery struct {
	Namespace string
	Service   string
	Start     time.Time
	End       time.Time
	Step      time.Duration
}

// Point is one sample in a time series.
type Point struct {
	Time  time.Time `json:"time"`
	Value float64   `json:"value"`
}

// Series is a named time series.
type Series struct {
	Name   string  `json:"name"`
	Points []Point `json:"points"`
}

// Totals summarises a metrics window.
type Totals struct {
	Requests  float64 `json:"requests"`
	Errors    float64 `json:"errors"`
	ErrorRate float64 `json:"error_rate"`
}

// Overview is the monitoring overview for one environment.
type Overview struct {
	Requests   []Point  `json:"requests"`
	ErrorRate  []Point  `json:"error_rate"`
	LatencyP50 []Point  `json:"latency_p50"`
	LatencyP95 []Point  `json:"latency_p95"`
	Instances  []Point  `json:"instances"`
	CPU        []Series `json:"cpu"`
	Memory     []Series `json:"memory"`
	Totals     Totals   `json:"totals"`
}

// RevisionRequests is one revision's request totals.
type RevisionRequests struct {
	Revision  string  `json:"revision"`
	Requests  float64 `json:"requests"`
	Errors    float64 `json:"errors"`
	ErrorRate float64 `json:"error_rate"`
	Latency95 float64 `json:"latency_p95"`
}

// RequestBreakdown is the requests view for one environment.
type RequestBreakdown struct {
	Classes   []Series           `json:"classes"`
	Revisions []RevisionRequests `json:"revisions"`
}

// Summary is the request traffic of one environment over a window.
type Summary struct {
	Requests  float64 `json:"requests"`
	Errors    float64 `json:"errors"`
	ErrorRate float64 `json:"error_rate"`
	Points    []Point `json:"points"`
}

// Metrics reads request, resource and instance metrics for an environment.
type Metrics interface {
	Overview(ctx context.Context, query MetricsQuery) (Overview, error)
	Requests(ctx context.Context, query MetricsQuery) (RequestBreakdown, error)
	Summaries(ctx context.Context, namespaces []string, start, end time.Time, step time.Duration) (map[string]Summary, error)
	Validate(ctx context.Context, expr string) error
}
