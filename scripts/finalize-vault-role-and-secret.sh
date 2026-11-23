#!/bin/bash

set -euo pipefail

export VAULT_TOKEN=$(sudo cat /root/.vault-root-token)


cat > /tmp/maagi-api.hcl <<'EOF'
  path "secret/data/maagi/*" {
    capabilities = ["read"]
  }
  path "secret/metadata/maagi/*" {
    capabilities = ["list", "read"]
  }
  path "secret/data/maagi/encryption/*" {
    capabilities = ["create", "update", "read"]
  }
  path "auth/token/renew-self" {
    capabilities = ["update"]
  }
  path "auth/token/lookup-self" {
    capabilities = ["read"]
  }
EOF

cat > /tmp/maagi-db-backup.hcl <<'EOF'
  path "secret/data/maagi/database" {
    capabilities = ["read"]
  }
  path "secret/data/maagi/s3-backup" {
    capabilities = ["read"]
  }
  path "auth/token/renew-self" {
    capabilities = ["update"]
  }
  path "auth/token/lookup-self" {
    capabilities = ["read"]
  }
EOF

# Copy into container and apply
docker cp /tmp/maagi-api.hcl maagi-vault:/tmp/maagi-api.hcl
docker cp /tmp/maagi-db-backup.hcl maagi-vault:/tmp/maagi-db-backup.hcl

docker exec -e VAULT_ADDR=http://127.0.0.1:8200 -e VAULT_TOKEN=$VAULT_TOKEN maagi-vault \
  vault policy write maagi-api /tmp/maagi-api.hcl

docker exec -e VAULT_ADDR=http://127.0.0.1:8200 -e VAULT_TOKEN=$VAULT_TOKEN maagi-vault \
  vault policy write maagi-db-backup /tmp/maagi-db-backup.hcl

# Create maagi-api policy
##docker exec -e VAULT_ADDR=http://127.0.0.1:8200 -e VAULT_TOKEN=$VAULT_TOKEN maagi-vault \
##  vault policy write maagi-api - <<'EOF'
##  path "secret/data/maagi/*" { 
##    capabilities = ["read"]
##  }
##  path "secret/metadata/maagi/*" {
##    capabilities = ["list", "read"]
##  }
##  path "secret/data/maagi/encryption/*" {
##    capabilities = ["create", "update", "read"]
##  }
##  path "auth/token/renew-self" {
##    capabilities = ["update"]
##  }
##  path "auth/token/lookup-self" {
##    capabilities = ["read"]
##  }
##EOF
##
### Create maagi-db-backup policy
##docker exec -e VAULT_ADDR=http://127.0.0.1:8200 -e VAULT_TOKEN=$VAULT_TOKEN maagi-vault \
##  vault policy write maagi-db-backup - <<'EOF'
##  path "secret/data/maagi/database" {
##    capabilities = ["read"]
##  }
##  path "secret/data/maagi/s3-backup" {
##    capabilities = ["read"]
##  }
##  path "auth/token/renew-self" {
##    capabilities = ["update"]
##  }
##  path "auth/token/lookup-self" {
##    capabilities = ["read"]
##  }
##EOF


# API AppRole
docker exec -e VAULT_ADDR=http://127.0.0.1:8200 -e VAULT_TOKEN=$VAULT_TOKEN maagi-vault \
    vault write auth/approle/role/maagi-api \
      token_ttl=1h token_max_ttl=24h \
      token_policies="maagi-api" \
      bind_secret_id=true secret_id_ttl=0

# Get API AppRole credentials
echo "=== API AppRole Credentials ==="
docker exec -e VAULT_ADDR=http://127.0.0.1:8200 -e VAULT_TOKEN=$VAULT_TOKEN maagi-vault \
   vault read auth/approle/role/maagi-api/role-id
docker exec -e VAULT_ADDR=http://127.0.0.1:8200 -e VAULT_TOKEN=$VAULT_TOKEN maagi-vault \
   vault write -f auth/approle/role/maagi-api/secret-id

# DB Backup AppRole
docker exec -e VAULT_ADDR=http://127.0.0.1:8200 -e VAULT_TOKEN=$VAULT_TOKEN maagi-vault \
  vault write auth/approle/role/maagi-db-backup \
      token_ttl=1h token_max_ttl=24h \
      token_policies="maagi-db-backup" \
      bind_secret_id=true secret_id_ttl=0

echo "=== DB Backup AppRole Credentials ==="
docker exec -e VAULT_ADDR=http://127.0.0.1:8200 -e VAULT_TOKEN=$VAULT_TOKEN maagi-vault \
    vault read auth/approle/role/maagi-db-backup/role-id
docker exec -e VAULT_ADDR=http://127.0.0.1:8200 -e VAULT_TOKEN=$VAULT_TOKEN maagi-vault \
    vault write -f auth/approle/role/maagi-db-backup/secret-id
