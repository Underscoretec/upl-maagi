#!/bin/bash

# MAAGI VPS Setup Script for Option 1 Deployment
# This script sets up a fresh VPS for MAAGI deployment using Docker Compose

set -e  # Exit on any error

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Logging functions
log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

log_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Check if running as root
if [[ $EUID -eq 0 ]]; then
   log_error "This script should not be run as root. Please run as a regular user with sudo privileges."
   exit 1
fi

# Function to check if command exists
command_exists() {
    command -v "$1" >/dev/null 2>&1
}

# Function to install Docker
install_docker() {
    log_info "Installing Docker..."

    # Update package index
    sudo apt-get update

    # Install packages to allow apt to use a repository over HTTPS
    sudo apt-get install -y \
        ca-certificates \
        curl \
        gnupg \
        lsb-release

    # Add Docker's official GPG key
    sudo mkdir -p /etc/apt/keyrings
    curl -fsSL https://download.docker.com/linux/ubuntu/gpg | sudo gpg --dearmor -o /etc/apt/keyrings/docker.gpg

    # Set up the repository
    echo \
      "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.gpg] https://download.docker.com/linux/ubuntu \
      $(lsb_release -cs) stable" | sudo tee /etc/apt/sources.list.d/docker.list > /dev/null

    # Update package index again
    sudo apt-get update

    # Install Docker Engine
    sudo apt-get install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin

    # Add current user to docker group
    sudo usermod -aG docker $USER

    log_success "Docker installed successfully"
}

# Function to install Docker Compose (standalone)
install_docker_compose() {
    log_info "Installing Docker Compose..."

    # Download Docker Compose
    DOCKER_COMPOSE_VERSION="v2.24.0"
    sudo curl -L "https://github.com/docker/compose/releases/download/${DOCKER_COMPOSE_VERSION}/docker-compose-$(uname -s)-$(uname -m)" -o /usr/local/bin/docker-compose

    # Apply executable permissions
    sudo chmod +x /usr/local/bin/docker-compose

    log_success "Docker Compose installed successfully"
}

# Function to configure firewall
configure_firewall() {
    log_info "Configuring UFW firewall..."

    # Enable UFW
    sudo ufw --force enable

    # Set default policies
    sudo ufw default deny incoming
    sudo ufw default allow outgoing

    # Allow SSH (be careful not to lock yourself out)
    sudo ufw allow ssh
    sudo ufw allow 22/tcp

    # Allow HTTP and HTTPS
    sudo ufw allow 80/tcp
    sudo ufw allow 443/tcp

    # Deny direct access to database ports (they should only be accessible via Docker internal network)
    sudo ufw deny 5432/tcp  # PostgreSQL
    sudo ufw deny 6379/tcp  # Redis
    sudo ufw deny 4222/tcp  # NATS

    # Allow monitoring ports only from localhost
    sudo ufw allow from 127.0.0.1 to any port 9090  # Prometheus
    sudo ufw allow from 127.0.0.1 to any port 3001  # Grafana

    log_success "Firewall configured successfully"
}

# Function to optimize system settings
optimize_system() {
    log_info "Optimizing system settings..."

    # Increase file limits
    cat << EOF | sudo tee -a /etc/security/limits.conf
* soft nofile 65536
* hard nofile 65536
root soft nofile 65536
root hard nofile 65536
EOF

    # Optimize kernel parameters
    cat << EOF | sudo tee -a /etc/sysctl.conf
# Network optimizations
net.core.rmem_max = 134217728
net.core.wmem_max = 134217728
net.ipv4.tcp_rmem = 4096 65536 134217728
net.ipv4.tcp_wmem = 4096 65536 134217728
net.core.netdev_max_backlog = 5000

# Memory management
vm.swappiness = 10
vm.dirty_ratio = 60
vm.dirty_background_ratio = 2

# File system optimizations
fs.file-max = 2097152
EOF

    # Apply sysctl settings
    sudo sysctl -p

    log_success "System optimizations applied"
}

# Function to install required packages
install_packages() {
    log_info "Installing required packages..."

    sudo apt-get update
    sudo apt-get install -y \
        curl \
        wget \
        git \
        unzip \
        htop \
        iotop \
        ntp \
        fail2ban \
        ufw \
        nginx-utils \
        jq \
        certbot \
        python3-certbot-nginx

    log_success "Required packages installed"
}

# Function to configure fail2ban
configure_fail2ban() {
    log_info "Configuring fail2ban..."

    # Create jail.local configuration
    cat << EOF | sudo tee /etc/fail2ban/jail.local
[DEFAULT]
bantime = 3600
findtime = 600
maxretry = 5

[sshd]
enabled = true
port = ssh
filter = sshd
logpath = /var/log/auth.log
maxretry = 3
bantime = 3600

[nginx-http-auth]
enabled = true
filter = nginx-http-auth
port = http,https
logpath = /var/log/nginx/error.log

[nginx-limit-req]
enabled = true
filter = nginx-limit-req
port = http,https
logpath = /var/log/nginx/error.log
maxretry = 10

[nginx-botsearch]
enabled = true
filter = nginx-botsearch
port = http,https
logpath = /var/log/nginx/access.log
maxretry = 2
EOF

    # Start and enable fail2ban
    sudo systemctl enable fail2ban
    sudo systemctl start fail2ban

    log_success "Fail2ban configured and started"
}

# Function to setup application directories
setup_directories() {
    log_info "Setting up application directories..."

    # Create main application directory
    sudo mkdir -p /opt/maagi
    sudo chown $USER:$USER /opt/maagi

    # Create subdirectories
    mkdir -p /opt/maagi/{storage,logs,backups,ssl,nginx,monitoring,database/init,scripts}

    # Set proper permissions
    chmod 755 /opt/maagi
    chmod 755 /opt/maagi/storage
    chmod 755 /opt/maagi/logs
    chmod 700 /opt/maagi/ssl
    chmod 755 /opt/maagi/backups

    log_success "Application directories created"
}

# Function to setup SSL with Let's Encrypt
setup_ssl() {
    log_info "Setting up SSL certificates..."

    if [ -z "$DOMAIN_NAME" ]; then
        log_warning "DOMAIN_NAME not set. Skipping SSL setup."
        log_warning "Run manually: sudo certbot --nginx -d yourdomain.com"
        return
    fi

    # Generate SSL certificate
    sudo certbot certonly --standalone \
        --non-interactive \
        --agree-tos \
        --email admin@$DOMAIN_NAME \
        -d $DOMAIN_NAME

    # Setup auto-renewal
    (crontab -l 2>/dev/null; echo "0 12 * * * /usr/bin/certbot renew --quiet") | crontab -

    log_success "SSL certificates configured for $DOMAIN_NAME"
}

# Function to create backup script
create_backup_script() {
    log_info "Creating backup script..."

    cat << 'EOF' > /opt/maagi/scripts/backup.sh
#!/bin/bash

# MAAGI Database Backup Script
set -e

# Configuration
BACKUP_DIR="/opt/maagi/backups"
DATE=$(date +%Y%m%d_%H%M%S)
RETENTION_DAYS=${BACKUP_RETENTION_DAYS:-7}

# Database connection details
DB_NAME=${DB_NAME:-maagi_db}
DB_USER=${DB_USERNAME:-maagi_user}
PGPASSWORD=${DB_PASSWORD}

# Create backup directory if it doesn't exist
mkdir -p $BACKUP_DIR

# Create database backup
echo "Creating database backup..."
docker exec maagi-postgres pg_dump -U $DB_USER -d $DB_NAME | gzip > $BACKUP_DIR/maagi_db_$DATE.sql.gz

# Create application data backup
echo "Creating application data backup..."
tar -czf $BACKUP_DIR/maagi_storage_$DATE.tar.gz -C /opt/maagi storage logs

# Clean up old backups
echo "Cleaning up old backups (older than $RETENTION_DAYS days)..."
find $BACKUP_DIR -name "*.sql.gz" -mtime +$RETENTION_DAYS -delete
find $BACKUP_DIR -name "*.tar.gz" -mtime +$RETENTION_DAYS -delete

echo "Backup completed successfully!"
EOF

    chmod +x /opt/maagi/scripts/backup.sh

    # Setup daily backup cron job
    (crontab -l 2>/dev/null; echo "0 2 * * * /opt/maagi/scripts/backup.sh >> /opt/maagi/logs/backup.log 2>&1") | crontab -

    log_success "Backup script created and scheduled"
}

# Function to create monitoring setup
create_monitoring_config() {
    log_info "Creating monitoring configuration..."

    # Create Prometheus configuration
    mkdir -p /opt/maagi/monitoring
    cat << EOF > /opt/maagi/monitoring/prometheus.yml
global:
  scrape_interval: 15s
  evaluation_interval: 15s

scrape_configs:
  - job_name: 'maagi-api'
    static_configs:
      - targets: ['maagi-api:8080']
    metrics_path: '/metrics'
    scrape_interval: 30s

  - job_name: 'postgres'
    static_configs:
      - targets: ['postgres:5432']
    scrape_interval: 30s

  - job_name: 'redis'
    static_configs:
      - targets: ['redis:6379']
    scrape_interval: 30s

  - job_name: 'nginx'
    static_configs:
      - targets: ['maagi-frontend:80']
    scrape_interval: 30s
EOF

    log_success "Monitoring configuration created"
}

# Function to create environment template
create_env_template() {
    log_info "Creating environment template..."

    cat << EOF > /opt/maagi/.env.production.example
# MAAGI Production Environment Configuration

# Database Configuration
DB_NAME=maagi_db
DB_USERNAME=maagi_user
DB_PASSWORD=your_secure_db_password

# Redis Configuration
REDIS_PASSWORD=your_secure_redis_password

# Application Security
JWT_SECRET=your_jwt_secret_key_min_32_chars
ENCRYPTION_KEY=your_encryption_key_32_chars

# CORS Configuration
CORS_ORIGINS=https://yourdomain.com,https://www.yourdomain.com

# Monitoring
GRAFANA_ADMIN_PASSWORD=your_grafana_admin_password

# Backup Configuration
BACKUP_RETENTION_DAYS=7

# Optional: External Services
# SENTRY_DSN=your_sentry_dsn
# SLACK_WEBHOOK=your_slack_webhook_url
EOF

    log_success "Environment template created at /opt/maagi/.env.production.example"
}

# Function to setup log rotation
setup_log_rotation() {
    log_info "Setting up log rotation..."

    cat << EOF | sudo tee /etc/logrotate.d/maagi
/opt/maagi/logs/*.log {
    daily
    missingok
    rotate 14
    compress
    delaycompress
    notifempty
    create 644 $USER $USER
    postrotate
        docker exec maagi-api killall -USR1 main 2>/dev/null || true
    endscript
}
EOF

    log_success "Log rotation configured"
}

# Main installation function
main() {
    log_info "Starting MAAGI VPS setup..."
    log_info "This script will install Docker, configure the firewall, and set up the environment for MAAGI."

    # Check Ubuntu version
    if ! grep -q "Ubuntu" /etc/os-release; then
        log_error "This script is designed for Ubuntu. Please adapt it for your distribution."
        exit 1
    fi

    # Update system
    log_info "Updating system packages..."
    sudo apt-get update && sudo apt-get upgrade -y

    # Install required packages
    install_packages

    # Install Docker if not present
    if ! command_exists docker; then
        install_docker
    else
        log_info "Docker is already installed"
    fi

    # Install Docker Compose if not present
    if ! command_exists docker-compose; then
        install_docker_compose
    else
        log_info "Docker Compose is already installed"
    fi

    # Configure firewall
    configure_firewall

    # Optimize system
    optimize_system

    # Configure fail2ban
    configure_fail2ban

    # Setup directories
    setup_directories

    # Create monitoring config
    create_monitoring_config

    # Create backup script
    create_backup_script

    # Setup log rotation
    setup_log_rotation

    # Create environment template
    create_env_template

    # Setup SSL if domain is provided
    if [ ! -z "$DOMAIN_NAME" ]; then
        setup_ssl
    fi

    log_success "MAAGI VPS setup completed successfully!"
    log_info ""
    log_info "Next steps:"
    log_info "1. Copy your environment configuration: cp /opt/maagi/.env.production.example /opt/maagi/.env.production"
    log_info "2. Edit /opt/maagi/.env.production with your actual values"
    log_info "3. Set up your GitHub repository secrets for deployment"
    log_info "4. Configure your domain name to point to this server"
    log_info "5. Run your GitHub Actions deployment workflow"
    log_info ""
    log_warning "Please log out and log back in for Docker group membership to take effect."
}

# Parse command line arguments
while [[ $# -gt 0 ]]; do
    case $1 in
        --domain)
            DOMAIN_NAME="$2"
            shift 2
            ;;
        --help)
            echo "Usage: $0 [--domain yourdomain.com]"
            echo ""
            echo "Options:"
            echo "  --domain    Domain name for SSL certificate setup"
            echo "  --help      Show this help message"
            exit 0
            ;;
        *)
            log_error "Unknown option: $1"
            echo "Use --help for usage information"
            exit 1
            ;;
    esac
done

# Run main function
main