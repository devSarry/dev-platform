#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
REGISTRY="localhost:5001"
REGISTRY_ADDR="127.0.0.1:5001"

TAG="${TAG:-$(git -C "$ROOT_DIR" rev-parse --short HEAD 2>/dev/null || true)}"
TAG="${TAG:-dev}"

APPS=("$@")
if [[ ${#APPS[@]} -eq 0 ]]; then
  APPS=(payments-api hello-django)
fi

declare -A DIGESTS=()

registry_digest() {
  local repository="$1" tag="$2" headers
  headers="$(curl -fsSI \
    -H 'Accept: application/vnd.oci.image.manifest.v1+json, application/vnd.oci.image.index.v1+json, application/vnd.docker.distribution.manifest.v2+json' \
    "http://${REGISTRY_ADDR}/v2/${repository}/manifests/${tag}" | tr -d '\r')"
  printf '%s\n' "$headers" | awk 'tolower($1) == "docker-content-digest:" { print $2 }'
}

build_and_push() {
  local name="$1" context="$2"
  local image="${REGISTRY}/sample/${name}:${TAG}"
  local digestfile pushed registry

  digestfile="$(mktemp)"
  echo "==> Building ${image}"
  podman build --tag "$image" "${ROOT_DIR}/sample-apps/${context}"

  echo "==> Pushing ${image}"
  podman push --tls-verify=false --digestfile "$digestfile" "$image"

  pushed="$(tr -d '[:space:]' < "$digestfile")"
  rm -f "$digestfile"

  registry="$(registry_digest "sample/${name}" "$TAG")"
  if [[ -z "$registry" ]]; then
    registry="$pushed"
  elif [[ "$registry" != "$pushed" ]]; then
    echo "warning: registry digest ${registry} differs from pushed digest ${pushed}; using registry digest" >&2
  fi

  DIGESTS["$name"]="$registry"
  echo "==> Pushed ${name} ${registry}"
}

curl -fsS "http://${REGISTRY_ADDR}/v2/" >/dev/null

for app in "${APPS[@]}"; do
  build_and_push "$app" "$app"
done

echo
echo "sample-images:"
for name in "${APPS[@]}"; do
  printf '%s=%s/sample/%s@%s\n' "$name" "$REGISTRY" "$name" "${DIGESTS[$name]}"
done
