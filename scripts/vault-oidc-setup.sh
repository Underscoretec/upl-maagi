#!/bin/bash
# Vault GitHub Actions OIDC Setup (Phase 6)
#
# Configures Vault JWT auth so GitHub Actions can exchange OIDC tokens for
# short-lived Vault tokens — replacing static GitHub secrets for deployment config.
#
# Usage:
#   ./vault-oidc-setup.sh setup      # Full setup: JWT auth, role, policy, KV secrets
#   ./vault-oidc-setup.sh test       # Validate: JWT auth enabled, role bound, policy applied
#   ./vault-oidc-setup.sh status     # Show current OIDC configuration
#   ./vault-oidc-setup.sh teardown   # Remove OIDC config (for re-setup)
#
# Environment:
#   VAULT_ADDR          Vault address (default: http://localhost:8200)
#   VAULT_TOKEN         Root or privileged token (required)
#   VAULT_CONTAINER     Docker container name (default: maagi-vault)
#   GITHUB_REPO         GitHub repository (default: ethoscloud/maagi)
#   OIDC_AUDIENCE       OIDC audience claim (default: https://github.com/ethoscloud)
#   DEPLOY_TTL          Deploy token TTL (default: 15m)
#
# Server connection details (required for setup):
#   DB_VPS_USER         SSH user for DB server
#   DB_VPS_HOST         DB server Tailscale hostname/IP
#   DB_VPS_PRIVATE_IP   DB server private IP (Docker network)
#   APP_VPS_USER        SSH user for App server
#   APP_VPS_HOST        App server Tailscale hostname/IP
#   APP_VPS_PRIVATE_IP  App server private IP (Docker network)
#
# Note: GHA runners connect via Tailscale VPN, so they reach Vault at
# http://<app-server-tailscale-ip>:8200 directly — no TLS or Traefik route needed.

set -euo pipefail

VAULT_ADDR="${VAULT_ADDR:-http://localhost:8200}"
VAULT_TOKEN="${VAULT_TOKEN:-}"
VAULT_CONTAINER="${VAULT_CONTAINER:-maagi-vault}"
GITHUB_REPO="${GITHUB_REPO:-ethoscloud/maagi}"
OIDC_AUDIENCE="${OIDC_AUDIENCE:-https://github.com/ethoscloud}"
DEPLOY_TTL="${DEPLOY_TTL:-15m}"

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

  if ! vault_exec status >/dev/null 2>&1; then
    log_error "Vault not reachable at ${VAULT_ADDR} (container: ${VAULT_CONTAINER})"
    exit 1
  fi
  log_info "Vault is running and reachable"
}

check_setup_prerequisites() {
  check_prerequisites

  local missing=()
  [ -z "${DB_VPS_USER:-}" ]        && missing+=("DB_VPS_USER")
  [ -z "${DB_VPS_HOST:-}" ]        && missing+=("DB_VPS_HOST")
  [ -z "${DB_VPS_PRIVATE_IP:-}" ]  && missing+=("DB_VPS_PRIVATE_IP")
  [ -z "${APP_VPS_USER:-}" ]       && missing+=("APP_VPS_USER")
  [ -z "${APP_VPS_HOST:-}" ]       && missing+=("APP_VPS_HOST")
  [ -z "${APP_VPS_PRIVATE_IP:-}" ] && missing+=("APP_VPS_PRIVATE_IP")

  if [ ${#missing[@]} -gt 0 ]; then
    log_error "Missing required environment variables for setup: ${missing[*]}"
    echo "  These are the server connection details to store in Vault."
    exit 1
  fi
}

# ---------------------------------------------------------------------------
# 6.1 — Enable JWT auth and configure GitHub OIDC
# ---------------------------------------------------------------------------
setup_jwt_auth() {
  log_step "6.1: Enabling JWT auth backend..."

  if vault_exec auth list -format=json 2>/dev/null | grep -q '"jwt/"'; then
    log_info "JWT auth backend already enabled"
  else
    vault_exec auth enable jwt
    log_info "JWT auth backend enabled"
  fi

  log_step "6.1: Configuring GitHub OIDC provider..."

  vault_exec write auth/jwt/config \
    oidc_discovery_url="https://token.actions.githubusercontent.com" \
    bound_issuer="https://token.actions.githubusercontent.com"

  log_info "GitHub OIDC provider configured"
}

# ---------------------------------------------------------------------------
# 6.2 — Apply deploy policy
# ---------------------------------------------------------------------------
setup_deploy_policy() {
  log_step "6.2: Writing deploy policy..."

  vault_exec_stdin policy write deploy - <<'POLICY'
# MAAGI Deploy Policy (GitHub Actions OIDC)
# Read-only access to deployment configuration and database connection details.

# Deployment server connection details
path "secret/data/maagi/deployment/*" {
  capabilities = ["read"]
}

# Database connection config (non-dynamic — host, port, name)
path "secret/data/maagi/database" {
  capabilities = ["read"]
}
POLICY

  log_info "Deploy policy written"
}

# ---------------------------------------------------------------------------
# 6.3 — Create deploy role bound to GitHub repo + main branch
# ---------------------------------------------------------------------------
setup_deploy_role() {
  log_step "6.3: Creating deploy role (bound to ${GITHUB_REPO}:main)..."

  # Use stdin JSON to avoid shell/docker exec quoting issues with bound_claims map
  vault_exec_stdin write auth/jwt/role/deploy - <<ROLE
{
  "role_type": "jwt",
  "bound_audiences": ["${OIDC_AUDIENCE}"],
  "bound_claims_type": "glob",
  "bound_claims": {
    "sub": "repo:${GITHUB_REPO}:ref:refs/heads/main"
  },
  "user_claim": "repository",
  "token_policies": ["deploy"],
  "token_ttl": "${DEPLOY_TTL}",
  "token_max_ttl": "30m",
  "token_type": "service"
}
ROLE

  log_info "Deploy role created (TTL: ${DEPLOY_TTL}, max: 30m)"
}

# ---------------------------------------------------------------------------
# 6.3 — Store deployment server config in Vault KV
# ---------------------------------------------------------------------------
store_deployment_config() {
  log_step "6.3: Storing deployment config in Vault KV..."

  vault_exec kv put secret/maagi/deployment/servers \
    db_vps_user="${DB_VPS_USER}" \
    db_vps_host="${DB_VPS_HOST}" \
    db_vps_private_ip="${DB_VPS_PRIVATE_IP}" \
    app_vps_user="${APP_VPS_USER}" \
    app_vps_host="${APP_VPS_HOST}" \
    app_vps_private_ip="${APP_VPS_PRIVATE_IP}"

  log_info "Deployment config stored at secret/maagi/deployment/servers"
}

# ---------------------------------------------------------------------------
# Smoke test
# ---------------------------------------------------------------------------
smoke_test() {
  log_step "Running OIDC smoke test..."

  local errors=0

  # 1. JWT auth is enabled
  if vault_exec auth list -format=json 2>/dev/null | grep -q '"jwt/"'; then
    log_info "JWT auth backend: ENABLED"
  else
    log_error "JWT auth backend: NOT ENABLED"
    errors=$((errors + 1))
  fi

  # 2. OIDC config is set
  local jwt_config
  jwt_config=$(vault_exec read -format=json auth/jwt/config 2>/dev/null) || true
  if echo "${jwt_config}" | grep -q "token.actions.githubusercontent.com"; then
    log_info "GitHub OIDC provider: CONFIGURED"
  else
    log_error "GitHub OIDC provider: NOT CONFIGURED"
    errors=$((errors + 1))
  fi

  # 3. Deploy role exists and is correctly bound
  local role_config
  role_config=$(vault_exec read -format=json auth/jwt/role/deploy 2>/dev/null) || true
  if echo "${role_config}" | grep -q "repo:${GITHUB_REPO}"; then
    log_info "Deploy role: CONFIGURED (bound to ${GITHUB_REPO})"
  else
    log_error "Deploy role: NOT CONFIGURED or wrong binding"
    errors=$((errors + 1))
  fi

  # 4. Deploy policy exists
  if vault_exec policy read deploy >/dev/null 2>&1; then
    log_info "Deploy policy: EXISTS"
  else
    log_error "Deploy policy: MISSING"
    errors=$((errors + 1))
  fi

  # 5. Deployment config in KV
  if vault_exec kv get secret/maagi/deployment/servers >/dev/null 2>&1; then
    log_info "Deployment KV config: EXISTS"
  else
    log_error "Deployment KV config: MISSING"
    errors=$((errors + 1))
  fi

  echo ""
  if [ ${errors} -eq 0 ]; then
    log_info "All smoke tests passed"
  else
    log_error "${errors} test(s) failed"
    return 1
  fi
}

# ---------------------------------------------------------------------------
# Status
# ---------------------------------------------------------------------------
show_status() {
  check_prerequisites

  echo ""
  echo "=== Vault GitHub Actions OIDC Configuration ==="
  echo ""

  # JWT auth
  if vault_exec auth list -format=json 2>/dev/null | grep -q '"jwt/"'; then
    log_info "JWT auth backend: ENABLED"
    echo ""
    vault_exec read auth/jwt/config 2>/dev/null | grep -E "oidc_discovery_url|bound_issuer" || true
  else
    log_warn "JWT auth backend: NOT ENABLED"
    return
  fi

  # Deploy role
  echo ""
  if vault_exec read auth/jwt/role/deploy >/dev/null 2>&1; then
    log_info "Deploy role: CONFIGURED"
    vault_exec read auth/jwt/role/deploy 2>/dev/null | grep -E "bound_claims|token_ttl|token_policies" || true
  else
    log_warn "Deploy role: NOT CONFIGURED"
  fi

  # Deploy policy
  echo ""
  if vault_exec policy read deploy >/dev/null 2>&1; then
    log_info "Deploy policy: EXISTS"
    vault_exec policy read deploy 2>/dev/null
  else
    log_warn "Deploy policy: MISSING"
  fi

  # KV secrets
  echo ""
  if vault_exec kv get secret/maagi/deployment/servers >/dev/null 2>&1; then
    log_info "Deployment KV config: EXISTS"
    vault_exec kv get -format=json secret/maagi/deployment/servers 2>/dev/null \
      | grep -oE '"[a-z_]+_vps_[a-z_]+":' || true
  else
    log_warn "Deployment KV config: MISSING"
  fi

  echo ""
}

# ---------------------------------------------------------------------------
# Teardown
# ---------------------------------------------------------------------------
teardown() {
  check_prerequisites

  log_warn "This will remove the GitHub Actions OIDC configuration from Vault."
  read -p "Continue? (y/N) " confirm
  if [ "$confirm" != "y" ] && [ "$confirm" != "Y" ]; then
    log_info "Aborted"
    return
  fi

  log_step "Deleting deploy role..."
  vault_exec delete auth/jwt/role/deploy 2>/dev/null || true

  log_step "Deleting deploy policy..."
  vault_exec policy delete deploy 2>/dev/null || true

  log_step "Disabling JWT auth backend..."
  vault_exec auth disable jwt 2>/dev/null || true

  log_step "Removing deployment KV config..."
  vault_exec kv delete secret/maagi/deployment/servers 2>/dev/null || true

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
      echo "=== Phase 6: GitHub Actions OIDC Setup ==="
      echo ""
      echo "  Vault:     ${VAULT_ADDR}"
      echo "  Repo:      ${GITHUB_REPO}"
      echo "  Audience:  ${OIDC_AUDIENCE}"
      echo "  TTL:       ${DEPLOY_TTL}"
      echo ""
      setup_jwt_auth
      setup_deploy_policy
      setup_deploy_role
      store_deployment_config
      echo ""
      log_info "Setup complete! Run './vault-oidc-setup.sh test' to verify."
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
      echo "Usage: $0 {setup|test|status|teardown}"
      echo ""
      echo "  setup     Full OIDC setup: JWT auth, deploy policy, deploy role, KV secrets"
      echo "  test      Validate: JWT auth, role binding, policy, KV config"
      echo "  status    Show current OIDC configuration"
      echo "  teardown  Remove OIDC config from Vault (interactive)"
      echo ""
      echo "Required env vars for setup:"
      echo "  VAULT_TOKEN           Root or admin token"
      echo "  DB_VPS_USER           SSH user for DB server"
      echo "  DB_VPS_HOST           DB server Tailscale hostname/IP"
      echo "  DB_VPS_PRIVATE_IP     DB server private IP"
      echo "  APP_VPS_USER          SSH user for App server"
      echo "  APP_VPS_HOST          App server Tailscale hostname/IP"
      echo "  APP_VPS_PRIVATE_IP    App server private IP"
      echo ""
      echo "Optional:"
      echo "  VAULT_ADDR            (default: http://localhost:8200)"
      echo "  VAULT_CONTAINER       (default: maagi-vault)"
      echo "  GITHUB_REPO           (default: ethoscloud/maagi)"
      echo "  OIDC_AUDIENCE         (default: https://github.com/ethoscloud)"
      echo "  DEPLOY_TTL            (default: 15m)"
      ;;
  esac
}

main "$@"
