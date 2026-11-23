#!/bin/bash
# Vault Initialization Script for MAAGI
#
# Supports both development (dev mode) and production (initialized + unsealed) Vault.
#
# Usage:
#   # First-time production setup (initializes, unseals, seeds everything)
#   ./vault-init.sh init
#
#   # Seed secrets into an already-running Vault (requires VAULT_TOKEN)
#   ./vault-init.sh seed-secrets
#
#   # Rotate encryption key
#   ./vault-init.sh rotate
#
#   # Check status
#   ./vault-init.sh status
#
# Environment:
#   VAULT_ADDR          Vault address (default: http://localhost:8200)
#   VAULT_TOKEN         Root or privileged token (required for init/seed)
#   VAULT_CONTAINER     Docker container name (default: maagi-vault)
#   UNSEAL_KEYS_FILE    Where to save unseal keys (default: /root/.vault-unseal-keys)

set -euo pipefail

VAULT_ADDR="${VAULT_ADDR:-http://localhost:8200}"
VAULT_TOKEN="${VAULT_TOKEN:-}"
VAULT_CONTAINER="${VAULT_CONTAINER:-maagi-vault}"
UNSEAL_KEYS_FILE="${UNSEAL_KEYS_FILE:-/root/.vault-unseal-keys}"
ROOT_TOKEN_FILE="${ROOT_TOKEN_FILE:-/root/.vault-root-token}"
# Auto-detect container runtime so the same script works in dev (podman) and prod (docker).
if [ -z "${CONTAINER_RUNTIME:-}" ]; then
  if command -v docker >/dev/null 2>&1; then
    CONTAINER_RUNTIME=docker
  elif command -v podman >/dev/null 2>&1; then
    CONTAINER_RUNTIME=podman
  else
    CONTAINER_RUNTIME=docker
  fi
fi
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
CYAN='\033[0;36m'
NC='\033[0m'

log_info()  { echo -e "${GREEN}[INFO]${NC} $*"; }
log_warn()  { echo -e "${YELLOW}[WARN]${NC} $*"; }
log_error() { echo -e "${RED}[ERROR]${NC} $*" >&2; }
log_step()  { echo -e "${CYAN}[STEP]${NC} $*"; }

# ---------------------------------------------------------------------------
# Helpers
# ---------------------------------------------------------------------------

vault_exec() {
  "${CONTAINER_RUNTIME}" exec -e VAULT_ADDR=http://127.0.0.1:8200 "${VAULT_CONTAINER}" vault "$@"
}

vault_api() {
  local method="$1" path="$2"
  shift 2
  curl -sf -X "$method" \
    -H "X-Vault-Token: ${VAULT_TOKEN}" \
    -H "Content-Type: application/json" \
    "$@" \
    "${VAULT_ADDR}/v1/${path}"
}

vault_put() {
  local path="$1" data="$2"
  vault_api POST "$path" -d "$data"
}

check_vault() {
  log_info "Checking Vault at ${VAULT_ADDR}..."
  local elapsed=0
  # Use sealedcode=200&uninitcode=200 so Vault returns 200 even when sealed/uninitialized
  while ! curl -sf "${VAULT_ADDR}/v1/sys/health?standbyok=true&sealedcode=200&uninitcode=200" > /dev/null 2>&1; do
    sleep 2
    elapsed=$((elapsed + 2))
    if [ "$elapsed" -ge 60 ]; then
      log_error "Vault not responsive after 60s"
      return 1
    fi
    echo -n "."
  done
  echo ""
  log_info "Vault is available"
}

require_token() {
  if [ -z "${VAULT_TOKEN}" ]; then
    log_error "VAULT_TOKEN is required. Set it via environment variable."
    log_error "For first-time init, use: ./vault-init.sh init"
    exit 1
  fi
}

generate_key() {
  openssl rand -base64 32
}

# ---------------------------------------------------------------------------
# Vault Initialization (first-time only)
# ---------------------------------------------------------------------------

do_init() {
  echo ""
  echo "=============================================="
  echo "  MAAGI Vault — Production Initialization"
  echo "=============================================="
  echo ""

  check_vault

  # Check if already initialized (use sealedcode/uninitcode to always get a body)
  local init_status
  init_status=$(curl -s "${VAULT_ADDR}/v1/sys/health?sealedcode=200&uninitcode=200" 2>/dev/null || echo '{}')
  local initialized
  initialized=$(echo "$init_status" | grep -o '"initialized":[a-z]*' | cut -d: -f2 || echo "unknown")

  if [ "$initialized" = "true" ]; then
    log_warn "Vault is already initialized."
    log_info "Use './vault-init.sh seed-secrets' to seed or update secrets."
    return 0
  fi

  # Initialize Vault
  log_step "Initializing Vault (3 key shares, 2 threshold)..."
  local init_output
  init_output=$(vault_exec operator init \
    -key-shares=3 \
    -key-threshold=2 \
    -format=json)

  # Extract unseal keys and root token.
  # `vault operator init -format=json` pretty-prints across multiple lines,
  # which breaks line-oriented grep -o patterns (the `[` and `]` of the keys
  # array end up on different lines). Parse the JSON with python3 instead —
  # available on every supported host (Ubuntu VPS + macOS dev).
  local root_token
  root_token=$(echo "$init_output" | python3 -c 'import json,sys; print(json.load(sys.stdin)["root_token"])')

  if [ -z "$root_token" ]; then
    log_error "Failed to extract root token from init output"
    log_error "Init succeeded but keys were not captured — Vault is now in an unrecoverable state, please wipe the data volume and retry"
    return 1
  fi

  # Save unseal keys to file
  mkdir -p "$(dirname "${UNSEAL_KEYS_FILE}")"
  echo "$init_output" | python3 -c '
import json, sys
data = json.load(sys.stdin)
for key in data["unseal_keys_b64"]:
    print(key)
' > "${UNSEAL_KEYS_FILE}"
  chmod 600 "${UNSEAL_KEYS_FILE}"

  if [ ! -s "${UNSEAL_KEYS_FILE}" ]; then
    log_error "Unseal keys file is empty after extraction — Vault is initialized but keys are lost"
    return 1
  fi
  log_info "Unseal keys saved to ${UNSEAL_KEYS_FILE} (chmod 600)"

  # Save root token
  mkdir -p "$(dirname "${ROOT_TOKEN_FILE}")"
  echo "$root_token" > "${ROOT_TOKEN_FILE}"
  chmod 600 "${ROOT_TOKEN_FILE}"
  log_info "Root token saved to ${ROOT_TOKEN_FILE} (chmod 600)"

  # Unseal
  log_step "Unsealing Vault..."
  local count=0
  while IFS= read -r key; do
    [ -z "$key" ] && continue
    vault_exec operator unseal "$key" > /dev/null 2>&1
    count=$((count + 1))
    [ "$count" -ge 2 ] && break
  done < "${UNSEAL_KEYS_FILE}"
  log_info "Vault unsealed"

  # Set token for subsequent operations
  VAULT_TOKEN="$root_token"
  export VAULT_TOKEN

  # Run full setup
  setup_engine
  setup_policies
  setup_encryption_keys
  setup_approles

  echo ""
  echo "=============================================="
  echo "  Vault Initialization Complete"
  echo "=============================================="
  echo ""
  echo "  Root token:      saved to ${ROOT_TOKEN_FILE}"
  echo "  Unseal keys:     saved to ${UNSEAL_KEYS_FILE}"
  echo ""
  echo "  IMPORTANT: Back up both files to a secure offline location."
  echo "  The root token should be revoked after AppRole credentials"
  echo "  are saved to the deployment secrets (GitHub Actions)."
  echo ""
  echo "  Next steps:"
  echo "    1. Save VAULT_ROLE_ID and VAULT_SECRET_ID in GitHub Secrets"
  echo "    2. Run: ./vault-init.sh seed-secrets  (to store app secrets)"
  echo "    3. Redeploy the application"
  echo "=============================================="
}

# ---------------------------------------------------------------------------
# Engine, Policies, and AppRoles
# ---------------------------------------------------------------------------

setup_engine() {
  log_step "Enabling KV secrets engine v2..."
  local enabled
  enabled=$(vault_api GET "sys/mounts" 2>/dev/null | grep -c '"secret/"' || true)

  if [ "$enabled" -gt 0 ]; then
    log_info "KV secrets engine already enabled"
  else
    vault_put "sys/mounts/secret" '{"type": "kv-v2"}'
    log_info "KV secrets engine enabled"
  fi

  # Enable audit logging
  log_step "Enabling audit logging..."
  vault_put "sys/audit/file" '{"type": "file", "options": {"file_path": "/vault/logs/audit.log"}}' 2>/dev/null || \
    log_info "Audit logging already enabled or not available"
}

setup_policies() {
  log_step "Creating Vault policies..."

  for policy_file in "${PROJECT_ROOT}/docker/vault/policies/"*.hcl; do
    [ -f "$policy_file" ] || continue
    local policy_name
    policy_name=$(basename "$policy_file" .hcl)
    local policy_content
    policy_content=$(cat "$policy_file")

    # Vault API expects the policy as an escaped string
    local payload
    payload=$(python3 -c "
import json, sys
with open('$policy_file') as f:
    print(json.dumps({'policy': f.read()}))
" 2>/dev/null || echo '{"policy": ""}')

    vault_api PUT "sys/policies/acl/${policy_name}" -d "$payload" 2>/dev/null && \
      log_info "  Policy '${policy_name}' created" || \
      log_warn "  Failed to create policy '${policy_name}'"
  done
}

setup_encryption_keys() {
  log_step "Setting up encryption keys..."

  local existing_code
  existing_code=$(curl -s -o /dev/null -w "%{http_code}" \
    -H "X-Vault-Token: $VAULT_TOKEN" \
    "$VAULT_ADDR/v1/secret/data/maagi/encryption/keys/v1")

  if [ "$existing_code" = "200" ]; then
    log_info "Encryption keys already exist, skipping generation"
    return 0
  fi

  local key
  key=$(generate_key)

  vault_put "secret/data/maagi/encryption/keys/v1" "$(cat <<EOF
{
  "data": {
    "key": "$key",
    "version": 1,
    "algorithm": "AES-256-GCM",
    "status": "active",
    "created_at": "$(date -u +%Y-%m-%dT%H:%M:%SZ)"
  }
}
EOF
)"

  vault_put "secret/data/maagi/encryption/config" "$(cat <<EOF
{
  "data": {
    "current_version": 1,
    "updated_at": "$(date -u +%Y-%m-%dT%H:%M:%SZ)"
  }
}
EOF
)"

  log_info "Encryption key v1 generated and stored"
}

create_approle() {
  local role_name="$1"
  local policies="$2"
  local description="$3"

  log_info "  Creating AppRole '${role_name}' (policies: ${policies})..."

  vault_put "auth/approle/role/${role_name}" "$(cat <<EOF
{
  "token_ttl": "1h",
  "token_max_ttl": "24h",
  "token_policies": [${policies}],
  "bind_secret_id": true,
  "secret_id_ttl": "0"
}
EOF
)"

  local role_id secret_id
  role_id=$(vault_api GET "auth/approle/role/${role_name}/role-id" 2>/dev/null | \
    grep -o '"role_id":"[^"]*"' | cut -d'"' -f4)
  secret_id=$(vault_api POST "auth/approle/role/${role_name}/secret-id" 2>/dev/null | \
    grep -o '"secret_id":"[^"]*"' | cut -d'"' -f4)

  echo ""
  echo "  ${description}:"
  echo "    VAULT_ROLE_ID=${role_id}"
  echo "    VAULT_SECRET_ID=${secret_id}"
  echo ""
}

setup_approles() {
  log_step "Setting up AppRole auth method..."

  # Enable AppRole
  vault_put "sys/auth/approle" '{"type": "approle"}' 2>/dev/null || \
    log_info "AppRole auth already enabled"

  echo ""
  echo "=============================================="
  echo "  AppRole Credentials (save these securely)"
  echo "=============================================="

  create_approle "maagi-api" '"maagi-api","maagi-encryption"' \
    "API Server (add to GitHub Secrets)"

  create_approle "maagi-db-backup" '"maagi-db-backup"' \
    "DB Server backup (add to DB server config)"

  echo "=============================================="
}

# ---------------------------------------------------------------------------
# Seed Secrets
# ---------------------------------------------------------------------------

do_seed_secrets() {
  echo ""
  echo "=============================================="
  echo "  MAAGI Vault — Seed Application Secrets"
  echo "=============================================="
  echo ""

  require_token
  check_vault

  echo ""
  echo "This will store application secrets in Vault."
  echo "Enter each secret when prompted (or press Enter to skip)."
  echo ""

  # Database
  log_step "Database secrets..."
  read -rp  "  DB_HOST [skip]: " val_db_host
  read -rp  "  DB_USER [skip]: " val_db_user
  read -rsp "  DB_PASSWORD [skip]: " val_db_pass; echo
  read -rp  "  DB_APP_USER [skip]: " val_db_app_user
  read -rsp "  DB_APP_PASSWORD [skip]: " val_db_app_pass; echo

  if [ -n "$val_db_pass" ]; then
    vault_put "secret/data/maagi/database" "$(cat <<EOF
{
  "data": {
    "host": "${val_db_host:-}",
    "user": "${val_db_user:-}",
    "password": "${val_db_pass}",
    "app_user": "${val_db_app_user:-}",
    "app_password": "${val_db_app_pass:-}"
  }
}
EOF
)" > /dev/null
    log_info "Database secrets stored"
  else
    log_warn "Skipped database secrets"
  fi

  # Auth
  log_step "Auth secrets..."
  read -rsp "  JWT_SECRET [skip]: " val_jwt; echo

  if [ -n "$val_jwt" ]; then
    vault_put "secret/data/maagi/auth" "$(cat <<EOF
{
  "data": {
    "jwt_secret": "${val_jwt}"
  }
}
EOF
)" > /dev/null
    log_info "Auth secrets stored"
  else
    log_warn "Skipped auth secrets"
  fi

  # Redis
  log_step "Redis secrets..."
  read -rsp "  REDIS_PASSWORD [skip]: " val_redis; echo

  if [ -n "$val_redis" ]; then
    vault_put "secret/data/maagi/redis" "$(cat <<EOF
{
  "data": {
    "password": "${val_redis}"
  }
}
EOF
)" > /dev/null
    log_info "Redis secrets stored"
  else
    log_warn "Skipped Redis secrets"
  fi

  # SMTP
  log_step "SMTP secrets..."
  read -rp  "  SMTP_HOST [skip]: " val_smtp_host
  read -rp  "  SMTP_PORT [skip]: " val_smtp_port
  read -rp  "  SMTP_USERNAME [skip]: " val_smtp_user
  read -rsp "  SMTP_PASSWORD [skip]: " val_smtp_pass; echo
  read -rp  "  SMTP_FROM [skip]: " val_smtp_from

  if [ -n "$val_smtp_pass" ]; then
    vault_put "secret/data/maagi/smtp" "$(cat <<EOF
{
  "data": {
    "host": "${val_smtp_host:-}",
    "port": "${val_smtp_port:-}",
    "username": "${val_smtp_user:-}",
    "password": "${val_smtp_pass}",
    "from": "${val_smtp_from:-}"
  }
}
EOF
)" > /dev/null
    log_info "SMTP secrets stored"
  else
    log_warn "Skipped SMTP secrets"
  fi

  # S3
  log_step "S3 storage secrets..."
  read -rp  "  S3_ACCESS_KEY_ID [skip]: " val_s3_key
  read -rsp "  S3_SECRET_ACCESS_KEY [skip]: " val_s3_secret; echo
  read -rp  "  S3_ENDPOINT [skip]: " val_s3_endpoint
  read -rp  "  S3_REGION [skip]: " val_s3_region

  if [ -n "$val_s3_secret" ]; then
    vault_put "secret/data/maagi/s3" "$(cat <<EOF
{
  "data": {
    "access_key_id": "${val_s3_key:-}",
    "secret_access_key": "${val_s3_secret}",
    "endpoint": "${val_s3_endpoint:-}",
    "region": "${val_s3_region:-}"
  }
}
EOF
)" > /dev/null
    log_info "S3 secrets stored"
  else
    log_warn "Skipped S3 secrets"
  fi

  # S3 Backup
  log_step "S3 backup secrets (DB server)..."
  read -rp  "  S3_BACKUP_ACCESS_KEY [skip]: " val_s3b_key
  read -rsp "  S3_BACKUP_SECRET_KEY [skip]: " val_s3b_secret; echo
  read -rp  "  S3_BACKUP_BUCKET [skip]: " val_s3b_bucket

  if [ -n "$val_s3b_secret" ]; then
    vault_put "secret/data/maagi/s3-backup" "$(cat <<EOF
{
  "data": {
    "access_key": "${val_s3b_key:-}",
    "secret_key": "${val_s3b_secret}",
    "bucket": "${val_s3b_bucket:-}"
  }
}
EOF
)" > /dev/null
    log_info "S3 backup secrets stored"
  else
    log_warn "Skipped S3 backup secrets"
  fi

  # Monitoring
  log_step "Monitoring secrets..."
  read -rsp "  GRAFANA_ADMIN_PASSWORD [skip]: " val_grafana; echo

  if [ -n "$val_grafana" ]; then
    vault_put "secret/data/maagi/monitoring" "$(cat <<EOF
{
  "data": {
    "grafana_password": "${val_grafana}"
  }
}
EOF
)" > /dev/null
    log_info "Monitoring secrets stored"
  else
    log_warn "Skipped monitoring secrets"
  fi

  echo ""
  log_info "Secret seeding complete."
  log_info "Secrets that were skipped retain their previous values (if any)."
}

# ---------------------------------------------------------------------------
# Key Rotation
# ---------------------------------------------------------------------------

do_rotate() {
  require_token
  check_vault

  local current_version
  current_version=$(curl -sf \
    -H "X-Vault-Token: $VAULT_TOKEN" \
    "$VAULT_ADDR/v1/secret/data/maagi/encryption/config" | \
    grep -o '"current_version":[0-9]*' | cut -d':' -f2 || echo "0")

  if [ -z "$current_version" ] || [ "$current_version" = "0" ]; then
    current_version=0
  fi

  local new_version=$((current_version + 1))
  local new_key
  new_key=$(generate_key)

  log_info "Rotating encryption key: v${current_version} -> v${new_version}..."

  vault_put "secret/data/maagi/encryption/keys/v${new_version}" "$(cat <<EOF
{
  "data": {
    "key": "$new_key",
    "version": $new_version,
    "algorithm": "AES-256-GCM",
    "status": "active",
    "created_at": "$(date -u +%Y-%m-%dT%H:%M:%SZ)"
  }
}
EOF
)"

  vault_put "secret/data/maagi/encryption/config" "$(cat <<EOF
{
  "data": {
    "current_version": $new_version,
    "updated_at": "$(date -u +%Y-%m-%dT%H:%M:%SZ)"
  }
}
EOF
)"

  log_info "Key rotated to version ${new_version}"
}

# ---------------------------------------------------------------------------
# Status
# ---------------------------------------------------------------------------

do_status() {
  check_vault

  echo ""
  # Vault health
  log_info "Vault health:"
  curl -sf "${VAULT_ADDR}/v1/sys/health" | python3 -m json.tool 2>/dev/null || \
    curl -sf "${VAULT_ADDR}/v1/sys/health"

  if [ -n "${VAULT_TOKEN}" ]; then
    echo ""
    log_info "Encryption key config:"
    curl -sf \
      -H "X-Vault-Token: $VAULT_TOKEN" \
      "$VAULT_ADDR/v1/secret/data/maagi/encryption/config" | python3 -m json.tool 2>/dev/null || \
      log_warn "Could not read encryption config (check token permissions)"

    echo ""
    log_info "Stored secret paths:"
    for path in database auth redis smtp s3 s3-backup monitoring; do
      local code
      code=$(curl -s -o /dev/null -w "%{http_code}" \
        -H "X-Vault-Token: $VAULT_TOKEN" \
        "$VAULT_ADDR/v1/secret/data/maagi/${path}")
      if [ "$code" = "200" ]; then
        echo "  secret/maagi/${path}: present"
      else
        echo "  secret/maagi/${path}: NOT FOUND"
      fi
    done
  fi
}

# ---------------------------------------------------------------------------
# Seed from env file (non-interactive)
# ---------------------------------------------------------------------------

do_seed_from_file() {
  local env_file="${2:-}"
  if [ -z "$env_file" ] || [ ! -f "$env_file" ]; then
    log_error "Usage: $0 seed-from-file <path-to-env-file>"
    log_error ""
    log_error "The env file should contain KEY=VALUE pairs (one per line)."
    log_error "Supported keys:"
    log_error "  DB_HOST, DB_USER, DB_PASSWORD, DB_APP_USER, DB_APP_PASSWORD"
    log_error "  JWT_SECRET"
    log_error "  REDIS_PASSWORD"
    log_error "  SMTP_HOST, SMTP_PORT, SMTP_USERNAME, SMTP_PASSWORD, SMTP_FROM"
    log_error "  S3_ACCESS_KEY_ID, S3_SECRET_ACCESS_KEY, S3_ENDPOINT, S3_REGION"
    log_error "  S3_BACKUP_ACCESS_KEY, S3_BACKUP_SECRET_KEY, S3_BACKUP_BUCKET"
    log_error "  GRAFANA_ADMIN_PASSWORD"
    exit 1
  fi

  require_token
  check_vault

  echo ""
  echo "=============================================="
  echo "  MAAGI Vault — Seed Secrets from File"
  echo "=============================================="
  echo ""
  log_info "Reading secrets from: ${env_file}"
  echo ""

  # Source the env file (handles simple KEY=VALUE and KEY="VALUE" formats)
  # Use a subshell-safe approach: read line by line
  local DB_HOST="" DB_USER="" DB_PASSWORD="" DB_APP_USER="" DB_APP_PASSWORD=""
  local JWT_SECRET=""
  local REDIS_PASSWORD=""
  local SMTP_HOST="" SMTP_PORT="" SMTP_USERNAME="" SMTP_PASSWORD="" SMTP_FROM=""
  local S3_ACCESS_KEY_ID="" S3_SECRET_ACCESS_KEY="" S3_ENDPOINT="" S3_REGION=""
  local S3_BACKUP_ACCESS_KEY="" S3_BACKUP_SECRET_KEY="" S3_BACKUP_BUCKET=""
  local GRAFANA_ADMIN_PASSWORD=""

  while IFS= read -r line || [ -n "$line" ]; do
    # Skip comments and blank lines
    [[ "$line" =~ ^[[:space:]]*# ]] && continue
    [[ -z "${line// /}" ]] && continue
    # Remove surrounding quotes from value
    local key="${line%%=*}"
    local val="${line#*=}"
    val="${val#\"}" ; val="${val%\"}"
    val="${val#\'}" ; val="${val%\'}"
    case "$key" in
      DB_HOST) DB_HOST="$val" ;;
      DB_USER) DB_USER="$val" ;;
      DB_PASSWORD) DB_PASSWORD="$val" ;;
      DB_APP_USER) DB_APP_USER="$val" ;;
      DB_APP_PASSWORD) DB_APP_PASSWORD="$val" ;;
      JWT_SECRET) JWT_SECRET="$val" ;;
      REDIS_PASSWORD) REDIS_PASSWORD="$val" ;;
      SMTP_HOST) SMTP_HOST="$val" ;;
      SMTP_PORT) SMTP_PORT="$val" ;;
      SMTP_USERNAME) SMTP_USERNAME="$val" ;;
      SMTP_PASSWORD) SMTP_PASSWORD="$val" ;;
      SMTP_FROM) SMTP_FROM="$val" ;;
      S3_ACCESS_KEY_ID) S3_ACCESS_KEY_ID="$val" ;;
      S3_SECRET_ACCESS_KEY) S3_SECRET_ACCESS_KEY="$val" ;;
      S3_ENDPOINT) S3_ENDPOINT="$val" ;;
      S3_REGION) S3_REGION="$val" ;;
      S3_BACKUP_ACCESS_KEY) S3_BACKUP_ACCESS_KEY="$val" ;;
      S3_BACKUP_SECRET_KEY) S3_BACKUP_SECRET_KEY="$val" ;;
      S3_BACKUP_BUCKET) S3_BACKUP_BUCKET="$val" ;;
      GRAFANA_ADMIN_PASSWORD) GRAFANA_ADMIN_PASSWORD="$val" ;;
    esac
  done < "$env_file"

  local stored=0

  # Database
  if [ -n "$DB_PASSWORD" ]; then
    log_step "Storing database secrets..."
    vault_put "secret/data/maagi/database" "$(cat <<EOF
{
  "data": {
    "host": "${DB_HOST}",
    "user": "${DB_USER}",
    "password": "${DB_PASSWORD}",
    "app_user": "${DB_APP_USER}",
    "app_password": "${DB_APP_PASSWORD}"
  }
}
EOF
)" > /dev/null
    log_info "  database: stored"
    stored=$((stored + 1))
  fi

  # Auth
  if [ -n "$JWT_SECRET" ]; then
    log_step "Storing auth secrets..."
    vault_put "secret/data/maagi/auth" "$(cat <<EOF
{
  "data": {
    "jwt_secret": "${JWT_SECRET}"
  }
}
EOF
)" > /dev/null
    log_info "  auth: stored"
    stored=$((stored + 1))
  fi

  # Redis
  if [ -n "$REDIS_PASSWORD" ]; then
    log_step "Storing Redis secrets..."
    vault_put "secret/data/maagi/redis" "$(cat <<EOF
{
  "data": {
    "password": "${REDIS_PASSWORD}"
  }
}
EOF
)" > /dev/null
    log_info "  redis: stored"
    stored=$((stored + 1))
  fi

  # SMTP
  if [ -n "$SMTP_PASSWORD" ]; then
    log_step "Storing SMTP secrets..."
    vault_put "secret/data/maagi/smtp" "$(cat <<EOF
{
  "data": {
    "host": "${SMTP_HOST}",
    "port": "${SMTP_PORT}",
    "username": "${SMTP_USERNAME}",
    "password": "${SMTP_PASSWORD}",
    "from": "${SMTP_FROM}"
  }
}
EOF
)" > /dev/null
    log_info "  smtp: stored"
    stored=$((stored + 1))
  fi

  # S3
  if [ -n "$S3_SECRET_ACCESS_KEY" ]; then
    log_step "Storing S3 secrets..."
    vault_put "secret/data/maagi/s3" "$(cat <<EOF
{
  "data": {
    "access_key_id": "${S3_ACCESS_KEY_ID}",
    "secret_access_key": "${S3_SECRET_ACCESS_KEY}",
    "endpoint": "${S3_ENDPOINT}",
    "region": "${S3_REGION}"
  }
}
EOF
)" > /dev/null
    log_info "  s3: stored"
    stored=$((stored + 1))
  fi

  # S3 Backup
  if [ -n "$S3_BACKUP_SECRET_KEY" ]; then
    log_step "Storing S3 backup secrets..."
    vault_put "secret/data/maagi/s3-backup" "$(cat <<EOF
{
  "data": {
    "access_key": "${S3_BACKUP_ACCESS_KEY}",
    "secret_key": "${S3_BACKUP_SECRET_KEY}",
    "bucket": "${S3_BACKUP_BUCKET}"
  }
}
EOF
)" > /dev/null
    log_info "  s3-backup: stored"
    stored=$((stored + 1))
  fi

  # Monitoring
  if [ -n "$GRAFANA_ADMIN_PASSWORD" ]; then
    log_step "Storing monitoring secrets..."
    vault_put "secret/data/maagi/monitoring" "$(cat <<EOF
{
  "data": {
    "grafana_password": "${GRAFANA_ADMIN_PASSWORD}"
  }
}
EOF
)" > /dev/null
    log_info "  monitoring: stored"
    stored=$((stored + 1))
  fi

  echo ""
  log_info "Seeding complete: ${stored} secret groups stored."
}

# ---------------------------------------------------------------------------
# Full rebuild (init + seed from file in one command)
# ---------------------------------------------------------------------------

do_rebuild() {
  local env_file="${2:-}"
  if [ -z "$env_file" ] || [ ! -f "$env_file" ]; then
    log_error "Usage: $0 rebuild <path-to-env-file>"
    log_error ""
    log_error "Runs full Vault initialization (init) then seeds all secrets from"
    log_error "the given env file. Use this after a server rebuild when Vault"
    log_error "data volume has been lost."
    exit 1
  fi

  # Phase 1: Initialize Vault
  do_init

  # Phase 2: Seed secrets from file
  do_seed_from_file "$@"

  echo ""
  echo "=============================================="
  echo "  Vault Rebuild Complete"
  echo "=============================================="
  echo ""
  echo "  Next steps:"
  echo "    1. Save the AppRole credentials (printed above) in GitHub Secrets"
  echo "    2. Update .env on this server: VAULT_ROLE_ID, VAULT_SECRET_ID"
  echo "    3. Restart the API:  docker compose up -d --force-recreate maagi-api"
  echo "    4. Verify:           ./vault-init.sh status"
  echo "    5. Delete the env file:  rm ${env_file}"
  echo "=============================================="
}

# ---------------------------------------------------------------------------
# Main
# ---------------------------------------------------------------------------

case "${1:-init}" in
  init)
    do_init
    ;;
  seed-secrets)
    do_seed_secrets
    ;;
  seed-from-file)
    do_seed_from_file "$@"
    ;;
  rebuild)
    do_rebuild "$@"
    ;;
  rotate)
    do_rotate
    ;;
  status)
    do_status
    ;;
  generate-key)
    generate_key
    ;;
  *)
    echo "Usage: $0 {init|seed-secrets|seed-from-file|rebuild|rotate|status|generate-key}"
    echo ""
    echo "Commands:"
    echo "  init              First-time Vault setup (initialize, unseal, create AppRoles)"
    echo "  seed-secrets      Interactively store application secrets in Vault"
    echo "  seed-from-file    Seed secrets from an env file (non-interactive)"
    echo "  rebuild           Full rebuild: init + seed-from-file (after data loss)"
    echo "  rotate            Rotate the encryption key"
    echo "  status            Show Vault health and stored secrets"
    echo "  generate-key      Generate a random AES-256 key (stdout)"
    exit 1
    ;;
esac
