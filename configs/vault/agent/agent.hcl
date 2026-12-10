# Vault Agent Configuration for DB Server
# Authenticates to Vault on the App server via AppRole,
# renders secrets into environment files for PostgreSQL and backup containers.

vault {
  address = "VAULT_ADDR_PLACEHOLDER"
}

auto_auth {
  method "approle" {
    config = {
      role_id_file_path   = "/vault/config/role-id"
      secret_id_file_path = "/vault/config/secret-id"
      remove_secret_id_file_after_reading = false
    }
  }

  sink "file" {
    config = {
      path = "/vault/secrets/.vault-token"
      mode = 0640
    }
  }
}

template_config {
  static_secret_render_interval = "5m"
  exit_on_retry_failure = true
}

# Static secrets: DB passwords, S3 backup keys
template {
  source      = "/vault/config/db-secrets.env.tpl"
  destination = "/vault/secrets/db-secrets.env"
  perms       = 0640
}

# Dynamic credentials for backup (Vault database secrets engine).
# Vault Agent automatically renews the lease and re-renders on rotation.
# Rendered into its own directory: the backup container mounts only that
# directory (not the file, which a re-render replaces, and not the rest of
# /vault/secrets with the agent token) and reads the file on every run.
# perms 0644: Vault Agent runs as root, backup container reads as non-root.
template {
  source      = "/vault/config/backup-dynamic-creds.env.tpl"
  destination = "/vault/secrets/backup/backup-dynamic-creds.env"
  perms       = 0644
}
