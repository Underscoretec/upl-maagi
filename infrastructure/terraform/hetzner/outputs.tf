output "db_server_public_ip" {
  description = "Public IPv4 address of the DB server"
  value       = module.db_server.ip_address
}

output "app_server_public_ip" {
  description = "Public IPv4 address of the App server"
  value       = module.app_server.ip_address
}

output "db_server_private_ip" {
  description = "Private network IP of the DB server"
  value       = var.db_private_ip
}

output "app_server_private_ip" {
  description = "Private network IP of the App server"
  value       = var.app_private_ip
}

output "network_id" {
  description = "Hetzner private network ID"
  value       = hcloud_network.maagi.id
}

output "db_server_name" {
  description = "Name of the DB server in Hetzner"
  value       = "${var.project_name}-db"
}

output "app_server_name" {
  description = "Name of the App server in Hetzner"
  value       = "${var.project_name}-app"
}

# Hetzner Object Storage buckets

output "s3_bucket_documents" {
  description = "Hetzner Object Storage bucket for documents"
  value       = aws_s3_bucket.documents.bucket
}

output "s3_bucket_files" {
  description = "Hetzner Object Storage bucket for files"
  value       = aws_s3_bucket.files.bucket
}

output "s3_bucket_backups" {
  description = "Hetzner Object Storage bucket for DB backups"
  value       = aws_s3_bucket.backups.bucket
}

output "s3_endpoint" {
  description = "Hetzner Object Storage endpoint"
  value       = var.s3_endpoint
}
