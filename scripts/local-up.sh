#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
source "$ROOT_DIR/platform-infra/versions.env"

export KIND_EXPERIMENTAL_PROVIDER=podman
CLUSTER_NAME="dev-platform"
KCTX="kind-${CLUSTER_NAME}"

for bin in podman podman-compose kind kubectl helm flux kustomize; do
  if ! command -v "$bin" >/dev/null 2>&1; then
    echo "Missing required tool: $bin (run 'make local-tools' first)" >&2
    exit 1
  fi
done

INOTIFY_INSTANCES="$(cat /proc/sys/fs/inotify/max_user_instances 2>/dev/null || echo 1024)"
if [ "$INOTIFY_INSTANCES" -lt 1024 ]; then
  echo "ERROR: fs.inotify.max_user_instances is ${INOTIFY_INSTANCES} (needs >= 1024 for kind + Flux + Knative + ESO)." >&2
  echo "Fix once with:" >&2
  echo "  printf 'fs.inotify.max_user_instances = 1024\nfs.inotify.max_user_watches = 524288\n' | sudo tee /etc/sysctl.d/99-kind-inotify.conf && sudo sysctl --system" >&2
  exit 1
fi

if [ ! -f "$ROOT_DIR/platform-infra/base/knative-serving/crds/serving-crds.yaml" ] || \
   [ ! -f "$ROOT_DIR/platform-infra/base/knative-eventing/crds/eventing-crds.yaml" ]; then
  "$ROOT_DIR/scripts/fetch-knative-manifests.sh"
fi

echo "==> Ensuring Podman network 'kind' exists"
if ! podman network exists kind; then
  podman network create kind
fi

echo "==> Starting local dev services via Compose (postgres, valkey, forgejo, registry, gcs, mailpit, webhook-catcher)"
(cd "$ROOT_DIR" && podman-compose up -d)

echo "==> Ensuring kind cluster '${CLUSTER_NAME}' exists (using Podman)"
if ! kind get clusters 2>/dev/null | grep -qx "$CLUSTER_NAME"; then
  kind create cluster --config "$ROOT_DIR/local-dev/kind-config.yaml"
fi

echo "==> Configuring containerd mirror for local OCI registry (localhost:5001 -> registry:5000)"
for node in $(kind get nodes --name "$CLUSTER_NAME"); do
  podman exec "$node" mkdir -p /etc/containerd/certs.d/localhost:5001
  podman exec -i "$node" tee /etc/containerd/certs.d/localhost:5001/hosts.toml >/dev/null <<'EOF'
[host."http://registry:5000"]
EOF
done

echo "==> Seeding local ESO secrets from local-dev/.env.local"
"$ROOT_DIR/scripts/local-seed-secrets.sh"

echo "==> Ensuring read-only monitoring roles on Postgres and Valkey"
"$ROOT_DIR/scripts/ensure-monitoring-roles.sh"

echo "==> Seeding local Forgejo repos (platform-infra, sandbox-deploy)"
"$ROOT_DIR/scripts/local-seed-git.sh"

echo "==> Installing Flux Operator ${FLUX_OPERATOR_VERSION}"
kubectl --context "$KCTX" create namespace flux-system --dry-run=client -o yaml | kubectl --context "$KCTX" apply -f -
helm --kube-context "$KCTX" upgrade --install flux-operator \
  oci://ghcr.io/controlplaneio-fluxcd/charts/flux-operator \
  --version "$FLUX_OPERATOR_VERSION" \
  --namespace flux-system \
  --wait

echo "==> Applying FluxInstance pointing at local Forgejo platform-infra repo"
kubectl --context "$KCTX" apply -f "$ROOT_DIR/platform-infra/clusters/local/flux-instance.yaml"

echo "==> Waiting for FluxInstance to become Ready"
kubectl --context "$KCTX" wait fluxinstance/flux -n flux-system --for=condition=Ready --timeout=5m

echo ""
echo "Local test environment is up! Flux is now reconciling cluster add-ons and sample workloads."
echo "  Forgejo:         http://127.0.0.1:3000  (user: platform-bot / pass: platform-local-dev-pass)"
echo "  Registry:        localhost:5001"
echo "  Postgres:        postgresql://platform:platform@127.0.0.1:5432/platform"
echo "  Valkey (Redis):  redis://127.0.0.1:6379"
echo "  Fake GCS:        http://127.0.0.1:4443"
echo "  Mailpit UI:      http://127.0.0.1:8025  (SMTP: 127.0.0.1:1025)"
echo "  Webhook Catcher: http://127.0.0.1:8090"
echo "  Gateway:         http://*.127.0.0.1.sslip.io:8080"
echo ""
echo "Run 'make local-smoke' to wait for full reconciliation and verify scale-to-zero + ESO + Gateway API + Eventing."
