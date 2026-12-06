package secrets

import (
	"context"
	"time"
)

// gcpStore is the future GCP Secret Manager adapter. It is selectable today so
// the wiring is complete, but reads and writes report that it is not built yet.
type gcpStore struct{}

func (gcpStore) Put(context.Context, string, map[string]string) error {
	return ErrNotImplemented
}

func (gcpStore) Delete(context.Context, string, ...string) error {
	return ErrNotImplemented
}

func (gcpStore) Names(context.Context, string) (map[string]time.Time, error) {
	return nil, ErrNotImplemented
}

func (gcpStore) Value(context.Context, string, string) (string, bool, error) {
	return "", false, ErrNotImplemented
}
