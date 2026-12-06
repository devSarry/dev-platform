#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

FORGEJO_URL="http://127.0.0.1:3000"
FORGEJO_USER="platform-bot"
FORGEJO_PASS="platform-local-dev-pass"
FORGEJO_EMAIL="platform-bot@dev.local"
FORGEJO_ORG="platform"

FORCE_SANDBOX=false
for arg in "$@"; do
  case "$arg" in
    --force-sandbox) FORCE_SANDBOX=true ;;
    *)
      echo "unknown option: $arg" >&2
      exit 2
      ;;
  esac
done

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

ensure_repo() {
  local repo_name="$1"

  echo "==> Ensuring Forgejo repo ${FORGEJO_ORG}/${repo_name} exists"
  curl -fsS -u "${FORGEJO_USER}:${FORGEJO_PASS}" \
    -H "Content-Type: application/json" \
    -d "{\"name\":\"${repo_name}\",\"private\":false,\"default_branch\":\"main\"}" \
    "${FORGEJO_URL}/api/v1/orgs/${FORGEJO_ORG}/repos" >/dev/null 2>&1 || true
}

repo_url() {
  echo "http://${FORGEJO_USER}:${FORGEJO_PASS}@127.0.0.1:3000/${FORGEJO_ORG}/$1.git"
}

repository_has_main() {
  local repo_name="$1"

  GIT_TERMINAL_PROMPT=0 git ls-remote --heads "$(repo_url "$repo_name")" main 2>/dev/null | grep -q .
}

push_folder() {
  local folder="$1"
  local repo_name="$2"
  local mode="$3"

  echo "==> Syncing ${folder}/ -> ${FORGEJO_ORG}/${repo_name} (${mode})"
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
    git push -q --force "$(repo_url "$repo_name")" main
  )
  rm -rf "$tmp_sync"
}

seed_platform_tenants() {
  echo "==> Seeding ${FORGEJO_ORG}/platform-tenants with empty tenant wiring"
  local tmp_seed
  tmp_seed="$(mktemp -d)"
  mkdir -p "${tmp_seed}/clusters/local"
  cat > "${tmp_seed}/clusters/local/kustomization.yaml" <<'YAML'
apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources: []
YAML
  (
    cd "$tmp_seed"
    git init -q -b main
    git config user.name "Platform Bot"
    git config user.email "$FORGEJO_EMAIL"
    git add -A
    git commit -q -m "seed platform tenant wiring"
    git push -q "$(repo_url "platform-tenants")" main
  )
  rm -rf "$tmp_seed"
}

ensure_repo "platform-infra"
ensure_repo "sandbox-deploy"
ensure_repo "platform-tenants"

push_folder "platform-infra" "platform-infra" "force"

if [ "$FORCE_SANDBOX" = "true" ]; then
  push_folder "sandbox-deploy" "sandbox-deploy" "forced reseed"
elif repository_has_main "sandbox-deploy"; then
  echo "==> Keeping ${FORGEJO_ORG}/sandbox-deploy as-is (the platform bot owns its commits)"
else
  push_folder "sandbox-deploy" "sandbox-deploy" "initial seed"
fi

if repository_has_main "platform-tenants"; then
  echo "==> Keeping ${FORGEJO_ORG}/platform-tenants as-is"
else
  seed_platform_tenants
fi

if kubectl --context kind-dev-platform get gitrepository flux-system -n flux-system >/dev/null 2>&1; then
  echo "==> Triggering Flux reconciliation"
  flux --context kind-dev-platform reconcile source git flux-system -n flux-system || true
fi

echo "==> Seed complete:"
echo "  ${FORGEJO_URL}/${FORGEJO_ORG}/platform-infra"
echo "  ${FORGEJO_URL}/${FORGEJO_ORG}/sandbox-deploy"
echo "  ${FORGEJO_URL}/${FORGEJO_ORG}/platform-tenants"
