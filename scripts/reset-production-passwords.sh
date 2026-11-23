#!/usr/bin/env bash
# reset-production-passwords.sh
#
# Resets seeded user passwords on the production database.
# Designed to run directly on the DB server (inside /opt/maagi-db/scripts/).
#
# Usage:
#   # Interactive — prompts for the sysadmin password, generates random for demo users
#   ./reset-production-passwords.sh
#
#   # Non-interactive — supply passwords via env vars
#   SYSADMIN_PASSWORD="MyStr0ng!Pass" DEMO_PASSWORD="D3m0-S3cure!" ./reset-production-passwords.sh
#
# Prerequisites:
#   - Docker is available (script runs psql inside the postgres container)
#   - The bcrypt-hash.go helper is in the same directory

set -euo pipefail

# --- Configuration ---
DB_CONTAINER="${DB_CONTAINER:-maagi-postgres}"
DB_NAME="${DB_NAME:-maagi_db}"
DB_USER="${DB_USER:-maagi_user}"
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"

# --- Colors ---
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

info()  { echo -e "${GREEN}[INFO]${NC} $*"; }
warn()  { echo -e "${YELLOW}[WARN]${NC} $*"; }
error() { echo -e "${RED}[ERROR]${NC} $*" >&2; }

# --- Generate bcrypt hash ---
bcrypt_hash() {
  local password="$1"
  if [ -f "${SCRIPT_DIR}/bcrypt-hash.go" ] && command -v go &>/dev/null; then
    go run "${SCRIPT_DIR}/bcrypt-hash.go" "$password"
  elif command -v htpasswd &>/dev/null; then
    htpasswd -nbBC 10 "" "$password" | cut -d: -f2
  elif command -v python3 &>/dev/null; then
    python3 -c "import bcrypt; print(bcrypt.hashpw(b'$password', bcrypt.gensalt(10)).decode())"
  else
    error "Need 'go', 'htpasswd', or 'python3 + bcrypt' to generate hashes"
    exit 1
  fi
}

# --- Verify docker access ---
if ! docker exec "${DB_CONTAINER}" pg_isready -U "${DB_USER}" -d "${DB_NAME}" &>/dev/null; then
  error "Cannot reach ${DB_CONTAINER}. Is the database running?"
  error "Try: docker compose ps"
  exit 1
fi

# --- Collect passwords ---
if [ -z "${SYSADMIN_PASSWORD:-}" ]; then
  echo ""
  echo "=== Production Password Reset ==="
  echo ""
  echo "This will reset passwords for all seeded users."
  echo ""
  read -rsp "Enter new sysadmin password (sysadmin@maagi.com): " SYSADMIN_PASSWORD
  echo ""
  if [ ${#SYSADMIN_PASSWORD} -lt 12 ]; then
    error "Sysadmin password must be at least 12 characters"
    exit 1
  fi
fi

if [ -z "${DEMO_PASSWORD:-}" ]; then
  DEMO_PASSWORD="$(openssl rand -base64 18 | tr -d '/+=' | head -c 16)!"
  echo ""
  info "Generated demo user password: ${DEMO_PASSWORD}"
  echo "  (save this — it won't be shown again)"
fi

# --- Hash passwords ---
info "Generating bcrypt hashes..."
SYSADMIN_HASH=$(bcrypt_hash "$SYSADMIN_PASSWORD")
DEMO_HASH=$(bcrypt_hash "$DEMO_PASSWORD")
info "Hashes generated"

# --- Build SQL ---
SQL=$(cat <<EOSQL
-- Reset sysadmin password
UPDATE identity.users
SET password_hash = '${SYSADMIN_HASH}', updated_at = NOW()
WHERE email = 'sysadmin@maagi.com';

-- Reset all demo tenant users to the demo password
-- Covers both @maagi-demo.com and legacy @example.com seeded users
UPDATE identity.users
SET password_hash = '${DEMO_HASH}', updated_at = NOW()
WHERE tenant_id = '550e8400-e29b-41d4-a716-446655440001'
  AND email != 'sysadmin@maagi.com';
EOSQL
)

# --- Preview ---
echo ""
info "Will update passwords for:"
echo "  - sysadmin@maagi.com  (custom password)"
echo "  - All demo tenant users (shared demo password)"
echo ""

# Show current users
info "Current demo users:"
docker exec -i "${DB_CONTAINER}" psql -U "${DB_USER}" -d "${DB_NAME}" -c "
  SELECT u.email, u.status,
         COALESCE(string_agg(r.name, ', '), 'NO ROLE') as roles
  FROM identity.users u
  LEFT JOIN identity.user_roles ur ON ur.user_id = u.id
  LEFT JOIN identity.roles r ON r.id = ur.role_id
  WHERE u.email = 'sysadmin@maagi.com'
     OR u.tenant_id = '550e8400-e29b-41d4-a716-446655440001'
  GROUP BY u.email, u.status
  ORDER BY u.email;
"

read -rp "Reset all passwords? [y/N] " confirm
if [[ ! "$confirm" =~ ^[Yy]$ ]]; then
  echo "Aborted."
  exit 0
fi

# --- Execute ---
info "Updating passwords..."
docker exec -i "${DB_CONTAINER}" psql -U "${DB_USER}" -d "${DB_NAME}" <<< "$SQL"

# --- Verify ---
info "Verifying updates..."
docker exec -i "${DB_CONTAINER}" psql -U "${DB_USER}" -d "${DB_NAME}" -c "
  SELECT u.email, u.status, u.updated_at,
         COALESCE(string_agg(r.name, ', '), 'NO ROLE') as roles
  FROM identity.users u
  LEFT JOIN identity.user_roles ur ON ur.user_id = u.id
  LEFT JOIN identity.roles r ON r.id = ur.role_id
  WHERE u.email = 'sysadmin@maagi.com'
     OR u.tenant_id = '550e8400-e29b-41d4-a716-446655440001'
  GROUP BY u.email, u.status, u.updated_at
  ORDER BY u.email;
"

echo ""
info "Passwords updated successfully."
warn "Store the demo password securely — it is not saved anywhere."
