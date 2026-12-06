# GKE Developer Platform — Build Plan (Living Reference)

## Monorepo Layout (1 Folder = 1 Production Repo)

- `platform-control/` — Control API + Renderer + Portal UI (**Laravel for Go (`go.laravel.com`) + Inertia v3 + React + TypeScript + Tailwind + shadcn/ui**).
- `platform-infra/` — Terraform bootstrap + cluster add-ons (Flux, Gateway API, Knative Serving + Eventing, ESO, Config Connector).
- `sandbox-deploy/` — Sample tenant deploy repo (`apps/`, `clusters/`).
- `sample-apps/` — Sample app repos (`.NET`, `Django`); no platform files (a `platform.yaml` export is optional).
- `local-dev/`, `scripts/`, `compose.yaml`, `Makefile` — Local dev orchestration harness.

## Key Architectural Decisions

- **Control Plane & Portal UI:** Built inside `platform-control/` with **Laravel for Go (`go.laravel.com`) + Inertia v3 + React + TypeScript + Tailwind + shadcn/ui**.
- **Runtime:** GKE on GCP; any language (.NET and Django first).
- **Scale to Zero & Eventing:** **Knative Serving** (`net-gateway-api`) for HTTP workloads, **Knative Eventing** for event-driven workers, scheduled jobs (`PingSource`), and one-off jobs (`JobSink`) — in-memory broker locally, Pub/Sub bridge on GCP. KEDA is not used.
- **Ingress (Settled):** **Kubernetes Gateway API** everywhere via Knative `net-gateway-api`:
  - **GKE / GCP:** **GKE Gateway Controller** (`gke-l7-global-external-managed` / regional / RILB as needed) backed by **GCP Load Balancer**, **Cloud Armor** (`GCPBackendPolicy`), **GCP Cloud DNS**, and **GCP Certificate Manager**. No Kourier.
  - **Local (`kind`):** **Envoy Gateway** implementing the exact same Gateway API (`Gateway`, `HTTPRoute`) so Knative `net-gateway-api` manifests stay identical across local and GKE.
- **GitOps:** Flux + Flux Operator (`FluxInstance`, `ResourceSet`, `ResourceSetInputProvider`). Plain YAML + Kustomize (`base/`, `envs/<env>/`, human-owned `components/overrides/`).
- **Secrets:** GCP Secret Manager + External Secrets Operator (`ExternalSecret` only in Git). Locally backed by an ESO Kubernetes `ClusterSecretStore`.
- **GCP Resources:** ~~Config Connector only~~. Under review: everything must also exist as **Terraform** for the escape hatch (see "Guiding principle: always an escape hatch").
- **Identity:** Entra ID + Saviynt (Workforce Identity Federation on GCP); Identity Port with static `local-dev/dev-identities.yaml` and optional local Keycloak OIDC (`compose.yaml` profile `oidc`).
- **Local Container Runtime:** Rootless **Podman** + **`podman-compose`** (`compose.yaml`) + **`kind`** (`KIND_EXPERIMENTAL_PROVIDER=podman`).

## Ports and adapters (local now, real later)

Every external system sits behind a small Go interface (port). Business logic depends only on the port. Adapters are picked by config in one constructor and registered in `services.New`, and tests use an in-memory fake. Local adapters are first-class: they stay in place for development and CI after the real ones exist.

| Port (package) | Purpose | Local adapter (now) | Real adapter (later) | Selected by |
| --- | --- | --- | --- | --- |
| `identity.Provider` | Sign-in, principal with logical groups | Static `dev-identities.yaml`, Keycloak OIDC | Entra ID OIDC (+ Graph for group overage) | `IDENTITY_PROVIDER` |
| `identity` group map | External group ID → logical group name | One-to-one (`group_mappings`, provider static/keycloak) | Entra group object IDs | data, per provider |
| `renderer.SubjectFormatter` | RBAC/IAM subjects for groups | `LocalSubjects` (plain group names) | `WorkforceSubjects(pool)` (WIF principals) | `RBAC_SUBJECTS` |
| `gitops.Host` | Create repos, cluster clone URLs, later PRs/comments/commit statuses/webhooks | Forgejo API | **GitHub** (decided Dec 7) | `GIT_PROVIDER` |
| `gitops` repo writer | Clone, commit, push rendered files | git CLI over HTTP | same (host-agnostic) | — |
| `secrets.Store` | Set, rotate and delete secret values (names only in Git) | Kubernetes Secrets in `platform-secret-store` (ESO Kubernetes provider) | GCP Secret Manager: one secret per name, each set/rotate adds a **version**; secret containers declared in Terraform. Workloads reload via stakater/Reloader. | `SECRETS_PROVIDER` |
| `resources.DatabaseProvisioner` | Create database and user per environment, credentials into `secrets.Store` | Shared local Postgres (`shared_nonprod`), password auth | Cloud SQL via **Terraform**: shared instance by default, optional dedicated instance per app; **IAM database auth via the Cloud SQL Auth Proxy** (no passwords) | `DATABASE_PROVISIONER` |
| `cluster.StatusReader` | Read Flux Kustomization, Knative Service and Job status | kubeconfig context `kind-dev-platform` | GKE (Workload Identity / in-cluster) | `CLUSTER_KUBECONTEXT` / in-cluster |
| `images.Registry` | Resolve tag → digest, list images | Local OCI registry `localhost:5001` | Artifact Registry | `IMAGE_REGISTRY` |
| `notify.Channel` | Email and chat notifications | Mailpit SMTP, webhook catcher | Team email lists, Slack/Teams webhooks | per-tenant channel config |
| `eventing` Pub/Sub bridge | Deliver Pub/Sub messages to Knative Brokers | Pub/Sub emulator or in-memory broker | GCP Pub/Sub push or source | per-cluster manifests |
| `resources.CacheProvisioner` | Cache per environment, credentials into `secrets.Store` | Shared Valkey with an ACL user and key prefix per environment | Memorystore via Config Connector | `CACHE_PROVISIONER` |
| `resources.BucketProvisioner` | Bucket per environment, access for the app identity | fake-gcs-server bucket | GCS bucket plus IAM for the app's Workload Identity SA, via Config Connector | `BUCKET_PROVISIONER` |
| `resources.EmailProvider` | SMTP settings per environment | Mailpit (`smtp://mailpit:1025`) | Organisation SMTP relay (provider still to be chosen) | `EMAIL_PROVIDER` |
| `observability.Logs` | Tail and search application logs per environment and process | Kubernetes pod logs (client-go, read-only) | Cloud Logging | `LOGS_PROVIDER` |
| `observability.Metrics` | Requests, latency, errors, CPU, memory, instance count | Prometheus (PromQL) scraping Knative queue-proxy, Envoy Gateway and cAdvisor | Google Managed Prometheus (same PromQL) / Cloud Monitoring | `METRICS_PROVIDER`, `METRICS_URL` |
| `billing.Reader` | Itemized cost per tenant/app/env resource for the Usage tab | Stub / estimate from compute presets | Cloud Billing export (BigQuery) + GKE cost allocation, CUD-adjusted | `BILLING_PROVIDER` |
| `edge.Network` | Edge cache purge; firewall and response rules beyond Gateway API | No-op purge; Envoy Gateway `SecurityPolicy` / `BackendTrafficPolicy` | Cloud CDN invalidation, Cloud Armor via `GCPBackendPolicy` | `EDGE_PROVIDER` |
| `gitops.Host` source side | List accounts and repos, read files for framework detection, create a repo from a template | Forgejo API | GitHub / Azure DevOps / GitLab | `GIT_PROVIDER` |
| `alerts.Backend` | Render alert rules and notification routing into Git; read active alerts | Prometheus Operator `PrometheusRule` + `AlertmanagerConfig` (Alertmanager in-cluster), with Slack webhook URLs and SMTP credentials as ESO-synced Secrets. Active alerts come from the Alertmanager API. | Cloud Monitoring alert policies with PromQL conditions + notification channels (Slack, email) via Config Connector. Active alerts come from the Cloud Monitoring incidents API. | `ALERTS_BACKEND` |
| `notify.Channel` (platform events) | Deployment failed or succeeded, membership, resource changes, using the Laravel Cloud categories | Slack incoming webhook (the webhook catcher locally), email via Mailpit | Slack, organisation SMTP relay | per-tenant channel config with per-app overrides |

Provisioners may return manifests to commit (Config Connector YAML, written to the platform-owned `platform-tenants` repo) as well as connection settings. The local adapters act directly on Compose services. Secret values only ever go to `secrets.Store`. On GCP they are Secret Manager entries. Locally they are Kubernetes Secrets in `platform-secret-store`, written by the control plane as the stand-in for Secret Manager. These are secret values, not workloads, so this does not break the GitOps rule.

Rules: keep ports minimal and phase-driven, with domain verbs rather than vendor terms. No `if local` branches outside the adapter constructor. Rendered manifests differ between local and GCP only through renderer options (subject formatter, cluster name, secret store name), never through forked templates.

## Phase Sequence

- **Phase 0A — Local Test Environment (Fast Inner Loop):** `compose.yaml` (Postgres, Redis, Forgejo, OCI Registry, Fake GCS, optional Pub/Sub emulator + Keycloak), `kind` cluster on Podman, Flux Operator reconciling Envoy Gateway + Knative Serving (`net-gateway-api`) + Knative Eventing + ESO + sample `echo` app with scale-to-zero smoke test.
- **Phase 0B — GCP Sandbox Environment (E2E Cloud Testing):** Terraform bootstrap for GCP test environment (single GKE cluster first, toggleable Org Folder + WIF mode), GKE Gateway + Cloud Armor + Cloud DNS + Certificate Manager, Flux + Config Connector + Knative (`net-gateway-api`) + ESO + Artifact Registry + shared Cloud SQL.
- **Phase 1 — Golden Path by Hand:** .NET and Django sample apps, fast cold-start tuning (<3s target), pull-based worker as Deployment + HPA (no KEDA), NetworkPolicy allowing Gateway + Knative Activator traffic.
- **Phase 2 — Manifest Renderer:** `platform.yaml` v1 JSON Schema, deterministic Go renderer + CLI with golden-file tests, two-stage Flux Kustomizations for pre-deploy migration Jobs.
- **Phase 3 — Control API & Core Portal:** Tenants, apps, environments, Postgres models, Identity Port, Forgejo/Git writer, Flux Notification Controller status webhooks, audit log.
- **Phase 4 — Managed Resources & Secrets:** Cloud SQL, Memorystore, GCS, Pub/Sub via Config Connector + Secret Manager + ESO; secret rotation via Git generation bump.
- **Phase 5 — Deployments & Triggers:** Digest promotion, auto/CI-gated/manual triggers, pre-deploy migration Jobs, superseding queued deploys, outbound webhooks.
- **Phase 6 — Alerts & Notifications:** Cloud Monitoring alert policies (Config Connector), tenant channels with per-app overrides, Laravel Cloud notification scopes.
- **Phase 7 — Preview Environments:** Flux Operator `ResourceSet` + `ResourceSetInputProvider` on labelled PRs, preview URL comments, DB cleanup on close/TTL.
- **Phase 8 — Portal Polish & Observability:** Full developer UX, plain-language Flux/Knative/Gateway status, logs & metrics views.
- **Phase 9 — Governance & Prod Hardening:** Saviynt access reports, drift checks, billing budgets/metering, dedicated prod cluster.

## Guiding principle: always an escape hatch (product owner, Dec 6)

The organisation must be able to stop using the platform at any time and keep running everything it created, from well-structured code it owns. The platform is a convenience layer over standard infrastructure-as-code, never the only record of what exists.

- **Kubernetes resources:** already plain YAML + Kustomize in each tenant's `<tenant>-deploy` repo (base, envs, human-owned overrides, Flux Kustomizations). Without the platform, a team keeps the repo and Flux, or runs `kustomize build | kubectl apply`. Keep it that way: no platform-only CRDs or controllers are required to run a workload. Each deploy repo should get a generated `README` explaining the layout and how to run it standalone.
- **Cloud infrastructure: Terraform.** Everything the platform creates must also exist as Terraform the organisation can take over: databases and users, caches, buckets and IAM, Secret Manager secret *containers* (never values), service accounts and Workload Identity bindings, alert policies and notification channels, DNS and certificates, and tenant folders, projects and IAM. This **supersedes the earlier "Config Connector only" decision** for GCP resources. Whether Config Connector stays as the in-cluster applier, or Terraform becomes the source of truth (applied by a platform runner, e.g. Flux's Terraform controller, or a CI pipeline in the platform repo), is decided once the product owner shares the Terraform examples and conventions.
- **Code shape:** Terraform lives in Git, one root module per tenant (plus per environment where it helps), using the org's own modules and conventions. It is readable, `terraform plan` clean, with state in a GCS backend per tenant, and nothing hidden in platform-only state. The platform renders it deterministically (golden-file tested, like the renderer) and never hand-edits it after a human change. Human-owned override files are preserved, like `components/overrides/` in the deploy repos.
- **Ports:** the `provisioning` and `alerts` adapters already return "manifests to commit" (`Provisioned.Manifests`, `alerts.Backend.Render`). These become Terraform renderers (`google_sql_database`, `google_sql_user`, `google_redis_instance`, `google_storage_bucket` + `google_storage_bucket_iam_member`, `google_secret_manager_secret`, `google_monitoring_alert_policy`, `google_monitoring_notification_channel`, …) alongside or instead of the Config Connector renderers.
- **Local stand-ins should follow the same rule** where practical. The local adapters today act imperatively on Compose Postgres/Valkey/fake-gcs and write secret values into Kubernetes Secrets. Target: render equivalent Terraform for local too (e.g. the `postgresql` provider for roles and databases), so the escape hatch is exercised in local development and CI, not only on GCP.
- **Secret values** stay outside both Git and Terraform state: Terraform declares the secret, and values are written to Secret Manager out of band. The platform must document how to rotate them without the platform.
- **Platform data export:** the control-plane DB (tenants, apps, settings, environments, deployments, alert rules) must be exportable. The optional `platform.yaml` export per app plus the rendered repos together must be enough to rebuild without the platform.

Open question (blocks the Terraform renderers): **Terraform conventions**. Which module sources and versions, how state is laid out, who runs `apply` (CI in the platform repo, a Terraform controller, or Atlantis-style PR automation), and whether the per-tenant Terraform lives in the tenant's deploy repo or a separate platform-owned repo. The product owner will share example code.

## Product-owner feedback on the test report (Dec 7)

Answers recorded in `docs/test-report.md` §13–14. They change these parts of the plan:

| Topic | Decision | Impact on the backlog |
| --- | --- | --- |
| **Git host** | **GitHub** is the target. | Next `gitops.Host` adapter: GitHub (repos, PRs, commit statuses, webhooks). Flux Operator previews use `GitHubPullRequest`. Forgejo stays the local stand-in. |
| **Tenant creation** | Platform admins create tenants, and **creating a tenant provisions a GCP project for the tenant** (Terraform, escape-hatch rule). | Tenant provisioning port gains "ensure tenant project" (+ IAM to `plat-<tenant>-*` groups, Secret Manager, Workload Identity pool bindings), rendered as Terraform. |
| **Databases** | One **shared Cloud SQL instance** is the default: each app/env gets a database on it. An app can opt into a **dedicated instance**. Apps connect through the **Cloud SQL Auth Proxy with IAM database authentication** (no passwords). The product owner will provide examples. | Database provisioner on GCP: `google_sql_database` + IAM DB user for the environment's Workload Identity service account, proxy sidecar or connector, and a `DATABASE_URL` pointing at the proxy with no `DB_PASSWORD`. The UI gets a "Dedicated instance" option on Add Database. Locally the password flow stays (Compose Postgres has no IAM auth); document the difference. |
| **Secrets** | Creating a secret creates a **GCP Secret Manager secret**, and the UI **adds new values (versions)**. Use **stakater/reloader** so workloads reload when a secret changes, and show a **toast** explaining that behaviour. | Secret store adapter for Secret Manager (secret per name, value = new version). Add Reloader to platform-infra. First verify Reloader can roll **Knative Services**; if it only handles Deployments/StatefulSets, keep the `secrets-generation` annotation for Knative and use Reloader for workers. Add the toast on set/rotate. |
| **Cluster settings** | Stay **immediate**, with a **warning in prod**, and after saving **offer to copy the change to the other environments** of the app. | C1 follow-up: prod warning in the sheet, plus a "Copy to staging / prod / …" prompt. |
| **Alerting on GCP** | Not sure everything should go through **Cloud Monitoring** (cost, complexity). Priority is **tight GCP integration**: deep links to Logs Explorer, Cloud Monitoring and Alertmanager. Email alerts through GCP alert channels if feasible, otherwise a mail API (e.g. Mailchimp Transactional). | **Open:** choose between in-cluster Prometheus + Alertmanager (or Managed Prometheus with managed Alertmanager) plus deep links, and Cloud Monitoring policies. The `alerts.Backend` port already supports both. Add deep links (Logs Explorer query per namespace/revision, Cloud Monitoring dashboards, Alertmanager) to Monitoring and Alerts now. |
| **Email** | No production SMTP relay decided. If GCP alert channels can't send email, use a mail API (Mailchimp Transactional / similar). | `notify` email adapter and the Email resource: add an HTTP mail-API transport behind the existing port when chosen. |
| **Usage** | Show **itemized costs per resource** (compute, database, bucket, …) from **GCP billing data**, including committed-use discounts. | Needs GCP: Cloud Billing export to BigQuery + GKE cost allocation (namespace/label costs) + resource labels `tenant/app/env`. The Usage tab reads through a `billing.Reader` port. There is no meaningful local version beyond a stub, so this is deferred to the GCP sandbox. |
| **"2/6" widget** | It is Laravel Cloud's onboarding/tutorial checklist. **Out of scope for now.** | — |
| **Laravel PHP-style providers** | Not used. `services.New` + ports, per the framework docs. | — |
| **Next priority** | *Not answered yet.* | Proposed: E1 (edge + domains), then O1/O2 (onboarding + deploy hook against GitHub), then Phase 0B GCP sandbox in parallel. |

Small open items from the walkthrough:
- Local app URLs need the gateway port (`:8080`). Show the port in portal links when `PLATFORM_PUBLIC_URL_PORT` is set.

## Decisions added Dec 6 (product owner)

- **Builds: team CI only.** The platform never builds images. Importing a repository links it and detects the framework and processes. The team's CI builds the image and calls the platform **deploy hook** (API token + commit SHA + image ref or digest). Templates ship a CI pipeline file that builds and calls the hook; that file is the team's CI, not a platform file. Locally, a Forgejo Actions runner (or `scripts/local-ci.sh`) plays the team's CI.
- **Resource scope:** Database (Postgres), Cache (Valkey / Memorystore), Bucket (GCS) and Email (SMTP relay). WebSockets are parked.
- **Order of work:** resources first. **Logs and metrics are a priority** and are built alongside them.
- **Alerts are team-managed.** Notification channels support **Slack and email**. Under the hood, alerting uses **Prometheus + Alertmanager** (local, and an option on GKE) or **Cloud Monitoring alert policies** on GCP, selected by `ALERTS_BACKEND`. Rules are written as PromQL once and rendered for either backend.

## Laravel Cloud parity backlog (from the screenshots in `docs/`)

| Screenshot | Feature | Our implementation | Wave |
| --- | --- | --- | --- |
| `app-configuration-2.png` | **Add resource** card and menu on the environment canvas (Database, Cache, Bucket, Email) | `resources` table per environment. A provisioner port per type. Credentials go to `secrets.Store`, and an `ExternalSecret` injects `DATABASE_URL`, `REDIS_URL`, `STORAGE_*` or `MAIL_*`. Each resource appears as a card on the canvas with a detail drawer: connection env var names, rotate, detach. | R1–R3 |
| `app-configuration-1.png` (Background processes), env Settings | **Environment variables and secrets** | Plain env vars plus write-only secret values (set, rotate, delete) through `secrets.Store`. Rotating bumps a secrets generation annotation in Git, so a new revision rolls. | R1 |
| `app-configuration-monitoring.png` | **Monitoring tab**: Overview, Requests, Metrics, Logs, with the "Deploy to start monitoring" empty state | `observability.Logs` (pod logs locally, Cloud Logging on GCP), with filtering by process, revision and text, and live tail. `observability.Metrics` (PromQL against local Prometheus or Managed Prometheus): request rate, p50/p95 latency, 5xx rate, instances, CPU and memory, with time-range picker and charts. | M1 |
| `app-configuration-1.png` | **App cluster settings drawer**, General / Autoscaling / Advanced | Compute presets (size names → cpu/memory). Scale to zero toggle plus "Sleep after N minutes" (Knative scale-to-zero retention/window). Wake-up interval (PingSource keep-warm). Scheduler toggle (PingSource calling a scheduled command). Background processes (workers/handlers) with "New process". Autoscaling min/max/target concurrency. Advanced: command, port, health check. A cost estimate from a price table in config. Changes stay staged until the next deploy. | C1 |
| `app-configuration-3.png` | **Edge network drawer**: Cache / Response rules / Firewall; canvas rows DDoS / CDN / Edge caching | Response rules (redirects, headers) as Gateway API `HTTPRoute` filters, which work locally and on GKE. Firewall (IP allow/deny, rate limits) through the `edge.Network` port: Envoy Gateway policies locally, Cloud Armor on GKE. Cache settings and purge through Cloud CDN on GCP; shown as "not available locally". | E1 |
| `app-configuration-1.png` (Domains) | **Custom domains**: add domain, DNS instructions, certificate status | Knative `DomainMapping` (or `HTTPRoute` hostnames) rendered into Git. Certificates come from Certificate Manager on GCP; locally sslip.io / self-signed. | E1 |
| env tabs | **Commands tab**: run one-off commands with output | A command runs as a Job created by the environment's rendered `JobSink` (declared in Git), triggered by a CloudEvent from the control plane. Output comes back through `observability.Logs`. History lives in the DB. | X1 |
| `repo-onboarding-1/3.png` | **Create application → Import a repository**: account picker, repo search, auto-detected entrypoint, static website toggle, advanced settings | The `gitops.Host` source side lists and searches repos. Framework detection (`.csproj` → dotnet, `manage.py` → Django, `package.json`, `go.mod`) produces default processes, port, health check and command. The app is linked to the repo; nothing is written into the app repo. | O1 |
| `reop-onboarding-2.png` | **Create application → Use a template**: clone a starter into a new repo (account, name, visibility) | Template repos (from `sample-apps/`, with a CI pipeline that calls the deploy hook) are copied into the tenant's Git account through `gitops.Host`. | O1 |
| `app-configuration-setting.png` | **Environment Settings page**: left sub-nav Environment (General, Deployments, Network, Preview environments) and Application (General). The Deployments section has Push to deploy, Deploy hook, Health checks (Configure), and Build commands | General: name, branch, tier, cluster, delete. Deployments: "Push to deploy", reworded to "Deploy automatically when CI reports a build for the branch" (CI only, maps to trigger `auto`); "Deploy hook" toggle that shows the hook URL plus token with rotate; Health checks drawer (path, port, timeouts, rendered into the readiness probe). In place of **Build commands**, a **CI integration** panel with a ready-to-copy pipeline snippet (GitHub Actions / Forgejo Actions / Azure Pipelines) that builds, pushes and calls the hook. Network: domains and edge settings. Preview environments: Phase 7 settings. Application General: name, repository, runtime, delete. | S1 (General, Health checks with C1; Deployments with O2) |
| (implied by team CI) | **Deploy hook** for CI, API tokens, push-to-deploy via CI | Tenant/app API tokens, `POST /api/v1/.../deployments` with commit SHA and image. Trigger modes (auto / CI-gated / manual) enforced per environment. Local CI = Forgejo Actions runner. | O2 |
| top bar "2/6" | Unclear (possibly an onboarding checklist or background-task counter) | Ask before building. | — |
| tenant overview (screenshot shared in chat) | **Tenant Overview tab**, with tenant tabs Overview / Applications / Resources / Network / Usage / Settings. Header with avatar, "Search environments" and "+ New application". An environments table: app · env, URL, requests (10h) with error % and a sparkline, latest deployment (status, commit message, branch, time, author), and a `⋯` menu. Below it, **Alerts** and **Active previews** panels with empty states. | The environments table reads `observability.Metrics`. The Alerts panel reads `alerts.Backend` active alerts. Active previews come from Phase 7 (empty state until then). The Resources and Network tabs list the tenant's resources and domains. Usage is Phase 9 metering (shown as an empty state until then). | T1 |
| (product owner) | **Alerts and notification channels managed by teams** | Each tenant has notification channels: **Slack** (webhook URL kept in `secrets.Store`) and **email** (address lists). Each environment gets default alert rules by tier: crash loop, 5xx rate, p95 latency, CPU/memory saturation, database health. Teams can edit thresholds, mute, add custom PromQL rules and route per app. Rules live in Git through `alerts.Backend`: PrometheusRule + Alertmanager locally, Cloud Monitoring policies on GCP. Active alerts show on the tenant Overview and the environment page. Platform events (deploy failed and so on) go to the same channels through `notify.Channel`. | A1 |

Waves (each ends with a demo and review):
1. **R1** secrets API + env vars UI, **R2** resource provisioner ports + local adapters, **M1** Monitoring: the logs and metrics views, plus the local Prometheus Operator stack (Prometheus + Alertmanager) installed through Flux.
2. **R3** Add resource UI + attach/detach flows end to end, **C1** App cluster settings drawer, **A1** alerts + notification channels (Slack, email), **T1** tenant Overview page.
3. **E1** Edge network + custom domains, **X1** Commands.
4. **O1** repo onboarding (import / template / detection), **O2** deploy hook, tokens and local CI. Then Phase 5 promotion, Phase 6 alerts, Phase 7 previews.

## Status and next steps (snapshot Dec 7, end of session 1)

**Built and merged on `main` (local stack):**
- Phase 2 (renderer).
- Phase 3 (control API and portal: identity, tenants/apps/envs, GitOps, deploys, status).
- Most of Phase 4 (secrets; database, cache, bucket and email resources).
- Monitoring: logs and metrics.
- Phase 6 locally (team alerts, Slack/email channels, resource health rules).
- From the Laravel Cloud parity work: tenant Overview, App cluster settings drawer, Commands.

Walkthrough: `docs/test-report.md`. Per-task record: `docs/build-status.md`.

**Next waves (local), in proposed order:**
1. **Feedback follow-ups:** prod warning and "copy to other envs" in cluster settings; secret toast plus a Reloader evaluation (Knative support); `:8080` in local URLs; GCP deep links (Logs Explorer, Monitoring, Alertmanager) in Monitoring and Alerts.
2. **E1:** edge network drawer (response rules and firewall via Gateway API / Envoy policies; cache settings shown as GCP-only) and custom domains.
3. **O1/O2:** create-application wizard (import a repo / use a template, framework detection); GitHub `gitops.Host` adapter design (Forgejo stays local); deploy hook + API tokens; CI integration panel; local CI on Forgejo Actions.
4. **Phase 5 remainder:** auto and CI-gated triggers, promotion PR approved by a prod-deployer, pre-deploy jobs gating rollout, outbound webhooks, rollback by revert.
5. **Escape hatch:** Terraform renderers for all resources/secrets/alerts/tenant projects (blocked on the product owner's Terraform examples and conventions); README in each deploy repo; control-plane data export.
6. **Phase 7 previews** (Flux Operator ResourceSets; the GitHub PR input needs the GitHub adapter); **Phase 8** polish; the parts of **Phase 9** that work locally (access report, drift checks).

**Needs the GCP sandbox (Phase 0B). Start it in parallel; it holds the riskiest unknowns:**
- Workforce Identity Federation + Entra (kubectl per namespace), Workload Identity per app/env.
- GKE Gateway (internal load balancer, Certificate Manager, Cloud Armor, Cloud CDN) → Envoy Gateway → Knative; the direct Knative-on-GKE-Gateway conformance test; wildcard env domains.
- Cloud SQL shared instance + Auth Proxy + IAM DB auth; Memorystore; GCS + IAM; Secret Manager + ESO GCP provider; tenant project creation, all via the chosen Terraform runner.
- Artifact Registry, Cloud Logging adapter, Managed Prometheus / alerting choice, billing export + GKE cost allocation for Usage.
- Real cold-start numbers on GKE (image streaming, headroom pods), GKE HPA scale to zero for workers.

**Prerequisites from the product owner for Phase 0B:** a sandbox GCP project/folder and billing; permission to create the Workforce Identity pool; an Entra test security group; GitHub org/repo access for the platform bot; Terraform module conventions and examples (including Cloud SQL proxy + IAM auth).

**Still open:** next priority (proposed above), Terraform conventions, alerting backend on GCP, production email (GCP channels vs mail API), Saviynt integration model, prod region/residency, preview data (empty vs seeded).
