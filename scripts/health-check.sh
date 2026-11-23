#!/bin/bash

# MAAGI Health Check Script
# This script performs comprehensive health checks on all MAAGI services

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
MAAGI_DIR="/opt/maagi"
API_URL="http://localhost:8080"
FRONTEND_URL="http://localhost"
PROMETHEUS_URL="http://localhost:9090"
GRAFANA_URL="http://localhost:3001"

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

# Function to check if a URL is responding
check_url() {
    local url=$1
    local service_name=$2
    local expected_status=${3:-200}
    local timeout=${4:-10}

    log_info "Checking $service_name at $url"

    if curl -f -s -m $timeout -o /dev/null -w "%{http_code}" "$url" | grep -q "$expected_status"; then
        log_success "$service_name is responding"
        return 0
    else
        log_error "$service_name is not responding or returned unexpected status"
        return 1
    fi
}

# Function to check Docker container health
check_container() {
    local container_name=$1
    local status=$(docker inspect --format='{{.State.Health.Status}}' "$container_name" 2>/dev/null || echo "not_found")

    log_info "Checking container: $container_name"

    case $status in
        "healthy")
            log_success "$container_name is healthy"
            return 0
            ;;
        "unhealthy")
            log_error "$container_name is unhealthy"
            return 1
            ;;
        "starting")
            log_warning "$container_name is starting"
            return 2
            ;;
        "not_found")
            log_error "$container_name not found"
            return 1
            ;;
        *)
            log_warning "$container_name status: $status"
            return 2
            ;;
    esac
}

# Function to check Docker service status
check_docker_service() {
    local service_name=$1

    log_info "Checking Docker service: $service_name"

    if docker-compose -f "$MAAGI_DIR/docker-compose.yml" ps "$service_name" | grep -q "Up"; then
        log_success "$service_name is running"
        return 0
    else
        log_error "$service_name is not running"
        return 1
    fi
}

# Function to check database connectivity
check_database() {
    log_info "Checking database connectivity"

    if docker exec maagi-postgres pg_isready -h localhost -p 5432 >/dev/null 2>&1; then
        log_success "Database is accessible"

        # Check if we can connect and run a simple query
        if docker exec maagi-postgres psql -U "${DB_USERNAME:-maagi_user}" -d "${DB_NAME:-maagi_db}" -c "SELECT 1;" >/dev/null 2>&1; then
            log_success "Database queries are working"
            return 0
        else
            log_error "Database queries are failing"
            return 1
        fi
    else
        log_error "Database is not accessible"
        return 1
    fi
}

# Function to check Redis connectivity
check_redis() {
    log_info "Checking Redis connectivity"

    if docker exec maagi-redis redis-cli ping | grep -q "PONG"; then
        log_success "Redis is responding"
        return 0
    else
        log_error "Redis is not responding"
        return 1
    fi
}

# Function to check NATS connectivity
check_nats() {
    log_info "Checking NATS connectivity"

    if docker exec maagi-nats nats --server=nats://localhost:4222 account info >/dev/null 2>&1; then
        log_success "NATS is responding"
        return 0
    else
        log_warning "NATS check failed (this might be normal if auth is configured)"
        return 2
    fi
}

# Function to check disk space
check_disk_space() {
    log_info "Checking disk space"

    local usage=$(df /opt/maagi | awk 'NR==2 {print $5}' | sed 's/%//')

    if [ "$usage" -lt 80 ]; then
        log_success "Disk usage is $usage% (healthy)"
        return 0
    elif [ "$usage" -lt 90 ]; then
        log_warning "Disk usage is $usage% (warning)"
        return 2
    else
        log_error "Disk usage is $usage% (critical)"
        return 1
    fi
}

# Function to check memory usage
check_memory() {
    log_info "Checking memory usage"

    local mem_usage=$(free | awk 'NR==2{printf "%.0f", $3*100/$2}')

    if [ "$mem_usage" -lt 80 ]; then
        log_success "Memory usage is $mem_usage% (healthy)"
        return 0
    elif [ "$mem_usage" -lt 90 ]; then
        log_warning "Memory usage is $mem_usage% (warning)"
        return 2
    else
        log_error "Memory usage is $mem_usage% (critical)"
        return 1
    fi
}

# Function to check SSL certificate expiry
check_ssl_certificate() {
    local domain=$1

    if [ -z "$domain" ]; then
        log_info "No domain specified, skipping SSL check"
        return 0
    fi

    log_info "Checking SSL certificate for $domain"

    local expiry_date=$(echo | openssl s_client -servername "$domain" -connect "$domain:443" 2>/dev/null | openssl x509 -noout -dates | grep notAfter | cut -d= -f2)
    local expiry_epoch=$(date -d "$expiry_date" +%s)
    local current_epoch=$(date +%s)
    local days_until_expiry=$(( (expiry_epoch - current_epoch) / 86400 ))

    if [ "$days_until_expiry" -gt 30 ]; then
        log_success "SSL certificate is valid for $days_until_expiry more days"
        return 0
    elif [ "$days_until_expiry" -gt 7 ]; then
        log_warning "SSL certificate expires in $days_until_expiry days"
        return 2
    else
        log_error "SSL certificate expires in $days_until_expiry days (critical)"
        return 1
    fi
}

# Function to check API endpoints
check_api_endpoints() {
    log_info "Checking API endpoints"

    local endpoints=(
        "/api/v1/health"
        "/api/v1/version"
        "/metrics"
    )

    local failures=0

    for endpoint in "${endpoints[@]}"; do
        if ! check_url "$API_URL$endpoint" "API $endpoint" 200 5; then
            ((failures++))
        fi
    done

    if [ $failures -eq 0 ]; then
        log_success "All API endpoints are healthy"
        return 0
    else
        log_error "$failures API endpoints are failing"
        return 1
    fi
}

# Function to check log files for errors
check_logs() {
    log_info "Checking recent logs for errors"

    local log_dir="/opt/maagi/logs"
    local error_count=0

    if [ -d "$log_dir" ]; then
        # Check for errors in the last hour
        error_count=$(find "$log_dir" -name "*.log" -mtime -1 -exec grep -i "error\|fatal\|panic" {} \; 2>/dev/null | wc -l)

        if [ "$error_count" -eq 0 ]; then
            log_success "No recent errors found in logs"
            return 0
        elif [ "$error_count" -lt 10 ]; then
            log_warning "Found $error_count recent errors in logs"
            return 2
        else
            log_error "Found $error_count recent errors in logs (critical)"
            return 1
        fi
    else
        log_warning "Log directory not found"
        return 2
    fi
}

# Function to run performance check
check_performance() {
    log_info "Running performance check"

    # Check API response time
    local api_response_time=$(curl -o /dev/null -s -w "%{time_total}" "$API_URL/api/v1/health" 2>/dev/null || echo "999")

    if (( $(echo "$api_response_time < 1.0" | bc -l) )); then
        log_success "API response time: ${api_response_time}s (good)"
        return 0
    elif (( $(echo "$api_response_time < 3.0" | bc -l) )); then
        log_warning "API response time: ${api_response_time}s (slow)"
        return 2
    else
        log_error "API response time: ${api_response_time}s (critical)"
        return 1
    fi
}

# Function to generate health report
generate_report() {
    local timestamp=$(date '+%Y-%m-%d %H:%M:%S')
    local report_file="/opt/maagi/logs/health-report-$(date +%Y%m%d-%H%M%S).json"

    cat << EOF > "$report_file"
{
    "timestamp": "$timestamp",
    "overall_status": "$1",
    "checks": {
        "containers": $2,
        "services": $3,
        "database": $4,
        "redis": $5,
        "nats": $6,
        "api_endpoints": $7,
        "frontend": $8,
        "disk_space": $9,
        "memory": ${10},
        "logs": ${11},
        "performance": ${12}
    }
}
EOF

    log_info "Health report saved to $report_file"
}

# Main health check function
main() {
    log_info "Starting MAAGI health check at $(date)"
    echo "================================="

    local overall_status="healthy"
    local check_results=()

    # Change to MAAGI directory
    cd "$MAAGI_DIR" || {
        log_error "Cannot access MAAGI directory: $MAAGI_DIR"
        exit 1
    }

    # Check Docker containers
    local containers=("maagi-api" "maagi-frontend" "maagi-postgres" "maagi-redis" "maagi-nats")
    local container_status=0
    for container in "${containers[@]}"; do
        if ! check_container "$container"; then
            container_status=1
            overall_status="unhealthy"
        fi
    done
    check_results+=($container_status)

    # Check Docker services
    local services=("maagi-api" "maagi-frontend" "postgres" "redis" "nats")
    local service_status=0
    for service in "${services[@]}"; do
        if ! check_docker_service "$service"; then
            service_status=1
            overall_status="unhealthy"
        fi
    done
    check_results+=($service_status)

    # Check database
    if ! check_database; then
        check_results+=(1)
        overall_status="unhealthy"
    else
        check_results+=(0)
    fi

    # Check Redis
    if ! check_redis; then
        check_results+=(1)
        overall_status="unhealthy"
    else
        check_results+=(0)
    fi

    # Check NATS
    local nats_result
    check_nats
    nats_result=$?
    if [ $nats_result -eq 1 ]; then
        overall_status="unhealthy"
    fi
    check_results+=($nats_result)

    # Check API endpoints
    if ! check_api_endpoints; then
        check_results+=(1)
        overall_status="unhealthy"
    else
        check_results+=(0)
    fi

    # Check frontend
    if ! check_url "$FRONTEND_URL/health" "Frontend"; then
        check_results+=(1)
        overall_status="unhealthy"
    else
        check_results+=(0)
    fi

    # Check system resources
    local disk_result memory_result logs_result perf_result

    check_disk_space
    disk_result=$?
    check_results+=($disk_result)

    check_memory
    memory_result=$?
    check_results+=($memory_result)

    check_logs
    logs_result=$?
    check_results+=($logs_result)

    check_performance
    perf_result=$?
    check_results+=($perf_result)

    # Update overall status based on warnings
    if [ $disk_result -eq 2 ] || [ $memory_result -eq 2 ] || [ $logs_result -eq 2 ] || [ $perf_result -eq 2 ]; then
        if [ "$overall_status" = "healthy" ]; then
            overall_status="warning"
        fi
    fi

    # Generate report
    generate_report "$overall_status" "${check_results[@]}"

    # Final status
    echo "================================="
    case $overall_status in
        "healthy")
            log_success "Overall system status: HEALTHY"
            exit 0
            ;;
        "warning")
            log_warning "Overall system status: WARNING"
            exit 2
            ;;
        "unhealthy")
            log_error "Overall system status: UNHEALTHY"
            exit 1
            ;;
    esac
}

# Parse command line arguments
case "${1:-}" in
    --quick)
        # Quick check - only essential services
        check_container "maagi-api"
        check_container "maagi-postgres"
        check_url "$API_URL/api/v1/health" "API Health"
        ;;
    --api-only)
        # Only check API
        check_api_endpoints
        ;;
    --help)
        echo "Usage: $0 [--quick|--api-only|--help]"
        echo ""
        echo "Options:"
        echo "  --quick     Quick health check (essential services only)"
        echo "  --api-only  Check API endpoints only"
        echo "  --help      Show this help message"
        exit 0
        ;;
    "")
        # Full health check
        main
        ;;
    *)
        log_error "Unknown option: $1"
        echo "Use --help for usage information"
        exit 1
        ;;
esac