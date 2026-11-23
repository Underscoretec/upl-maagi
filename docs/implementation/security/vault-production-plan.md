# Vault Production Implementation Plan

Last updated: 2026-03-08

## Problem Statement

Vault is running in **dev mode** on production (`server -dev`), which means:
- All secrets are stored in-memory only (lost on container restart)
- Root token is hardcoded (`staging-root-token`)
- No encryption of data at rest
- No audit logging

Additionally, **11 secrets sit in plaintext** in `.env` files on disk across both servers. Anyone with SSH access or a container escape can read them.

## Current State

### What exists

| Component | Status |
|-----------|--------|
| `docker/vault/config/vault-production.hcl` | Production config with file storage, TLS, telemetry — **written but not used** |
| `docker/vault/config/vault.hcl` | Dev/staging config (non-dev mode with file storage) — **not used** |
| `docker/vault/policies/maagi-encryption.hcl` | Policy for encryption key access — **exists** |
| `scripts/vault-init.sh` | Init script (KV engine, key generation, AppRole, policy) — **exists, dev-mode only** |
| `internal/shared/infrastructure/encryption/vault_key_provider.go` | Go Vault client with AppRole auth support — **fully implemented** |
| `internal/shared/infrastructure/encryption/key_provider_factory.go` | Auto-detection with fallback — **fully implemented** |

### What's broken

- `docker-compose.production-app.yml` line 255: `command: server -dev -dev-root-token-id=...`
- `VAULT_TOKEN=staging-root-token` hardcoded as default in compose
- Vault is only used for encryption keys; all other secrets are in `.env` files
- The init script uses `dev-root-token` and targets dev/staging

### Secrets audit

**App server** (`/opt/maagi/.env`) — 11 secrets:

| Secret | Category | Currently | Should be |
|--------|----------|-----------|-----------|
| `DB_PASSWORD` | Database | `.env` plaintext | Vault `secret/maagi/database` |
| `DB_APP_PASSWORD` | Database | `.env` plaintext | Vault `secret/maagi/database` |
| `REDIS_PASSWORD` | Cache | `.env` plaintext | Vault `secret/maagi/redis` |
| `JWT_SECRET` | Auth (critical) | `.env` plaintext | Vault `secret/maagi/auth` |
| `ENCRYPTION_KEY` | Encryption (critical) | `.env` plaintext | Vault `secret/maagi/encryption` |
| `SMTP_USERNAME` | Email | `.env` plaintext | Vault `secret/maagi/smtp` |
| `SMTP_PASSWORD` | Email | `.env` plaintext | Vault `secret/maagi/smtp` |
| `S3_ACCESS_KEY_ID` | Storage | `.env` plaintext | Vault `secret/maagi/s3` |
| `S3_SECRET_ACCESS_KEY` | Storage | `.env` plaintext | Vault `secret/maagi/s3` |
| `GRAFANA_ADMIN_PASSWORD` | Monitoring | `.env` plaintext | Vault `secret/maagi/monitoring` |
| `VAULT_TOKEN` | Vault itself | `.env` plaintext | **Eliminated** (replaced by AppRole) |

**DB server** (`/opt/maagi-db/.env`) — 4 secrets:

| Secret | Category | Currently | Should be |
|--------|----------|-----------|-----------|
| `DB_PASSWORD` | Database | `.env` plaintext | Vault `secret/maagi/database` |
| `DB_APP_PASSWORD` | Database | `.env` plaintext | Vault `secret/maagi/database` |
| `S3_BACKUP_ACCESS_KEY` | Backup storage | `.env` plaintext | Vault `secret/maagi/s3-backup` |
| `S3_BACKUP_SECRET_KEY` | Backup storage | `.env` plaintext | Vault `secret/maagi/s3-backup` |

## Architecture Decision: Where does Vault run?

### Two-server topology

```
┌─────────────────────────┐         ┌─────────────────────────┐
│       APP SERVER        │         │       DB SERVER          │
│                         │  private│                          │
│  Traefik                │   net   │  PostgreSQL              │
│  Backend API ──────────────────────→  (port 5432)            │
│  Frontend (nginx)       │         │                          │
│  Redis                  │         │  Backup cron             │
│  NATS                   │         │                          │
│  Vault  ◄───────────────────────────  (needs secrets too)   │
│  Grafana / OTEL         │         │                          │
└─────────────────────────┘         └─────────────────────────┘
```

**Vault stays on the app server** — it's where the API lives and where most secrets are consumed. The DB server becomes a Vault **client**: instead of reading secrets from its local `.env`, its backup script and postgres init can pull secrets from Vault over the private network.

### DB server secret access

The DB server needs 4 secrets (DB passwords, S3 backup keys). Two approaches:

**Option A: Vault Agent on DB server** (recommended)
- Run a lightweight Vault Agent sidecar on the DB server
- Agent authenticates to Vault via AppRole and renders secrets into templates
- Secrets are written to a tmpfs mount (never on disk)
- Agent handles token renewal automatically

**Option B: Envconsul / one-shot fetch**
- A startup script calls Vault's HTTP API to fetch secrets
- Writes them to a tmpfs-backed file, sources them into the environment
- Simpler but no automatic token renewal

**Recommendation**: Option A for ongoing processes (postgres), Option B for cron jobs (backups).

## Implementation Plan

### Phase 1: Vault Production Mode (app server)

**Goal**: Replace dev-mode Vault with persistent, production-configured Vault.

#### 1.1 Update docker-compose.production-app.yml

Replace the current Vault service:

```yaml
vault:
  image: hashicorp/vault:1.21
  container_name: maagi-vault
  restart: unless-stopped
  cap_add:
    - IPC_LOCK
  environment:
    VAULT_ADDR: http://127.0.0.1:8200
    VAULT_API_ADDR: http://127.0.0.1:8200
    VAULT_LOG_LEVEL: info
  volumes:
    - vault-data:/vault/file
    - vault-logs:/vault/logs
    - ./configs/vault:/vault/config:ro
  ports:
    - "127.0.0.1:8200:8200"
  networks:
    - maagi-network
  command: server -config=/vault/config/vault.hcl
  healthcheck:
    test: ["CMD", "vault", "status", "-address=http://127.0.0.1:8200"]
    interval: 30s
    timeout: 10s
    retries: 3
```

Key changes:
- Remove `-dev` flag and `-dev-root-token-id`
- Mount config file instead of using dev mode
- Use `server -config=...` command
- Data persists in `vault-data` volume

#### 1.2 Create production Vault config

Use the existing `docker/vault/config/vault.hcl` as a base, but for production start without TLS (internal network only, behind Traefik) and switch to TLS later:

```hcl
listener "tcp" {
  address     = "0.0.0.0:8200"
  tls_disable = true  # OK: Vault is only accessible on internal Docker network
}

storage "file" {
  path = "/vault/file"
}

api_addr = "http://vault:8200"

disable_mlock = false
ui = false  # Disable UI in production

telemetry {
  prometheus_retention_time = "30s"
  disable_hostname = true
}

default_lease_ttl = "768h"
max_lease_ttl = "8760h"

log_level = "info"
log_format = "json"
```

#### 1.3 Vault initialization (one-time)

First boot requires manual initialization:

```bash
# SSH into app server
ssh user@app-server

# Initialize Vault (generates unseal keys and root token)
docker exec maagi-vault vault operator init \
  -key-shares=3 \
  -key-threshold=2 \
  -format=json > /root/vault-init.json

# CRITICAL: Save vault-init.json securely (offline/password manager)
# It contains the unseal keys and initial root token

# Unseal Vault (need 2 of 3 keys)
docker exec maagi-vault vault operator unseal <key1>
docker exec maagi-vault vault operator unseal <key2>
```

#### 1.4 Update vault-init.sh for production

Modify `scripts/vault-init.sh` to:
- Accept root token as parameter (not hardcoded)
- Create broader policies (not just encryption)
- Create separate AppRoles for API and DB server
- Seed all application secrets

#### 1.5 Auto-unseal on restart

For single-server setups without cloud KMS, use a systemd service that reads unseal keys from a protected file:

```bash
# /opt/maagi/scripts/vault-unseal.sh
#!/bin/bash
VAULT_ADDR=http://127.0.0.1:8200
for key in $(cat /root/.vault-unseal-keys); do
  vault operator unseal "$key"
done
```

Protected by filesystem permissions (`chmod 600`, owned by root). This is an acceptable trade-off for a single-server deployment — the alternative (cloud KMS auto-unseal) requires a cloud provider account.

### Phase 2: Migrate Secrets to Vault

**Goal**: Move all 11 app server secrets into Vault KV v2.

#### 2.1 Vault secret paths

```
secret/maagi/
├── database/
│   ├── password        # DB_PASSWORD
│   ├── app_password    # DB_APP_PASSWORD
│   ├── host            # DB_HOST (not secret, but useful to centralize)
│   ├── user            # DB_USER
│   └── app_user        # DB_APP_USER
├── auth/
│   ├── jwt_secret      # JWT_SECRET
│   └── jwt_expires_in  # JWT_EXPIRES_IN
├── encryption/
│   ├── config          # (already exists)
│   └── keys/           # (already exists)
├── redis/
│   └── password        # REDIS_PASSWORD
├── smtp/
│   ├── host            # SMTP_HOST
│   ├── port            # SMTP_PORT
│   ├── username        # SMTP_USERNAME
│   ├── password        # SMTP_PASSWORD
│   └── from            # SMTP_FROM
├── s3/
│   ├── access_key_id       # S3_ACCESS_KEY_ID
│   ├── secret_access_key   # S3_SECRET_ACCESS_KEY
│   ├── endpoint            # S3_ENDPOINT
│   └── region              # S3_REGION
├── s3-backup/
│   ├── access_key      # S3_BACKUP_ACCESS_KEY
│   ├── secret_key      # S3_BACKUP_SECRET_KEY
│   └── bucket          # S3_BACKUP_BUCKET
└── monitoring/
    └── grafana_password # GRAFANA_ADMIN_PASSWORD
```

#### 2.2 Vault policies

**`maagi-api` policy** (for backend API AppRole):

```hcl
# Read all application secrets
path "secret/data/maagi/*" {
  capabilities = ["read"]
}

# Manage encryption keys (rotate, create)
path "secret/data/maagi/encryption/*" {
  capabilities = ["create", "update", "read"]
}

path "secret/metadata/maagi/encryption/*" {
  capabilities = ["list", "read"]
}

# Token self-management
path "auth/token/renew-self" {
  capabilities = ["update"]
}
path "auth/token/lookup-self" {
  capabilities = ["read"]
}
```

**`maagi-db-backup` policy** (for DB server AppRole — restricted):

```hcl
# Only database and backup secrets
path "secret/data/maagi/database" {
  capabilities = ["read"]
}
path "secret/data/maagi/s3-backup" {
  capabilities = ["read"]
}

path "auth/token/renew-self" {
  capabilities = ["update"]
}
```

#### 2.3 Modify Go config loading

Add a Vault secret loader in `internal/shared/config/config.go`:

```go
func loadSecretsFromVault(cfg *Config) error {
    vaultAddr := os.Getenv("VAULT_ADDR")
    if vaultAddr == "" {
        return nil // Vault not configured, use env vars
    }

    client := newVaultClient(vaultAddr) // reuse existing HTTP client pattern

    // Load database secrets
    if dbSecrets, err := client.Read("secret/data/maagi/database"); err == nil {
        cfg.Database.Password = dbSecrets["password"]
        cfg.Database.AppPassword = dbSecrets["app_password"]
    }

    // Load auth secrets
    if authSecrets, err := client.Read("secret/data/maagi/auth"); err == nil {
        cfg.JWT.Secret = authSecrets["jwt_secret"]
    }

    // ... etc for each secret group
    return nil
}
```

This runs after viper loads env vars, overriding any `.env` values with Vault values. If Vault is unavailable, env vars remain the fallback.

#### 2.4 Seed secrets during deployment

Update `scripts/vault-init.sh` to accept secrets and store them:

```bash
# Called once during initial setup, or when secrets change
vault kv put secret/maagi/database \
  password="$DB_PASSWORD" \
  app_password="$DB_APP_PASSWORD" \
  host="$DB_HOST" \
  user="$DB_USER" \
  app_user="$DB_APP_USER"

vault kv put secret/maagi/auth \
  jwt_secret="$JWT_SECRET"

# ... etc
```

#### 2.5 Strip secrets from .env files

After migration, the `.env` files should only contain non-secret configuration:

```env
# /opt/maagi/.env (after migration)
APP_ENV=production
APP_NAME=MAAGI Real Estate Management
APP_VERSION=1.0.2
LOG_LEVEL=info
SERVER_HOST=0.0.0.0
SERVER_PORT=8080

# Vault connection (not a secret — AppRole handles auth)
VAULT_ADDR=http://vault:8200
VAULT_ROLE_ID=<from vault-init output>
VAULT_SECRET_ID=<from vault-init output>

# Non-secret config
ALLOWED_ORIGINS=https://app1.maagi.ethoscloud.com,https://app2.maagi.ethoscloud.com
FRONTEND_URL=https://app1.maagi.ethoscloud.com
# ... routing, gRPC flags, etc.
```

### Phase 3: DB Server Secret Access

**Goal**: DB server fetches secrets from Vault instead of local `.env`.

#### 3.1 Vault Agent on DB server

Add to `docker-compose.production-db.yml`:

```yaml
vault-agent:
  image: hashicorp/vault:1.21
  container_name: maagi-vault-agent
  restart: unless-stopped
  environment:
    VAULT_ADDR: http://<app-server-private-ip>:8200
  volumes:
    - ./vault-agent-config.hcl:/vault/config/agent.hcl:ro
    - vault-agent-secrets:/vault/secrets  # tmpfs recommended
  command: agent -config=/vault/config/agent.hcl
  networks:
    - maagi-db-network
```

Vault Agent config:

```hcl
auto_auth {
  method "approle" {
    config = {
      role_id_file_path   = "/vault/config/role-id"
      secret_id_file_path = "/vault/config/secret-id"
    }
  }

  sink "file" {
    config = {
      path = "/vault/secrets/.vault-token"
    }
  }
}

template {
  source      = "/vault/config/db.env.tpl"
  destination = "/vault/secrets/db.env"
}
```

Template (`db.env.tpl`):

```
{{ with secret "secret/data/maagi/database" }}
DB_PASSWORD={{ .Data.data.password }}
DB_APP_PASSWORD={{ .Data.data.app_password }}
{{ end }}
{{ with secret "secret/data/maagi/s3-backup" }}
S3_BACKUP_ACCESS_KEY={{ .Data.data.access_key }}
S3_BACKUP_SECRET_KEY={{ .Data.data.secret_key }}
{{ end }}
```

#### 3.2 Network access

Vault on the app server must be reachable from the DB server. Currently Vault only listens on `127.0.0.1:8200`. Options:

- **Bind to private network IP**: Change Vault listener to `0.0.0.0:8200` but firewall to only allow the DB server's private IP
- **SSH tunnel**: More secure but adds complexity
- **Tailscale/WireGuard**: If already using Tailscale between servers, use that

**Recommendation**: Bind to private network interface + iptables firewall rule. Both servers are on Hetzner's private network already.

### Phase 4: Audit and Monitoring

#### 4.1 Enable Vault audit logging

```bash
vault audit enable file file_path=/vault/logs/audit.log
```

Logs every secret access with timestamp, accessor, and path (secrets are HMAC'd, not logged in plaintext).

#### 4.2 Vault metrics

The production config already includes Prometheus telemetry. Add Vault to the Prometheus scrape targets.

## Rollout Order

| Step | Phase | Risk | Reversible? |
|------|-------|------|-------------|
| 1 | Switch Vault to production mode | Medium — requires init + unseal | Yes (revert to dev mode) |
| 2 | Seed existing secrets into Vault | Low — additive only | Yes (secrets stay in .env too) |
| 3 | Add Vault loader to Go config | Low — falls back to env vars | Yes (remove loader) |
| 4 | Verify API reads from Vault | Low — test on staging first | Yes |
| 5 | Strip secrets from app `.env` | **High — point of no return** | Restore from backup |
| 6 | Set up Vault Agent on DB server | Medium | Yes (revert to .env) |
| 7 | Strip secrets from DB `.env` | **High** | Restore from backup |
| 8 | Enable audit logging | Low | Yes |

**Important**: Steps 5 and 7 should only happen after thorough verification that the application successfully reads all secrets from Vault. Keep a secure backup of the `.env` files until confident.

## Implementation Status

| File | Action | Status |
|------|--------|--------|
| `docker-compose.production-app.yml` | Remove `-dev` from Vault command, mount config | ✅ Done |
| `configs/vault/vault.hcl` | Production Vault config (file storage, no TLS, no UI) | ✅ Done |
| `docker/vault/policies/maagi-api.hcl` | Broad read policy for all app secrets | ✅ Done |
| `docker/vault/policies/maagi-db-backup.hcl` | Restricted policy for DB server | ✅ Done |
| `scripts/vault-init.sh` | Production init, seed-secrets, rotate, status, AppRoles | ✅ Done |
| `scripts/vault-unseal.sh` | Auto-unseal on restart using stored keys | ✅ Done |
| `internal/shared/config/config.go` | `loadSecretsFromVault()` — DB, auth, Redis, SMTP, S3 | ✅ Done |
| `.github/workflows/deploy-production-hetzner.yml` | Copy Vault configs/scripts, AppRole env vars | ✅ Done |
| `docker-compose.production-db.yml` | Vault Agent sidecar for DB server secrets (Phase 3) | ✅ Done |
| `configs/vault/agent/agent.hcl` | Vault Agent config (AppRole auth, template rendering) | ✅ Done |
| `configs/vault/agent/db-secrets.env.tpl` | Template for DB + S3 backup secrets | ✅ Done |
| `docker-compose.production-app.yml` | Expose Vault on private network for DB server | ✅ Done |
| `configs/monitoring/otel-collector/otel-collector.yml` | Vault Prometheus metrics scraping (Phase 4) | ✅ Done |

## Existing Code That Already Supports This

- `vault_key_provider.go`: Full Vault KV v2 client with AppRole auth, key caching, rotation
- `key_provider_factory.go`: Auto-detection (`USE_VAULT_ENCRYPTION` env), fallback to local
- `vault-init.sh`: KV engine setup, key generation, AppRole creation (needs production update)
- `vault-production.hcl`: Production config template (needs listener update)
- `maagi-encryption.hcl`: Encryption-specific policy (needs broadening for all secrets)
