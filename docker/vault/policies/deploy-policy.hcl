# MAAGI Deploy Policy (GitHub Actions OIDC)
# Read-only access to deployment configuration and database connection details.
# Deploy jobs don't need write access or dynamic DB credentials.

# Deployment server connection details
path "secret/data/maagi/deployment/*" {
  capabilities = ["read"]
}

# Database connection config (non-dynamic — host, port, name)
path "secret/data/maagi/database" {
  capabilities = ["read"]
}
