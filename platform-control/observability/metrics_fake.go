package observability

import (
	"context"
	"sync"
	"time"
)

// MetricsFake is an in-memory Metrics implementation for tests.
type MetricsFake struct {
	OverviewValue  Overview
	Breakdown      RequestBreakdown
	SummariesValue map[string]Summary
	Err            error
	ValidateErr    error

	mutex          sync.Mutex
	queries        []MetricsQuery
	summaryQueries []SummaryQuery
	validated      []string
}

// SummaryQuery records one batched Summaries lookup.
type SummaryQuery struct {
	Namespaces []string
	Start      time.Time
	End        time.Time
	Step       time.Duration
}

// NewMetricsFake builds an empty fake metrics reader.
func NewMetricsFake() *MetricsFake {
	return &MetricsFake{}
}

// Overview returns the configured overview.
func (f *MetricsFake) Overview(ctx context.Context, query MetricsQuery) (Overview, error) {
	f.record(query)
	if f.Err != nil {
		return Overview{}, f.Err
	}

	return cloneOverview(f.OverviewValue), nil
}

// Requests returns the configured request breakdown.
func (f *MetricsFake) Requests(ctx context.Context, query MetricsQuery) (RequestBreakdown, error) {
	f.record(query)
	if f.Err != nil {
		return RequestBreakdown{}, f.Err
	}

	return cloneBreakdown(f.Breakdown), nil
}

// Summaries returns the configured per-namespace summaries.
func (f *MetricsFake) Summaries(ctx context.Context, namespaces []string, start, end time.Time, step time.Duration) (map[string]Summary, error) {
	f.recordSummaries(SummaryQuery{
		Namespaces: append([]string(nil), namespaces...),
		Start:      start,
		End:        end,
		Step:       step,
	})
	if f.Err != nil {
		return map[string]Summary{}, f.Err
	}

	summaries := make(map[string]Summary, len(f.SummariesValue))
	for namespace, summary := range f.SummariesValue {
		summary.Points = append([]Point(nil), summary.Points...)
		summaries[namespace] = summary
	}

	return summaries, nil
}

// Validate records an expression and reports the configured validation error.
func (f *MetricsFake) Validate(ctx context.Context, expr string) error {
	f.mutex.Lock()
	f.validated = append(f.validated, expr)
	f.mutex.Unlock()

	return f.ValidateErr
}

// Validated returns the expressions the fake has validated.
func (f *MetricsFake) Validated() []string {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	return append([]string(nil), f.validated...)
}

// Queries returns the environment queries the fake has answered.
func (f *MetricsFake) Queries() []MetricsQuery {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	return append([]MetricsQuery(nil), f.queries...)
}

// SummaryQueries returns the batched summaries lookups the fake has answered.
func (f *MetricsFake) SummaryQueries() []SummaryQuery {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	return append([]SummaryQuery(nil), f.summaryQueries...)
}

func (f *MetricsFake) record(query MetricsQuery) {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	f.queries = append(f.queries, query)
}

func (f *MetricsFake) recordSummaries(query SummaryQuery) {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	f.summaryQueries = append(f.summaryQueries, query)
}

func cloneOverview(value Overview) Overview {
	value.Requests = append([]Point(nil), value.Requests...)
	value.ErrorRate = append([]Point(nil), value.ErrorRate...)
	value.LatencyP50 = append([]Point(nil), value.LatencyP50...)
	value.LatencyP95 = append([]Point(nil), value.LatencyP95...)
	value.Instances = append([]Point(nil), value.Instances...)
	value.CPU = cloneSeries(value.CPU)
	value.Memory = cloneSeries(value.Memory)

	return value
}

func cloneBreakdown(value RequestBreakdown) RequestBreakdown {
	value.Classes = cloneSeries(value.Classes)
	value.Revisions = append([]RevisionRequests(nil), value.Revisions...)

	return value
}

func cloneSeries(series []Series) []Series {
	cloned := make([]Series, len(series))
	for i, item := range series {
		cloned[i] = Series{Name: item.Name, Points: append([]Point(nil), item.Points...)}
	}

	return cloned
}
