#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
source "$ROOT_DIR/platform-infra/versions.env"

SERVING_CRDS_DIR="$ROOT_DIR/platform-infra/base/knative-serving/crds"
SERVING_CORE_DIR="$ROOT_DIR/platform-infra/base/knative-serving/core"
EVENTING_CRDS_DIR="$ROOT_DIR/platform-infra/base/knative-eventing/crds"
EVENTING_CORE_DIR="$ROOT_DIR/platform-infra/base/knative-eventing/core"
EVENTING_INMEM_DIR="$ROOT_DIR/platform-infra/base/knative-eventing/in-memory-broker"

mkdir -p "$SERVING_CRDS_DIR" "$SERVING_CORE_DIR" "$EVENTING_CRDS_DIR" "$EVENTING_CORE_DIR" "$EVENTING_INMEM_DIR"

echo "==> Fetching Knative Serving ${KNATIVE_SERVING_VERSION} CRDs & core manifests"
curl -fsSL "https://github.com/knative/serving/releases/download/${KNATIVE_SERVING_VERSION}/serving-crds.yaml" \
  -o "$SERVING_CRDS_DIR/serving-crds.yaml"
curl -fsSL "https://github.com/knative/serving/releases/download/${KNATIVE_SERVING_VERSION}/serving-core.yaml" \
  -o "$SERVING_CORE_DIR/serving-core.yaml"

echo "==> Fetching Knative net-gateway-api ${KNATIVE_NET_GATEWAY_API_VERSION} manifest"
curl -fsSL "https://github.com/knative-extensions/net-gateway-api/releases/download/${KNATIVE_NET_GATEWAY_API_VERSION}/net-gateway-api.yaml" \
  -o "$SERVING_CORE_DIR/net-gateway-api.yaml"

echo "==> Fetching Knative Eventing ${KNATIVE_EVENTING_VERSION} CRDs, core, and in-memory broker manifests"
curl -fsSL "https://github.com/knative/eventing/releases/download/${KNATIVE_EVENTING_VERSION}/eventing-crds.yaml" \
  -o "$EVENTING_CRDS_DIR/eventing-crds.yaml"
curl -fsSL "https://github.com/knative/eventing/releases/download/${KNATIVE_EVENTING_VERSION}/eventing-core.yaml" \
  -o "$EVENTING_CORE_DIR/eventing-core.yaml"
curl -fsSL "https://github.com/knative/eventing/releases/download/${KNATIVE_EVENTING_VERSION}/in-memory-channel.yaml" \
  -o "$EVENTING_INMEM_DIR/in-memory-channel.yaml"
curl -fsSL "https://github.com/knative/eventing/releases/download/${KNATIVE_EVENTING_VERSION}/mt-channel-broker.yaml" \
  -o "$EVENTING_INMEM_DIR/mt-channel-broker.yaml"

echo "Done."
