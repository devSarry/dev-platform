#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

FORGEJO_URL="http://127.0.0.1:3000"
FORGEJO_USER="platform-bot"
FORGEJO_PASS="platform-local-dev-pass"
FORGEJO_EMAIL="platform-bot@dev.local"
FORGEJO_ORG="platform"

echo "==> Waiting for Forgejo to be ready at ${FORGEJO_URL}"
for i in $(seq 1 40); do
  if curl -fsS "${FORGEJO_URL}/api/healthz" >/dev/null 2>&1; then
    break
  fi
  sleep 2
done

echo "==> Ensuring Forgejo admin user (${FORGEJO_USER}) and org (${FORGEJO_ORG}) exist"
podman exec -u 1000 dev-platform-forgejo \
  forgejo admin user create \
    --username "$FORGEJO_USER" \
    --password "$FORGEJO_PASS" \
    --email "$FORGEJO_EMAIL" \
    --admin \
    --must-change-password=false >/dev/null 2>&1 || true

curl -fsS -u "${FORGEJO_USER}:${FORGEJO_PASS}" \
  -H "Content-Type: application/json" \
  -d "{\"username\":\"${FORGEJO_ORG}\",\"visibility\":\"public\"}" \
  "${FORGEJO_URL}/api/v1/orgs" >/dev/null 2>&1 || true

sync_repo() {
  local folder="$1"
  local repo_name="$2"

  echo "==> Ensuring Forgejo repo ${FORGEJO_ORG}/${repo_name} exists"
  curl -fsS -u "${FORGEJO_USER}:${FORGEJO_PASS}" \
    -H "Content-Type: application/json" \
    -d "{\"name\":\"${repo_name}\",\"private\":false,\"default_branch\":\"main\"}" \
    "${FORGEJO_URL}/api/v1/orgs/${FORGEJO_ORG}/repos" >/dev/null 2>&1 || true

  echo "==> Syncing ${folder}/ -> ${FORGEJO_URL}/${FORGEJO_ORG}/${repo_name}.git"
  local tmp_sync
  tmp_sync="$(mktemp -d)"
  cp -R "$ROOT_DIR/${folder}/." "$tmp_sync/"
  (
    cd "$tmp_sync"
    git init -q -b main
    git config user.name "Platform Bot"
    git config user.email "$FORGEJO_EMAIL"
    git add -A
    git commit -q -m "sync ${folder} $(date -u +%Y-%m-%dT%H:%M:%SZ)"
    git push -q --force "http://${FORGEJO_USER}:${FORGEJO_PASS}@127.0.0.1:3000/${FORGEJO_ORG}/${repo_name}.git" main
  )
  rm -rf "$tmp_sync"
}

sync_repo "platform-infra" "platform-infra"
sync_repo "sandbox-deploy" "sandbox-deploy"

if kubectl --context kind-dev-platform get gitrepository flux-system -n flux-system >/dev/null 2>&1; then
  echo "==> Triggering Flux reconciliation"
  flux --context kind-dev-platform reconcile source git flux-system -n flux-system || true
fi
if kubectl --context kind-dev-platform get gitrepository sandbox-deploy -n flux-system >/dev/null 2>&1; then
  flux --context kind-dev-platform reconcile source git sandbox-deploy -n flux-system || true
fi

echo "==> Sync complete:"
echo "  ${FORGEJO_URL}/${FORGEJO_ORG}/platform-infra"
echo "  ${FORGEJO_URL}/${FORGEJO_ORG}/sandbox-deploy"
