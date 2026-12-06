package gitops

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"app/renderer"
)

func TestSyncTenantWritesManifestsAndOverridesScaffold(t *testing.T) {
	repo := newBareRepo(t, "sandbox-deploy")
	git := testClient(repo.root)

	result, err := git.syncTenantRepository(context.Background(), "sandbox", tenantFixture("echo", "dev"), "test")
	if err != nil {
		t.Fatal(err)
	}
	if !result.Changed || result.Commit == "" {
		t.Fatalf("expected a commit, got %+v", result)
	}

	namespace := gitShow(t, repo.bare, "apps/echo/envs/dev/infra/namespace.yaml")
	if !strings.HasPrefix(namespace, generatedHeader) || !strings.Contains(namespace, "name: sandbox-echo-dev") {
		t.Fatalf("unexpected namespace manifest:\n%s", namespace)
	}

	overrides := gitShow(t, repo.bare, "apps/echo/components/overrides/kustomization.yaml")
	if !strings.Contains(overrides, "Human-owned") {
		t.Fatalf("overrides scaffold was not written:\n%s", overrides)
	}

	flux := gitShow(t, repo.bare, "clusters/local/sandbox-echo-dev.yaml")
	if !strings.Contains(flux, "name: sandbox-echo-dev-infra") {
		t.Fatalf("unexpected Flux Kustomization:\n%s", flux)
	}

	cluster := gitShow(t, repo.bare, "clusters/local/kustomization.yaml")
	if !strings.HasPrefix(cluster, generatedHeader) || !strings.Contains(cluster, "- sandbox-echo-dev.yaml") {
		t.Fatalf("unexpected cluster kustomization:\n%s", cluster)
	}
}

func TestSyncTenantMakesNoCommitWhenNothingChanged(t *testing.T) {
	repo := newBareRepo(t, "sandbox-deploy")
	git := testClient(repo.root)
	tenant := tenantFixture("echo", "dev")

	if _, err := git.syncTenantRepository(context.Background(), "sandbox", tenant, "test"); err != nil {
		t.Fatal(err)
	}
	before := gitCommitCount(t, repo.bare)

	result, err := git.syncTenantRepository(context.Background(), "sandbox", tenant, "test")
	if err != nil {
		t.Fatal(err)
	}
	if result.Changed {
		t.Fatalf("expected no new commit, got %+v", result)
	}
	if result.Commit == "" {
		t.Fatal("expected the current HEAD commit to be reported")
	}
	if after := gitCommitCount(t, repo.bare); after != before {
		t.Fatalf("commit count changed from %s to %s", before, after)
	}
}

func TestSyncTenantPreservesHumanOverrides(t *testing.T) {
	repo := newBareRepo(t, "sandbox-deploy")
	git := testClient(repo.root)
	tenant := tenantFixture("echo", "dev")

	if _, err := git.syncTenantRepository(context.Background(), "sandbox", tenant, "test"); err != nil {
		t.Fatal(err)
	}

	custom := "# Human-owned Kustomize component.\napiVersion: kustomize.config.k8s.io/v1alpha1\nkind: Component\npatches: []\n# tuned by hand\n"
	commitFile(t, repo.bare, "apps/echo/components/overrides/kustomization.yaml", custom)

	if _, err := git.syncTenantRepository(context.Background(), "sandbox", tenant, "test"); err != nil {
		t.Fatal(err)
	}

	if got := gitShow(t, repo.bare, "apps/echo/components/overrides/kustomization.yaml"); got != custom {
		t.Fatalf("human overrides were overwritten:\n%s", got)
	}
}

func TestSyncTenantKeepsHandWrittenClusterManifestsListed(t *testing.T) {
	repo := newBareRepo(t, "sandbox-deploy")
	git := testClient(repo.root)
	tenant := tenantFixture("echo", "dev")

	if _, err := git.syncTenantRepository(context.Background(), "sandbox", tenant, "test"); err != nil {
		t.Fatal(err)
	}

	commitFile(t, repo.bare, "clusters/local/echo.yaml", "apiVersion: v1\nkind: ConfigMap\nmetadata:\n  name: echo\n")

	if _, err := git.syncTenantRepository(context.Background(), "sandbox", tenant, "test"); err != nil {
		t.Fatal(err)
	}

	cluster := gitShow(t, repo.bare, "clusters/local/kustomization.yaml")
	for _, want := range []string{"- echo.yaml", "- sandbox-echo-dev.yaml"} {
		if !strings.Contains(cluster, want) {
			t.Fatalf("cluster kustomization is missing %q:\n%s", want, cluster)
		}
	}
}

func TestSyncTenantDeletesGeneratedFilesForRemovedEnvironments(t *testing.T) {
	repo := newBareRepo(t, "sandbox-deploy")
	git := testClient(repo.root)

	if _, err := git.syncTenantRepository(context.Background(), "sandbox", tenantFixture("echo", "dev", "staging"), "test"); err != nil {
		t.Fatal(err)
	}

	if _, err := git.syncTenantRepository(context.Background(), "sandbox", tenantFixture("echo", "dev"), "test"); err != nil {
		t.Fatal(err)
	}

	if gitFileExists(t, repo.bare, "apps/echo/envs/staging/infra/namespace.yaml") {
		t.Fatal("staging infrastructure was not removed")
	}
	if gitFileExists(t, repo.bare, "clusters/local/sandbox-echo-dev-staging.yaml") {
		t.Fatal("staging Flux Kustomization was not removed")
	}

	cluster := gitShow(t, repo.bare, "clusters/local/kustomization.yaml")
	if strings.Contains(cluster, "sandbox-echo-dev-staging.yaml") {
		t.Fatalf("cluster kustomization still lists the removed staging environment:\n%s", cluster)
	}
	if !strings.Contains(cluster, "- sandbox-echo-dev.yaml") {
		t.Fatalf("cluster kustomization lost the dev environment:\n%s", cluster)
	}
}

func TestCredentialsAreRedactedFromErrors(t *testing.T) {
	repository := Repository{
		Name:        "sandbox-deploy",
		PushURL:     "http://platform-bot:super-secret@127.0.0.1:1/platform/sandbox-deploy.git",
		ClusterURL:  "http://forgejo:3000/platform/sandbox-deploy.git",
		authorName:  "Test Bot",
		authorEmail: "bot@test.local",
	}

	_, err := syncRepository(context.Background(), repository, "test", func(Workspace) error { return nil })
	if err == nil {
		t.Fatal("expected the clone to fail")
	}
	if strings.Contains(err.Error(), "super-secret") {
		t.Fatalf("error leaked the password: %v", err)
	}

	redacted := redactRepositoryError(repository, "fatal: unable to access '"+repository.PushURL+"'")
	if strings.Contains(redacted, "super-secret") || strings.Contains(redacted, "platform-bot:") {
		t.Fatalf("credentials were not redacted: %s", redacted)
	}
}

func TestForgejoHostEnsuresRepository(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v1/orgs/platform/repos" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		user, password, ok := r.BasicAuth()
		if !ok || user != "platform-bot" || password != "super-secret" {
			t.Errorf("unexpected credentials %q %q", user, password)
		}

		var body struct {
			Name     string `json:"name"`
			AutoInit bool   `json:"auto_init"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode body: %v", err)
		}
		if body.Name != "sandbox-deploy" || !body.AutoInit {
			t.Errorf("unexpected body %+v", body)
		}

		switch calls.Add(1) {
		case 1:
			w.WriteHeader(http.StatusCreated)
		case 2:
			w.WriteHeader(http.StatusConflict)
		default:
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	defer server.Close()

	host, err := NewHost(Config{
		Enabled:        true,
		Provider:       "forgejo",
		APIURL:         server.URL,
		Org:            "platform",
		Cluster:        "local",
		Username:       "platform-bot",
		Password:       "super-secret",
		ClusterBaseURL: "http://forgejo:3000",
	})
	if err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"sandbox-deploy", "sandbox-deploy"} {
		repository, err := host.EnsureRepository(context.Background(), name)
		if err != nil {
			t.Fatalf("ensure repository: %v", err)
		}
		if repository.Name != "sandbox-deploy" {
			t.Errorf("repository name is %q", repository.Name)
		}
		if !strings.Contains(repository.PushURL, "platform-bot:super-secret@") {
			t.Errorf("push URL lacks credentials: %s", repository.PushURL)
		}
		if repository.ClusterURL != "http://forgejo:3000/platform/sandbox-deploy.git" {
			t.Errorf("cluster URL is %q", repository.ClusterURL)
		}
	}

	if _, err := host.EnsureRepository(context.Background(), "sandbox-deploy"); err == nil {
		t.Fatal("expected an error for an unexpected status")
	}
}

func TestNewHostRejectsUnknownProvider(t *testing.T) {
	if _, err := NewHost(Config{Provider: "bitbucket"}); err == nil {
		t.Fatal("expected an unknown provider to fail")
	}
}

func TestConfigSelectsTheSubjectFormatter(t *testing.T) {
	local, err := Config{Subjects: "local"}.subjectFormatter()
	if err != nil {
		t.Fatal(err)
	}
	if subject := local("plat-payments-owner"); subject.Kind != "Group" || subject.Name != "plat-payments-owner" {
		t.Fatalf("unexpected local subject %+v", subject)
	}

	workforce, err := Config{Subjects: "workforce", WorkforcePool: "pool-1"}.subjectFormatter()
	if err != nil {
		t.Fatal(err)
	}
	subject := workforce("plat-payments-owner")
	if !strings.Contains(subject.Name, "workforcePools/pool-1/group/plat-payments-owner") {
		t.Fatalf("unexpected workforce subject %+v", subject)
	}

	if _, err := (Config{Subjects: "workforce"}).subjectFormatter(); err == nil {
		t.Fatal("expected a missing pool to fail")
	}
	if _, err := (Config{Subjects: "other"}).subjectFormatter(); err == nil {
		t.Fatal("expected an unknown subject format to fail")
	}
}

func TestPlatformTenantsFilesUseHostClusterURLs(t *testing.T) {
	entries := []tenantRepository{{
		Slug: "payments",
		Repository: Repository{
			Name:       "payments-deploy",
			ClusterURL: "https://github.example/platform/payments-deploy.git",
		},
	}}

	files, err := platformTenantsFiles(entries, "prod")
	if err != nil {
		t.Fatal(err)
	}

	wiring := string(files["clusters/prod/payments.yaml"])
	for _, want := range []string{
		"name: payments-deploy",
		"url: https://github.example/platform/payments-deploy.git",
		"name: tenant-payments",
		"path: ./clusters/prod",
	} {
		if !strings.Contains(wiring, want) {
			t.Fatalf("wiring is missing %q:\n%s", want, wiring)
		}
	}
	if strings.Contains(wiring, "forgejo") {
		t.Fatalf("wiring hard-codes the local host:\n%s", wiring)
	}

	cluster := string(files["clusters/prod/kustomization.yaml"])
	if !strings.Contains(cluster, "- payments.yaml") {
		t.Fatalf("cluster kustomization is missing the tenant:\n%s", cluster)
	}
}

func testClient(root string) *GitOps {
	return &GitOps{
		config:    Config{Enabled: true, Org: "platform", Cluster: "local"},
		host:      NewFakeHost(root),
		formatter: renderer.LocalSubjects,
	}
}

func tenantFixture(app string, environments ...string) renderer.Tenant {
	tenant := renderer.Tenant{
		Name: "sandbox",
		Apps: []renderer.TenantApp{{
			Settings: renderer.AppSettings{
				APIVersion: renderer.AppAPIVersion,
				Kind:       renderer.AppKind,
				Name:       app,
				Runtime:    "dotnet",
				Processes: map[string]renderer.Process{
					"web": {Type: "web", Port: 8080},
				},
			},
		}},
	}

	for _, environment := range environments {
		tenant.Apps[0].Environments = append(tenant.Apps[0].Environments, renderer.Environment{
			Name:    environment,
			Tier:    environment,
			Cluster: "local",
		})
	}

	return tenant
}

func newBareRepo(t *testing.T, name string) struct{ root, bare string } {
	t.Helper()

	root := t.TempDir()
	bare := filepath.Join(root, name+".git")
	if err := os.MkdirAll(filepath.Dir(bare), 0o755); err != nil {
		t.Fatal(err)
	}
	gitTest(t, "", "init", "--bare", bare)
	gitTest(t, "", "--git-dir", bare, "symbolic-ref", "HEAD", "refs/heads/main")

	work := t.TempDir()
	gitTest(t, "", "clone", bare, work)
	if err := os.WriteFile(filepath.Join(work, "README.md"), []byte("seed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitTest(t, work, "add", "-A")
	gitTest(t, work, "-c", "user.name=Seed", "-c", "user.email=seed@test.local", "commit", "-m", "seed")
	gitTest(t, work, "push", "origin", "HEAD:main")

	return struct{ root, bare string }{root: root, bare: bare}
}

func commitFile(t *testing.T, bare, path, content string) {
	t.Helper()

	work := t.TempDir()
	gitTest(t, "", "clone", bare, work)

	full := filepath.Join(work, filepath.FromSlash(path))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	gitTest(t, work, "add", "-A")
	gitTest(t, work, "-c", "user.name=Human", "-c", "user.email=human@test.local", "commit", "-m", "human edit")
	gitTest(t, work, "push", "origin", "HEAD:main")
}

func gitShow(t *testing.T, bare, path string) string {
	t.Helper()

	return gitTest(t, "", "--git-dir", bare, "show", "HEAD:"+path)
}

func gitFileExists(t *testing.T, bare, path string) bool {
	t.Helper()

	cmd := exec.Command("git", "--git-dir", bare, "cat-file", "-e", "HEAD:"+path)

	return cmd.Run() == nil
}

func gitCommitCount(t *testing.T, bare string) string {
	t.Helper()

	return strings.TrimSpace(gitTest(t, "", "--git-dir", bare, "rev-list", "--count", "HEAD"))
}

func gitTest(t *testing.T, dir string, args ...string) string {
	t.Helper()

	cmd := exec.Command("git", args...)
	if dir != "" {
		cmd.Dir = dir
	}
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")

	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, output)
	}

	return string(output)
}
