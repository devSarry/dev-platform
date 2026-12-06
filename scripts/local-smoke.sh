#!/usr/bin/env bash
set -euo pipefail

export KIND_EXPERIMENTAL_PROVIDER=podman
KCTX="kind-dev-platform"

echo "==> 1. Checking Compose backing services"
curl -fsS http://127.0.0.1:3000/api/healthz >/dev/null && echo "  [ok] Forgejo"
curl -fsS http://127.0.0.1:5001/v2/ >/dev/null && echo "  [ok] Local OCI Registry"
curl -fsS http://127.0.0.1:4443/storage/v1/b >/dev/null && echo "  [ok] Fake GCS"
curl -fsS http://127.0.0.1:8025/api/v1/info >/dev/null && echo "  [ok] Mailpit"
curl -fsS http://127.0.0.1:8090/ >/dev/null && echo "  [ok] Webhook Catcher"
podman exec dev-platform-postgres pg_isready -U platform -d platform >/dev/null && echo "  [ok] Postgres"
podman exec dev-platform-valkey valkey-cli ping | grep -q PONG && echo "  [ok] Valkey"

echo "==> 2. Waiting for all Flux Kustomizations to become Ready"
for ks in \
  infra-gateway-controller \
  infra-gateway-config \
  infra-knative-crds \
  infra-knative \
  infra-knative-eventing-crds \
  infra-knative-eventing \
  infra-eso \
  infra-eso-store \
  infra-monitoring \
  infra-monitoring-scrapes \
  platform-tenants \
  tenant-sandbox \
  sandbox-echo-dev; do
  echo "  waiting for kustomization/${ks}..."
  kubectl --context "$KCTX" wait "kustomization/${ks}" -n flux-system \
    --for=condition=Ready --timeout=8m >/dev/null
  echo "  [ok] kustomization/${ks}"
done

echo "==> 3. Verifying Knative Eventing CRDs (PingSource, JobSink, Broker)"
for crd in pingsources.sources.knative.dev jobsinks.sinks.knative.dev brokers.eventing.knative.dev; do
  kubectl --context "$KCTX" get crd "$crd" >/dev/null
done
echo "  [ok] Knative Eventing CRDs ready (PingSource, JobSink, Broker)"

echo "==> 4. Verifying ESO secret sync in sandbox-echo-dev"
kubectl --context "$KCTX" wait externalsecret/echo-secrets -n sandbox-echo-dev \
  --for=condition=Ready --timeout=2m >/dev/null
echo "  [ok] ExternalSecret sandbox-echo-dev/echo-secrets Ready"

echo "==> 5. Verifying Knative Service via Envoy Gateway (Gateway API)"
kubectl --context "$KCTX" wait ksvc/echo -n sandbox-echo-dev \
  --for=condition=Ready --timeout=3m >/dev/null

HOST="echo.sandbox-echo-dev.127.0.0.1.sslip.io"
RESP="$(curl -fsS --retry 5 --retry-delay 2 -H "Host: ${HOST}" http://127.0.0.1:8080/)"
echo "  Response from http://${HOST}:8080/ -> ${RESP}"
echo "$RESP" | grep -q "hello-from-local-eso"
echo "  [ok] Gateway API -> Knative Serving -> ESO secret injection verified!"

echo "==> 6. Verifying monitoring endpoints through Envoy Gateway"
curl -fsS --retry 10 --retry-delay 2 "http://prometheus.127.0.0.1.sslip.io:8080/-/ready" >/dev/null
echo "  [ok] Prometheus ready"
curl -fsS --retry 10 --retry-delay 2 "http://alertmanager.127.0.0.1.sslip.io:8080/-/ready" >/dev/null
echo "  [ok] Alertmanager ready"

echo "==> 7. Verifying scale-to-zero and cold-start wake"
echo "  Waiting for echo pods to scale to 0 (up to 90s)..."
SCALED_TO_ZERO=false
for i in $(seq 1 45); do
  POD_COUNT="$(kubectl --context "$KCTX" get pods -n sandbox-echo-dev -l serving.knative.dev/service=echo --no-headers 2>/dev/null | wc -l | tr -d ' ')"
  if [ "$POD_COUNT" = "0" ]; then
    SCALED_TO_ZERO=true
    break
  fi
  sleep 2
done
if [ "$SCALED_TO_ZERO" != "true" ]; then
  echo "  [warn] Pods did not reach 0 within 90s (current: ${POD_COUNT})" >&2
  exit 1
fi
echo "  [ok] Scaled to 0 pods"

START_MS="$(date +%s%3N)"
WAKE_RESP="$(curl -fsS -H "Host: ${HOST}" http://127.0.0.1:8080/)"
END_MS="$(date +%s%3N)"
ELAPSED_MS=$((END_MS - START_MS))
echo "$WAKE_RESP" | grep -q "hello-from-local-eso"
echo "  [ok] Cold-start wake succeeded in ${ELAPSED_MS}ms -> ${WAKE_RESP}"

echo ""
echo "ALL LOCAL SMOKE CHECKS PASSED!"
