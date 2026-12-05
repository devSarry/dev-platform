package renderer

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// WriteTenant writes rendered files below outDir and creates each app's
// overrides scaffold only when the file does not exist yet.
func WriteTenant(outDir string, tenant Tenant, files Files) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}

	for _, path := range files.Paths() {
		if err := writeFile(outDir, path, files[path]); err != nil {
			return err
		}
	}

	for _, app := range tenant.Apps {
		for path, content := range RenderOverridesScaffold(app.Settings.Name) {
			full, err := outputPath(outDir, path)
			if err != nil {
				return err
			}
			if _, err := os.Stat(full); err == nil {
				continue
			} else if !errors.Is(err, os.ErrNotExist) {
				return fmt.Errorf("inspect overrides scaffold: %w", err)
			}
			if err := writeFile(outDir, path, content); err != nil {
				return err
			}
		}
	}

	return nil
}

func writeFile(outDir, relative string, content []byte) error {
	full, err := outputPath(outDir, relative)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return fmt.Errorf("create directory for %s: %w", relative, err)
	}
	if err := os.WriteFile(full, content, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", relative, err)
	}

	return nil
}

func outputPath(outDir, relative string) (string, error) {
	clean := filepath.Clean(filepath.FromSlash(relative))
	if clean == "." || filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(os.PathSeparator)) {
		return "", fmt.Errorf("renderer: unsafe output path %q", relative)
	}

	return filepath.Join(outDir, clean), nil
}
