#!/usr/bin/env bash
#
# End-to-end demo of the platform through the portal's HTTP endpoints.
#
# The script signs in as the local development identities, creates a throwaway
# application in the sandbox tenant, deploys a sample image, waits for Flux and
# Knative to serve it, checks the authorization rules and scale-to-zero, then
# deletes the application again. It never applies Kubernetes manifests itself;
# only the control plane and Flux write to the cluster.
#
# Usage:
#   scripts/local-e2e.sh            # run and clean up afterwards
#   scripts/local-e2e.sh --keep     # leave the application in place
#
# Environment overrides:
#   APP_URL              control plane URL (default http://localhost:8000)
#   CLUSTER_KUBECONTEXT  kind context (default kind-dev-platform)
#   GATEWAY_URL          local Gateway address (default http://127.0.0.1:8080)
#   IMAGE_REGISTRY_URL   registry API (default http://127.0.0.1:5001)
#   IMAGE_REGISTRY_HOST  registry name in image references (default localhost:5001)
#   IMAGE_REGISTRY_EXAMPLE_ORG  sample image org (default sample)

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

APP_URL="${APP_URL:-http://localhost:8000}"
APP_URL="${APP_URL%/}"
KCTX="${CLUSTER_KUBECONTEXT:-kind-dev-platform}"
GATEWAY_URL="${GATEWAY_URL:-http://127.0.0.1:8080}"
REGISTRY_URL="${IMAGE_REGISTRY_URL:-http://127.0.0.1:5001}"
REGISTRY_URL="${REGISTRY_URL%/}"
REGISTRY_HOST="${IMAGE_REGISTRY_HOST:-localhost:5001}"
REGISTRY_ORG="${IMAGE_REGISTRY_EXAMPLE_ORG:-sample}"
GIT_API_URL="${GIT_API_URL:-http://127.0.0.1:3000}"
TENANT="${E2E_TENANT:-sandbox}"
IMAGE_REPO="${REGISTRY_ORG}/hello-django"

KEEP=false
for arg in "$@"; do
  case "$arg" in
    --keep) KEEP=true ;;
    -h|--help)
      sed -n '2,30p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'
      exit 0
      ;;
    *)
      echo "unknown option: $arg" >&2
      exit 2
      ;;
  esac
done

TMP_DIR="$(mktemp -d "${TMPDIR:-/tmp}/local-e2e.XXXXXX")"
ALICE_JAR="$TMP_DIR/alice.jar"
BOB_JAR="$TMP_DIR/bob.jar"
EVE_JAR="$TMP_DIR/eve.jar"
DAN_JAR="$TMP_DIR/dan.jar"
PAGE="$TMP_DIR/page.html"
BODY="$TMP_DIR/body"

STAMP="$(date +%Y%m%d%H%M%S)"
APP_SLUG="e2e-${STAMP}"
APP_NAME="E2E ${STAMP}"
ENV_NAME="dev"
NAMESPACE="${TENANT}-${APP_SLUG}-${ENV_NAME}"
APP_CREATED=false
APP_DELETED=false
CLEANUP_ATTEMPTED=false
IMAGE=""

SUMMARY=()
FAILED=false

record() {
  SUMMARY+=("$1|$2|$3")
}

step() {
  echo ""
  echo "==> $*"
}

ok() {
  record "$1" "true" "${2:-}"
  echo "  [ok] $1${2:+ — $2}"
}

warn() {
  record "$1" "true" "WARN: $2"
  echo "  [warn] $2"
}

fail_step() {
  record "$1" "false" "$2"
  echo "  [fail] $1 — $2" >&2
  exit 1
}

print_summary() {
  echo ""
  echo "================================================================"
  echo " Local end-to-end summary"
  echo "================================================================"
  local failures=0 row name result detail mark
  for row in "${SUMMARY[@]}"; do
    IFS='|' read -r name result detail <<<"$row"
    if [ "$result" = "true" ]; then
      mark="✓"
    else
      mark="✗"
      failures=$((failures + 1))
    fi
    printf ' %s  %-36s %s\n' "$mark" "$name" "$detail"
  done
  echo "================================================================"
  if [ "$failures" -gt 0 ]; then
    echo " Result: $failures step(s) failed."
    return 1
  fi
  echo " Result: all steps passed."
}

finalize() {
  local code=$?
  trap - EXIT
  set +e

  if [ "$KEEP" = false ] && [ "$APP_CREATED" = true ] && [ "$APP_DELETED" = false ] && [ "$CLEANUP_ATTEMPTED" = false ]; then
    echo ""
    echo "==> Cleaning up after the failed run"
    cleanup || true
  fi

  rm -rf "$TMP_DIR"

  if ! print_summary; then
    exit 1
  fi
  exit "$code"
}
trap finalize EXIT

csrf_token() {
  local jar=$1 value
  value="$(awk '$6=="XSRF-TOKEN"{v=$7} END{print v}' "$jar")"
  [ -n "$value" ] || return 1
  python3 -c 'import sys, urllib.parse; print(urllib.parse.unquote(sys.argv[1]))' "$value"
}

# request JAR METHOD URL [BODY] prints the HTTP status code and stores the body
# in $BODY. Bodies are JSON, matching the Inertia client.
request() {
  local jar=$1 method=$2 url=$3 body=${4:-} token code
  token="$(csrf_token "$jar")" || {
    echo "no XSRF-TOKEN cookie in $jar" >&2
    return 1
  }

  local args=(
    -sS -b "$jar" -c "$jar" -X "$method"
    -H "Accept: application/json"
    -H "X-Requested-With: XMLHttpRequest"
    -H "X-XSRF-TOKEN: $token"
    -o "$BODY" -w "%{http_code}"
  )
  if [ -n "$body" ]; then
    args+=(-H "Content-Type: application/json" --data "$body")
  fi

  code="$(curl "${args[@]}" "$url")"
  printf '%s' "$code"
}

login() {
  local identity=$1 jar=$2 code
  rm -f "$jar"
  curl -fsS -c "$jar" -o /dev/null "$APP_URL/login"

  code="$(request "$jar" POST "$APP_URL/login" "{\"id\":\"$identity\"}")"
  case "$code" in
    200|302|303) ;;
    *) return 1 ;;
  esac

  code="$(curl -sS -b "$jar" -c "$jar" -o "$PAGE" -w "%{http_code}" "$APP_URL/")"
  [ "$code" = "200" ] || return 1

  local email
  email="$(python3 - "$PAGE" <<'PY'
import json, re, sys
html = open(sys.argv[1], encoding="utf-8").read()
match = re.search(r'<script data-page="app" type="application/json">(.*?)</script>', html, re.S)
if not match:
    raise SystemExit(1)
page = json.loads(match.group(1))
user = (page.get("props", {}).get("auth") or {}).get("user") or {}
print(user.get("email", ""))
PY
)"
  [ "$email" = "${identity#dev-}@dev.local" ]
}

page_props() {
  python3 - "$1" <<'PY'
import json, re, sys
html = open(sys.argv[1], encoding="utf-8").read()
match = re.search(r'<script data-page="app" type="application/json">(.*?)</script>', html, re.S)
if not match:
    raise SystemExit(1)
page = json.loads(match.group(1))
print(json.dumps(page.get("props", {})))
PY
}

env_state() {
  python3 - "$PAGE" <<'PY'
import json, re, sys
html = open(sys.argv[1], encoding="utf-8").read()
match = re.search(r'<script data-page="app" type="application/json">(.*?)</script>', html, re.S)
if not match:
    print("no-page||")
    raise SystemExit
props = json.loads(match.group(1)).get("props", {})
environment = props.get("environment") or {}
deployments = props.get("deployments") or []
newest = deployments[0] if deployments else {}
print(
    (environment.get("status") or ""),
    (environment.get("url") or ""),
    (newest.get("status") or ""),
    (newest.get("source_ref") or ""),
    sep="|",
)
PY
}

newest_tag() {
  python3 - "$REGISTRY_URL" "$IMAGE_REPO" <<'PY'
import json, sys, urllib.request
base, repo = sys.argv[1], sys.argv[2]
manifest_accept = ", ".join([
    "application/vnd.oci.image.manifest.v1+json",
    "application/vnd.docker.distribution.manifest.v2+json",
])
def get(url, accept=None):
    request = urllib.request.Request(url)
    if accept:
        request.add_header("Accept", accept)
    with urllib.request.urlopen(request, timeout=15) as response:
        return response.read()
tags = (json.loads(get(f"{base}/v2/{repo}/tags/list")).get("tags") or [])
best = None
for tag in tags:
    try:
        manifest = json.loads(get(f"{base}/v2/{repo}/manifests/{tag}", manifest_accept))
        digest = (manifest.get("config") or {}).get("digest")
        created = ""
        if digest:
            created = json.loads(get(f"{base}/v2/{repo}/blobs/{digest}")).get("created", "")
        key = (created, tag)
    except Exception:
        key = ("", tag)
    if best is None or key > best:
        best = key
print(best[1] if best else "")
PY
}

repo_head() {
  curl -fsS "${GIT_API_URL}/api/v1/repos/platform/${TENANT}-deploy/commits?limit=1" 2>/dev/null |
    python3 -c 'import json,sys; data=json.load(sys.stdin); print(data[0]["sha"] if data else "")' 2>/dev/null || true
}

wait_for_quiescence() {
  local previous current stable=0
  previous="$(repo_head)"
  [ -n "$previous" ] || return 0
  for _ in $(seq 1 12); do
    sleep 5
    current="$(repo_head)"
    if [ -n "$current" ] && [ "$current" = "$previous" ]; then
      stable=$((stable + 1))
      [ "$stable" -ge 2 ] && return 0
    else
      stable=0
    fi
    previous="$current"
  done
  return 0
}

namespace_exists() {
  kubectl --context "$KCTX" get namespace "$NAMESPACE" >/dev/null 2>&1
}

cleanup() {
  step "Clean up (delete env, then app, wait for Flux to prune the namespace)"
  CLEANUP_ATTEMPTED=true

  if [ "$APP_DELETED" = true ]; then
    ok "Cleanup" "already deleted"
    return 0
  fi

  if ! login dev-alice "$ALICE_JAR"; then
    record "Cleanup" "false" "could not sign in as dev-alice"
    echo "  [fail] Cleanup — could not sign in as dev-alice" >&2
    return 1
  fi

  local code
  code="$(request "$ALICE_JAR" DELETE "$APP_URL/tenants/$TENANT/apps/$APP_SLUG/envs/$ENV_NAME" || true)"
  case "$code" in
    200|302|303|404) ;;
    *)
      record "Cleanup" "false" "deleting the environment returned HTTP $code"
      echo "  [fail] Cleanup — deleting the environment returned HTTP $code" >&2
      return 1
      ;;
  esac

  code="$(request "$ALICE_JAR" DELETE "$APP_URL/tenants/$TENANT/apps/$APP_SLUG" || true)"
  case "$code" in
    200|302|303|404) ;;
    *)
      record "Cleanup" "false" "deleting the application returned HTTP $code"
      echo "  [fail] Cleanup — deleting the application returned HTTP $code" >&2
      return 1
      ;;
  esac
  APP_DELETED=true

  echo "  waiting for Flux to prune namespace ${NAMESPACE} (up to 4 min)..."
  local start=$SECONDS
  while namespace_exists; do
    if [ $((SECONDS - start)) -ge 240 ]; then
      record "Cleanup" "false" "namespace ${NAMESPACE} still exists after 4 min"
      echo "  [fail] Cleanup — namespace ${NAMESPACE} still exists after 4 min" >&2
      return 1
    fi
    printf '  [%3ds] namespace still present\n' "$((SECONDS - start))"
    sleep 5
  done

  ok "Cleanup" "env and app deleted; ${NAMESPACE} pruned"
}

preflight() {
  step "Preflight (Compose services, kind context, sample images, control plane)"
  local missing=()
  for bin in curl python3 kubectl podman; do
    command -v "$bin" >/dev/null 2>&1 || missing+=("$bin")
  done
  [ "${#missing[@]}" -eq 0 ] || fail_step "Preflight" "missing tools: ${missing[*]}"

  local service
  for service in \
    "Forgejo|${GIT_API_URL}/api/healthz" \
    "OCI registry|${REGISTRY_URL}/v2/" \
    "Mailpit|http://127.0.0.1:8025/api/v1/info" \
    "Webhook catcher|http://127.0.0.1:8090/"; do
    local name="${service%%|*}" url="${service#*|}"
    curl -fsS -o /dev/null --max-time 5 "$url" ||
      fail_step "Preflight" "$name is not answering at $url (run 'make local-up')"
  done
  podman exec dev-platform-postgres pg_isready -U platform -d platform >/dev/null 2>&1 ||
    fail_step "Preflight" "Postgres is not ready (run 'make local-up')"
  podman exec dev-platform-valkey valkey-cli ping 2>/dev/null | grep -q PONG ||
    fail_step "Preflight" "Valkey is not ready (run 'make local-up')"

  kubectl config get-contexts -o name | grep -qx "$KCTX" ||
    fail_step "Preflight" "kind context $KCTX not found (run 'make local-up')"

  if ! curl -fsS "${REGISTRY_URL}/v2/${IMAGE_REPO}/tags/list" 2>/dev/null | grep -q '"tags":\[[^]]'; then
    echo "  sample images missing; building them with scripts/build-sample-apps.sh..."
    "$ROOT_DIR/scripts/build-sample-apps.sh" ||
      fail_step "Preflight" "could not build sample images"
  fi

  if [ "$(curl -sS -o /dev/null -w "%{http_code}" --max-time 5 "$APP_URL/login" || true)" != "200" ]; then
    cat >&2 <<EOF
The control plane is not answering on $APP_URL.
Start it in another terminal:
  make dev
(and 'make local-up' if the cluster or Compose services are down)
EOF
    fail_step "Preflight" "control plane unreachable at $APP_URL"
  fi

  ok "Preflight" "services up, context $KCTX, control plane at $APP_URL"
}

main() {
  echo "Local end-to-end demo"
  echo "  app:       ${TENANT}/${APP_SLUG}"
  echo "  namespace: ${NAMESPACE}"

  preflight

  step "Sign in as dev-alice (static identity provider)"
  login dev-alice "$ALICE_JAR" || fail_step "Sign in as alice" "login failed"
  ok "Sign in as alice" "dashboard rendered"

  step "Create app ${APP_SLUG}, update settings, create env ${ENV_NAME}"
  local code
  code="$(request "$ALICE_JAR" POST "$APP_URL/tenants/$TENANT/apps" \
    "{\"name\":$(python3 -c 'import json,sys;print(json.dumps(sys.argv[1]))' "$APP_NAME"),\"slug\":\"$APP_SLUG\",\"runtime\":\"python\"}")"
  case "$code" in
    200|302|303) ;;
    *) fail_step "Create application" "HTTP $code — $(head -c 300 "$BODY")" ;;
  esac
  APP_CREATED=true

  code="$(request "$ALICE_JAR" PUT "$APP_URL/tenants/$TENANT/apps/$APP_SLUG/settings" \
    '{"processes":[{"name":"web","type":"web","command":"","port":8080,"healthCheck":"/healthz","cpu":"","memory":"","minScale":0,"maxScale":0,"trigger_kind":"none","trigger_value":""}],"env":[{"key":"DJANGO_ALLOWED_HOSTS","value":"*"}],"secrets":[],"database":""}')"
  case "$code" in
    200|302|303) ;;
    *) fail_step "Create application" "settings update returned HTTP $code — $(head -c 300 "$BODY")" ;;
  esac

  code="$(request "$ALICE_JAR" POST "$APP_URL/tenants/$TENANT/apps/$APP_SLUG/envs" \
    "{\"name\":\"$ENV_NAME\",\"deploy_trigger\":\"auto\",\"scale_to_zero\":false,\"env\":[]}")"
  case "$code" in
    200|302|303) ;;
    *) fail_step "Create application" "environment create returned HTTP $code — $(head -c 300 "$BODY")" ;;
  esac

  echo "  waiting for the first Git commit to settle before deploying..."
  wait_for_quiescence
  ok "Create application" "app, web process and env ${ENV_NAME} created"

  step "Sign in as dev-bob and deploy the sample image"
  login dev-bob "$BOB_JAR" || fail_step "Deploy as bob" "login failed"
  local tag
  tag="$(newest_tag)"
  [ -n "$tag" ] || fail_step "Deploy as bob" "no image tags in ${REGISTRY_URL}/v2/${IMAGE_REPO}"
  IMAGE="${REGISTRY_HOST}/${IMAGE_REPO}:${tag}"
  echo "  deploying ${IMAGE}"
  code="$(request "$BOB_JAR" POST "$APP_URL/tenants/$TENANT/apps/$APP_SLUG/envs/$ENV_NAME/deployments" \
    "{\"image\":\"$IMAGE\"}")"
  case "$code" in
    200|302|303) ;;
    *) fail_step "Deploy as bob" "HTTP $code — $(head -c 300 "$BODY")" ;;
  esac
  ok "Deploy as bob" "$IMAGE accepted"

  step "Wait for environment ready and deployment live (up to 5 min)"
  local env_url="" state status url deploy_status source start=$SECONDS
  while :; do
    request "$ALICE_JAR" POST "$APP_URL/tenants/$TENANT/apps/$APP_SLUG/envs/$ENV_NAME/status" >/dev/null || true
    code="$(curl -sS -b "$ALICE_JAR" -c "$ALICE_JAR" -o "$PAGE" -w "%{http_code}" \
      "$APP_URL/tenants/$TENANT/apps/$APP_SLUG/envs/$ENV_NAME")"
    [ "$code" = "200" ] || fail_step "Wait for deployment" "environment page returned HTTP $code"

    state="$(env_state)" || state="||"
    IFS='|' read -r status url deploy_status source <<<"$state"
    printf '  [%3ds] env=%-12s deployment=%-12s %s\n' "$((SECONDS - start))" "${status:-?}" "${deploy_status:-?}" "${url:--}"

    if [ "$status" = "ready" ] && [ "$deploy_status" = "live" ]; then
      env_url="$url"
      break
    fi
    if [ "$status" = "failed" ]; then
      fail_step "Wait for deployment" "environment failed: $(page_props "$PAGE" | python3 -c 'import json,sys;p=json.load(sys.stdin);print((p.get("environment") or {}).get("status_message",""))' 2>/dev/null)"
    fi
    [ $((SECONDS - start)) -lt 300 ] ||
      fail_step "Wait for deployment" "not ready after 5 min (env=${status:-?}, deployment=${deploy_status:-?})"
    sleep 8
  done
  [ -n "$env_url" ] || fail_step "Wait for deployment" "environment is ready but has no URL"
  ok "Wait for deployment" "ready and live at $env_url"

  step "Request the app through the Gateway"
  local host
  host="$(python3 -c 'import sys, urllib.parse; print(urllib.parse.urlparse(sys.argv[1]).netloc.split(":")[0])' "$env_url")"
  code="$(curl -sS -m 60 -H "Host: $host" -o "$BODY" -w "%{http_code}" "$GATEWAY_URL/")"
  [ "$code" = "200" ] || fail_step "Gateway request" "HTTP $code from ${GATEWAY_URL} with Host $host"
  python3 -c 'import json,sys; data=json.load(open(sys.argv[1])); sys.exit(0 if data.get("app")=="hello-django" else 1)' "$BODY" ||
    fail_step "Gateway request" "unexpected body: $(head -c 200 "$BODY")"
  ok "Gateway request" "Host $host served hello-django"

  step "Authorization checks (eve 403 on tenant, dan 403 on deploy)"
  login dev-eve "$EVE_JAR" || fail_step "Authorization checks" "eve login failed"
  code="$(curl -sS -b "$EVE_JAR" -o /dev/null -w "%{http_code}" "$APP_URL/tenants/$TENANT")"
  [ "$code" = "403" ] || fail_step "Authorization checks" "dev-eve got HTTP $code on the tenant page, want 403"

  login dev-dan "$DAN_JAR" || fail_step "Authorization checks" "dan login failed"
  code="$(request "$DAN_JAR" POST "$APP_URL/tenants/$TENANT/apps/$APP_SLUG/envs/$ENV_NAME/deployments" \
    "{\"image\":\"$IMAGE\"}")"
  [ "$code" = "403" ] || fail_step "Authorization checks" "dev-dan got HTTP $code when deploying, want 403"
  ok "Authorization checks" "eve 403 on tenant, dan 403 on deploy"

  step "Scale to zero and measure the cold start (up to 3 min)"
  start=$SECONDS
  while :; do
    local pods
    pods="$(kubectl --context "$KCTX" get pods -n "$NAMESPACE" --no-headers 2>/dev/null | wc -l | tr -d ' ')"
    [ "$pods" = "0" ] && break
    printf '  [%3ds] %s pod(s) still running\n' "$((SECONDS - start))" "$pods"
    [ $((SECONDS - start)) -lt 180 ] ||
      fail_step "Scale to zero" "pods still running after 3 min: $(kubectl --context "$KCTX" get pods -n "$NAMESPACE" --no-headers 2>/dev/null | tr '\n' ' ')"
    sleep 5
  done

  local begin end elapsed
  begin="$(date +%s%3N)"
  curl -sS -m 90 -H "Host: $host" -o "$BODY" "$GATEWAY_URL/" >/dev/null ||
    fail_step "Scale to zero" "cold-start request failed"
  end="$(date +%s%3N)"
  elapsed=$((end - begin))
  if [ "$elapsed" -gt 3000 ]; then
    warn "Scale to zero" "cold start ${elapsed}ms exceeds the 3000ms target"
  else
    ok "Scale to zero" "scaled to 0; cold start ${elapsed}ms"
  fi

  if [ "$KEEP" = true ]; then
    ok "Cleanup" "skipped (--keep); the app stays in the portal"
    return 0
  fi

  cleanup || exit 1
}

main
