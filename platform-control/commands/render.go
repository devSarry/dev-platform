package commands

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"

	"go.laravel.com/console"

	"app/renderer"
)

// Render writes a tenant JSON document as a deploy repository.
type Render struct {
	input string
	out   string
}

func (*Render) Name() string        { return "platform:render" }
func (*Render) Description() string { return "Render tenant manifests into a deploy directory" }

func (r *Render) Flags(flags *flag.FlagSet) {
	flags.StringVar(&r.input, "input", "", "Path to the tenant `JSON` file")
	flags.StringVar(&r.out, "out", "", "Directory to write the rendered manifests to")
}

func (r *Render) Run(_ context.Context, c *console.Console) error {
	if r.input == "" {
		return errors.New("--input is required")
	}
	if r.out == "" {
		return errors.New("--out is required")
	}

	content, err := os.ReadFile(r.input)
	if err != nil {
		return fmt.Errorf("read tenant: %w", err)
	}

	var tenant renderer.Tenant
	if err := json.Unmarshal(content, &tenant); err != nil {
		return fmt.Errorf("decode tenant: %w", err)
	}

	files, err := renderer.RenderTenant(tenant, renderer.Options{
		SubjectFormatter: renderer.LocalSubjects,
	})
	if err != nil {
		return err
	}
	if err := renderer.WriteTenant(r.out, tenant, files); err != nil {
		return err
	}

	c.Successf("Rendered %d files for tenant %s into %s.", len(files), tenant.Name, r.out)
	for _, path := range files.Paths() {
		c.Line(path)
	}

	return nil
}
