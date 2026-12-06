package observability

import (
	"context"
	"sync"
)

// Fake is an in-memory Logs implementation for tests.
type Fake struct {
	Lines []LogLine
	Err   error

	mutex   sync.Mutex
	queries []LogQuery
}

// NewFake builds an empty fake log reader.
func NewFake() *Fake {
	return &Fake{}
}

// Query returns the configured lines after applying the same filters the
// Kubernetes adapter applies.
func (f *Fake) Query(ctx context.Context, query LogQuery) ([]LogLine, error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	f.queries = append(f.queries, query)
	if f.Err != nil {
		return nil, f.Err
	}

	limit := query.Limit
	if limit <= 0 {
		limit = defaultLogLimit
	}

	lines := []LogLine{}
	for _, line := range f.Lines {
		if matchesLogQuery(line, query) {
			lines = append(lines, line)
		}
	}
	if len(lines) > limit {
		lines = lines[len(lines)-limit:]
	}

	return append([]LogLine(nil), lines...), nil
}

// Queries returns the queries the fake has answered.
func (f *Fake) Queries() []LogQuery {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	return append([]LogQuery(nil), f.queries...)
}
