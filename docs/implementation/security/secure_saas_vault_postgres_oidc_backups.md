# Secure Containerized SaaS Architecture with PostgreSQL, Vault, GitHub OIDC, and S3 Backups

This document describes a **secure production architecture** for a
containerized SaaS platform using:

-   PostgreSQL with Row Level Security (RLS)
-   HashiCorp Vault for secrets management
-   GitHub Actions CI/CD with OIDC authentication
-   Docker containers
-   S3-compatible object storage for database backups

The design assumes **two servers**:

Server 1: Database host\
Server 2: Application host (API, frontend, Vault)

------------------------------------------------------------------------

# 1. High-Level Architecture

                         Internet
                             │
                      Reverse Proxy
                             │
                   ┌─────────────────┐
                   │ Application Host│
                   │                 │
                   │ frontend        │
                   │ api             │
                   │ vault           │
                   └───────┬─────────┘
                           │ private network
                           │
                   ┌───────▼────────┐
                   │ Database Host  │
                   │ postgres       │
                   └────────────────┘

Security goals:

-   database isolated from internet
-   dynamic secrets via Vault
-   no static secrets in GitHub
-   automated encrypted backups

------------------------------------------------------------------------

# 2. Container Layout

## Application Server Containers

-   reverse proxy
-   frontend
-   API
-   Vault

## Database Server Containers

-   PostgreSQL
-   backup container

------------------------------------------------------------------------

# 3. Docker Network Segmentation

Example docker-compose networks:

``` yaml
networks:
  public:
  backend:
    internal: true
```

Example service configuration:

``` yaml
services:
  api:
    networks:
      - backend

  vault:
    networks:
      - backend

  postgres:
    networks:
      - backend
```

`internal: true` prevents external access.

------------------------------------------------------------------------

# 4. Vault Authentication Model

Application containers authenticate to Vault using **AppRole**.

Startup flow:

    API container starts
            │
            │ authenticate to Vault
            ▼
    Vault returns token
            │
            ▼
    retrieve database credentials
            │
            ▼
    connect to Postgres

Enable AppRole:

    vault auth enable approle

Create role:

    vault write auth/approle/role/api \
      token_policies="api-policy"

------------------------------------------------------------------------

# 5. Dynamic PostgreSQL Credentials

Vault generates temporary database users.

Enable database secrets engine:

    vault secrets enable database

Configure connection:

    vault write database/config/postgres \
    plugin_name=postgresql-database-plugin \
    allowed_roles="app-role" \
    connection_url="postgresql://{{username}}:{{password}}@postgres:5432/appdb"

Define role:

    vault write database/roles/app-role \
    db_name=postgres \
    creation_statements="
    CREATE ROLE \"{{name}}\" LOGIN PASSWORD '{{password}}'
    VALID UNTIL '{{expiration}}';
    GRANT app_user TO \"{{name}}\";" \
    default_ttl="1h"

Vault now creates **temporary DB users**.

------------------------------------------------------------------------

# 6. GitHub Actions OIDC Authentication

Avoid storing secrets in GitHub.

Use **OIDC authentication**.

Workflow authentication flow:

    GitHub Action
         │
    OIDC token
         ▼
    Vault JWT auth
         │
         ▼
    temporary Vault token

Enable Vault JWT auth:

    vault auth enable jwt

Configure GitHub provider:

    vault write auth/jwt/config \
    oidc_discovery_url="https://token.actions.githubusercontent.com" \
    bound_issuer="https://token.actions.githubusercontent.com"

Create role:

    vault write auth/jwt/role/github-deploy \
    role_type="jwt" \
    bound_subject="repo:ORG/REPO:ref:refs/heads/main" \
    user_claim="sub" \
    policies="deploy-policy" \
    ttl="15m"

------------------------------------------------------------------------

# 7. Example GitHub Actions Workflow

``` yaml
permissions:
  id-token: write
  contents: read

jobs:
  deploy:
    runs-on: ubuntu-latest

    steps:
      - uses: actions/checkout@v4

      - name: Login to Vault
        run: |
          TOKEN=$(curl -s \
          -X POST \
          -d '{"role":"github-deploy","jwt":"${ACTIONS_ID_TOKEN_REQUEST_TOKEN}"}' \
          $VAULT_ADDR/v1/auth/jwt/login | jq -r '.auth.client_token')

          echo "VAULT_TOKEN=$TOKEN" >> $GITHUB_ENV
```

------------------------------------------------------------------------

# 8. Database Backup Strategy

Backups are performed using **pg_dump** and stored in an **S3-compatible
object storage**.

Backup goals:

-   encrypted backups
-   automated daily backups
-   lifecycle retention

------------------------------------------------------------------------

# 9. Backup Container

Example backup container in docker-compose:

``` yaml
services:

  pgbackup:
    image: postgres:16
    volumes:
      - ./backups:/backups
    environment:
      POSTGRES_HOST: postgres
    networks:
      - backend
```

------------------------------------------------------------------------

# 10. Backup Script

Example backup script:

``` bash
#!/bin/bash

TIMESTAMP=$(date +%Y%m%d_%H%M%S)
BACKUP_FILE="/tmp/db_$TIMESTAMP.sql"

pg_dump -h postgres -U backup_user appdb > $BACKUP_FILE

gzip $BACKUP_FILE

aws s3 cp $BACKUP_FILE.gz s3://saas-db-backups/
```

------------------------------------------------------------------------

# 11. S3 Credentials via Vault

Vault can generate temporary credentials for S3 access.

Example policy:

    path "aws/creds/backup-role" {
      capabilities = ["read"]
    }

Backup container workflow:

    backup job starts
          │
    request S3 credentials from Vault
          │
    upload backup
          │
    credentials expire

------------------------------------------------------------------------

# 12. Backup Encryption

Example:

    pg_dump appdb | gzip | gpg --symmetric --cipher-algo AES256 > backup.sql.gz.gpg

Upload encrypted backups to object storage.

------------------------------------------------------------------------

# 13. Backup Retention Policy

Example:

Daily backups: 14 days\
Weekly backups: 8 weeks\
Monthly backups: 12 months

Lifecycle rules in object storage enforce deletion.

------------------------------------------------------------------------

# 14. Restore Procedure

    aws s3 cp s3://saas-db-backups/backup.sql.gz .

    gunzip backup.sql.gz

    psql -h postgres -U admin appdb < backup.sql

------------------------------------------------------------------------

# 15. Monitoring

Recommended stack:

-   Prometheus
-   Grafana

Monitor:

-   PostgreSQL connections
-   backup job success
-   Vault authentication
-   disk space usage

------------------------------------------------------------------------

# 16. Security Checklist

  Area         Recommendation
  ------------ ---------------------------
  Secrets      Vault dynamic credentials
  CI/CD        GitHub OIDC
  Database     private network only
  Containers   run as non-root
  Backups      encrypted S3 storage
  Monitoring   centralized metrics
  TLS          everywhere

------------------------------------------------------------------------

# 17. Final Architecture

                         GitHub Actions
                               │
                               │ OIDC
                               ▼
                            Vault
                               │
                 ┌─────────────┴─────────────┐
                 │                           │
       dynamic DB credentials          S3 credentials
                 │                           │
                 ▼                           ▼
             API containers            Backup container
                 │                           │
                 ▼                           ▼
               PostgreSQL             S3 Object Storage

This architecture provides:

-   strong isolation
-   dynamic credentials
-   secure CI/CD
-   automated encrypted backups
