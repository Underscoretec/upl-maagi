#!/usr/bin/env bash
# =============================================================================
# Vault KV bootstrap: secret/data/maagi/migration
# =============================================================================
#
# Provisions the Vault KV entry that Phase 2's loadSecretsFromVault reads
# at API startup to populate DB_MIGRATION_USER + DB_MIGRATION_PASSWORD.
#
# Writes secret/data/maagi/migration with:
#   user     = migration_role  (or --user)
#   password = <generated 32-char URL-safe>  (or --password)
#
# Then prints the SQL the operator must run against Postgres to set the
# matching password on the migration_role role (cannot be automated here
# — this script intentionally does not connect to Postgres because Vault
# and the DB usually live on different hosts in staging/prod).
#
# Idempotent: re-running rotates the password to a new generated value.
# Pass --password <value> to set a specific password.
#
# Runtime detection — Vault almost never lives on the operator host in
# this repo. The script tries, in order:
#   1. local `vault` CLI on PATH (used during dev when the operator has
#      the CLI installed)
#   2. `docker exec <container> vault ...` (prod default — Vault runs in
#      Docker as the `maagi-vault` container)
#   3. `podman exec <container> vault ...` (dev compose default — Vault
#      runs in Podman as the `maagi-vault` container)
#
# Override the container name with --container <name> (or env
# VAULT_CONTAINER). Force the runtime with --runtime local | docker |
# podman (or env VAULT_RUNTIME).
#
# When the script falls back to docker/podman exec, VAULT_ADDR is set
# inside the container to http://127.0.0.1:8200 (vault's loopback
# listener). The operator's VAULT_ADDR env var is ignored in that mode
# because it'd point at the host-published port (which the in-container
# CLI cannot reach).
#
# Usage (local CLI):
#   export VAULT_ADDR=http://vault:8200
#   export VAULT_TOKEN=<root-or-policy-with-write-on-secret/maagi/migration>
#   bash scripts/ops/vault-bootstrap-migration-creds.sh
#
# Usage (containerized vault, prod default):
#   export VAULT_TOKEN=<...>                # required; passed into container
#   bash scripts/ops/vault-bootstrap-migration-creds.sh --container maagi-vault
#
# Options:
#   --user <name>         Role name to write (default: migration_role)
#   --password <pwd>      Password to write (default: generated 32-char)
#   --container <name>    Vault container name (default: maagi-vault, env: VAULT_CONTAINER)
#   --runtime <r>         Force runtime: local | docker | podman (default: auto-detect)
#   --dry-run             Show what would be written without doing it
#   --read                Show current Vault KV state (no write)
#
# Prereqs:
#   - VAULT_TOKEN env var set
#   - Either: local vault CLI on PATH; OR: a running container with the
#     vault CLI inside (the official `hashicorp/vault` image has it)
# =============================================================================

set -euo pipefail

USER_NAME="migration_role"
PASSWORD=""
DRY_RUN=false
READ_ONLY=false
CONTAINER_NAME="${VAULT_CONTAINER:-maagi-vault}"
RUNTIME_OVERRIDE="${VAULT_RUNTIME:-}"

while [[ $# -gt 0 ]]; do
    case "$1" in
        --user)       USER_NAME="$2"; shift 2 ;;
        --password)   PASSWORD="$2"; shift 2 ;;
        --container)  CONTAINER_NAME="$2"; shift 2 ;;
        --runtime)    RUNTIME_OVERRIDE="$2"; shift 2 ;;
        --dry-run)    DRY_RUN=true; shift ;;
        --read)       READ_ONLY=true; shift ;;
        -h|--help)
            sed -n '/^# Usage (local CLI):/,/^# ===/p' "$0" | sed 's/^# \{0,1\}//' | sed '$d'
            exit 0 ;;
        *)            echo "unknown arg: $1" >&2; exit 1 ;;
    esac
done

[[ -n "${VAULT_TOKEN:-}" ]] || { echo "❌ VAULT_TOKEN not set" >&2; exit 1; }

# -----------------------------------------------------------------------------
# Runtime detection: local CLI vs docker exec vs podman exec
# -----------------------------------------------------------------------------
RUNTIME=""
VAULT_CMD=()

detect_runtime() {
    local forced="$1"

    case "$forced" in
        local)
            command -v vault >/dev/null 2>&1 \
                || { echo "❌ --runtime local but vault CLI not on PATH" >&2; exit 1; }
            RUNTIME="local"
            VAULT_CMD=(vault)
            return ;;
        docker)
            command -v docker >/dev/null 2>&1 \
                || { echo "❌ --runtime docker but docker not on PATH" >&2; exit 1; }
            docker inspect "$CONTAINER_NAME" >/dev/null 2>&1 \
                || { echo "❌ docker container '$CONTAINER_NAME' not found" >&2; exit 1; }
            RUNTIME="docker"
            VAULT_CMD=(docker exec -i -e VAULT_TOKEN -e "VAULT_ADDR=http://127.0.0.1:8200" "$CONTAINER_NAME" vault)
            return ;;
        podman)
            command -v podman >/dev/null 2>&1 \
                || { echo "❌ --runtime podman but podman not on PATH" >&2; exit 1; }
            podman inspect "$CONTAINER_NAME" >/dev/null 2>&1 \
                || { echo "❌ podman container '$CONTAINER_NAME' not found" >&2; exit 1; }
            RUNTIME="podman"
            VAULT_CMD=(podman exec -i -e VAULT_TOKEN -e "VAULT_ADDR=http://127.0.0.1:8200" "$CONTAINER_NAME" vault)
            return ;;
        "")
            : ;;  # auto-detect below
        *)
            echo "❌ unknown --runtime '$forced' (expected: local | docker | podman)" >&2
            exit 1 ;;
    esac

    # Auto-detect order: local CLI → docker container → podman container.
    # Local first: if the operator installed the CLI on the host, they
    # likely set VAULT_ADDR for a reason and want to use it.
    if command -v vault >/dev/null 2>&1; then
        RUNTIME="local"
        VAULT_CMD=(vault)
        return
    fi

    if command -v docker >/dev/null 2>&1 \
       && docker inspect "$CONTAINER_NAME" >/dev/null 2>&1; then
        RUNTIME="docker"
        VAULT_CMD=(docker exec -i -e VAULT_TOKEN -e "VAULT_ADDR=http://127.0.0.1:8200" "$CONTAINER_NAME" vault)
        return
    fi

    if command -v podman >/dev/null 2>&1 \
       && podman inspect "$CONTAINER_NAME" >/dev/null 2>&1; then
        RUNTIME="podman"
        VAULT_CMD=(podman exec -i -e VAULT_TOKEN -e "VAULT_ADDR=http://127.0.0.1:8200" "$CONTAINER_NAME" vault)
        return
    fi

    echo "❌ No vault runtime found." >&2
    echo "   Tried:" >&2
    echo "     local: \`command -v vault\` → not on PATH" >&2
    echo "     docker container '$CONTAINER_NAME' → not running / docker missing" >&2
    echo "     podman container '$CONTAINER_NAME' → not running / podman missing" >&2
    echo "" >&2
    echo "   Pass --container <name> if your vault container has a different name," >&2
    echo "   or --runtime local + install the vault CLI on this host." >&2
    exit 1
}

detect_runtime "$RUNTIME_OVERRIDE"

case "$RUNTIME" in
    local)
        [[ -n "${VAULT_ADDR:-}" ]] || { echo "❌ VAULT_ADDR not set (required for --runtime local)" >&2; exit 1; }
        echo "🔗 Vault: $VAULT_ADDR (local CLI)"
        ;;
    docker|podman)
        echo "🔗 Vault: $RUNTIME exec $CONTAINER_NAME (VAULT_ADDR forced to http://127.0.0.1:8200 inside container)"
        ;;
esac

# Quick health probe so we fail fast on a sealed / unreachable vault.
# `vault status` returns 0 = unsealed, 2 = sealed, anything else = error.
set +e
"${VAULT_CMD[@]}" status >/dev/null 2>&1
STATUS_RC=$?
set -e
case "$STATUS_RC" in
    0)  echo "   status: unsealed ✅" ;;
    2)  echo "❌ Vault is sealed. Unseal it first (scripts/ops/vault-unseal.sh or operator runbook)." >&2; exit 1 ;;
    *)  echo "⚠️  vault status exited rc=$STATUS_RC — proceeding anyway (CLI version may differ)" ;;
esac

# -----------------------------------------------------------------------------
# --read mode
# -----------------------------------------------------------------------------
if [[ "$READ_ONLY" == "true" ]]; then
    echo ""
    echo "📖 Current secret/maagi/migration:"
    # Use -field=... to avoid jq inside the container.
    READ_USER=$("${VAULT_CMD[@]}" kv get -field=user secret/maagi/migration 2>/dev/null || true)
    READ_PWD=$("${VAULT_CMD[@]}" kv get -field=password secret/maagi/migration 2>/dev/null || true)
    if [[ -z "$READ_USER" && -z "$READ_PWD" ]]; then
        echo "   (not found)"
    else
        echo "   user     = ${READ_USER:-<missing>}"
        echo "   password = <${#READ_PWD} chars, hidden>"
    fi
    exit 0
fi

# -----------------------------------------------------------------------------
# Generate / write password
# -----------------------------------------------------------------------------
if [[ -z "$PASSWORD" ]]; then
    PASSWORD=$(LC_ALL=C tr -dc 'A-Za-z0-9_-' </dev/urandom | head -c 32)
fi

echo ""
echo "📋 About to write secret/maagi/migration:"
echo "   user     = $USER_NAME"
echo "   password = <${#PASSWORD} chars, hidden>"
echo ""

if [[ "$DRY_RUN" == "true" ]]; then
    echo "(dry-run — nothing written)"
    exit 0
fi

"${VAULT_CMD[@]}" kv put secret/maagi/migration user="$USER_NAME" password="$PASSWORD" >/dev/null
echo "✅ Wrote secret/maagi/migration"

# -----------------------------------------------------------------------------
# Print the manual follow-up
# -----------------------------------------------------------------------------
echo ""
echo "📋 Next steps (manual, see PHASE5-RUNBOOK.md):"
echo ""
echo "  1. Set the matching password on the Postgres role. From the DB server:"
echo ""
echo "     docker exec -i maagi-postgres psql -U maagi_user -d maagi_db <<SQL"
echo "     ALTER ROLE $USER_NAME PASSWORD '$PASSWORD';"
echo "     -- Lets $USER_NAME create new self-owned schemas (e.g. jobs); without"
echo "     -- it, schema-creating migrations fail with 'permission denied for database'."
echo "     GRANT CREATE ON DATABASE maagi_db TO $USER_NAME;"
echo "     SQL"
echo ""
echo "  2. Restart the API so loadSecretsFromVault picks up the new credentials."
echo ""
echo "  3. Verify startup log shows:"
echo "       ✅ Connected to PostgreSQL (migration runner)"
echo "       (then Goose's normal output)"
echo ""
echo "  4. (Optional) Confirm migration_role is the connecting user via:"
echo ""
echo "     docker exec maagi-postgres psql -U maagi_user -d maagi_db -c \\"
echo "       \"SELECT usename, application_name, state FROM pg_stat_activity\""
echo "       \" WHERE usename='$USER_NAME';\""
echo ""
