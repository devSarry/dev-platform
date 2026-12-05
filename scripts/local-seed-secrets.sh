#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
KCTX="${KCTX:-kind-dev-platform}"
NS="platform-secret-store"
ENV_FILE="$ROOT_DIR/local-dev/.env.local"
EXAMPLE_FILE="$ROOT_DIR/local-dev/.env.local.example"

if [ ! -f "$ENV_FILE" ]; then
  echo "==> Creating git-ignored ${ENV_FILE} from .env.local.example"
  cp "$EXAMPLE_FILE" "$ENV_FILE"
fi

kubectl --context "$KCTX" create namespace "$NS" --dry-run=client -o yaml \
  | kubectl --context "$KCTX" apply -f - >/dev/null

declare -A SECRET_ARGS=()

while IFS= read -r raw || [ -n "$raw" ]; do
  line="$(echo "$raw" | sed 's/^[[:space:]]*//;s/[[:space:]]*$//')"
  [[ -z "$line" || "$line" == \#* ]] && continue
  lhs="${line%%=*}"
  val="${line#*=}"
  secret_name="${lhs%%__*}"
  key_name="${lhs#*__}"
  if [ "$secret_name" = "$lhs" ] || [ -z "$key_name" ]; then
    echo "Skipping malformed line (expected <secret>__<KEY>=<value>): $line" >&2
    continue
  fi
  SECRET_ARGS["$secret_name"]+="--from-literal=${key_name}=${val} "
done < "$ENV_FILE"

for secret_name in "${!SECRET_ARGS[@]}"; do
  echo "==> Seeding local ESO secret ${NS}/${secret_name}"
  # shellcheck disable=SC2086
  kubectl --context "$KCTX" create secret generic "$secret_name" \
    -n "$NS" ${SECRET_ARGS[$secret_name]} \
    --dry-run=client -o yaml \
    | kubectl --context "$KCTX" apply -f - >/dev/null
done

echo "==> Local ESO secrets seeded from local-dev/.env.local"
