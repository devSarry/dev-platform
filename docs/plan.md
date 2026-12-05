# GKE Developer Platform — Build Plan (Living Reference)

## Monorepo Layout (1 Folder = 1 Production Repo)

- `platform-control/` — Control API + Renderer + Portal UI (**Laravel for Go (`go.laravel.com`) + Inertia v3 + React + TypeScript + Tailwind + shadcn/ui**).
- `platform-infra/` — Terraform bootstrap + cluster add-ons (Flux, Gateway API, Knative Serving, KEDA, ESO, Config Connector).
- `sandbox-deploy/` — Sample tenant deploy repo (`apps/`, `clusters/`).
- `sample-apps/` — Sample app repos (`.NET`, `Django`) with `platform.yaml`.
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
- **GCP Resources:** Declarative Config Connector manifests in `infra/`.
- **Identity:** Entra ID + Saviynt (Workforce Identity Federation on GCP); Identity Port with static `local-dev/dev-identities.yaml` and optional local Keycloak OIDC (`compose.yaml` profile `oidc`).
- **Local Container Runtime:** Rootless **Podman** + **`podman-compose`** (`compose.yaml`) + **`kind`** (`KIND_EXPERIMENTAL_PROVIDER=podman`).

## Phase Sequence

- **Phase 0A — Local Test Environment (Fast Inner Loop):** `compose.yaml` (Postgres, Redis, Forgejo, OCI Registry, Fake GCS, optional Pub/Sub emulator + Keycloak), `kind` cluster on Podman, Flux Operator reconciling Envoy Gateway + Knative Serving (`net-gateway-api`) + KEDA + ESO + sample `echo` app with scale-to-zero smoke test.
- **Phase 0B — GCP Sandbox Environment (E2E Cloud Testing):** Terraform bootstrap for GCP test environment (single GKE cluster first, toggleable Org Folder + WIF mode), GKE Gateway + Cloud Armor + Cloud DNS + Certificate Manager, Flux + Config Connector + Knative (`net-gateway-api`) + KEDA + ESO + Artifact Registry + shared Cloud SQL.
- **Phase 1 — Golden Path by Hand:** .NET and Django sample apps, fast cold-start tuning (<3s target), KEDA queue worker, NetworkPolicy allowing Gateway + Knative Activator traffic.
- **Phase 2 — Manifest Renderer:** `platform.yaml` v1 JSON Schema, deterministic Go renderer + CLI with golden-file tests, two-stage Flux Kustomizations for pre-deploy migration Jobs.
- **Phase 3 — Control API & Core Portal:** Tenants, apps, environments, Postgres models, Identity Port, Forgejo/Git writer, Flux Notification Controller status webhooks, audit log.
- **Phase 4 — Managed Resources & Secrets:** Cloud SQL, Memorystore, GCS, Pub/Sub via Config Connector + Secret Manager + ESO; secret rotation via Git generation bump.
- **Phase 5 — Deployments & Triggers:** Digest promotion, auto/CI-gated/manual triggers, pre-deploy migration Jobs, superseding queued deploys, outbound webhooks.
- **Phase 6 — Alerts & Notifications:** Cloud Monitoring alert policies (Config Connector), tenant channels with per-app overrides, Laravel Cloud notification scopes.
- **Phase 7 — Preview Environments:** Flux Operator `ResourceSet` + `ResourceSetInputProvider` on labelled PRs, preview URL comments, DB cleanup on close/TTL.
- **Phase 8 — Portal Polish & Observability:** Full developer UX, plain-language Flux/Knative/Gateway status, logs & metrics views.
- **Phase 9 — Governance & Prod Hardening:** Saviynt access reports, drift checks, billing budgets/metering, dedicated prod cluster.
