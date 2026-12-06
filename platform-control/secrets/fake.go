package secrets

import (
	"context"
	"sync"
	"time"
)

// Fake is an in-memory Store for tests.
type Fake struct {
	// Err makes every call fail.
	Err error

	mutex   sync.Mutex
	entries map[string]map[string]fakeEntry
}

type fakeEntry struct {
	value     string
	updatedAt time.Time
}

// NewFake builds an empty fake store.
func NewFake() *Fake {
	return &Fake{entries: map[string]map[string]fakeEntry{}}
}

func (f *Fake) Put(ctx context.Context, key string, values map[string]string) error {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	if f.Err != nil {
		return f.Err
	}

	entry, ok := f.entries[key]
	if !ok {
		entry = map[string]fakeEntry{}
		f.entries[key] = entry
	}

	now := time.Now().UTC()
	for name, value := range values {
		entry[name] = fakeEntry{value: value, updatedAt: now}
	}

	return nil
}

func (f *Fake) Delete(ctx context.Context, key string, names ...string) error {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	if f.Err != nil {
		return f.Err
	}

	entry, ok := f.entries[key]
	if !ok {
		return nil
	}
	for _, name := range names {
		delete(entry, name)
	}

	return nil
}

func (f *Fake) Names(ctx context.Context, key string) (map[string]time.Time, error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	if f.Err != nil {
		return nil, f.Err
	}

	names := make(map[string]time.Time, len(f.entries[key]))
	for name, entry := range f.entries[key] {
		names[name] = entry.updatedAt
	}

	return names, nil
}

// Value reads a stored value for adapters and assertions. Handlers never call
// it.
func (f *Fake) Value(ctx context.Context, key, name string) (string, bool, error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	if f.Err != nil {
		return "", false, f.Err
	}

	entry, ok := f.entries[key][name]
	if !ok {
		return "", false, nil
	}

	return entry.value, true, nil
}

// SeedValue reads a stored value without an error. Tests use it to assert what
// Put wrote.
func (f *Fake) SeedValue(key, name string) (string, bool) {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	entry, ok := f.entries[key][name]
	if !ok {
		return "", false
	}

	return entry.value, true
}

// Seed writes values without going through Put, for tests that only need the
// store to hold an existing secret.
func (f *Fake) Seed(key string, values map[string]string) {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	entry, ok := f.entries[key]
	if !ok {
		entry = map[string]fakeEntry{}
		f.entries[key] = entry
	}

	now := time.Now().UTC()
	for name, value := range values {
		entry[name] = fakeEntry{value: value, updatedAt: now}
	}
}
