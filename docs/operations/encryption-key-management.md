# Encryption Key Management Guide

This document describes how to set up and manage encryption keys for MAAGI's sensitive data protection system.

## Overview

MAAGI uses AES-256-GCM encryption for field-level encryption of sensitive data including:
- Bank account numbers
- IBAN numbers
- SWIFT/BIC codes
- Routing numbers
- Tax IDs
- Passport numbers
- National ID numbers

## Key Provider Options

MAAGI supports multiple key providers through the `KeyProvider` interface:

| Provider | Use Case | Status |
|----------|----------|--------|
| `LocalKeyProvider` | Development, testing, single-server deployments | ✅ Implemented |
| `VaultKeyProvider` | Production with HashiCorp Vault | 🔄 Planned |
| `AWSKMSKeyProvider` | Production with AWS Key Management Service | 🔄 Planned |

### Which key each environment uses

| Environment | Key source |
|-------------|------------|
| Development | Local key (`ENCRYPTION_MASTER_KEY` in `.env.local`) |
| Staging | Local key. The deploy writes `ENCRYPTION_MASTER_KEY` into `.env`: the `ENCRYPTION_MASTER_KEY` secret, else a key derived from `ENCRYPTION_KEY`. Staging's Vault runs in memory and keeps nothing across a restart, so it holds no keys. |
| Production | Vault (`USE_VAULT_ENCRYPTION=true`), key versions under `secret/maagi/encryption/keys` |

## Local Key Provider Setup

The `LocalKeyProvider` uses environment variables for key storage. This is suitable for:
- Local development
- Testing environments
- Single-server deployments without a secrets manager

### Environment Variables

| Variable | Description | Required | Default |
|----------|-------------|----------|---------|
| `ENCRYPTION_MASTER_KEY` | Base64-encoded 32-byte (256-bit) encryption key | No* | Auto-generated |
| `ENCRYPTION_KEY_VERSION` | Integer version number of the key | No | `1` |
| `SENSITIVE_DATA_ENCRYPTION_ENABLED` | Enable/disable encryption (`true`/`false`) | No | `true` |

*If `ENCRYPTION_MASTER_KEY` is not set, a random key is generated at startup. This is only suitable for development.

### Generating an Encryption Key

#### Using OpenSSL (Recommended)

```bash
# Generate a 32-byte (256-bit) key and encode as base64
openssl rand -base64 32
```

Example output: `K7gNU3sdo+OL0wNhqoVWhr3g6s1xYv72ol/pe/Unols=`

#### Using Go

```go
package main

import (
    "crypto/rand"
    "encoding/base64"
    "fmt"
)

func main() {
    key := make([]byte, 32)
    rand.Read(key)
    fmt.Println(base64.StdEncoding.EncodeToString(key))
}
```

#### Using Python

```python
import secrets
import base64

key = secrets.token_bytes(32)
print(base64.b64encode(key).decode())
```

### Configuration Examples

#### Development (.env.local)

```bash
# Development - auto-generates a key if not set
# WARNING: Data encrypted in dev cannot be decrypted after restart without a fixed key
SENSITIVE_DATA_ENCRYPTION_ENABLED=true
# ENCRYPTION_MASTER_KEY=  # Optional - will auto-generate if not set
```

#### Production (.env.production)

```bash
# Production - MUST set a fixed key
SENSITIVE_DATA_ENCRYPTION_ENABLED=true
ENCRYPTION_MASTER_KEY=K7gNU3sdo+OL0wNhqoVWhr3g6s1xYv72ol/pe/Unols=
ENCRYPTION_KEY_VERSION=1
```

#### Docker Compose

```yaml
services:
  api:
    environment:
      - SENSITIVE_DATA_ENCRYPTION_ENABLED=true
      - ENCRYPTION_MASTER_KEY=${ENCRYPTION_MASTER_KEY}
      - ENCRYPTION_KEY_VERSION=${ENCRYPTION_KEY_VERSION:-1}
```

#### Kubernetes Secret

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: maagi-encryption-keys
type: Opaque
stringData:
  ENCRYPTION_MASTER_KEY: "K7gNU3sdo+OL0wNhqoVWhr3g6s1xYv72ol/pe/Unols="
  ENCRYPTION_KEY_VERSION: "1"
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: maagi-api
spec:
  template:
    spec:
      containers:
        - name: api
          envFrom:
            - secretRef:
                name: maagi-encryption-keys
```

## Key Rotation

### Overview

Key rotation is the process of replacing the active encryption key with a new one while maintaining the ability to decrypt data encrypted with older keys.

### Rotation Process

1. **Generate new key** with incremented version number
2. **Mark old key as "rotated"** (still valid for decryption)
3. **Re-encrypt existing data** with the new key (background job)
4. **Revoke old keys** once all data is re-encrypted

### Manual Key Rotation (Local Provider)

```bash
# 1. Generate new key
NEW_KEY=$(openssl rand -base64 32)

# 2. Update environment with new key and incremented version
export ENCRYPTION_MASTER_KEY=$NEW_KEY
export ENCRYPTION_KEY_VERSION=2

# 3. Restart the application

# 4. Run re-encryption job
./bin/encrypt-data -database-url "$DATABASE_URL" -table all
```

### Programmatic Key Rotation

```go
ctx := context.Background()

// Rotate key
newVersion, err := keyProvider.RotateKey(ctx)
if err != nil {
    log.Fatalf("Key rotation failed: %v", err)
}

log.Printf("Rotated to key version %d", newVersion)

// Re-encrypt data
migrationService := ownerEncryption.NewDataMigrationService(db, fieldEncryptor, logger)
report, err := migrationService.RunFullMigration(ctx)
if err != nil {
    log.Fatalf("Re-encryption failed: %v", err)
}
```

## HashiCorp Vault Integration (Planned)

### Architecture

```
┌─────────────────┐     ┌─────────────────┐
│   MAAGI API     │────▶│  HashiCorp      │
│                 │     │  Vault          │
│ VaultKeyProvider│────▶│                 │
└─────────────────┘     │  ┌───────────┐  │
                        │  │ Transit   │  │
                        │  │ Engine    │  │
                        │  └───────────┘  │
                        └─────────────────┘
```

### Planned Environment Variables

| Variable | Description |
|----------|-------------|
| `VAULT_ADDR` | Vault server address (e.g., `https://vault.example.com:8200`) |
| `VAULT_TOKEN` | Vault authentication token |
| `VAULT_TRANSIT_KEY` | Name of the transit key in Vault |
| `VAULT_NAMESPACE` | Vault namespace (enterprise only) |

### Vault Transit Engine Setup

```bash
# Enable transit secrets engine
vault secrets enable transit

# Create encryption key
vault write -f transit/keys/maagi-sensitive-data \
    type=aes256-gcm96 \
    exportable=false \
    allow_plaintext_backup=false

# Create policy for MAAGI
vault policy write maagi-transit - <<EOF
path "transit/encrypt/maagi-sensitive-data" {
  capabilities = ["update"]
}
path "transit/decrypt/maagi-sensitive-data" {
  capabilities = ["update"]
}
path "transit/keys/maagi-sensitive-data" {
  capabilities = ["read"]
}
path "transit/keys/maagi-sensitive-data/rotate" {
  capabilities = ["update"]
}
EOF

# Create AppRole for MAAGI
vault auth enable approle
vault write auth/approle/role/maagi \
    token_policies="maagi-transit" \
    token_ttl=1h \
    token_max_ttl=4h
```

## AWS KMS Integration (Planned)

### Planned Environment Variables

| Variable | Description |
|----------|-------------|
| `AWS_REGION` | AWS region |
| `AWS_KMS_KEY_ID` | KMS key ID or ARN |
| `AWS_ACCESS_KEY_ID` | AWS access key (or use IAM roles) |
| `AWS_SECRET_ACCESS_KEY` | AWS secret key (or use IAM roles) |

## Data Migration CLI Tool

The `encrypt-data` CLI tool handles encryption of existing plaintext data.

### Usage

```bash
# Build the tool
go build -o bin/encrypt-data ./cmd/encrypt-data

# Show help
./bin/encrypt-data -help

# Dry run - see what would be encrypted
./bin/encrypt-data -database-url "$DATABASE_URL" -dry-run

# Verify current encryption status
./bin/encrypt-data -database-url "$DATABASE_URL" -verify

# Encrypt all tables
./bin/encrypt-data -database-url "$DATABASE_URL" -table all

# Encrypt specific table
./bin/encrypt-data -database-url "$DATABASE_URL" -table financial_accounts

# With custom batch size
./bin/encrypt-data -database-url "$DATABASE_URL" -batch-size 500 -verbose
```

### Options

| Flag | Description | Default |
|------|-------------|---------|
| `-database-url` | PostgreSQL connection string | `$DATABASE_URL` |
| `-batch-size` | Records per batch | `1000` |
| `-dry-run` | Preview without changes | `false` |
| `-verify` | Only check encryption status | `false` |
| `-verbose` | Detailed output | `false` |
| `-table` | Table to migrate (`all`, `financial_accounts`, `owners`) | `all` |

## Security Best Practices

### Key Storage

1. **Never commit keys to source control**
2. **Use environment variables or secrets managers**
3. **Rotate keys quarterly** (at minimum)
4. **Use different keys per environment** (dev, staging, production)

### Key Generation

1. **Use cryptographically secure random generators**
2. **Generate keys of appropriate length** (32 bytes for AES-256)
3. **Store key backups securely** (encrypted, offline)

### Access Control

1. **Limit who can access encryption keys**
2. **Audit all key access**
3. **Use principle of least privilege**

### Monitoring

1. **Monitor key usage counts**
2. **Alert on unusual encryption/decryption patterns**
3. **Track key rotation compliance**

## Troubleshooting

### Common Issues

#### "Invalid key length" Error

```
Error: Failed to initialize key provider: invalid key length: must be 32 bytes for AES-256
```

**Solution**: Ensure your key is exactly 32 bytes (256 bits). When base64 encoded, this produces a ~44 character string.

```bash
# Check key length
echo -n "$ENCRYPTION_MASTER_KEY" | base64 -d | wc -c
# Should output: 32
```

#### "No active encryption key available" Error

```
Error: No active encryption key available
```

**Solution**: Set the `ENCRYPTION_MASTER_KEY` environment variable or ensure the key provider is properly initialized.

#### Decryption Failures After Key Rotation

```
Error: Failed to decrypt: key version 1 not found
```

**Solution**: Ensure old keys remain available (with "rotated" status) until all data has been re-encrypted with the new key.

### Verifying Encryption Status

```bash
# Check how many records are encrypted
./bin/encrypt-data -database-url "$DATABASE_URL" -verify
```

Example output:
```
=== Encryption Verification Report ===
Timestamp: 2024-12-14T20:30:00Z
All tables fully encrypted: true

✅ owner.owner_financial_accounts:
   Total: 50 | Encrypted: 50 | Plaintext: 0
✅ owner.owners:
   Total: 23 | Encrypted: 23 | Plaintext: 0
```

## Related Documentation

- [Sensitive Data Protection Implementation Plan](../implementation/agency/security/sensitive-data-protection-implementation-plan.md)
- [Sensitive Data Protection Progress](../implementation/agency/security/sensitive-data-protection-progress.md)
- [API Guidelines](../../CLAUDE-API-GUIDELINES.md)
