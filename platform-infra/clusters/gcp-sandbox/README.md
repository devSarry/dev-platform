# GCP Sandbox Cluster (`Phase 0B`)

This directory holds the Flux entrypoint and cluster-specific overlays for the GCP E2E test environment.

## Target Ingress Architecture (GKE Gateway)

Unlike the local `kind` cluster (which uses Envoy Gateway to implement the Kubernetes Gateway API), the GKE cluster uses **GKE Gateway Controller** natively:

- **GatewayClass:** `gke-l7-global-external-managed` (or `gke-l7-regional-external-managed` / `gke-l7-rilb` for internal-only environments)
- **Knative Serving Ingress:** `net-gateway-api` (`gateway-api.ingress.networking.knative.dev`) — identical to local!
- **Security:** Cloud Armor security policies attached via GKE `GCPBackendPolicy`
- **DNS & TLS:** GCP Cloud DNS + GCP Certificate Manager (`networking.gke.io/certmap`)
- **Secrets:** External Secrets Operator `ClusterSecretStore` backed by GCP Secret Manager via GKE Workload Identity
- **GCP Resources:** Config Connector (`cnrm-system`) managing Cloud SQL, Memorystore, GCS, Pub/Sub, and IAM
