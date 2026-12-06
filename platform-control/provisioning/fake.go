package provisioning

import (
	"context"
	"strings"
	"sync"

	"app/renderer"
)

// Call records one method invocation on a Fake.
type Call struct {
	Kind    Kind
	Action  string
	Request Request
}

// Fake is an in-memory Provisioner for tests. Create one per kind so recorded
// calls carry the right Kind, or use Set to place the same fake in every slot.
type Fake struct {
	Kind Kind
	Err  error
	// Manifests is returned with every successful provision, so tests can
	// exercise the platform-owned manifest path.
	Manifests renderer.Files

	mu    sync.Mutex
	calls []Call
	state map[string]Provisioned
}

// NewFake builds an empty fake for kind.
func NewFake(kind Kind) *Fake {
	return &Fake{Kind: kind, state: map[string]Provisioned{}}
}

// Set returns a Set whose provisioners all answer with this fake. Use distinct
// fakes per kind when a test needs to assert which provisioner was called.
func (f *Fake) Set() Set {
	return Set{Database: f, Cache: f, Bucket: f, Email: f}
}

// Calls returns a copy of every recorded call.
func (f *Fake) Calls() []Call {
	f.mu.Lock()
	defer f.mu.Unlock()

	return append([]Call(nil), f.calls...)
}

// Provision records the request and returns credentials that stay stable until
// the next rotation.
func (f *Fake) Provision(ctx context.Context, request Request) (Provisioned, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.calls = append(f.calls, Call{Kind: f.Kind, Action: "provision", Request: request})
	if f.Err != nil {
		return Provisioned{}, f.Err
	}

	if provisioned, ok := f.state[request.Namespace]; ok {
		return provisioned, nil
	}

	provisioned := f.credentials(request.Namespace, "password")
	f.state[request.Namespace] = provisioned

	return provisioned, nil
}

// Rotate records the request and replaces the stored credentials.
func (f *Fake) Rotate(ctx context.Context, request Request) (Provisioned, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.calls = append(f.calls, Call{Kind: f.Kind, Action: "rotate", Request: request})
	if f.Err != nil {
		return Provisioned{}, f.Err
	}

	provisioned := f.credentials(request.Namespace, "rotated")
	f.state[request.Namespace] = provisioned

	return provisioned, nil
}

// Deprovision records the request and forgets the stored credentials.
func (f *Fake) Deprovision(ctx context.Context, request Request) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.calls = append(f.calls, Call{Kind: f.Kind, Action: "deprovision", Request: request})
	if f.Err != nil {
		return f.Err
	}

	delete(f.state, request.Namespace)

	return nil
}

func (f *Fake) credentials(namespace, generation string) Provisioned {
	return Provisioned{
		Env: map[string]string{
			"FAKE_HOST":   namespace,
			"FAKE_KIND":   string(f.Kind),
			"FAKE_REGION": "local",
		},
		Secrets: map[string]string{
			strings.ToUpper(string(f.Kind)) + "_PASSWORD": namespace + "-" + generation,
		},
		Manifests: f.Manifests,
		Summary:   map[string]string{"Fake": "true", "Namespace": namespace},
	}
}
