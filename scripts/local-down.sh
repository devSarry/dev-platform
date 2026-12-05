#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
export KIND_EXPERIMENTAL_PROVIDER=podman

echo "==> Deleting kind cluster 'dev-platform'"
kind delete cluster --name dev-platform || true

echo "==> Stopping Compose dev services"
(cd "$ROOT_DIR" && podman-compose --profile oidc --profile emulators down) || true

echo "Done. (Volumes preserved; add '-v' to podman-compose down to wipe data.)"
