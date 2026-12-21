#!/bin/bash
# Vault Dynamic Database Credentials Setup (Phase 5.1-5.4)
#
# Sets up Vault's database secrets engine to issue short-lived PostgreSQL
# credentials for the MAAGI API and backup processes.
#
# Usage:
#   ./vault-dynamic-db-setup.sh setup          # Full setup (5.1-5.4)
#   ./vault-dynamic-db-setup.sh backup-role    # Re-write only the backup role (5.3.2)
#   ./vault-dynamic-db-setup.sh test           # Smoke test: request creds, connect, verify
#   ./vault-dynamic-db-setup.sh status         # Show current configuration
#   ./vault-dynamic-db-setup.sh teardown       # Remove dynamic DB config (for re-setup)
#
# Environment:
#   VAULT_ADDR          Vault address (default: http://localhost:8200)
#   VAULT_TOKEN         Root or privileged token (required)
#   VAULT_CONTAINER     Docker container name (default: maagi-vault)
#   DB_HOST             PostgreSQL host as seen from Vault container (required for setup)
#   DB_PORT             PostgreSQL port (default: 5432)
#   DB_NAME             Database name (default: maagi_db)
#   DB_SUPERUSER        Superuser for Vault connection (default: maagi_user)
#   DB_SUPERUSER_PASS   Superuser password (required for setup)
#
# Prerequisites:
#   - Phase 8.1 complete (app_user and app_readonly roles exist in PostgreSQL)
#   - Vault running and initialized
#   - maagi-api and maagi-db-backup AppRoles configured

set -euo pipefail

VAULT_ADDR="${VAULT_ADDR:-http://localhost:8200}"
VAULT_TOKEN="${VAULT_TOKEN:-}"
VAULT_CONTAINER="${VAULT_CONTAINER:-maagi-vault}"
DB_HOST="${DB_HOST:-}"
DB_PORT="${DB_PORT:-5432}"
DB_NAME="${DB_NAME:-maagi_db}"
DB_SUPERUSER="${DB_SUPERUSER:-maagi_user}"
DB_SUPERUSER_PASS="${DB_SUPERUSER_PASS:-}"

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
CYAN='\033[0;36m'
NC='\033[0m'

log_info()  { echo -e "${GREEN}[INFO]${NC} $*"; }
log_warn()  { echo -e "${YELLOW}[WARN]${NC} $*"; }
log_error() { echo -e "${RED}[ERROR]${NC} $*" >&2; }
log_step()  { echo -e "${CYAN}[STEP]${NC} $*"; }

vault_exec() {
  docker exec -e VAULT_ADDR=http://127.0.0.1:8200 \
    -e VAULT_TOKEN="${VAULT_TOKEN}" \
    "${VAULT_CONTAINER}" vault "$@"
}

# vault_exec with stdin passthrough (for heredoc/pipe input)
vault_exec_stdin() {
  docker exec -i -e VAULT_ADDR=http://127.0.0.1:8200 \
    -e VAULT_TOKEN="${VAULT_TOKEN}" \
    "${VAULT_CONTAINER}" vault "$@"
}

# ---------------------------------------------------------------------------
# Preflight checks
# ---------------------------------------------------------------------------
check_prerequisites() {
  if [ -z "${VAULT_TOKEN}" ]; then
    log_error "VAULT_TOKEN is required"
    exit 1
  fi

  # Verify Vault is reachable
  if ! vault_exec status >/dev/null 2>&1; then
    log_error "Vault not reachable at ${VAULT_ADDR} (container: ${VAULT_CONTAINER})"
    exit 1
  fi
  log_info "Vault is running and reachable"
}

check_setup_prerequisites() {
  check_prerequisites

  if [ -z "${DB_HOST}" ]; then
    log_error "DB_HOST is required (PostgreSQL host as seen from the Vault container)"
    echo "  Example: DB_HOST=172.20.0.2 (Docker internal IP) or DB_HOST=maagi-postgres"
    exit 1
  fi

  if [ -z "${DB_SUPERUSER_PASS}" ]; then
    log_error "DB_SUPERUSER_PASS is required"
    exit 1
  fi
}

# ---------------------------------------------------------------------------
# 5.1 — Enable database secrets engine
# ---------------------------------------------------------------------------
setup_database_engine() {
  log_step "5.1: Enabling database secrets engine..."

  # Check if already enabled
  if vault_exec secrets list -format=json 2>/dev/null | grep -q '"database/"'; then
    log_info "Database secrets engine already enabled"
    return 0
  fi

  vault_exec secrets enable database
  log_info "Database secrets engine enabled"
}

# ---------------------------------------------------------------------------
# 5.2 — Configure PostgreSQL connection
# ---------------------------------------------------------------------------
setup_postgres_connection() {
  log_step "5.2: Configuring PostgreSQL connection in Vault..."

  local conn_url="postgresql://{{username}}:{{password}}@${DB_HOST}:${DB_PORT}/${DB_NAME}?sslmode=disable"

  vault_exec write database/config/maagi-postgres \
    plugin_name="postgresql-database-plugin" \
    allowed_roles="maagi-app-dynamic,maagi-backup-dynamic" \
    connection_url="${conn_url}" \
    username="${DB_SUPERUSER}" \
    password="${DB_SUPERUSER_PASS}" \
    max_open_connections=5 \
    max_idle_connections=2 \
    max_connection_lifetime="0s"

  log_info "PostgreSQL connection configured (host: ${DB_HOST}:${DB_PORT}/${DB_NAME})"

  # Verify connection
  if vault_exec read database/config/maagi-postgres >/dev/null 2>&1; then
    log_info "Connection configuration verified"
  else
    log_error "Failed to verify connection configuration"
    exit 1
  fi
}

# ---------------------------------------------------------------------------
# 5.3.1 — Create dynamic role for API
# ---------------------------------------------------------------------------
setup_api_role() {
  log_step "5.3.1: Creating dynamic role for API (maagi-app-dynamic)..."

  # The created role:
  # - Gets LOGIN + password + expiry
  # - Is a member of maagi_app (inherits connection permissions)
  # - Is granted app_user with SET (so SET ROLE app_user works)
  # - INHERIT FALSE ensures the dynamic role itself can't access tables
  #   without explicit SET ROLE (matches our Phase 8 security model)
  vault_exec write database/roles/maagi-app-dynamic \
    db_name="maagi-postgres" \
    creation_statements="
      CREATE ROLE \"{{name}}\" LOGIN PASSWORD '{{password}}'
        VALID UNTIL '{{expiration}}'
        NOINHERIT
        IN ROLE maagi_app;
      GRANT app_user TO \"{{name}}\" WITH INHERIT FALSE, SET TRUE;
      GRANT USAGE ON SCHEMA app TO \"{{name}}\";
    " \
    revocation_statements="
      REASSIGN OWNED BY \"{{name}}\" TO maagi_user;
      DROP OWNED BY \"{{name}}\";
      DROP ROLE IF EXISTS \"{{name}}\";
    " \
    renew_statements="
      ALTER ROLE \"{{name}}\" VALID UNTIL '{{expiration}}';
    " \
    default_ttl="1h" \
    max_ttl="24h"

  log_info "API dynamic role created (TTL: 1h, max: 24h)"
}

# ---------------------------------------------------------------------------
# 5.3.2 — Create dynamic role for backup
# ---------------------------------------------------------------------------
setup_backup_role() {
  log_step "5.3.2: Creating dynamic role for backup (maagi-backup-dynamic)..."

  # Backups must read every row of every table: BYPASSRLS (tenant tables
  # FORCE row-level security; the attribute isn't inherited through role
  # membership, so it is set on the login role itself) and the built-in
  # pg_read_all_data (SELECT on all tables and sequences, USAGE on all
  # schemas, including ones added later). Read-only: no write grants.
  # Revocation: a bare DROP ROLE fails while the user still holds a grant
  # ("privileges for schema app"), so expired users piled up (587 found on
  # 2026-11-28). DROP OWNED removes its grants first.
  # (No comments inside the continued command below: a comment line ends it.)
  vault_exec write database/roles/maagi-backup-dynamic \
    db_name="maagi-postgres" \
    creation_statements="
      CREATE ROLE \"{{name}}\" LOGIN PASSWORD '{{password}}'
        VALID UNTIL '{{expiration}}'
        BYPASSRLS;
      GRANT pg_read_all_data TO \"{{name}}\";
    " \
    revocation_statements="
      DROP OWNED BY \"{{name}}\";
      DROP ROLE IF EXISTS \"{{name}}\";
    " \
    renew_statements="
      ALTER ROLE \"{{name}}\" VALID UNTIL '{{expiration}}';
    " \
    default_ttl="2h" \
    max_ttl="4h"

  log_info "Backup dynamic role created (TTL: 2h, max: 4h)"
}

# ---------------------------------------------------------------------------
# 5.4 — Update Vault policies
# ---------------------------------------------------------------------------
update_policies() {
  log_step "5.4: Updating Vault policies for dynamic credentials..."

  # Update maagi-api policy to include database creds and lease renewal
  vault_exec_stdin policy write maagi-api - <<'POLICY'
# MAAGI API Policy (updated for dynamic DB credentials)

# Read all application secrets (KV v2)
path "secret/data/maagi/*" {
  capabilities = ["read"]
}

# List secret paths
path "secret/metadata/maagi/*" {
  capabilities = ["list", "read"]
}

# Manage encryption keys (rotate, create)
path "secret/data/maagi/encryption/*" {
  capabilities = ["create", "update", "read"]
}

# Dynamic database credentials
path "database/creds/maagi-app-dynamic" {
  capabilities = ["read"]
}

# Lease management (renew and revoke dynamic credentials)
path "sys/leases/renew" {
  capabilities = ["update"]
}

path "sys/leases/revoke" {
  capabilities = ["update"]
}

# Token self-management
path "auth/token/renew-self" {
  capabilities = ["update"]
}

path "auth/token/lookup-self" {
  capabilities = ["read"]
}
POLICY

  log_info "Updated maagi-api policy with database/creds access"

  # Update maagi-db-backup policy
  vault_exec_stdin policy write maagi-db-backup - <<'POLICY'
# MAAGI DB Backup Policy (updated for dynamic credentials)

# Static secrets (legacy, will be removed after migration)
path "secret/data/maagi/database" {
  capabilities = ["read"]
}

path "secret/data/maagi/s3-backup" {
  capabilities = ["read"]
}

# Dynamic database credentials (read-only role)
path "database/creds/maagi-backup-dynamic" {
  capabilities = ["read"]
}

# Lease management
path "sys/leases/renew" {
  capabilities = ["update"]
}

# Token self-management
path "auth/token/renew-self" {
  capabilities = ["update"]
}

path "auth/token/lookup-self" {
  capabilities = ["read"]
}
POLICY

  log_info "Updated maagi-db-backup policy with database/creds access"
}

# ---------------------------------------------------------------------------
# Smoke test
# ---------------------------------------------------------------------------
smoke_test() {
  log_step "Running smoke test..."

  # Request API credentials
  log_info "Requesting API dynamic credentials..."
  local creds
  creds=$(vault_exec read -format=json database/creds/maagi-app-dynamic 2>&1)
  if [ $? -ne 0 ]; then
    log_error "Failed to request API credentials: ${creds}"
    return 1
  fi

  local username password lease_id ttl
  username=$(echo "${creds}" | grep -o '"username":"[^"]*"' | cut -d'"' -f4)
  password=$(echo "${creds}" | grep -o '"password":"[^"]*"' | cut -d'"' -f4)
  lease_id=$(echo "${creds}" | grep -o '"lease_id":"[^"]*"' | cut -d'"' -f4)
  ttl=$(echo "${creds}" | grep -o '"lease_duration":[0-9]*' | cut -d: -f2)

  log_info "Got credentials: user=${username}, TTL=${ttl}s, lease=${lease_id}"

  # Test connection (if psql is available in the Vault container or locally)
  if command -v psql &>/dev/null; then
    log_info "Testing PostgreSQL connection..."

    # Test bare connection (should fail on table access)
    local bare_result
    bare_result=$(PGPASSWORD="${password}" psql -h "${DB_HOST}" -p "${DB_PORT}" -U "${username}" -d "${DB_NAME}" \
      -c "SELECT COUNT(*) FROM messaging.announcements;" 2>&1) || true

    if echo "${bare_result}" | grep -q "permission denied"; then
      log_info "Bare connection correctly denied table access"
    else
      log_warn "Bare connection was NOT denied — check NOINHERIT settings"
    fi

    # Test with SET ROLE (should succeed)
    local role_result
    role_result=$(PGPASSWORD="${password}" psql -h "${DB_HOST}" -p "${DB_PORT}" -U "${username}" -d "${DB_NAME}" \
      -c "SET ROLE app_user; SELECT COUNT(*) FROM messaging.announcements;" 2>&1)

    if echo "${role_result}" | grep -q "count"; then
      log_info "SET ROLE app_user + query succeeded"
    else
      log_error "SET ROLE app_user + query failed: ${role_result}"
      return 1
    fi
  else
    log_warn "psql not available locally — skipping connection test"
    log_info "Test manually: PGPASSWORD='${password}' psql -h ${DB_HOST} -p ${DB_PORT} -U '${username}' -d ${DB_NAME}"
  fi

  # Request backup credentials
  log_info "Requesting backup dynamic credentials..."
  local backup_creds
  backup_creds=$(vault_exec read -format=json database/creds/maagi-backup-dynamic 2>&1)
  if [ $? -ne 0 ]; then
    log_error "Failed to request backup credentials: ${backup_creds}"
    return 1
  fi

  local backup_user
  backup_user=$(echo "${backup_creds}" | grep -o '"username":"[^"]*"' | cut -d'"' -f4)
  log_info "Got backup credentials: user=${backup_user}"

  # Revoke test credentials
  log_info "Revoking test credentials..."
  vault_exec lease revoke "${lease_id}" 2>/dev/null || true

  log_info "Smoke test passed"
}

# ---------------------------------------------------------------------------
# Status
# ---------------------------------------------------------------------------
show_status() {
  check_prerequisites

  echo ""
  echo "=== Vault Dynamic DB Configuration ==="
  echo ""

  # Check database engine
  if vault_exec secrets list -format=json 2>/dev/null | grep -q '"database/"'; then
    log_info "Database secrets engine: ENABLED"
  else
    log_warn "Database secrets engine: NOT ENABLED"
    return
  fi

  # Check connection config
  echo ""
  if vault_exec read database/config/maagi-postgres >/dev/null 2>&1; then
    log_info "PostgreSQL connection: CONFIGURED"
    vault_exec read database/config/maagi-postgres 2>/dev/null | grep -E "connection_url|username|allowed_roles" || true
  else
    log_warn "PostgreSQL connection: NOT CONFIGURED"
  fi

  # Check roles
  echo ""
  for role in maagi-app-dynamic maagi-backup-dynamic; do
    if vault_exec read "database/roles/${role}" >/dev/null 2>&1; then
      local ttl
      ttl=$(vault_exec read -format=json "database/roles/${role}" 2>/dev/null | grep -o '"default_ttl":[0-9]*' | cut -d: -f2)
      log_info "Role ${role}: CONFIGURED (TTL: ${ttl}s)"
    else
      log_warn "Role ${role}: NOT CONFIGURED"
    fi
  done

  # Check active leases
  echo ""
  log_info "Active leases:"
  vault_exec list sys/leases/lookup/database/creds/maagi-app-dynamic 2>/dev/null || echo "  (none)"
  echo ""
}

# ---------------------------------------------------------------------------
# Teardown
# ---------------------------------------------------------------------------
teardown() {
  check_prerequisites

  log_warn "This will remove the dynamic database configuration from Vault."
  read -p "Continue? (y/N) " confirm
  if [ "$confirm" != "y" ] && [ "$confirm" != "Y" ]; then
    log_info "Aborted"
    return
  fi

  log_step "Revoking all dynamic DB leases..."
  vault_exec lease revoke -prefix database/creds/ 2>/dev/null || true

  log_step "Deleting dynamic roles..."
  vault_exec delete database/roles/maagi-app-dynamic 2>/dev/null || true
  vault_exec delete database/roles/maagi-backup-dynamic 2>/dev/null || true

  log_step "Deleting PostgreSQL connection config..."
  vault_exec delete database/config/maagi-postgres 2>/dev/null || true

  log_step "Disabling database secrets engine..."
  vault_exec secrets disable database 2>/dev/null || true

  log_info "Teardown complete"
}

# ---------------------------------------------------------------------------
# Main
# ---------------------------------------------------------------------------
main() {
  local cmd="${1:-help}"

  case "${cmd}" in
    setup)
      check_setup_prerequisites
      echo ""
      echo "=== Phase 5.1-5.4: Vault Dynamic DB Credentials Setup ==="
      echo ""
      echo "  Vault:    ${VAULT_ADDR}"
      echo "  Database: ${DB_SUPERUSER}@${DB_HOST}:${DB_PORT}/${DB_NAME}"
      echo ""
      setup_database_engine
      setup_postgres_connection
      setup_api_role
      setup_backup_role
      update_policies
      echo ""
      log_info "Setup complete! Run './vault-dynamic-db-setup.sh test' to verify."
      ;;
    backup-role)
      # Re-write only the backup role definition (e.g. after changing its
      # creation statements); existing leases keep their old grants until they
      # expire (max 4h). Needs only a Vault token allowed to write
      # database/roles/*: the database connection is already configured.
      check_prerequisites
      setup_backup_role
      ;;
    test)
      check_prerequisites
      smoke_test
      ;;
    status)
      show_status
      ;;
    teardown)
      teardown
      ;;
    help|*)
      echo "Usage: $0 {setup|backup-role|test|status|teardown}"
      echo ""
      echo "  setup     Full setup (5.1-5.4): enable engine, configure PG, create roles, update policies"
      echo "  backup-role  Re-write only the backup role definition (5.3.2)"
      echo "  test      Smoke test: request credentials, verify connection, revoke"
      echo "  status    Show current dynamic DB configuration"
      echo "  teardown  Remove dynamic DB config from Vault (interactive)"
      echo ""
      echo "Required env vars for setup:"
      echo "  VAULT_TOKEN         Root or admin token"
      echo "  DB_HOST             PostgreSQL host (as seen from Vault container)"
      echo "  DB_SUPERUSER_PASS   Superuser (maagi_user) password"
      echo ""
      echo "Optional:"
      echo "  VAULT_ADDR          (default: http://localhost:8200)"
      echo "  VAULT_CONTAINER     (default: maagi-vault)"
      echo "  DB_PORT             (default: 5432)"
      echo "  DB_NAME             (default: maagi_db)"
      echo "  DB_SUPERUSER        (default: maagi_user)"
      ;;
  esac
}

main "$@"
