#!/bin/bash

# gRPC Rollout Management Script
# Usage: ./scripts/grpc-rollout.sh [command] [options]

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"
CONFIG_FILE="$PROJECT_DIR/configs/feature_flags.json"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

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

# Update feature flag configuration
update_config() {
    local key="$1"
    local value="$2"
    
    if [[ ! -f "$CONFIG_FILE" ]]; then
        log_error "Config file not found: $CONFIG_FILE"
        exit 1
    fi
    
    # Use jq to update the configuration
    if command -v jq >/dev/null 2>&1; then
        jq ".$key = $value" "$CONFIG_FILE" > "${CONFIG_FILE}.tmp" && mv "${CONFIG_FILE}.tmp" "$CONFIG_FILE"
        log_success "Updated $key to $value"
    else
        log_error "jq is required for configuration updates. Please install jq."
        exit 1
    fi
}

# Display current configuration
show_config() {
    if [[ -f "$CONFIG_FILE" ]]; then
        log_info "Current gRPC Configuration:"
        if command -v jq >/dev/null 2>&1; then
            jq '.' "$CONFIG_FILE"
        else
            cat "$CONFIG_FILE"
        fi
    else
        log_error "Config file not found: $CONFIG_FILE"
    fi
}

# Enable gRPC server
enable_server() {
    log_info "Enabling gRPC server..."
    update_config "grpc_server_enabled" "true"
    log_success "gRPC server enabled. Restart the application to apply changes."
}

# Disable gRPC server
disable_server() {
    log_info "Disabling gRPC server..."
    update_config "grpc_server_enabled" "false"
    log_success "gRPC server disabled. Restart the application to apply changes."
}

# Start traffic split rollout
start_rollout() {
    local percentage="${1:-10}"
    
    log_info "Starting gRPC rollout with ${percentage}% traffic..."
    
    # Enable gRPC for financial operations
    update_config "use_grpc_financial" "true"
    
    # Set traffic percentage
    update_config "grpc_traffic_percent" "$percentage"
    
    # Enable fallback for safety
    update_config "enable_fallback" "true"
    
    log_success "Rollout started: ${percentage}% of traffic will use gRPC"
    log_info "Monitor metrics and errors. Use 'increase' command to gradually increase traffic."
}

# Increase traffic percentage
increase_traffic() {
    local new_percentage="${1:-25}"
    
    log_info "Increasing gRPC traffic to ${new_percentage}%..."
    update_config "grpc_traffic_percent" "$new_percentage"
    log_success "Traffic increased to ${new_percentage}%"
}

# Complete rollout (100% gRPC)
complete_rollout() {
    log_info "Completing gRPC rollout (100% traffic)..."
    update_config "grpc_traffic_percent" "100"
    log_success "Rollout complete: 100% of traffic using gRPC"
    log_warning "Consider disabling fallback after monitoring for stability"
}

# Emergency rollback to legacy
emergency_rollback() {
    log_warning "Performing emergency rollback to legacy implementation..."
    
    update_config "use_grpc_financial" "false"
    update_config "grpc_traffic_percent" "0"
    
    log_success "Emergency rollback complete: All traffic using legacy implementation"
}

# Gradual rollback
gradual_rollback() {
    local percentage="${1:-50}"
    
    log_info "Rolling back gRPC traffic to ${percentage}%..."
    update_config "grpc_traffic_percent" "$percentage"
    log_success "Rollback complete: ${percentage}% of traffic using gRPC"
}

# Disable fallback (production readiness)
disable_fallback() {
    log_info "Disabling fallback to legacy implementation..."
    update_config "enable_fallback" "false"
    log_success "Fallback disabled. gRPC is now the primary implementation."
    log_warning "Ensure monitoring and alerting are in place before disabling fallback"
}

# Health check
health_check() {
    log_info "Performing gRPC health check..."
    
    local grpc_address
    if command -v jq >/dev/null 2>&1; then
        grpc_address=$(jq -r '.grpc_server_address // "localhost:9090"' "$CONFIG_FILE")
    else
        grpc_address="localhost:9090"
    fi
    
    # Check if grpc_health_probe is available
    if command -v grpc_health_probe >/dev/null 2>&1; then
        if grpc_health_probe -addr="$grpc_address" -connect-timeout=5s -rpc-timeout=5s; then
            log_success "gRPC server is healthy at $grpc_address"
        else
            log_error "gRPC server is not responding at $grpc_address"
            exit 1
        fi
    else
        log_warning "grpc_health_probe not found. Install it for proper health checks:"
        log_info "go install github.com/grpc-ecosystem/grpc-health-probe@latest"
        
        # Basic connection test
        if timeout 5 bash -c "</dev/tcp/${grpc_address%:*}/${grpc_address#*:}"; then
            log_success "gRPC server port is reachable at $grpc_address"
        else
            log_error "gRPC server port is not reachable at $grpc_address"
            exit 1
        fi
    fi
}

# Show usage
usage() {
    echo "Usage: $0 [command] [options]"
    echo
    echo "Commands:"
    echo "  config              Show current configuration"
    echo "  enable-server       Enable gRPC server"
    echo "  disable-server      Disable gRPC server"
    echo "  start-rollout [%]   Start rollout with specified percentage (default: 10%)"
    echo "  increase [%]        Increase traffic percentage (default: 25%)"
    echo "  complete            Complete rollout (100% traffic)"
    echo "  rollback [%]        Gradual rollback to specified percentage (default: 50%)"
    echo "  emergency-rollback  Emergency rollback to legacy (0% gRPC)"
    echo "  disable-fallback    Disable fallback to legacy (production mode)"
    echo "  health-check        Check gRPC server health"
    echo "  help               Show this help message"
    echo
    echo "Examples:"
    echo "  $0 start-rollout 5     # Start with 5% of traffic"
    echo "  $0 increase 25         # Increase to 25% of traffic"
    echo "  $0 complete            # Move to 100% gRPC traffic"
    echo "  $0 emergency-rollback  # Immediately rollback to legacy"
}

# Main command processing
case "${1:-help}" in
    "config")
        show_config
        ;;
    "enable-server")
        enable_server
        ;;
    "disable-server")
        disable_server
        ;;
    "start-rollout")
        start_rollout "$2"
        ;;
    "increase")
        increase_traffic "$2"
        ;;
    "complete")
        complete_rollout
        ;;
    "rollback")
        gradual_rollback "$2"
        ;;
    "emergency-rollback")
        emergency_rollback
        ;;
    "disable-fallback")
        disable_fallback
        ;;
    "health-check")
        health_check
        ;;
    "help"|*)
        usage
        ;;
esac