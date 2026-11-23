# -----------------------------------------------------------------------------
# REQUIRED PARAMETERS
# -----------------------------------------------------------------------------

variable "hcloud_token" {
  description = "Hetzner Cloud API token"
  type        = string
  sensitive   = true
}

variable "ssh_key_name" {
  description = "Name of an existing SSH key in Hetzner Cloud (must already exist — the module looks it up by name)"
  type        = string
}

variable "tailscale_api_key" {
  description = "Tailscale API key for device management"
  type        = string
  sensitive   = true
}

variable "tailscale_tailnet" {
  description = "Tailscale tailnet name (e.g., 'example.com')"
  type        = string
}

variable "db_password" {
  description = "PostgreSQL superuser (maagi_user) password"
  type        = string
  sensitive   = true
}

variable "db_app_password" {
  description = "PostgreSQL RLS application role (maagi_app) password"
  type        = string
  sensitive   = true
}

variable "s3_access_key" {
  description = "Hetzner Object Storage access key (from Hetzner Cloud Console)"
  type        = string
  sensitive   = true
}

variable "s3_secret_key" {
  description = "Hetzner Object Storage secret key (from Hetzner Cloud Console)"
  type        = string
  sensitive   = true
}

variable "s3_endpoint" {
  description = "Hetzner Object Storage endpoint (e.g., https://fsn1.your-objectstorage.com)"
  type        = string
}

variable "s3_region" {
  description = "Hetzner Object Storage region (matches your Hetzner location, e.g., fsn1)"
  type        = string
  default     = "fsn1"
}

# -----------------------------------------------------------------------------
# OPTIONAL PARAMETERS
# -----------------------------------------------------------------------------

variable "project_name" {
  description = "Project name prefix for all resources"
  type        = string
  default     = "maagi"
}

variable "location" {
  description = "Hetzner Cloud location (fsn1, nbg1, hel1)"
  type        = string
  default     = "fsn1"
}

variable "server_image" {
  description = "Server OS image"
  type        = string
  default     = "ubuntu-24.04"
}

variable "db_server_type" {
  description = "Hetzner server type for DB server (2 vCPU / 4 GB recommended)"
  type        = string
  default     = "cx22"
}

variable "app_server_type" {
  description = "Hetzner server type for App server (4 vCPU / 8 GB recommended)"
  type        = string
  default     = "cx32"
}

variable "ssh_username" {
  description = "Non-root username created on servers"
  type        = string
  default     = "sprantic"
}

# Database

variable "postgres_version" {
  description = "PostgreSQL Docker image version"
  type        = string
  default     = "17-alpine"
}

variable "db_name" {
  description = "PostgreSQL database name"
  type        = string
  default     = "maagi_db"
}

variable "db_user" {
  description = "PostgreSQL superuser name"
  type        = string
  default     = "maagi_user"
}

variable "db_app_user" {
  description = "PostgreSQL RLS application role name"
  type        = string
  default     = "maagi_app"
}

# Networking

variable "network_ip_range" {
  description = "IP range for the Hetzner private network"
  type        = string
  default     = "10.0.0.0/16"
}

variable "subnet_ip_range" {
  description = "Subnet IP range within the private network"
  type        = string
  default     = "10.0.1.0/24"
}

variable "network_zone" {
  description = "Hetzner network zone (eu-central, us-east)"
  type        = string
  default     = "eu-central"
}

variable "db_private_ip" {
  description = "Private network IP for the DB server"
  type        = string
  default     = "10.0.1.2"
}

variable "app_private_ip" {
  description = "Private network IP for the App server"
  type        = string
  default     = "10.0.1.3"
}

# Backups

variable "backup_schedule" {
  description = "Cron schedule for automated DB backups (default: daily at 02:00 UTC)"
  type        = string
  default     = "0 2 * * *"
}

variable "backup_retention_days" {
  description = "Number of days to retain DB backups in Hetzner Object Storage"
  type        = number
  default     = 30
}
