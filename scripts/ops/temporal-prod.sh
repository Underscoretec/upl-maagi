#!/usr/bin/env bash
#
# Temporal prod ops — status + first-time namespace bootstrap.
#
# WHERE TO RUN: [App Server] only. This script docker-exec's into the
# maagi-temporal container and docker-run's admin-tools on the
# maagi-network — both need to be local. Production hosts don't ship
# the project Makefile, so this script replaces the dev equivalents
# (`make temporal-status` / `make temporal-bootstrap`). Deployed by
# the CI/CD workflow to /opt/maagi/scripts/ops/temporal-prod.sh.
#
# It assumes the prod DB user is `maagi_user` (matches
# docker-compose.production-db.yml) and the postgres container is
# named `maagi-postgres`. Override via env if your topology differs.
#
# Usage (always [App Server]):
#   bash /opt/maagi/scripts/ops/temporal-prod.sh status
#   bash /opt/maagi/scripts/ops/temporal-prod.sh bootstrap
#
# Both subcommands are idempotent.

set -euo pipefail

NETWORK="${TEMPORAL_NETWORK:-maagi-network}"
SERVER_CONTAINER="${TEMPORAL_SERVER_CONTAINER:-maagi-temporal}"
ADMIN_IMAGE="${TEMPORAL_ADMIN_IMAGE:-temporalio/admin-tools:1.31.0}"
ADDRESS="${TEMPORAL_ADDRESS:-temporal:7233}"
NAMESPACE="${TEMPORAL_NAMESPACE:-default}"
RETENTION="${TEMPORAL_RETENTION:-168h}"   # 7 days; bump for compliance archive

cmd="${1:-}"
case "$cmd" in
  status)
    echo "📊 Temporal cluster (gRPC :7233):"
    if docker exec "$SERVER_CONTAINER" nc -z localhost 7233 2>/dev/null; then
      echo "  ✓ accepting connections"
    else
      echo "  ✗ unreachable (is $SERVER_CONTAINER running?)" >&2
      exit 1
    fi
    echo
    echo "📊 Namespace '$NAMESPACE':"
    docker run --rm --network "$NETWORK" "$ADMIN_IMAGE" \
      temporal operator namespace describe -n "$NAMESPACE" \
      --address "$ADDRESS" 2>&1 | head -12 || {
        echo "  (namespace not registered yet — run: bash $0 bootstrap)"
      }
    ;;

  bootstrap)
    echo "🪪 Registering namespace '$NAMESPACE' (retention $RETENTION) on prod..."
    docker run --rm --network "$NETWORK" "$ADMIN_IMAGE" \
      temporal operator namespace create -n "$NAMESPACE" \
      --address "$ADDRESS" --retention "$RETENTION" 2>&1 | tail -5 || true
    echo
    echo "🏷  Registering TenantId search attribute (lets the Web UI filter by tenant)..."
    # Lets ops run queries like TenantId="d0cfb0c3-…" in the Web UI.
    # See docs/proposals/agency/workflows/temporal-multi-tenancy.md
    # for why we picked this over namespace-per-tenant for the pilot.
    docker run --rm --network "$NETWORK" "$ADMIN_IMAGE" \
      temporal operator search-attribute create \
      --name TenantId --type Keyword \
      --namespace "$NAMESPACE" --address "$ADDRESS" 2>&1 | tail -5 || true
    echo "✅ Bootstrap complete (idempotent — already-exists is OK for both ops)"
    echo
    # Derive the Tailnet hostname for the Next-Steps echo. Prefer the env
    # var (set by the deploy workflow), fall back to /opt/maagi/.env, then
    # to the live tailscale CLI, then to a generic placeholder. Keeps this
    # script portable across prod/staging without hardcoded magic DNS.
    TS_HOST="${TAILSCALE_HOSTNAME:-}"
    if [ -z "$TS_HOST" ] && [ -f /opt/maagi/.env ]; then
      TS_HOST=$(awk -F= '$1=="TAILSCALE_HOSTNAME"{print $2}' /opt/maagi/.env)
    fi
    if [ -z "$TS_HOST" ] && command -v tailscale >/dev/null 2>&1; then
      TS_HOST=$(tailscale status --json 2>/dev/null | sed -n 's/.*"DNSName"[[:space:]]*:[[:space:]]*"\([^"]*\)\.".*/\1/p' | head -1)
    fi
    : "${TS_HOST:=<your-tailnet-host>}"

    echo "Next steps:"
    echo "  1. Confirm Web UI reachable on Tailnet:"
    echo "     curl -u admin:<dashboard-auth-pw> https://${TS_HOST}/temporal/"
    echo "  2. TEMPORAL_ENABLED defaults to 'true' in the deploy workflow."
    echo "     To mute Temporal cluster-wide without a code change:"
    echo "       set the TEMPORAL_ENABLED GitHub repository variable to 'false'"
    echo "       and re-run the deploy workflow."
    echo "  3. Watch the heartbeat workflow tick hourly in the Web UI (default namespace)"
    echo "     to confirm the chain works end-to-end."
    ;;

  *)
    echo "Usage: $0 {status|bootstrap}" >&2
    exit 2
    ;;
esac
