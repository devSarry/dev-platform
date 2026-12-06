package gitops

import (
	"context"
	"errors"
	"strings"

	"app/renderer"
)

// PutPlatformResourceManifests writes provisioner-owned manifests into the
// platform-owned repository. Tenants cannot edit these files.
func (g *GitOps) PutPlatformResourceManifests(ctx context.Context, files renderer.Files) (Result, error) {
	if !g.config.Enabled {
		return Result{}, ErrDisabled
	}

	paths := files.Paths()
	for _, path := range paths {
		if err := platformResourcePath(path); err != nil {
			return Result{}, err
		}
	}

	repository, err := g.host.EnsureRepository(ctx, platformTenantsRepo)
	if err != nil {
		return Result{}, err
	}

	return syncRepository(ctx, repository, "platform: write resource manifests", func(workspace Workspace) error {
		for _, path := range paths {
			if err := workspace.Write(path, files[path]); err != nil {
				return err
			}
		}

		return nil
	})
}

// DeletePlatformResourceManifests removes provisioner-owned manifests that a
// detached resource no longer needs.
func (g *GitOps) DeletePlatformResourceManifests(ctx context.Context, paths []string) (Result, error) {
	if !g.config.Enabled {
		return Result{}, ErrDisabled
	}
	if len(paths) == 0 {
		return Result{}, nil
	}
	for _, path := range paths {
		if err := platformResourcePath(path); err != nil {
			return Result{}, err
		}
	}

	repository, err := g.host.EnsureRepository(ctx, platformTenantsRepo)
	if err != nil {
		return Result{}, err
	}

	return syncRepository(ctx, repository, "platform: remove resource manifests", func(workspace Workspace) error {
		existing, err := workspace.Files()
		if err != nil {
			return err
		}

		present := make(map[string]bool, len(existing))
		for _, path := range existing {
			present[path] = true
		}
		for _, path := range paths {
			if !present[path] {
				continue
			}
			if err := workspace.Remove(path); err != nil {
				return err
			}
		}

		return nil
	})
}

func platformResourcePath(path string) error {
	if !strings.HasPrefix(path, "tenants/") || strings.Contains(path, "..") {
		return errors.New("gitops: resource manifests must live under tenants/: " + path)
	}

	return nil
}
