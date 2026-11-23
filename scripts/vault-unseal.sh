#!/usr/bin/env bash
# vault-unseal.sh
#
# Auto-unseals Vault on container restart using locally stored unseal keys.
# Designed to run on the app server at /opt/maagi/scripts/vault-unseal.sh
#
# The unseal keys file is created during initial Vault setup and must be
# protected with strict file permissions (chmod 600, owned by root).
#
# Usage:
#   ./vault-unseal.sh                        # Uses default paths
#   UNSEAL_KEYS_FILE=/path/to/keys ./vault-unseal.sh

set -euo pipefail

VAULT_ADDR="${VAULT_ADDR:-http://127.0.0.1:8200}"
VAULT_CONTAINER="${VAULT_CONTAINER:-maagi-vault}"
UNSEAL_KEYS_FILE="${UNSEAL_KEYS_FILE:-/root/.vault-unseal-keys}"
MAX_WAIT=60

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

info()  { echo -e "${GREEN}[INFO]${NC} $*"; }
warn()  { echo -e "${YELLOW}[WARN]${NC} $*"; }
error() { echo -e "${RED}[ERROR]${NC} $*" >&2; }

# Wait for Vault container to be responsive
info "Waiting for Vault at ${VAULT_ADDR}..."
elapsed=0
while ! docker exec "${VAULT_CONTAINER}" sh -c "VAULT_ADDR=${VAULT_ADDR} vault status -format=json 2>/dev/null || true" | grep -q '"initialized"'; do
  sleep 2
  elapsed=$((elapsed + 2))
  if [ "$elapsed" -ge "$MAX_WAIT" ]; then
    error "Vault not responsive after ${MAX_WAIT}s"
    exit 1
  fi
done

# Check if already unsealed
sealed=$(docker exec "${VAULT_CONTAINER}" sh -c "VAULT_ADDR=${VAULT_ADDR} vault status -format=json 2>/dev/null || true" | grep -o '"sealed":[a-z]*' | cut -d: -f2)
if [ "$sealed" = "false" ]; then
  info "Vault is already unsealed"
  exit 0
fi

# Check unseal keys file
if [ ! -f "${UNSEAL_KEYS_FILE}" ]; then
  error "Unseal keys file not found: ${UNSEAL_KEYS_FILE}"
  error "Run vault-init.sh first to initialize Vault"
  exit 1
fi

# Verify permissions
perms=$(stat -c '%a' "${UNSEAL_KEYS_FILE}" 2>/dev/null || stat -f '%Lp' "${UNSEAL_KEYS_FILE}" 2>/dev/null)
if [ "$perms" != "600" ]; then
  warn "Unseal keys file has permissions ${perms}, expected 600"
  warn "Fix with: chmod 600 ${UNSEAL_KEYS_FILE}"
fi

# Unseal
info "Unsealing Vault..."
while IFS= read -r key; do
  [ -z "$key" ] && continue
  docker exec "${VAULT_CONTAINER}" vault operator unseal -address="${VAULT_ADDR}" "$key" > /dev/null 2>&1
done < "${UNSEAL_KEYS_FILE}"

# Verify
sealed=$(docker exec "${VAULT_CONTAINER}" sh -c "VAULT_ADDR=${VAULT_ADDR} vault status -format=json 2>/dev/null || true" | grep -o '"sealed":[a-z]*' | cut -d: -f2)
if [ "$sealed" = "false" ]; then
  info "Vault unsealed successfully"
else
  error "Vault is still sealed after applying all keys"
  exit 1
fi
