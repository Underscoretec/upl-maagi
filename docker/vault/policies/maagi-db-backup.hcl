# MAAGI DB Backup Policy (updated for dynamic credentials)
# Restricted access for the DB server — database, backup secrets, and dynamic credentials.

# Static secrets (legacy, will be removed after full dynamic migration)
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
