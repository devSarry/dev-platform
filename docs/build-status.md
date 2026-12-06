# Build status board

Live tracker for the multi-agent build. The orchestrator (Opus 5.5) splits the plan into tasks, implementation agents (DeepSeek V4.1 Flash 1017 via OpenRouter) do the coding, and the orchestrator reviews, re-runs the checks, and commits each accepted task.

Watch an agent live in a second terminal: `opencode -s <session-id>` (or from the parent session press `Down` for the subagent picker).

## Tasks

| # | Task | Phase | Agent session | Status | Review | Commit |
| --- | --- | --- | --- | --- | --- | --- |
| A | Manifest renderer + JSON Schema + `platform:render` | 2 | `ses_db7879634ffeQCbC9aTvoMYRyx` | done | golden + kustomize tests re-run, output inspected | `0adafb6` |
| A2 | Renderer: infra → predeploy → app Flux chain | 2 | `ses_db7879634ffeQCbC9aTvoMYRyx` | done | dependsOn chain inspected, tests re-run | `934b9f9` |
| B1 | Postgres + domain model (tenants, apps, envs, groups, audit) | 3 | `ses_db7873e59ffek6mbO7PRLdnLUQ` | done | vet + tests re-run, code reviewed | `7df7c95` |
| B2 | Identity port, dev sign-in, portal shell | 3 | `ses_db773ca53ffeJTLfrUpnQi1BQn` | done | tests re-run; live server: login → dashboard → tenant, 404 | `2813616` |
| — | Unify app settings on `renderer.AppSettings` | 2/3 | orchestrator | done | tests re-run, reseeded | `f9295a7` |
| C | .NET 10 AOT + Django sample apps, image build script | 1 | `ses_db786f594ffe0QUgONlb2mTDXB` | done | images in registry, digests verified | `45f2d96` |
| D | Laravel Cloud-style portal + tenant/app/settings/env CRUD, manifest preview, members, audit | 3 | `ses_db7657eb4ffelJLqf90KKrNoGa` | done | tests + lint re-run, screenshot compared to reference, no hard-coded local values outside config | `f3cd977` |
| E | GitOps writer behind `gitops.Host` port: tenant deploy repos, platform-tenants Flux wiring, sync jobs | 3 | `ses_db76503a1ffe6C02q3ZIvgdZY4` | done | tests re-run; Flux shows tenant-payments, tenant-sandbox, payments-payments-api-dev-infra Ready; namespace + RBAC + quota exist; smoke passes; re-sync is a no-op | `a92ded9` |
| F | Deployments (manual deploy by digest) + Flux/Knative status collector | 3/5 | `ses_db7306795ffeU4DlDvs7DIT9Ug` | done | tests re-run; both sample apps live via gateway (my curl: 0.73s / 1.0s cold); env rows ready, deployments live; screenshot checked | `2731e31` |
| F2 | LimitRange + restore memory quota; single platform settings via services | 3 | `ses_db7306795ffeU4DlDvs7DIT9Ug` | done | tests re-run; quota counts queue-proxy usage; both apps 200 | `293f177` |
| — | Platform admins view every tenant (gap found by H) | 3 | orchestrator | done | new test + suite green | `364cc91` |
| G | OIDC sign-in adapter (Keycloak locally, Entra-ready) | 3 | `ses_db74a6575ffe5zV47IC1G1VZ8D` | done | tests re-run; code reviewed (PKCE, JWKS, nonce/state constant-time); agent did a real Keycloak login as alice | `5f651de` |
| H | `make local-e2e` script + `docs/local-demo.md` feature checklist | 3 | `ses_db695ff46ffe5E05Qmnlf6hix4` | done | orchestrator ran e2e 3×: all steps pass except scale-to-zero for brand-new namespaces (real bug, see I) | `8eaaac2` |
| I | Fix: apps in new namespaces never scaled to zero — kube-proxy iptables-nft 48 KiB batch limit; switched to nftables | 1/3 | `ses_db66474d3ffe74B5JRMLCzojSt` | done | orchestrator confirmed nftables + no sync failures; removed the agent's fragile kube-proxy DaemonSet copy; `make local-e2e` 9/9 (cold start 957ms) | `6cc9ace` |

## Wave plan after Phase 3 (from the Laravel Cloud screenshots; see docs/plan.md "Laravel Cloud parity backlog")

Each wave-1+ agent works in its own git worktree (`~/.local/share/opencode/worktree/9bdc58/<task>`, branch `wave1/<task>`); the orchestrator reviews, commits and merges.

| # | Task | Wave | Agent session | Status | Review | Commit |
| --- | --- | --- | --- | --- | --- | --- |
| R1 | `secrets.Store` port (k8s Secrets locally) + env Variables/Secrets UI, secrets-generation rollout | 1 | `ses_db568dd27ffePMnhxC8YqtqvzA` | done | screenshots reviewed; agent proved rotation rolls a new revision in 37s and no values in Git; **orchestrator found a leak**: invalid secret forms flashed the value into the DB session as old input → fixed with `DontFlash` + regression test (verified it fails without the fix); merged with M1/T1/R2, suite green, live page check | merged into main |
| R2 | Provisioner ports + local adapters (Postgres, Valkey ACL, fake-gcs, Mailpit) + Config Connector manifest adapters | 1 | `ses_db56870e1ffeYI9fdnHvBH0rEP` | done | tests re-run (live Compose integration incl. isolation + rotation); SQL quoting reviewed; note: Provision re-issues credentials each call — R3 must persist secrets every time | `8d59b58` (merged `7ea1420`) |
| M1 | Monitoring tab: logs + metrics (PromQL), local Prometheus Operator + Alertmanager via Flux | 1 | `ses_db567f5d0ffeO3txdU2BvgMIA5` | done | screenshots reviewed; sent back once for multi-line log folding + timestamp check; merged with R2 (conflicts resolved), full suite green; orchestrator re-rendered demo envs and removed the agent's hard-coded scrape NetworkPolicies; verified Prometheus scrapes queue-proxy through generated policies. Known limit: requests in the first scrape interval after a cold start are under-counted | `a5a35df` (merged `5fa0ca5`) |
| R3 | Add resource UI + attach/rotate/detach end to end | 2 | `ses_db42be28fffeByFzdP3MRqGOQW` | done | screenshots reviewed; agent proved /resources all ok from the cluster, old DB password rejected after rotate, no values in Git; **orchestrator added**: environments with attached resources cannot be deleted (+test) | `9b22476` (merged `ff011fd`) |
| C1 | App cluster settings drawer (compute presets, sleep-after, wake-up, scheduler, processes, cost) | 3 | `ses_db3ef3cc9ffegbpOmgNP2Ojs06` | done | screenshots vs reference; orchestrator renumbered migration, fixed copy, resolved 7 renderer conflicts with X1; preset verified live on main | merged into main |
| A1 | Team-managed alerts + notification channels (Slack, email): PrometheusRule/Alertmanager or Cloud Monitoring | 2 | `ses_db42b46feffeYU1cECiqFJTy4t` | done | screenshots reviewed; crash-loop paged Slack + email in 4m34s (target < 5 min); orchestrator renumbered migrations, merged with R3 (test helper + fake signature fixes), live page check on main | merged into main |
| T1 | Tenant Overview tab (environments table with requests/errors, alerts, active previews) | 2 | `ses_db53c285effe2ffvckH6QvG79u` | done | screenshot vs reference; suite green on main after merge | merged into main |
| E1 | Edge network drawer (response rules, firewall, cache) + custom domains | 3 | — | planned | | |
| X1 | Commands tab: one-off commands rendered as Jobs in Git (Flux applies), live output | 3 | `ses_db3eee106ffe6XvKoFt4GFG11Q` | done | screenshots reviewed; live runs: migrate/report exit 0, bad command exit 1 with output; prune after 1h verified; suite green on main after merge | merged into main |
| A2 | Resource health alerts (postgres/redis exporters, DB/cache rules) + resource-change notifications | 3 | `ses_db3ee9dadffeKMvDT0JRUw9HwU` | done | tests re-run; exporters Ready; DB rules listed on main | merged into main |
| O1 | Create-application wizard: import repo / use template, framework detection | 4 | — | planned | | |
| O2 | Deploy hook + API tokens + CI integration panel + local CI (Forgejo Actions) | 4 | — | planned | | |

## Review checkpoint (Dec 6, evening)

Waves 1–3 merged. Product-owner walkthrough: **`docs/test-report.md`** (screenshots in `docs/test-report/`). Verified on merged main: `go test ./...` all packages, `make local-e2e` 9/9, `local-smoke.sh` pass, orchestrator review run 26/26 (deploy + DB/cache attach + command + compute preset + health rules + all pages). Paused for feedback before E1/O1/O2.

**Session 1 closed (Dec 7).** Product-owner answers folded into docs/plan.md ("Product-owner feedback on the test report" + "Status and next steps"). To resume on another machine: docs/handoff.md. Agent brief/design moved into docs/agents/.

**New guiding principle (Dec 6): escape hatch.** All infra the platform creates must exist as Terraform (GCP) and plain Kubernetes YAML the org can take over. See docs/plan.md. This affects the provisioning/alerts renderers (Config Connector → Terraform) and the local adapters. Waiting for the product owner's Terraform examples before delegating.

## Phase 3 summary (local) — stopped here for review

**Built:** Postgres platform model; identity port (static dev identities + OIDC/Keycloak, Entra-ready); group-based authorization; Laravel Cloud-style portal (tenants, apps, settings, environments, manifests, members, audit, deployments); renderer (Phase 2) producing infra → predeploy → app Flux chains; GitOps writer to per-tenant deploy repos + platform-owned `platform-tenants` wiring; manual deploy by image digest; Flux/Knative status collector; ports for Git host, image registry, cluster status, identity, RBAC subjects.

**Demo:** `make dev`, then follow `docs/local-demo.md` (18 manual test cases) or run `make local-e2e` (9 automated steps).

**Measured (local kind on Podman):**
- First request after scale to zero through the gateway: .NET AOT 680–735 ms, Django 907–1032 ms (target < 3 s).
- Container start alone: .NET ~200 ms, Django ~600 ms.
- Create env → infra Ready: about 1 min (Flux 1 m interval); deploy → live: about 65 s; delete env → namespace pruned: 35 s–3 min.

**Acceptance (Phase 3):** a developer creates an app and a working dev environment entirely in the portal with no files in the app repo ✓; a user outside the tenant's groups is refused ✓ (both covered by `make local-e2e`).

**Not done yet / open:**
- Phase 0B (GCP sandbox: Terraform, GKE, WIF, Config Connector), Phase 1 items: Pub/Sub → Eventing bridge choice, PingSource/JobSink/worker demos, headroom pods, Knative-on-GKE-Gateway conformance.
- Phases 4–9 (resources/secrets API, CI-gated + auto triggers and promotion, alerts/notifications, previews, governance).
- Open questions still blocking later phases: Git host (Phase 2+ production adapter), Saviynt integration model, prod region/residency, preview data, production SMTP relay, meaning of Laravel Cloud's top-bar \"2/6\". Decided Dec 6: team CI builds images (platform never builds).

## Defaults assumed (flag for review)

- Control plane language: Go (Laravel for Go), as already scaffolded in the repo.
- Local Git host: Forgejo (Gitea-compatible API). The production Git host is still an open question.
- Portal UI follows the Laravel Cloud dashboard look: top bar with tenant / app · env switchers, tab bar, environment canvas with grouped resource cards and status dots, "Latest deployments" list.
- Platform admin group `plat-platform-admin` may create tenants and view every tenant read-only (locally: dev-alice). Creating a tenant does not grant the creator a role (Saviynt governs membership).
- Local kube-proxy runs in nftables mode (iptables-nft breaks at ~48 KiB of Knative Services).
- Pub/Sub → Eventing bridge: renderer emits Triggers filtered on the Pub/Sub event type; ingestion choice is still to be measured in Phase 1.
