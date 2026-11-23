# MAAGI Encryption Keys Policy
# Grants access to encryption keys stored in the secret/maagi/encryption path

# Read encryption keys
path "secret/data/maagi/encryption/*" {
  capabilities = ["read"]
}

# List encryption keys
path "secret/metadata/maagi/encryption/*" {
  capabilities = ["list", "read"]
}

# Create/Update encryption keys (for key rotation)
path "secret/data/maagi/encryption/*" {
  capabilities = ["create", "update", "read"]
}

# Delete old encryption keys (if needed)
path "secret/data/maagi/encryption/*" {
  capabilities = ["delete"]
}

# Transit secrets engine for encryption operations (optional - for Vault-managed encryption)
path "transit/encrypt/maagi-*" {
  capabilities = ["update"]
}

path "transit/decrypt/maagi-*" {
  capabilities = ["update"]
}

path "transit/keys/maagi-*" {
  capabilities = ["read"]
}

# Allow token renewal
path "auth/token/renew-self" {
  capabilities = ["update"]
}

# Allow token lookup
path "auth/token/lookup-self" {
  capabilities = ["read"]
}
