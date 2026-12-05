#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
source "$ROOT_DIR/platform-infra/versions.env"

CRDS_DIR="$ROOT_DIR/platform-infra/base/knative-serving/crds"
CORE_DIR="$ROOT_DIR/platform-infra/base/knative-serving/core"
mkdir -p "$CRDS_DIR" "$CORE_DIR"

echo "==> Fetching Knative Serving ${KNATIVE_SERVING_VERSION} CRDs & core manifests"
curl -fsSL "https://github.com/knative/serving/releases/download/${KNATIVE_SERVING_VERSION}/serving-crds.yaml" \
  -o "$CRDS_DIR/serving-crds.yaml"
curl -fsSL "https://github.com/knative/serving/releases/download/${KNATIVE_SERVING_VERSION}/serving-core.yaml" \
  -o "$CORE_DIR/serving-core.yaml"

echo "==> Fetching Knative net-gateway-api ${KNATIVE_NET_GATEWAY_API_VERSION} manifest"
curl -fsSL "https://github.com/knative-extensions/net-gateway-api/releases/download/${KNATIVE_NET_GATEWAY_API_VERSION}/net-gateway-api.yaml" \
  -o "$CORE_DIR/net-gateway-api.yaml"

echo "Done."
