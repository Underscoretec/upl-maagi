# Vault Production Configuration for MAAGI
# Single-node deployment with file storage on internal Docker network.
# TLS is disabled because Vault is only accessible within the Docker network
# (bound to 127.0.0.1 on the host). External access goes through Traefik.

listener "tcp" {
  address     = "0.0.0.0:8200"
  tls_disable = true
}

storage "file" {
  path = "/vault/file"
}

api_addr = "http://vault:8200"

disable_mlock = true

# Disable UI in production
ui = false

telemetry {
  prometheus_retention_time = "30s"
  disable_hostname = true
}

default_lease_ttl = "768h"   # 32 days
max_lease_ttl     = "8760h"  # 1 year

log_level  = "info"
log_format = "json"
