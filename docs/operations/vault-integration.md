# HashiCorp Vault Integration for MAAGI

This document describes how to use HashiCorp Vault for encryption key management in MAAGI.

## Overview

MAAGI supports two key provider implementations:

1. **LocalKeyProvider** (default): Uses environment variables for key storage. Suitable for development and testing.
2. **VaultKeyProvider**: Uses HashiCorp Vault KV v2 secrets engine. Recommended for staging and production.

## Quick Start (Development)

Dev Vault runs in **sealed mode with file storage** — same shape as
production, so deploy-time bugs like missed unseal cycles surface
locally. State persists across container restarts in podman volume
`maagi_vault_data_dev` and the project-local `./tmp/vault-dev/` directory
(both gitignored).

### 1. Start Vault + sidecar

```bash
make dev-services        # brings up everything including vault + vault-unseal,
                         # auto-runs `vault-init` on first boot
# or just the vault stack:
make vault-start         # vault + sidecar only
make vault-init          # idempotent — runs init the first time, no-op after
```

First boot writes:
- `./tmp/vault-dev/unseal-keys`  — read-only mount into the sidecar
- `./tmp/vault-dev/root-token`   — for app + admin use
- AppRole credentials printed to stdout

The `maagi-vault-unseal-dev` sidecar polls Vault every 30s and auto-unseals.

### 2. Configure `.env.local`

```bash
USE_VAULT_ENCRYPTION=true
VAULT_ADDR=http://localhost:8200
VAULT_TOKEN=$(cat ./tmp/vault-dev/root-token)
```

For staging/production (using AppRole):
```bash
VAULT_ADDR=http://vault:8200
VAULT_ROLE_ID=<role-id-from-init>
VAULT_SECRET_ID=<secret-id-from-init>
USE_VAULT_ENCRYPTION=true
```

### 3. Reset dev state when needed

```bash
make vault-reset         # stops vault + sidecar, removes the volume, deletes keys
make vault-start         # re-inits cleanly
```

## Architecture

### Key Storage Structure

Keys are stored in Vault KV v2 at the following paths:

```
secret/data/maagi/encryption/
├── config            # Current key version and metadata
└── keys/
    ├── v1           # Key version 1
    ├── v2           # Key version 2 (after rotation)
    └── ...
```

Each key version contains:
```json
{
  "key": "<base64-encoded-32-byte-key>",
  "version": 1,
  "algorithm": "AES-256-GCM",
  "status": "active|rotated|revoked",
  "created_at": "2024-12-14T10:00:00Z"
}
```

### Key Lifecycle

1. **Active**: The current key used for encryption
2. **Rotated**: Previous key, still valid for decryption
3. **Revoked**: Key that should no longer be used

## Key Management

### Rotate Keys

```bash
# Using make target
make vault-rotate

# Using script directly
./scripts/vault-init.sh rotate
```

### Check Status

```bash
make vault-status
```

### Generate Key (without storing)

```bash
make vault-generate-key
```

## Security Considerations

### Development Mode

- Same sealed mode as production (file storage, real init flow)
- State persists across container restarts (`maagi_vault_data_dev` volume)
- Root token + unseal keys generated fresh on first init, saved under
  `./tmp/vault-dev/` (chmod 600, gitignored)
- Use `make vault-reset` to wipe state and re-init

### Production Mode

For production, you should:

1. **Use proper Vault deployment** with persistent storage
2. **Enable TLS** for all Vault communication
3. **Use AppRole authentication** instead of static tokens
4. **Implement token renewal** in your application
5. **Set up audit logging** in Vault
6. **Configure key rotation policies**

### AppRole Setup

AppRole is the recommended authentication method for applications:

```bash
# Enable AppRole (done by vault-init.sh)
vault auth enable approle

# Create role with policies
vault write auth/approle/role/maagi \
    token_ttl=1h \
    token_max_ttl=24h \
    token_policies="maagi-encryption" \
    bind_secret_id=true
```

## Configuration Reference

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `VAULT_ADDR` | Vault server address | `http://localhost:8200` |
| `VAULT_TOKEN` | Static token (dev only) | - |
| `VAULT_ROLE_ID` | AppRole Role ID | - |
| `VAULT_SECRET_ID` | AppRole Secret ID | - |
| `USE_VAULT_ENCRYPTION` | Enable Vault provider | `false` |

### VaultKeyProviderConfig

```go
type VaultKeyProviderConfig struct {
    VaultAddr   string        // Vault server address
    Token       string        // Static token (dev mode)
    RoleID      string        // AppRole Role ID
    SecretID    string        // AppRole Secret ID
    KeyPath     string        // Path to keys (default: secret/data/maagi/encryption/keys)
    ConfigPath  string        // Path to config (default: secret/data/maagi/encryption/config)
    TokenTTL    time.Duration // Token cache TTL (default: 55m)
    CacheTTL    time.Duration // Key cache TTL (default: 5m)
    HTTPClient  *http.Client  // Custom HTTP client
}
```

## Fallback Behavior

The `NewKeyProviderWithFallback()` function provides automatic fallback:

1. If `USE_VAULT_ENCRYPTION=true` and Vault is configured, use Vault
2. If Vault is unavailable, fall back to LocalKeyProvider
3. LocalKeyProvider generates a random key in development mode

```go
// Recommended for applications
provider, err := encryption.NewKeyProviderWithFallback()
```

## Troubleshooting

### Vault Connection Failed

```
Error: failed to authenticate with Vault: vault server is unavailable
```

**Solution**: Ensure Vault is running and accessible:
```bash
curl http://localhost:8200/v1/sys/health
```

### Key Not Found

```
Error: encryption key not found: version 1
```

**Solution**: Initialize Vault with keys:
```bash
make vault-init
```

### Token Expired

```
Error: auth failed with status 403
```

**Solution**: Re-authenticate using AppRole credentials or refresh the token.

## Deployment Auth Troubleshooting (GitHub Actions → Vault JWT)

The deploy workflow exchanges a GitHub OIDC token for a Vault token via
`auth/jwt/login` against the `deploy` role. Two failure modes have been
seen in production:

Vault runs as a container on the VPS (service `vault`, container name
`maagi-vault`, image `hashicorp/vault:1.21`, file storage backend mounted
on the `vault-data` volume, config at `./configs/vault/vault.hcl`,
published on `127.0.0.1:8200`). All commands below assume you've SSHed to
the VPS — Vault is not exposed publicly.

### 1. `invalid issued at (iat) claim: token issued in the future`

Root cause: the **host** clock is behind GitHub's OIDC issuer, so the JWT's
`iat` claim looks "from the future." Linux containers share the host clock,
so fixing the host fixes Vault — do not try to `apt install ntp` inside the
container.

**Fix on the VPS host (root cause):**

```bash
timedatectl status                          # check current drift / NTP state
sudo timedatectl set-ntp true               # ensure NTP is enabled
sudo systemctl restart systemd-timesyncd    # force a resync
timedatectl timesync-status                 # confirm Offset is now sub-second
```

If `systemd-timesyncd` is unstable on this hypervisor, install `chrony`:

```bash
sudo apt install -y chrony && sudo systemctl enable --now chronyd
```

Container picks up the new time immediately — no restart needed.

**Defense in depth — bump JWT role leeway:**

```bash
docker exec -it maagi-vault sh -c '
  export VAULT_TOKEN=<root-or-admin-token>
  vault write auth/jwt/role/deploy \
    clock_skew_leeway=120 \
    expiration_leeway=120 \
    not_before_leeway=120
'
```

`not_before_leeway` is the one that specifically tolerates an `iat` slightly
in the future; the other two cover the matching edges. Defaults are 60s.

### 2. `Vault is sealed`

Root cause: the `maagi-vault` container restarted (manual `docker restart`,
host reboot, `docker compose up -d`, or a crash with `restart: unless-stopped`)
and has not been unsealed yet. Vault always starts sealed; the master key
is reconstituted from a quorum of unseal keys before it services any
request.

**Unsealing is handled by the `maagi-vault-unseal` sidecar.** It reads keys
from `/root/.vault-unseal-keys` on the VPS (mounted read-only into the
container at `/vault/unseal-keys`) and runs a poll loop (default 30s)
against Vault's health endpoint: whenever `sealed=true` is observed, it
applies the keys one at a time until Vault reports `sealed=false`, then
goes back to polling. Reaction time to a Vault restart is bounded by
`POLL_INTERVAL` (configurable via env, default 30s). The sidecar's own
Docker healthcheck mirrors Vault's sealed state, so `docker ps` shows it
unhealthy whenever Vault is sealed for more than ~1.5 minutes — useful as
a monitoring signal in its own right.

**You should never run `vault operator unseal` by hand against `maagi-vault`** —
the sidecar will do it within the next poll tick and hand-typing keys
risks leaking them into shell history.

**Operator action when the deploy fails with `Vault is sealed`:**

In the steady state, no operator action is required — the sidecar will
unseal within `POLL_INTERVAL` and the workflow will succeed on retry.
Verify:

```bash
ssh <vps>

# 1. Confirm sidecar is healthy and Vault is open (give it up to ~30s)
docker ps --filter name=maagi-vault --format 'table {{.Names}}\t{{.Status}}'
docker exec maagi-vault vault status        # Sealed: false

# 2. If still sealed after 60s, tail sidecar logs to diagnose
docker logs --tail 50 maagi-vault-unseal
```

Then re-run the failed GitHub Actions job.

**If the sidecar isn't recovering:**

| Symptom in sidecar logs | Likely cause | Fix |
|---|---|---|
| Stuck on initial reachability check | `maagi-vault` itself isn't healthy | `docker logs maagi-vault` — usually a config or storage issue, not an unseal one |
| `Applied 0 unseal keys` | `/root/.vault-unseal-keys` missing on host | Restore the file from the password manager (one key per line, no blank lines mid-file) |
| `WARNING: Vault still sealed after applying keys — will retry` (logged each tick) | Key quorum mismatch (e.g. only 2 of 3 keys present, or keys belong to a different init) | Verify against the password manager that all keys correspond to the **current** Vault init; if Vault was re-initialised you must use the new key set |
| Sidecar container itself is unhealthy / restarting | Sidecar bug or network split from Vault | `docker logs maagi-vault-unseal`; as a last resort `docker restart maagi-vault-unseal` |

**Long-term hardening — cloud auto-unseal:**

The sidecar is a stopgap that still depends on a plaintext keys file on
the host. The proper long-term fix is cloud-KMS auto-unseal (Vault asks
e.g. AWS KMS to unwrap the master key at boot, no operator and no
on-disk keys). Edit `./configs/vault/vault.hcl`:

```hcl
seal "awskms" {
  region     = "eu-west-3"
  kms_key_id = "alias/maagi-vault-unseal"
}
```

Then `docker compose -f docker-compose.production-infra.yml up -d vault`
and run `vault operator migrate` **once** to move the existing Shamir-sealed
root key onto the new seal. After that, the `maagi-vault-unseal` sidecar
and the `/root/.vault-unseal-keys` file can both be retired. Track this
under the prod-resilience plan rather than rolling it in as a hotfix.

### Smoke test after either fix

```bash
# From the VPS host (Vault is bound to 127.0.0.1 only)
curl -sf http://127.0.0.1:8200/v1/sys/health | jq
# Expect: "sealed": false, "initialized": true

# Or from inside the container
docker exec maagi-vault vault status
```

Then re-run the failed GitHub Actions job — no rebuild needed; the OIDC
exchange happens fresh each run.

## Monitoring

The VaultKeyProvider includes a `Health()` method for health checks:

```go
if err := provider.Health(ctx); err != nil {
    // Vault is unhealthy
}
```

Metrics tracked locally:
- `UsageCount`: Number of encryptions per key version

## Migration from LocalKeyProvider

1. Set up Vault in staging environment
2. Run `vault-init.sh` to create initial keys
3. Copy the key from `ENCRYPTION_MASTER_KEY` to Vault (if migrating existing data)
4. Enable `USE_VAULT_ENCRYPTION=true`
5. Test encryption/decryption with existing data
6. Deploy to production

## Related Documentation

- [Encryption Key Management](./encryption-key-management.md)
- [Sensitive Data Protection](../implementation/agency/security/sensitive-data-protection-progress.md)
- [HashiCorp Vault Documentation](https://developer.hashicorp.com/vault/docs)
