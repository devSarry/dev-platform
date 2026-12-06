package gitops

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// syncRepository clones the repository, applies change, and pushes a commit
// when the tree changed. A rejected push re-clones and tries again.
func syncRepository(ctx context.Context, repository Repository, message string, change Change) (Result, error) {
	var lastErr error
	for attempt := 1; attempt <= 3; attempt++ {
		result, retry, err := attemptSync(ctx, repository, message, change)
		switch {
		case err == nil:
			return result, nil
		case !retry:
			return Result{}, err
		default:
			lastErr = err
		}
	}

	return Result{}, fmt.Errorf("gitops: could not push %s after 3 attempts: %w", repository.Name, lastErr)
}

func attemptSync(ctx context.Context, repository Repository, message string, change Change) (Result, bool, error) {
	dir, err := os.MkdirTemp("", "platform-gitops-*")
	if err != nil {
		return Result{}, false, fmt.Errorf("gitops: create work directory: %w", err)
	}
	defer os.RemoveAll(dir)

	if _, err := runGit(ctx, "", repository, "clone", "--depth", "1", "--branch", "main", repository.PushURL, dir); err != nil {
		return Result{}, false, err
	}
	if err := change(dirWorkspace{dir: dir}); err != nil {
		return Result{}, false, err
	}

	head, err := runGit(ctx, dir, repository, "rev-parse", "--short", "HEAD")
	if err != nil {
		return Result{}, false, err
	}
	status, err := runGit(ctx, dir, repository, "status", "--porcelain")
	if err != nil {
		return Result{}, false, err
	}
	if strings.TrimSpace(status) == "" {
		return Result{Repository: repository.Name, Commit: strings.TrimSpace(head)}, false, nil
	}

	if _, err := runGit(ctx, dir, repository, "add", "-A"); err != nil {
		return Result{}, false, err
	}
	if _, err := runGit(ctx, dir, repository, "commit", "-m", message); err != nil {
		return Result{}, false, err
	}
	commit, err := runGit(ctx, dir, repository, "rev-parse", "--short", "HEAD")
	if err != nil {
		return Result{}, false, err
	}

	if _, err := runGit(ctx, dir, repository, "push", "origin", "HEAD:main"); err != nil {
		return Result{}, isRejectedPush(err), err
	}

	return Result{
		Repository: repository.Name,
		Changed:    true,
		Commit:     strings.TrimSpace(commit),
	}, false, nil
}

func runGit(ctx context.Context, dir string, repository Repository, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	if dir != "" {
		cmd.Dir = dir
	}
	cmd.Env = append(os.Environ(),
		"GIT_TERMINAL_PROMPT=0",
		"GIT_AUTHOR_NAME="+authorName(repository),
		"GIT_AUTHOR_EMAIL="+authorEmail(repository),
		"GIT_COMMITTER_NAME="+authorName(repository),
		"GIT_COMMITTER_EMAIL="+authorEmail(repository),
	)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		message := strings.TrimSpace(stderr.String())
		if message == "" {
			message = err.Error()
		}

		return "", fmt.Errorf("git %s: %s", args[0], redactRepositoryError(repository, message))
	}

	return stdout.String(), nil
}

func authorName(repository Repository) string {
	if repository.authorName != "" {
		return repository.authorName
	}

	return "Platform Bot"
}

func authorEmail(repository Repository) string {
	if repository.authorEmail != "" {
		return repository.authorEmail
	}

	return "platform-bot@dev.local"
}

func redactRepositoryError(repository Repository, message string) string {
	message = strings.ReplaceAll(message, repository.PushURL, redactedURL(repository))

	parsed, err := url.Parse(repository.PushURL)
	if err != nil || parsed.User == nil {
		return message
	}
	if password, ok := parsed.User.Password(); ok && password != "" {
		message = strings.ReplaceAll(message, password, "***")
	}
	message = strings.ReplaceAll(message, parsed.User.String()+"@", "***@")

	return message
}

func redactedURL(repository Repository) string {
	parsed, err := url.Parse(repository.PushURL)
	if err != nil {
		return repository.Name
	}
	parsed.User = nil

	return parsed.String()
}

func isRejectedPush(err error) bool {
	message := err.Error()

	return strings.Contains(message, "non-fast-forward") ||
		strings.Contains(message, "fetch first") ||
		strings.Contains(message, "rejected")
}

type dirWorkspace struct {
	dir string
}

func (w dirWorkspace) Files() ([]string, error) {
	var files []string
	err := filepath.WalkDir(w.dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if entry.Name() == ".git" {
				return filepath.SkipDir
			}

			return nil
		}

		relative, err := filepath.Rel(w.dir, path)
		if err != nil {
			return err
		}
		files = append(files, filepath.ToSlash(relative))

		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(files)

	return files, nil
}

func (w dirWorkspace) Read(path string) ([]byte, error) {
	full, err := w.path(path)
	if err != nil {
		return nil, err
	}

	return os.ReadFile(full)
}

func (w dirWorkspace) Write(path string, content []byte) error {
	full, err := w.path(path)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return err
	}

	return os.WriteFile(full, content, 0o644)
}

func (w dirWorkspace) Remove(path string) error {
	full, err := w.path(path)
	if err != nil {
		return err
	}

	return os.Remove(full)
}

func (w dirWorkspace) path(relative string) (string, error) {
	clean := filepath.Clean(filepath.FromSlash(relative))
	if clean == "." || filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(os.PathSeparator)) {
		return "", errors.New("gitops: unsafe repository path " + relative)
	}

	return filepath.Join(w.dir, clean), nil
}
