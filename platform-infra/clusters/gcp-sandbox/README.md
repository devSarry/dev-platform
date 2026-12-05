# GCP Sandbox Cluster (`Phase 0B`)

This directory holds the Flux entrypoint and cluster-specific overlays for the GCP E2E test environment.

## Target Ingress Architecture (GKE Gateway)

Unlike the local `kind` cluster (which uses Envoy Gateway to implement the Kubernetes Gateway API), the GKE cluster uses **GKE Gateway Controller** natively:

- **GatewayClass:** `gke-l7-global-external-managed` (or `gke-l7-regional-external-managed` / `gke-l7-rilb` for internal-only environments)
- **Knative Serving & Eventing:** `net-gateway-api` (`gateway-api.ingress.networking.knative.dev`) for HTTP workloads + Knative Eventing (`PingSource`, `JobSink`, Pub/Sub bridge) for schedules/jobs/events (no KEDA)
- **Security:** Cloud Armor security policies attached via GKE `GCPBackendPolicy`
- **DNS & TLS:** GCP Cloud DNS + GCP Certificate Manager (`networking.gke.io/certmap`)
- **Secrets:** External Secrets Operator `ClusterSecretStore` backed by GCP Secret Manager via GKE Workload Identity
- **GCP Resources:** Config Connector (`cnrm-system`) managing Cloud SQL, Memorystore, GCS, Pub/Sub, and IAM
