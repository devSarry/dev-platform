package gitops

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// FakeHost is an in-memory deploy-repository host for tests. It backs every
// repository with a file:// bare repository below Root.
type FakeHost struct {
	Root string

	repositories map[string]Repository
}

// NewFakeHost builds a FakeHost rooted at root, usually t.TempDir().
func NewFakeHost(root string) *FakeHost {
	return &FakeHost{Root: root, repositories: map[string]Repository{}}
}

// EnsureRepository creates the bare repository when it is missing.
func (f *FakeHost) EnsureRepository(ctx context.Context, name string) (Repository, error) {
	if repository, ok := f.repositories[name]; ok {
		return repository, nil
	}

	path := filepath.Join(f.Root, name+".git")
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		if err := seedBareRepository(ctx, path); err != nil {
			return Repository{}, err
		}
	} else if err != nil {
		return Repository{}, err
	}

	repository := Repository{
		Name:        name,
		PushURL:     "file://" + path,
		ClusterURL:  "http://git.example/platform/" + name + ".git",
		authorName:  "Test Bot",
		authorEmail: "bot@test.local",
	}
	f.repositories[name] = repository

	return repository, nil
}

func seedBareRepository(ctx context.Context, path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if _, err := execGit(ctx, "", "init", "--bare", path); err != nil {
		return err
	}
	if _, err := execGit(ctx, "", "--git-dir", path, "symbolic-ref", "HEAD", "refs/heads/main"); err != nil {
		return err
	}

	work, err := os.MkdirTemp("", "platform-gitops-seed-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)

	if _, err := execGit(ctx, "", "clone", path, work); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(work, "README.md"), []byte("seed\n"), 0o644); err != nil {
		return err
	}
	if _, err := execGit(ctx, work, "add", "-A"); err != nil {
		return err
	}
	if _, err := execGit(ctx, work, "commit", "-m", "seed"); err != nil {
		return err
	}
	if _, err := execGit(ctx, work, "push", "origin", "HEAD:main"); err != nil {
		return err
	}

	return nil
}

func execGit(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	if dir != "" {
		cmd.Dir = dir
	}
	cmd.Env = append(os.Environ(),
		"GIT_TERMINAL_PROMPT=0",
		"GIT_AUTHOR_NAME=Test Bot",
		"GIT_AUTHOR_EMAIL=bot@test.local",
		"GIT_COMMITTER_NAME=Test Bot",
		"GIT_COMMITTER_EMAIL=bot@test.local",
	)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		message := strings.TrimSpace(stderr.String())
		if message == "" {
			message = err.Error()
		}

		return "", fmt.Errorf("git %s: %s", args[0], message)
	}

	return stdout.String(), nil
}
