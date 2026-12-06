# Handoff: resuming on another computer

Everything needed to continue is in this Git repository. The local stack (kind cluster, Compose volumes, Forgejo repos, portal database, registry images) is **not** in Git and is rebuilt from the repo with the steps below.

## 1. What's in Git vs. rebuilt locally
| In Git | Rebuilt on the new machine |
| --- | --- |
| All code (`platform-control/`, `platform-infra/`, `sample-apps/`, `scripts/`, `local-dev/`) | kind cluster + Flux add-ons (`make local-up`, `make local-sync`) |
| Plan, status, test report and screenshots (`docs/`) | Forgejo repos: `platform-infra` and `sandbox-deploy` are pushed by `make local-sync`; `<tenant>-deploy` and `platform-tenants` are written by `platform:sync` |
| Agent brief, design spec and reference screenshot (`docs/agents/`) | Portal DB (`migrate:fresh --seed`); demo deployments must be redeployed |
| Review/e2e scripts (`scripts/local-e2e.sh`, `scripts/local-review-flows.py`) | Sample images in the local registry (`make sample-images`) |
| `.env.example` files | `platform-control/.env` and `local-dev/.env.local` (copy from the examples; gitignored) |

## 2. Set up the work computer
```sh
git clone <this repo> dev-platform && cd dev-platform
make local-tools                      # pinned kubectl, kind, flux, helm, kustomize (versions in platform-infra/versions.env)
cp local-dev/.env.local.example local-dev/.env.local
make local-up                         # Compose services + kind (Podman) + Flux; seeds ESO secrets + monitoring roles
# (local-up also creates the read-only Postgres/Valkey users for the exporters)
make local-sync                       # push platform-infra + sandbox-deploy to Forgejo, reconcile
make sample-images                    # build + push the .NET and Django sample images
TAG=r3res1 ./scripts/build-sample-apps.sh hello-django   # tag used by the docs/review script (has /resources)

cd platform-control
cp .env.example .env && go run . key:generate
npm ci && npm run build
go run . migrate:fresh --seed && go run . platform:sync
make -C .. dev                        # portal on http://localhost:8000
```
Requirements: Podman (rootless) + podman-compose, Go 1.27, Node 24, Python 3. On rootless Podman, kind needs `KIND_EXPERIMENTAL_PROVIDER=podman` (the scripts set it). Give the kind node about 6 GB of RAM; the monitoring stack uses about 1 GB.

**Verify:**
```sh
./scripts/local-smoke.sh                       # Flux, ESO, Knative, gateway, monitoring, scale to zero
make local-e2e                                 # 9-step portal walkthrough
python3 -I scripts/local-review-flows.py       # deploy + DB/cache + command + cluster settings + pages
```
Then work through `docs/test-report.md`. App URLs need the gateway port: `http://<app>.<ns>.127.0.0.1.sslip.io:8080`.

## 3. Known setup pitfalls (from this session)
- **kube-proxy must run in nftables mode** (it's set in `local-dev/kind-config.yaml`). With iptables, new Services stop syncing once Knative creates enough of them, and new apps never scale to zero.
- **Stale `/dev` mounts on the kind node** (rootless Podman, after USB devices change) break privileged pod restarts. Recreate the cluster with `make local-down && make local-up`.
- **Feature tests read the Vite manifest:** run `npm run build` before `go test ./...` after frontend changes.
- **Formatting ignores `**/testdata/**`**, because golden files must stay byte-exact.
- **Namespace pruning** can take up to about 7 minutes on a loaded node.

## 4. Working with the implementation agents (OpenCode)
- Orchestrator: Claude Opus. Implementation agents: `openrouter/deepseek/deepseek-v4.1-flash-1017` (default variant) as `general` subagents.
- Every agent prompt starts with: read `docs/agents/brief.md` (rules, ports and adapters, worktree and GitOps rules), `docs/agents/design.md` + the screenshots in `docs/` for UI work, `AGENTS.md`, `docs/plan.md`.
- Parallel tasks each get their own git worktree and branch, their own Postgres database (`platform_<task>`), their own `APP_URL` port and their own demo tenant (`<task>demo`). Each database lists all concurrent demo tenants, so `platform-tenants` wiring doesn't prune the others. Only one agent per wave may change `platform-infra/`.
- The orchestrator reviews each result (screenshots, code, tests, live checks), sends rework when a task falls short, commits on the branch and merges into `main`, then reruns the full suite and a live page check, and updates `docs/build-status.md`.
- Paths in `docs/agents/brief.md` that mention the old machine's worktree folder (`~/.local/share/opencode/worktree/...`) are examples. New worktrees are created per task.

## 5. Where to pick up
See `docs/plan.md` → **"Product-owner feedback on the test report (Dec 7)"** and **"Status and next steps"**. The open decision is the **next priority** (proposed: feedback follow-ups → E1 → O1/O2, with Phase 0B GCP sandbox in parallel) plus the **Terraform examples** that unblock the escape-hatch work.
