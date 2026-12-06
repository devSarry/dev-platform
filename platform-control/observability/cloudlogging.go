package observability

import (
	"context"
	"errors"
)

// ErrNotImplemented marks an adapter that is not built yet.
var ErrNotImplemented = errors.New("observability: not implemented")

// CloudLogging is the future Cloud Logging adapter. Kubernetes pod logs vanish
// when a workload scales to zero, so history will come from Cloud Logging.
type CloudLogging struct{}

// NewCloudLogging builds the Cloud Logging log reader.
func NewCloudLogging() Logs {
	return &CloudLogging{}
}

// Query is not implemented yet.
func (CloudLogging) Query(context.Context, LogQuery) ([]LogLine, error) {
	return nil, ErrNotImplemented
}
