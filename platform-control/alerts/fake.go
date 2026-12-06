package alerts

import (
	"context"
	"sync"

	"app/renderer"
)

// Fake is an in-memory Backend for tests. It records the specs it rendered and
// answers Active with the configured alerts.
type Fake struct {
	ActiveValue []ActiveAlert
	ActiveErr   error
	RenderErr   error
	Files       renderer.Files

	mutex sync.Mutex
	specs []Spec
}

func NewFake() *Fake {
	return &Fake{Files: renderer.Files{}}
}

func (f *Fake) Render(spec Spec) (renderer.Files, error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	f.specs = append(f.specs, spec)
	if f.RenderErr != nil {
		return nil, f.RenderErr
	}

	files := renderer.Files{}
	for path, content := range f.Files {
		files[path] = content
	}

	return files, nil
}

func (f *Fake) Active(ctx context.Context, tenant string) ([]ActiveAlert, error) {
	if f.ActiveErr != nil {
		return nil, f.ActiveErr
	}

	return append([]ActiveAlert(nil), f.ActiveValue...), nil
}

// Rendered returns the specs the fake has rendered.
func (f *Fake) Rendered() []Spec {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	return append([]Spec(nil), f.specs...)
}
