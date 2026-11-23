#!/bin/bash

# MAAGI Monitoring and Alerting Script
# This script monitors MAAGI services and sends alerts when issues are detected

set -e

# Configuration
MAAGI_DIR="/opt/maagi"
ALERT_EMAIL="${ALERT_EMAIL:-admin@yourdomain.com}"
SLACK_WEBHOOK="${SLACK_WEBHOOK:-}"
TELEGRAM_BOT_TOKEN="${TELEGRAM_BOT_TOKEN:-}"
TELEGRAM_CHAT_ID="${TELEGRAM_CHAT_ID:-}"

# Alert thresholds
CPU_THRESHOLD=80
MEMORY_THRESHOLD=85
DISK_THRESHOLD=85
API_RESPONSE_THRESHOLD=3.0

# State file to track alert history
STATE_FILE="/tmp/maagi-alerts-state"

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

# Function to check if alert was already sent
alert_sent() {
    local alert_key=$1
    local current_time=$(date +%s)
    local cooldown=3600  # 1 hour cooldown

    if [ -f "$STATE_FILE" ]; then
        local last_alert=$(grep "^$alert_key:" "$STATE_FILE" 2>/dev/null | cut -d: -f2)
        if [ -n "$last_alert" ]; then
            local time_diff=$((current_time - last_alert))
            if [ $time_diff -lt $cooldown ]; then
                return 0  # Alert was sent recently
            fi
        fi
    fi
    return 1  # Alert was not sent recently
}

# Function to mark alert as sent
mark_alert_sent() {
    local alert_key=$1
    local current_time=$(date +%s)

    # Create state file if it doesn't exist
    touch "$STATE_FILE"

    # Update or add alert timestamp
    if grep -q "^$alert_key:" "$STATE_FILE"; then
        sed -i "s/^$alert_key:.*/$alert_key:$current_time/" "$STATE_FILE"
    else
        echo "$alert_key:$current_time" >> "$STATE_FILE"
    fi
}

# Function to send email alert
send_email_alert() {
    local subject=$1
    local message=$2

    if [ -n "$ALERT_EMAIL" ] && command -v mail >/dev/null 2>&1; then
        echo "$message" | mail -s "$subject" "$ALERT_EMAIL"
        log_info "Email alert sent to $ALERT_EMAIL"
    fi
}

# Function to send Slack alert
send_slack_alert() {
    local message=$1
    local severity=${2:-warning}

    if [ -n "$SLACK_WEBHOOK" ]; then
        local color="warning"
        local emoji=":warning:"

        case $severity in
            "critical")
                color="danger"
                emoji=":rotating_light:"
                ;;
            "warning")
                color="warning"
                emoji=":warning:"
                ;;
            "info")
                color="good"
                emoji=":information_source:"
                ;;
        esac

        local payload=$(cat << EOF
{
    "attachments": [
        {
            "color": "$color",
            "fields": [
                {
                    "title": "MAAGI Alert",
                    "value": "$emoji $message",
                    "short": false
                },
                {
                    "title": "Server",
                    "value": "$(hostname)",
                    "short": true
                },
                {
                    "title": "Time",
                    "value": "$(date)",
                    "short": true
                }
            ]
        }
    ]
}
EOF
)

        curl -X POST -H 'Content-type: application/json' \
            --data "$payload" \
            "$SLACK_WEBHOOK" \
            >/dev/null 2>&1

        log_info "Slack alert sent"
    fi
}

# Function to send Telegram alert
send_telegram_alert() {
    local message=$1

    if [ -n "$TELEGRAM_BOT_TOKEN" ] && [ -n "$TELEGRAM_CHAT_ID" ]; then
        local formatted_message="🚨 *MAAGI Alert*

$message

Server: $(hostname)
Time: $(date)"

        curl -s -X POST \
            "https://api.telegram.org/bot${TELEGRAM_BOT_TOKEN}/sendMessage" \
            -d chat_id="$TELEGRAM_CHAT_ID" \
            -d text="$formatted_message" \
            -d parse_mode="Markdown" \
            >/dev/null 2>&1

        log_info "Telegram alert sent"
    fi
}

# Function to send alert via all configured channels
send_alert() {
    local alert_key=$1
    local subject=$2
    local message=$3
    local severity=${4:-warning}

    # Check if alert was already sent recently
    if alert_sent "$alert_key"; then
        log_info "Alert '$alert_key' was already sent recently, skipping"
        return
    fi

    log_warning "Sending alert: $subject"

    # Send via all configured channels
    send_email_alert "$subject" "$message"
    send_slack_alert "$message" "$severity"
    send_telegram_alert "$message"

    # Mark alert as sent
    mark_alert_sent "$alert_key"
}

# Function to check CPU usage
check_cpu_usage() {
    local cpu_usage=$(top -bn1 | grep "Cpu(s)" | awk '{print $2}' | sed 's/%us,//')

    if (( $(echo "$cpu_usage > $CPU_THRESHOLD" | bc -l) )); then
        send_alert "high_cpu" \
            "High CPU Usage Alert" \
            "CPU usage is at ${cpu_usage}% (threshold: ${CPU_THRESHOLD}%)" \
            "warning"
    fi
}

# Function to check memory usage
check_memory_usage() {
    local memory_usage=$(free | awk 'NR==2{printf "%.1f", $3*100/$2}')

    if (( $(echo "$memory_usage > $MEMORY_THRESHOLD" | bc -l) )); then
        send_alert "high_memory" \
            "High Memory Usage Alert" \
            "Memory usage is at ${memory_usage}% (threshold: ${MEMORY_THRESHOLD}%)" \
            "warning"
    fi
}

# Function to check disk usage
check_disk_usage() {
    local disk_usage=$(df /opt/maagi | awk 'NR==2 {print $5}' | sed 's/%//')

    if [ "$disk_usage" -gt "$DISK_THRESHOLD" ]; then
        send_alert "high_disk" \
            "High Disk Usage Alert" \
            "Disk usage is at ${disk_usage}% (threshold: ${DISK_THRESHOLD}%)" \
            "critical"
    fi
}

# Function to check service health
check_service_health() {
    local services=("maagi-api" "maagi-frontend" "maagi-postgres" "maagi-redis" "maagi-nats")

    for service in "${services[@]}"; do
        if ! docker-compose -f "$MAAGI_DIR/docker-compose.yml" ps "$service" | grep -q "Up"; then
            send_alert "service_down_$service" \
                "Service Down Alert" \
                "Service $service is not running" \
                "critical"
        fi
    done
}

# Function to check API response time
check_api_response() {
    local api_url="http://localhost:8080/api/v1/health"
    local response_time=$(curl -o /dev/null -s -w "%{time_total}" "$api_url" 2>/dev/null || echo "999")

    if (( $(echo "$response_time > $API_RESPONSE_THRESHOLD" | bc -l) )); then
        send_alert "slow_api" \
            "Slow API Response Alert" \
            "API response time is ${response_time}s (threshold: ${API_RESPONSE_THRESHOLD}s)" \
            "warning"
    fi
}

# Function to check database connectivity
check_database_health() {
    if ! docker exec maagi-postgres pg_isready -h localhost -p 5432 >/dev/null 2>&1; then
        send_alert "database_down" \
            "Database Connection Alert" \
            "Cannot connect to PostgreSQL database" \
            "critical"
    fi
}

# Function to check SSL certificate expiry
check_ssl_expiry() {
    local domain=${1:-}

    if [ -z "$domain" ]; then
        return 0
    fi

    local expiry_date=$(echo | openssl s_client -servername "$domain" -connect "$domain:443" 2>/dev/null | openssl x509 -noout -dates | grep notAfter | cut -d= -f2)
    local expiry_epoch=$(date -d "$expiry_date" +%s)
    local current_epoch=$(date +%s)
    local days_until_expiry=$(( (expiry_epoch - current_epoch) / 86400 ))

    if [ "$days_until_expiry" -le 7 ]; then
        send_alert "ssl_expiry" \
            "SSL Certificate Expiry Alert" \
            "SSL certificate for $domain expires in $days_until_expiry days" \
            "critical"
    elif [ "$days_until_expiry" -le 30 ]; then
        send_alert "ssl_expiry_warning" \
            "SSL Certificate Expiry Warning" \
            "SSL certificate for $domain expires in $days_until_expiry days" \
            "warning"
    fi
}

# Function to check error logs
check_error_logs() {
    local log_dir="/opt/maagi/logs"
    local error_count=0

    if [ -d "$log_dir" ]; then
        # Check for errors in the last 10 minutes
        error_count=$(find "$log_dir" -name "*.log" -mmin -10 -exec grep -i "error\|fatal\|panic" {} \; 2>/dev/null | wc -l)

        if [ "$error_count" -gt 10 ]; then
            send_alert "high_error_rate" \
                "High Error Rate Alert" \
                "Found $error_count errors in logs in the last 10 minutes" \
                "warning"
        fi
    fi
}

# Function to check backup status
check_backup_status() {
    local backup_dir="/opt/maagi/backups"
    local latest_backup=""

    if [ -d "$backup_dir" ]; then
        latest_backup=$(find "$backup_dir" -name "*.sql.gz" -type f -printf '%T@ %p\n' | sort -n | tail -1 | cut -d' ' -f2-)

        if [ -n "$latest_backup" ]; then
            local backup_age=$(( ($(date +%s) - $(stat -c %Y "$latest_backup")) / 86400 ))

            if [ "$backup_age" -gt 2 ]; then
                send_alert "old_backup" \
                    "Backup Status Alert" \
                    "Latest backup is $backup_age days old" \
                    "warning"
            fi
        else
            send_alert "no_backup" \
                "Backup Status Alert" \
                "No backup files found" \
                "critical"
        fi
    fi
}

# Function to send recovery notification
send_recovery_notification() {
    local alert_key=$1
    local message=$2

    # Remove from state file to allow future alerts
    if [ -f "$STATE_FILE" ]; then
        sed -i "/^$alert_key:/d" "$STATE_FILE"
    fi

    send_slack_alert "✅ RECOVERED: $message" "info"
    send_telegram_alert "✅ RECOVERED: $message"
}

# Main monitoring function
main() {
    log_info "Starting MAAGI monitoring check at $(date)"

    # Change to MAAGI directory
    cd "$MAAGI_DIR" || {
        log_error "Cannot access MAAGI directory: $MAAGI_DIR"
        exit 1
    }

    # Run all checks
    check_cpu_usage
    check_memory_usage
    check_disk_usage
    check_service_health
    check_api_response
    check_database_health
    check_error_logs
    check_backup_status

    # Check SSL if domain is provided
    if [ -n "$DOMAIN_NAME" ]; then
        check_ssl_expiry "$DOMAIN_NAME"
    fi

    log_info "Monitoring check completed"
}

# Function to test alerts
test_alerts() {
    log_info "Testing alert system..."

    send_alert "test_alert" \
        "MAAGI Alert System Test" \
        "This is a test alert to verify the alert system is working correctly." \
        "info"

    log_success "Test alert sent"
}

# Parse command line arguments
case "${1:-}" in
    --test)
        test_alerts
        ;;
    --help)
        echo "Usage: $0 [--test|--help]"
        echo ""
        echo "Options:"
        echo "  --test      Send test alerts to verify configuration"
        echo "  --help      Show this help message"
        echo ""
        echo "Environment variables:"
        echo "  ALERT_EMAIL         Email address for alerts"
        echo "  SLACK_WEBHOOK       Slack webhook URL"
        echo "  TELEGRAM_BOT_TOKEN  Telegram bot token"
        echo "  TELEGRAM_CHAT_ID    Telegram chat ID"
        echo "  DOMAIN_NAME         Domain name for SSL checks"
        exit 0
        ;;
    "")
        main
        ;;
    *)
        log_error "Unknown option: $1"
        echo "Use --help for usage information"
        exit 1
        ;;
esac