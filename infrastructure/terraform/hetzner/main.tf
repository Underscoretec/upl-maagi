# MAAGI Production Infrastructure - Hetzner Cloud (2-Server Architecture)
#
# Provisions:
#   - Server 1 (DB):  PostgreSQL + automated backups to S3
#   - Server 2 (App): API + Frontend + Traefik + Redis + NATS + Vault + Observability
#   - S3 Buckets:     Hetzner Object Storage (documents, files, backups)
#
# Uses: https://github.com/sprantic/terraform-hcloud-tailscale-server

terraform {
  required_version = ">= 1.5.0"

  required_providers {
    hcloud = {
      source  = "hetznercloud/hcloud"
      version = "~> 1.45"
    }
    tailscale = {
      source  = "tailscale/tailscale"
      version = "~> 0.17"
    }
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
  }
}

provider "hcloud" {
  token = var.hcloud_token
}

# Required by the sprantic/terraform-hcloud-tailscale-server module
provider "tailscale" {
  api_key = var.tailscale_api_key
  tailnet = var.tailscale_tailnet
}

# IMPORTANT: This is NOT AWS. The hashicorp/aws provider is used solely as a
# generic S3 client to manage Hetzner Object Storage buckets. All traffic goes
# to Hetzner's S3-compatible endpoint — nothing touches AWS.
provider "aws" {
  region     = var.s3_region
  access_key = var.s3_access_key
  secret_key = var.s3_secret_key

  endpoints {
    s3 = var.s3_endpoint  # e.g. https://fsn1.your-objectstorage.com (Hetzner)
  }

  # Disable all AWS-specific checks — we are talking to Hetzner, not AWS
  skip_credentials_validation = true
  skip_metadata_api_check     = true
  skip_region_validation      = true
  skip_requesting_account_id  = true
}

# -----------------------------------------------------------------------------
# S3 Buckets on Hetzner Object Storage
#
# These use the aws_s3_bucket resource type because Hetzner Object Storage is
# S3-compatible. The provider above routes all calls to Hetzner's endpoint.
# No data goes to or through AWS.
# -----------------------------------------------------------------------------

resource "aws_s3_bucket" "documents" {
  bucket        = "${var.project_name}-documents"
  force_destroy = false
}

resource "aws_s3_bucket" "files" {
  bucket        = "${var.project_name}-files"
  force_destroy = false
}

resource "aws_s3_bucket" "backups" {
  bucket        = "${var.project_name}-db-backups"
  force_destroy = false
}

# Note: Hetzner Object Storage does not support S3 lifecycle configurations.
# Backup retention is handled by the backup container's BACKUP_KEEP_DAYS setting.

# -----------------------------------------------------------------------------
# Private Network (connects DB and App servers)
# -----------------------------------------------------------------------------

resource "hcloud_network" "maagi" {
  name     = "${var.project_name}-network"
  ip_range = var.network_ip_range
}

resource "hcloud_network_subnet" "maagi" {
  network_id   = hcloud_network.maagi.id
  type         = "cloud"
  network_zone = var.network_zone
  ip_range     = var.subnet_ip_range
}

# -----------------------------------------------------------------------------
# SSH Key
#
# The SSH key must already exist in Hetzner Cloud. The module looks it up by
# name via a data source at plan time.
# Create one if needed: hcloud ssh-key create --name <name> --public-key-from-file ~/.ssh/id_ed25519.pub
# Then set ssh_key_name in terraform.tfvars to match.
# -----------------------------------------------------------------------------

# -----------------------------------------------------------------------------
# Firewalls (Hetzner Cloud level — applied before traffic reaches the server)
#
# The sprantic/terraform-hcloud-tailscale-server module creates a firewall per
# server that only allows ICMP, Tailscale UDP, and outbound TCP. It does NOT
# open any inbound TCP ports (not even SSH — it assumes Tailscale-only access).
#
# For production we need ports 80/443 on the App server (Let's Encrypt + HTTPS)
# and port 5432 on the DB server (private network access from App server).
#
# We add rules to the module-created firewalls after provisioning by looking
# them up by their known names: <server_name>-firewall.
# -----------------------------------------------------------------------------

# Look up the module-created firewalls by name
data "hcloud_firewall" "db" {
  name       = "${var.project_name}-db-firewall"
  depends_on = [module.db_server]
}

data "hcloud_firewall" "app" {
  name       = "${var.project_name}-app-firewall"
  depends_on = [module.app_server]
}

# Add HTTP + HTTPS inbound rules to the App server firewall
# These are needed for Let's Encrypt ACME HTTP-01 challenge and Traefik TLS
resource "hcloud_firewall" "app_web" {
  name = "${var.project_name}-app-web-firewall"

  # HTTP — Let's Encrypt ACME challenge + redirect to HTTPS
  rule {
    direction  = "in"
    protocol   = "tcp"
    port       = "80"
    source_ips = ["0.0.0.0/0", "::/0"]
  }

  # HTTPS — Traefik TLS termination
  rule {
    direction  = "in"
    protocol   = "tcp"
    port       = "443"
    source_ips = ["0.0.0.0/0", "::/0"]
  }
}

# Attach the web firewall to the App server (additive — module firewall stays)
resource "hcloud_firewall_attachment" "app_web" {
  firewall_id = hcloud_firewall.app_web.id
  server_ids  = [data.hcloud_server.app.id]
}

# Add Vault API inbound rule to the App server firewall (DB server only, for Vault Agent)
resource "hcloud_firewall" "app_vault" {
  name = "${var.project_name}-app-vault-firewall"

  # Vault API — only from DB server private IP (for Vault Agent)
  rule {
    direction  = "in"
    protocol   = "tcp"
    port       = "8200"
    source_ips = ["${var.db_private_ip}/32"]
  }
}

# Attach the Vault firewall to the App server
resource "hcloud_firewall_attachment" "app_vault" {
  firewall_id = hcloud_firewall.app_vault.id
  server_ids  = [data.hcloud_server.app.id]
}

# Add PostgreSQL inbound rule to the DB server firewall (private network only)
resource "hcloud_firewall" "db_postgres" {
  name = "${var.project_name}-db-postgres-firewall"

  # PostgreSQL — only from private network subnet
  rule {
    direction  = "in"
    protocol   = "tcp"
    port       = "5432"
    source_ips = [var.subnet_ip_range]
  }
}

# Attach the PostgreSQL firewall to the DB server
resource "hcloud_firewall_attachment" "db_postgres" {
  firewall_id = hcloud_firewall.db_postgres.id
  server_ids  = [data.hcloud_server.db.id]
}

# -----------------------------------------------------------------------------
# Server 1: Database Server
# -----------------------------------------------------------------------------

module "db_server" {
  source = "git::https://github.com/sprantic/terraform-hcloud-tailscale-server.git?ref=main"

  server_name        = "${var.project_name}-db"
  image              = var.server_image
  server_type        = var.db_server_type
  location           = var.location
  ssh_keys           = [var.ssh_key_name]
  username           = var.ssh_username
  tailscale_api_key  = var.tailscale_api_key
  tailscale_tailnet  = var.tailscale_tailnet

  docker_compose_project_name = "maagi-db"
  docker_compose_yaml         = templatefile("${path.module}/templates/docker-compose-db.yml.tpl", {
    postgres_version    = var.postgres_version
    db_name             = var.db_name
    db_user             = var.db_user
    db_password         = var.db_password
    db_app_user         = var.db_app_user
    db_app_password     = var.db_app_password
    s3_endpoint         = var.s3_endpoint
    s3_region           = var.s3_region
    s3_access_key       = var.s3_access_key
    s3_secret_key       = var.s3_secret_key
    s3_backup_bucket    = aws_s3_bucket.backups.bucket
    backup_schedule     = var.backup_schedule
    backup_retention    = var.backup_retention_days
  })

  runcmd = <<-EOT
    # Configure firewall: allow PostgreSQL only from private network
    ufw default deny incoming
    ufw allow ssh
    ufw allow 41641/udp  # Tailscale
    ufw allow from ${var.subnet_ip_range} to any port 5432
    ufw --force enable
  EOT
}

# Attach DB server to private network
resource "hcloud_server_network" "db" {
  server_id  = module.db_server.ip_address != "" ? data.hcloud_server.db.id : 0
  network_id = hcloud_network.maagi.id
  ip         = var.db_private_ip
}

data "hcloud_server" "db" {
  name = "${var.project_name}-db"

  depends_on = [module.db_server]
}

# -----------------------------------------------------------------------------
# Server 2: Application Server
# -----------------------------------------------------------------------------

module "app_server" {
  source = "git::https://github.com/sprantic/terraform-hcloud-tailscale-server.git?ref=main"

  server_name        = "${var.project_name}-app"
  image              = var.server_image
  server_type        = var.app_server_type
  location           = var.location
  ssh_keys           = [var.ssh_key_name]
  username           = var.ssh_username
  tailscale_api_key  = var.tailscale_api_key
  tailscale_tailnet  = var.tailscale_tailnet

  docker_compose_project_name = "maagi-app"
  docker_compose_yaml         = ""  # App compose is deployed via CI/CD with secrets

  runcmd = <<-EOT
    # Configure firewall: allow HTTP/HTTPS from internet
    ufw default deny incoming
    ufw allow ssh
    ufw allow 41641/udp  # Tailscale
    ufw allow 80/tcp     # HTTP (redirect to HTTPS)
    ufw allow 443/tcp    # HTTPS (Traefik TLS)
    ufw --force enable

    # Pre-create app directories
    mkdir -p /opt/maagi/{logs,configs/deployment/traefik/dynamic,configs/events,monitoring/grafana/{dashboards,provisioning},monitoring/otel-collector,scripts}
    chown -R ${var.ssh_username}:${var.ssh_username} /opt/maagi
  EOT
}

# Attach App server to private network
resource "hcloud_server_network" "app" {
  server_id  = module.app_server.ip_address != "" ? data.hcloud_server.app.id : 0
  network_id = hcloud_network.maagi.id
  ip         = var.app_private_ip
}

data "hcloud_server" "app" {
  name = "${var.project_name}-app"

  depends_on = [module.app_server]
}
