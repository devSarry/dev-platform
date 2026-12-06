package observability

import (
	"context"
	"sync"
)

// MetricsFake is an in-memory Metrics implementation for tests.
type MetricsFake struct {
	OverviewValue Overview
	Breakdown     RequestBreakdown
	Err           error

	mutex   sync.Mutex
	queries []MetricsQuery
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

// Queries returns the queries the fake has answered.
func (f *MetricsFake) Queries() []MetricsQuery {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	return append([]MetricsQuery(nil), f.queries...)
}

func (f *MetricsFake) record(query MetricsQuery) {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	f.queries = append(f.queries, query)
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
