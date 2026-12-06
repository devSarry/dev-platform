package gitops

import "context"

// Host is the deploy-repository boundary. Forgejo implements it today; a
// GitHub or GitLab adapter can replace it without changing the sync logic.
type Host interface {
	EnsureRepository(ctx context.Context, name string) (Repository, error)
}

// Repository is a deploy repository as the platform needs it.
type Repository struct {
	Name       string
	PushURL    string
	ClusterURL string

	authorName  string
	authorEmail string
}

// Change edits one checked-out repository.
type Change func(workspace Workspace) error

// Workspace is the file view of a checked-out repository. Paths are
// slash-separated and relative to the repository root.
type Workspace interface {
	Files() ([]string, error)
	Read(path string) ([]byte, error)
	Write(path string, content []byte) error
	Remove(path string) error
}

// Result describes one repository sync.
type Result struct {
	Repository string
	Changed    bool
	Commit     string
}
