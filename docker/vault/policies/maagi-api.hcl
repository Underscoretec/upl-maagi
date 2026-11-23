# MAAGI API Policy (updated for dynamic DB credentials)
# Grants the backend API access to all application secrets, encryption keys,
# and dynamic database credentials.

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
