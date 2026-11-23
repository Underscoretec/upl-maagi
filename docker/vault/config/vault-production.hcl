# Vault Production Configuration for MAAGI
# Use this configuration when running Vault in production mode (not dev mode)
#
# To use this config:
# 1. Copy to VPS: ./vault/config/vault.hcl
# 2. Update docker-compose.vps.yml command to:
#    command: server -config=/vault/config/vault.hcl
# 3. Initialize and unseal Vault manually

# Listener configuration
listener "tcp" {
  address     = "0.0.0.0:8200"
  tls_disable = false
  tls_cert_file = "/vault/config/tls/vault.crt"
  tls_key_file  = "/vault/config/tls/vault.key"
}

# For staging without TLS (not recommended for production)
# listener "tcp" {
#   address     = "0.0.0.0:8200"
#   tls_disable = true
# }

# Storage backend - file storage for single-node deployments
storage "file" {
  path = "/vault/file"
}

# For high-availability setups, consider using:
# storage "postgresql" {
#   connection_url = "postgres://user:password@postgres:5432/vault"
# }

# API address for Vault to advertise
api_addr = "https://vault.yourdomain.com:8200"
cluster_addr = "https://vault.yourdomain.com:8201"

# Disable memory locking (not recommended, but required in some container environments)
# disable_mlock = true

# UI enabled
ui = true

# Telemetry configuration for Prometheus
telemetry {
  prometheus_retention_time = "30s"
  disable_hostname = true
}

# Default lease TTLs
default_lease_ttl = "768h"  # 32 days
max_lease_ttl = "8760h"     # 1 year

# Logging
log_level = "info"
log_format = "json"

# Seal configuration (for auto-unseal in production)
# Uncomment and configure one of the following:

# AWS KMS auto-unseal
# seal "awskms" {
#   region     = "us-east-1"
#   kms_key_id = "your-kms-key-id"
# }

# GCP Cloud KMS auto-unseal
# seal "gcpckms" {
#   project     = "your-project"
#   region      = "global"
#   key_ring    = "vault-keyring"
#   crypto_key  = "vault-key"
# }

# Azure Key Vault auto-unseal
# seal "azurekeyvault" {
#   tenant_id      = "your-tenant-id"
#   client_id      = "your-client-id"
#   client_secret  = "your-client-secret"
#   vault_name     = "your-vault-name"
#   key_name       = "vault-key"
# }
