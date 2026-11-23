#!/bin/bash
# Read-only probe of a tenant's data footprint. Safe to run in production.
#
# Outputs row counts for every tenant-scoped table in the schema, organised
# by schema, with the suspect tables (currently NOT cleared by
# clear_tenant_data.sh) flagged with a leading ⚠ so they jump out.
#
# Usage:
#   ./scripts/check_tenant_data.sh <tenant_id> [--show-suspects] [--csv]
#
# Options:
#   --show-suspects   For each suspect table with rows > 0, dump up to 5
#                     sample rows so the operator can confirm the source
#                     of "stale" data shown in the UI.
#   --csv             Emit a single CSV (schema,table,row_count,is_suspect)
#                     instead of the human-readable layout. Useful for
#                     piping to a spreadsheet or comparing across runs.
#
# Environment variables (optional overrides):
#   DB_NAME              Database name (default: maagi_db)
#   DB_USERNAME / DB_USER  Database user (default: maagi_user for prod, maagi_user for dev)
#   POSTGRES_CONTAINER   Container name (auto-detected if not set)
#   CONTAINER_RUNTIME    "docker" or "podman" (auto-detected; defaults to docker for prod)
#
# This script NEVER writes. It executes only SELECT statements.

set -e

# ─── Load .env if present ───────────────────────────────────
if [[ -f .env ]]; then
    eval "$(grep -E '^(DB_|POSTGRES_|CONTAINER_)' .env | grep -v '^#' | sed 's/\r$//')"
fi

# ─── Auto-detect container runtime (prefer docker for prod) ──
if [[ -n "$CONTAINER_RUNTIME" ]]; then
    RUNTIME="$CONTAINER_RUNTIME"
elif command -v docker &>/dev/null && docker ps &>/dev/null 2>&1; then
    RUNTIME="docker"
elif command -v podman &>/dev/null && podman ps &>/dev/null 2>&1; then
    RUNTIME="podman"
else
    echo "ERROR: Neither docker nor podman is available." >&2
    exit 1
fi

# ─── Auto-detect container name ─────────────────────────────
if [[ -n "$POSTGRES_CONTAINER" ]]; then
    CONTAINER="$POSTGRES_CONTAINER"
else
    for candidate in maagi-postgres maagi-postgres-prod postgres maagi-postgres-dev; do
        if $RUNTIME ps --format '{{.Names}}' 2>/dev/null | grep -q "^${candidate}$"; then
            CONTAINER="$candidate"
            break
        fi
    done
    if [[ -z "$CONTAINER" ]]; then
        echo "ERROR: No PostgreSQL container found. Running containers:" >&2
        $RUNTIME ps --format '  {{.Names}} ({{.Image}})' >&2
        echo "" >&2
        echo "Set POSTGRES_CONTAINER=<name> to specify manually." >&2
        exit 1
    fi
fi

# ─── Credentials ─────────────────────────────────────────────
DB_NAME="${DB_NAME:-maagi_db}"
DB_USER="${DB_USERNAME:-${DB_USER:-maagi_user}}"

# ─── Arguments ──────────────────────────────────────────────
TENANT_ID=""
SHOW_SUSPECTS=false
CSV_MODE=false

for arg in "$@"; do
    case "$arg" in
        --show-suspects) SHOW_SUSPECTS=true ;;
        --csv)           CSV_MODE=true ;;
        --help|-h)
            sed -n '2,25p' "$0"
            exit 0
            ;;
        *)
            if [[ -z "$TENANT_ID" ]]; then
                TENANT_ID="$arg"
            fi
            ;;
    esac
done

if [[ -z "$TENANT_ID" ]]; then
    echo "Usage: $0 <tenant_id> [--show-suspects] [--csv]" >&2
    exit 1
fi

if ! [[ "$TENANT_ID" =~ ^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$ ]]; then
    echo "ERROR: '$TENANT_ID' is not a valid UUID." >&2
    exit 1
fi

# ─── Helper: run SQL (read-only) ────────────────────────────
run_sql() {
    $RUNTIME exec -i "$CONTAINER" psql -U "$DB_USER" -d "$DB_NAME" "$@"
}

# ─── Resolve tenant name ────────────────────────────────────
TENANT_NAME=$(run_sql -t -A -c "SELECT name FROM tenant.organizations WHERE id = '$TENANT_ID'" 2>/dev/null | head -1 | xargs)
if [[ -z "$TENANT_NAME" ]]; then
    echo "ERROR: No tenant found with ID '$TENANT_ID'." >&2
    exit 1
fi

# ─── Suspect tables (NOT cleared by clear_tenant_data.sh as of 2026-06-04) ──
# Updating this list whenever clear_tenant_data.sh is updated is part of the
# same code review. The names live in lower case for awk comparison.
SUSPECTS=(
    "financial.disbursement"
    "financial.payment_destination"
    "financial.payment_batches"
    "financial.payment_batch_rows"
    "financial.historical_commission_rates"
    "rental.rent_payment_events"
    "reporting.tenant_usage_analytics"
    "tenant.registrations"
)

is_suspect() {
    local needle="$1"
    for s in "${SUSPECTS[@]}"; do
        [[ "$s" == "$needle" ]] && return 0
    done
    return 1
}

# ─── Header ──────────────────────────────────────────────────
if [[ "$CSV_MODE" == "false" ]]; then
    echo "========================================"
    echo "Tenant data probe (READ-ONLY)"
    echo "========================================"
    echo "Runtime   : $RUNTIME"
    echo "Container : $CONTAINER"
    echo "Database  : $DB_NAME ($DB_USER)"
    echo "Tenant ID : $TENANT_ID"
    echo "Tenant    : $TENANT_NAME"
    echo ""
    echo "Legend    : ⚠ = table not cleared by clear_tenant_data.sh"
    echo ""
fi

# ─── Discover all tenant-scoped tables, then count per tenant ──
# A tenant-scoped table is any table with a column named tenant_id. We list
# them once via the catalog (fast), then run one COUNT per table. We avoid
# trying to read tables that have no tenant_id (mostly reference tables).
TABLES=$(run_sql -t -A -F'.' -c "
    SELECT table_schema, table_name
    FROM information_schema.columns
    WHERE column_name = 'tenant_id'
      AND table_schema IN (
          'financial','rental','owner','property','tax','messaging',
          'engagement','sales','maintenance','reporting','notifications',
          'files','ocr','documents','import','tenant'
      )
    ORDER BY table_schema, table_name;
" 2>/dev/null)

if [[ "$CSV_MODE" == "true" ]]; then
    echo "schema,table,row_count,is_suspect"
fi

PREV_SCHEMA=""
SUSPECT_HITS=()

while IFS='.' read -r SCHEMA TABLE; do
    [[ -z "$SCHEMA" || -z "$TABLE" ]] && continue
    fq="${SCHEMA}.${TABLE}"

    # IMPORTANT: redirect stdin from /dev/null so `podman/docker exec -i` does
    # not slurp the rest of the outer while-loop heredoc on its own stdin.
    COUNT=$(run_sql -t -A -c "SELECT COUNT(*) FROM ${fq} WHERE tenant_id = '$TENANT_ID';" </dev/null 2>/dev/null | tr -d ' \n')
    [[ -z "$COUNT" ]] && COUNT="?"

    marker=" "
    if is_suspect "$fq"; then
        marker="⚠"
        [[ "$COUNT" != "0" && "$COUNT" != "?" ]] && SUSPECT_HITS+=("$fq:$COUNT")
    fi

    if [[ "$CSV_MODE" == "true" ]]; then
        is_susp="false"
        is_suspect "$fq" && is_susp="true"
        echo "${SCHEMA},${TABLE},${COUNT},${is_susp}"
    else
        if [[ "$SCHEMA" != "$PREV_SCHEMA" ]]; then
            echo ""
            echo "── ${SCHEMA} ──"
            PREV_SCHEMA="$SCHEMA"
        fi
        printf "  %s %-45s : %s\n" "$marker" "$TABLE" "$COUNT"
    fi
done <<< "$TABLES"

# ─── Suspect summary ────────────────────────────────────────
if [[ "$CSV_MODE" == "false" ]]; then
    echo ""
    echo "========================================"
    if [[ ${#SUSPECT_HITS[@]} -eq 0 ]]; then
        echo "✓ No suspect tables hold data for this tenant."
    else
        echo "⚠ Suspect tables with non-zero counts for this tenant:"
        for h in "${SUSPECT_HITS[@]}"; do
            echo "    ${h%:*}: ${h#*:} rows"
        done
        echo ""
        echo "These tables are NOT touched by clear_tenant_data.sh."
        echo "Their data persists across data-clear operations and may"
        echo "appear in the Payment Center / Disbursements pages."
    fi
    echo "========================================"
fi

# ─── Optional: sample rows from non-zero suspect tables ─────
if [[ "$SHOW_SUSPECTS" == "true" && ${#SUSPECT_HITS[@]} -gt 0 ]]; then
    echo ""
    echo "── Sample rows from suspect tables (LIMIT 5) ──"
    for h in "${SUSPECT_HITS[@]}"; do
        fq="${h%:*}"
        echo ""
        echo "── ${fq} ──"
        # Pull at most 5 rows; use \x for vertical layout to handle wide rows.
        run_sql -P pager=off -x -c "SELECT * FROM ${fq} WHERE tenant_id = '$TENANT_ID' LIMIT 5;" </dev/null 2>/dev/null
    done
fi
