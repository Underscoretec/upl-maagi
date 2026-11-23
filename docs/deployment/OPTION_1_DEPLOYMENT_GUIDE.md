# MAAGI Option 1 Deployment Guide
## Docker Compose on Single VPS

This guide provides step-by-step instructions for deploying MAAGI using Option 1: Docker Compose on a single VPS. This is the recommended approach for MVP launches and small to medium-scale deployments.

## Table of Contents

1. [Prerequisites](#prerequisites)
2. [VPS Setup](#vps-setup)
3. [GitHub Repository Configuration](#github-repository-configuration)
4. [Domain and DNS Configuration](#domain-and-dns-configuration)
5. [SSL Certificate Setup](#ssl-certificate-setup)
6. [First Deployment](#first-deployment)
7. [Monitoring and Maintenance](#monitoring-and-maintenance)
8. [Troubleshooting](#troubleshooting)

## Prerequisites

### VPS Requirements
- **Operating System**: Ubuntu 22.04 LTS (recommended)
- **CPU**: 4 vCPUs minimum (8 recommended for production)
- **RAM**: 8GB minimum (16GB recommended for production)
- **Storage**: 100GB SSD minimum
- **Network**: Public IPv4 address with unrestricted outbound access

### Recommended VPS Providers
- **Hetzner Cloud**: CX41 (€16/month) - Best value for money
- **DigitalOcean**: Droplet 8GB (€48/month) - Better ecosystem
- **Vultr**: High Performance 8GB (€32/month) - Good alternative

### Local Requirements
- Git access to the MAAGI repository
- GitHub account with repository access
- Domain name (for production deployment)

## VPS Setup

### 1. Initial Server Setup

```bash
# Connect to your VPS
ssh root@your-vps-ip

# Create a new user (replace 'deploy' with your preferred username)
adduser deploy
usermod -aG sudo deploy

# Copy SSH keys to new user
rsync --archive --chown=deploy:deploy ~/.ssh /home/deploy

# Switch to the new user
su - deploy
```

### 2. Run the Automated Setup Script

```bash
# Download and run the VPS setup script
curl -fsSL https://raw.githubusercontent.com/your-org/maagi/main/scripts/vps-setup.sh -o vps-setup.sh
chmod +x vps-setup.sh

# Run with your domain name (optional)
./vps-setup.sh --domain yourdomain.com

# Or run without domain for IP-only access
./vps-setup.sh
```

The setup script will:
- Install Docker and Docker Compose
- Configure UFW firewall
- Install required packages
- Set up fail2ban for security
- Create application directories
- Configure system optimizations
- Set up monitoring and backup scripts
- Create environment templates

### 3. Manual Setup (Alternative)

If you prefer manual setup, follow these steps:

```bash
# Update system
sudo apt update && sudo apt upgrade -y

# Install Docker
curl -fsSL https://get.docker.com -o get-docker.sh
sh get-docker.sh
sudo usermod -aG docker $USER

# Install Docker Compose
sudo curl -L "https://github.com/docker/compose/releases/latest/download/docker-compose-$(uname -s)-$(uname -m)" -o /usr/local/bin/docker-compose
sudo chmod +x /usr/local/bin/docker-compose

# Configure firewall
sudo ufw enable
sudo ufw allow ssh
sudo ufw allow http
sudo ufw allow https

# Create application directory
sudo mkdir -p /opt/maagi
sudo chown $USER:$USER /opt/maagi
```

## GitHub Repository Configuration

### 1. Fork or Access the Repository

Ensure you have access to the MAAGI repository and the necessary permissions to configure GitHub Actions.

### 2. Configure GitHub Secrets

Go to your repository settings → Secrets and variables → Actions, and add the following secrets:

#### Required Secrets

```bash
# VPS Connection
VPS_HOST=your.vps.ip.address
VPS_USER=deploy
VPS_SSH_KEY=your_private_ssh_key_content

# Database Configuration
DB_PASSWORD=your_secure_database_password
REDIS_PASSWORD=your_secure_redis_password
JWT_SECRET=your_jwt_secret_minimum_32_characters
GRAFANA_ADMIN_PASSWORD=your_grafana_password

# Application Configuration
CORS_ORIGINS=https://yourdomain.com,https://www.yourdomain.com
```

#### Optional Secrets

```bash
# Notifications
SLACK_WEBHOOK=https://hooks.slack.com/services/your/slack/webhook

# External Services
SENTRY_DSN=your_sentry_dsn
```

### 3. SSH Key Setup

Generate an SSH key pair for GitHub Actions:

```bash
# On your local machine
ssh-keygen -t rsa -b 4096 -C "github-actions@yourdomain.com" -f github-actions-key

# Add the public key to your VPS
ssh-copy-id -i github-actions-key.pub deploy@your-vps-ip

# Add the private key content to GitHub Secrets as VPS_SSH_KEY
cat github-actions-key
```

## Domain and DNS Configuration

### 1. DNS Records

Configure the following DNS records:

```
Type: A
Name: @
Value: your.vps.ip.address
TTL: 300

Type: A
Name: www
Value: your.vps.ip.address
TTL: 300

Type: CNAME
Name: api
Value: yourdomain.com
TTL: 300
```

### 2. Update Environment Configuration

```bash
# Connect to your VPS
ssh deploy@your-vps-ip

# Copy and edit environment file
cd /opt/maagi
cp .env.production.example .env.production
nano .env.production
```

Update the following values in `.env.production`:

```env
# Update with your actual values
DB_PASSWORD=your_actual_db_password
REDIS_PASSWORD=your_actual_redis_password
JWT_SECRET=your_actual_jwt_secret_32_chars_min
CORS_ORIGINS=https://yourdomain.com,https://www.yourdomain.com
GRAFANA_ADMIN_PASSWORD=your_actual_grafana_password
```

## SSL Certificate Setup

### 1. Automatic SSL with Let's Encrypt

If you ran the setup script with a domain, SSL should already be configured. If not:

```bash
# Install Certbot
sudo apt install certbot python3-certbot-nginx

# Stop any running services
sudo systemctl stop nginx

# Generate certificate
sudo certbot certonly --standalone -d yourdomain.com -d www.yourdomain.com

# Set up auto-renewal
(crontab -l 2>/dev/null; echo "0 12 * * * /usr/bin/certbot renew --quiet") | crontab -
```

### 2. Manual SSL Certificate

If you have your own SSL certificates:

```bash
# Copy certificates to the VPS
scp your-certificate.crt deploy@your-vps-ip:/opt/maagi/ssl/
scp your-private-key.key deploy@your-vps-ip:/opt/maagi/ssl/
scp your-ca-bundle.crt deploy@your-vps-ip:/opt/maagi/ssl/

# Set proper permissions
chmod 600 /opt/maagi/ssl/*
```

## First Deployment

### 1. Push Code to Trigger Deployment

```bash
# Make a commit to the main branch
git commit --allow-empty -m "Deploy to production"
git push origin main
```

### 2. Monitor Deployment

1. Go to your GitHub repository → Actions
2. Watch the deployment workflow progress
3. Check each step for any errors

### 3. Manual Deployment (if needed)

If automatic deployment fails, you can deploy manually:

```bash
# Connect to VPS
ssh deploy@your-vps-ip
cd /opt/maagi

# Login to GitHub Container Registry
echo $GITHUB_TOKEN | docker login ghcr.io -u your-github-username --password-stdin

# Pull and start services
docker-compose -f docker-compose.yml pull
docker-compose -f docker-compose.yml up -d

# Check status
docker-compose ps
```

### 4. Verify Deployment

```bash
# Run health check
./scripts/health-check.sh

# Check individual services
curl -f http://localhost:8080/api/v1/health
curl -f http://localhost/health

# Check logs
docker-compose logs -f maagi-api
docker-compose logs -f maagi-frontend
```

## Monitoring and Maintenance

### 1. Access Monitoring Dashboards

#### Grafana Dashboard
- URL: `http://your-vps-ip:3001`
- Username: `admin`
- Password: `your_grafana_password`

#### Prometheus Metrics
- URL: `http://your-vps-ip:9090`

### 2. Set Up Automated Monitoring

```bash
# Set up cron jobs for monitoring
crontab -e

# Add these lines:
# Health check every 5 minutes
*/5 * * * * /opt/maagi/scripts/health-check.sh --quick >> /opt/maagi/logs/health.log 2>&1

# Full monitoring check every 15 minutes
*/15 * * * * /opt/maagi/scripts/monitor-alerts.sh >> /opt/maagi/logs/monitoring.log 2>&1

# Daily backup at 2 AM
0 2 * * * /opt/maagi/scripts/backup.sh >> /opt/maagi/logs/backup.log 2>&1
```

### 3. Log Management

```bash
# View recent logs
docker-compose logs -f --tail=100 maagi-api

# Check log rotation
sudo cat /etc/logrotate.d/maagi

# Manual log cleanup
find /opt/maagi/logs -name "*.log" -mtime +14 -delete
```

### 4. Backup Verification

```bash
# Check backup status
ls -la /opt/maagi/backups/

# Test backup restore (on a test database)
gunzip -c /opt/maagi/backups/latest_backup.sql.gz | docker exec -i maagi-postgres psql -U maagi_user -d test_db
```

## Troubleshooting

### Common Issues

#### 1. Services Not Starting

```bash
# Check Docker status
sudo systemctl status docker

# Check container logs
docker-compose logs maagi-api
docker-compose logs maagi-postgres

# Restart services
docker-compose down
docker-compose up -d
```

#### 2. Database Connection Issues

```bash
# Check PostgreSQL logs
docker-compose logs maagi-postgres

# Verify database credentials
docker exec -it maagi-postgres psql -U maagi_user -d maagi_db

# Reset database password
docker exec -it maagi-postgres psql -U postgres -c "ALTER USER maagi_user PASSWORD 'new_password';"
```

#### 3. SSL Certificate Issues

```bash
# Check certificate status
sudo certbot certificates

# Renew certificate manually
sudo certbot renew --force-renewal

# Check certificate files
ls -la /opt/maagi/ssl/
```

#### 4. High Resource Usage

```bash
# Check system resources
htop
df -h
free -m

# Check Docker resource usage
docker stats

# Restart resource-heavy containers
docker-compose restart maagi-api
```

#### 5. Network Issues

```bash
# Check firewall status
sudo ufw status

# Check open ports
netstat -tlnp

# Test external connectivity
curl -I https://yourdomain.com
```

### Health Check Commands

```bash
# Quick health check
./scripts/health-check.sh --quick

# Full health check
./scripts/health-check.sh

# API-only check
./scripts/health-check.sh --api-only

# Test alerts
./scripts/monitor-alerts.sh --test
```

### Emergency Procedures

#### 1. Service Recovery

```bash
# Emergency restart all services
cd /opt/maagi
docker-compose down
docker-compose up -d

# Rollback to previous version
docker-compose down
docker pull ghcr.io/your-org/maagi/backend:previous
docker pull ghcr.io/your-org/maagi/frontend:previous
docker-compose up -d
```

#### 2. Database Recovery

```bash
# Restore from backup
gunzip -c /opt/maagi/backups/backup_YYYYMMDD_HHMMSS.sql.gz | docker exec -i maagi-postgres psql -U maagi_user -d maagi_db

# Emergency database restart
docker-compose restart maagi-postgres
```

### Performance Optimization

#### 1. Database Optimization

```sql
-- Connect to database
docker exec -it maagi-postgres psql -U maagi_user -d maagi_db

-- Check slow queries
SELECT query, mean_time, calls, total_time
FROM pg_stat_statements
ORDER BY mean_time DESC
LIMIT 10;

-- Analyze database performance
ANALYZE;
VACUUM;
```

#### 2. Application Optimization

```bash
# Monitor API response times
curl -w "@curl-format.txt" -o /dev/null -s http://localhost:8080/api/v1/health

# Check memory usage
docker stats maagi-api

# Scale services if needed (requires modification to docker-compose.yml)
docker-compose up -d --scale maagi-api=2
```

## Security Considerations

### 1. Regular Security Updates

```bash
# Update system packages
sudo apt update && sudo apt upgrade -y

# Update Docker images
docker-compose pull
docker-compose up -d

# Check for security vulnerabilities
docker scan ghcr.io/your-org/maagi/backend:latest
```

### 2. Access Control

```bash
# Review firewall rules
sudo ufw status numbered

# Check fail2ban status
sudo fail2ban-client status

# Review SSH access logs
sudo tail -f /var/log/auth.log
```

### 3. Backup Security

```bash
# Encrypt backups (optional)
gpg --symmetric --cipher-algo AES256 /opt/maagi/backups/latest_backup.sql.gz

# Test backup integrity
gunzip -t /opt/maagi/backups/*.sql.gz
```

## Support and Maintenance Schedule

### Daily Tasks (Automated)
- Health checks every 5 minutes
- Monitoring alerts every 15 minutes
- Daily backups at 2 AM
- Log rotation

### Weekly Tasks (Manual)
- Review monitoring dashboards
- Check backup integrity
- Review error logs
- Security updates

### Monthly Tasks (Manual)
- Full system update
- SSL certificate renewal check
- Performance review
- Backup cleanup

## Additional Resources

- [MAAGI API Documentation](../api/README.md)
- [Frontend Documentation](../frontend/README.md)
- [Monitoring Guide](../monitoring/README.md)
- [Security Best Practices](../security/README.md)

## Getting Help

If you encounter issues:

1. Check the troubleshooting section above
2. Review the logs: `docker-compose logs -f`
3. Run health checks: `./scripts/health-check.sh`
4. Check the GitHub Issues page
5. Contact the development team

---

**Document Version**: 1.0
**Last Updated**: January 2025
**Next Review**: February 2025