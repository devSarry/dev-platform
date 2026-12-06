#!/usr/bin/env bash
# Creates the read-only monitoring roles the exporters use. Safe to re-run:
# the role and ACL user are reset to the passwords in local-dev/.env.local.
#
#   ./scripts/ensure-monitoring-roles.sh
#
# The matching Kubernetes Secret is seeded by scripts/local-seed-secrets.sh.
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ENV_FILE="$ROOT_DIR/local-dev/.env.local"
EXAMPLE_FILE="$ROOT_DIR/local-dev/.env.local.example"
POSTGRES_CONTAINER="${POSTGRES_CONTAINER:-dev-platform-postgres}"
VALKEY_CONTAINER="${VALKEY_CONTAINER:-dev-platform-valkey}"

if [ ! -f "$ENV_FILE" ]; then
  echo "==> Creating git-ignored ${ENV_FILE} from .env.local.example"
  cp "$EXAMPLE_FILE" "$ENV_FILE"
fi

secret_value() {
  local key="$1"
  sed -n "s/^platform-monitoring__${key}=//p" "$ENV_FILE" | tail -n 1
}

POSTGRES_PASSWORD="$(secret_value POSTGRES_EXPORTER_PASSWORD)"
REDIS_PASSWORD="$(secret_value REDIS_EXPORTER_PASSWORD)"
if [ -z "$POSTGRES_PASSWORD" ] || [ -z "$REDIS_PASSWORD" ]; then
  echo "platform-monitoring__POSTGRES_EXPORTER_PASSWORD and platform-monitoring__REDIS_EXPORTER_PASSWORD must be set in ${ENV_FILE}" >&2
  exit 1
fi

echo "==> Ensuring Postgres role platform_monitoring (pg_monitor, pg_read_all_stats)"
podman exec -i "$POSTGRES_CONTAINER" psql -v ON_ERROR_STOP=1 -U platform -d postgres \
  -v password="$POSTGRES_PASSWORD" <<'SQL'
DO $$
BEGIN
  IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'platform_monitoring') THEN
    CREATE ROLE platform_monitoring LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE;
  END IF;
END
$$;
ALTER ROLE platform_monitoring WITH LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE PASSWORD :'password';
GRANT pg_monitor, pg_read_all_stats TO platform_monitoring;
SQL

echo "==> Ensuring Valkey ACL user platform_monitoring (read-only, config|get for maxmemory)"
podman exec "$VALKEY_CONTAINER" valkey-cli ACL SETUSER platform_monitoring \
  reset on ">${REDIS_PASSWORD}" '~*' \
  '+@all' '-@admin' '-@dangerous' '+config|get' '+client|list' '+info' '+memory|usage' >/dev/null

echo "==> Monitoring roles ready"
