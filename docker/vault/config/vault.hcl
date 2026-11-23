# Vault Configuration for MAAGI Development/Staging
# This configuration is used when running Vault in non-dev mode

# Listener configuration
listener "tcp" {
  address     = "0.0.0.0:8200"
  tls_disable = true  # Disable TLS for dev/staging; enable in production
}

# Storage backend - file storage for dev/staging
storage "file" {
  path = "/vault/file"
}

# API address for Vault to advertise
api_addr = "http://127.0.0.1:8200"

# Disable memory locking in container (handled by IPC_LOCK capability)
disable_mlock = false

# UI enabled for development
ui = true

# Telemetry configuration
telemetry {
  prometheus_retention_time = "30s"
  disable_hostname = true
}

# Default lease TTLs
default_lease_ttl = "768h"  # 32 days
max_lease_ttl = "8760h"     # 1 year

# Logging
log_level = "info"
