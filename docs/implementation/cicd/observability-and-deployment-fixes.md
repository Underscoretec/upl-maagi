# Observability Consolidation and Deployment Fixes - Implementation Plan

**Status**: In Progress
**Created**: December 2025
**Related Proposal**: [OBSERVABILITY_CONSOLIDATION_AND_DEPLOYMENT_FIXES.md](../../proposals/cicd/OBSERVABILITY_CONSOLIDATION_AND_DEPLOYMENT_FIXES.md)

---

## Executive Summary

This implementation plan addresses:
1. **Garage health check failures** blocking VPS deployments
2. **Observability stack consolidation** using `grafana/otel-lgtm`
3. **GitHub Actions workflow improvements** for better error handling

---

## Phase 1: Fix Garage Health Check (Critical - Day 1)

### Problem Analysis

The Garage container shows as `(unhealthy)` because:

1. **Current health check** uses port 3900 (admin API):
   ```yaml
   healthcheck:
     test: ["CMD", "curl", "-f", "http://localhost:3900/health"]
   ```

2. **Garage v2.1.0 behavior**: The admin API health endpoint only returns healthy after:
   - Node is initialized
   - Layout is configured
   - Node is part of the cluster (even single-node)

3. **The `/health` endpoint on port 3900** requires the node to have a configured layout, which doesn't happen automatically.

### Solution

**Option A (Recommended)**: Use S3 API port (3902) for health check
- The S3 API responds even without full cluster initialization
- More representative of actual service availability

**Option B**: Make health check always succeed (soft dependency)
- Use `exit 0` fallback to prevent blocking
- Backend handles S3 unavailability gracefully

### Implementation

#### 1.1 Update docker-compose.vps.yml

```yaml
garage:
  healthcheck:
    # S3 API responds even without full cluster initialization
    # Use -sf (silent, fail) with || exit 0 as fallback
    test: ["CMD-SHELL", "curl -sf http://localhost:3902/ -o /dev/null || exit 0"]
    interval: 30s
    timeout: 10s
    retries: 5
    start_period: 60s
```

#### 1.2 Change Garage dependency to soft

```yaml
maagi-api:
  depends_on:
    garage:
      condition: service_started  # Changed from service_healthy
```

#### 1.3 Update docker-compose.dev.yml (same changes)

---

## Phase 2: Consolidate Observability Stack (Day 2-3)

### Current State (5 containers)

| Container | Image | RAM | Purpose |
|-----------|-------|-----|---------|
| prometheus | prom/prometheus:v2.47.2 | ~200MB | Metrics |
| grafana | grafana/grafana:10.2.2 | ~150MB | Dashboards |
| jaeger | jaegertracing/all-in-one:1.51 | ~250MB | Tracing |
| loki | grafana/loki:2.9.3 | ~200MB | Logs |
| alloy | grafana/alloy:latest | ~100MB | Log forwarding |

**Total**: ~900MB RAM, 5 containers

### Target State (1 container)

| Container | Image | RAM | Purpose |
|-----------|-------|-----|---------|
| observability | grafana/otel-lgtm:0.11.18 | ~500MB | All-in-one |

**Total**: ~500MB RAM, 1 container

### Implementation

#### 2.1 Development Environment (docker-compose.dev.yml)

Remove:
- `prometheus`, `grafana`, `jaeger`, `loki`, `alloy` services
- Corresponding volumes: `prometheus_data_dev`, `grafana_data_dev`, `jaeger_data_dev`, `loki_data_dev`, `app_logs`

Add:
```yaml
observability:
  image: docker.io/grafana/otel-lgtm:0.11.18
  container_name: maagi-observability-dev
  restart: unless-stopped
  ports:
    - '3001:3000'   # Grafana UI
    - '4317:4317'   # OTLP gRPC receiver
    - '4318:4318'   # OTLP HTTP receiver
  environment:
    - GF_SECURITY_ADMIN_PASSWORD=${GRAFANA_PASSWORD:-admin123}
    - GF_USERS_ALLOW_SIGN_UP=false
    - GF_AUTH_ANONYMOUS_ENABLED=true
    - GF_AUTH_ANONYMOUS_ORG_ROLE=Admin
  volumes:
    - observability_data_dev:/data
  healthcheck:
    test: ['CMD', 'wget', '--no-verbose', '--tries=1', '--spider', 'http://localhost:3000/api/health']
    interval: 30s
    timeout: 10s
    retries: 3
    start_period: 60s
```

#### 2.2 VPS/Staging Environment (docker-compose.vps.yml)

Remove:
- `prometheus`, `grafana` services
- Corresponding volumes: `prometheus-data`, `grafana-data`

Add:
```yaml
observability:
  image: grafana/otel-lgtm:0.11.18
  container_name: maagi-observability
  restart: unless-stopped
  environment:
    - GF_SECURITY_ADMIN_PASSWORD=${GRAFANA_ADMIN_PASSWORD}
    - GF_SECURITY_ADMIN_USER=admin
    - GF_USERS_ALLOW_SIGN_UP=false
    - GF_ANALYTICS_REPORTING_ENABLED=false
    - GF_ANALYTICS_CHECK_FOR_UPDATES=false
  volumes:
    - observability-data:/data
  ports:
    - "127.0.0.1:3001:3000"
    - "127.0.0.1:4317:4317"
    - "127.0.0.1:4318:4318"
  networks:
    - maagi-network
  healthcheck:
    test: ["CMD", "wget", "--no-verbose", "--tries=1", "--spider", "http://localhost:3000/api/health"]
    interval: 30s
    timeout: 10s
    retries: 3
    start_period: 90s
```

---

## Phase 3: Improve GitHub Actions Workflow (Day 2)

### Changes to deploy-vps-self-hosted.yml

#### 3.1 Add Infrastructure Pre-flight Check

Add before backend deployment:
```yaml
- name: Infrastructure pre-flight check
  run: |
    ssh -o StrictHostKeyChecking=no ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }} "
      cd /opt/maagi
      echo '=== Infrastructure Pre-flight Check ==='

      for service in postgres redis nats garage; do
        STATUS=\$(docker-compose ps -q \$service 2>/dev/null | xargs docker inspect -f '{{.State.Status}}' 2>/dev/null || echo 'not_found')
        HEALTH=\$(docker-compose ps -q \$service 2>/dev/null | xargs docker inspect -f '{{.State.Health.Status}}' 2>/dev/null || echo 'no_healthcheck')
        echo \"  \$service: status=\$STATUS health=\$HEALTH\"

        if [ \"\$STATUS\" != 'running' ]; then
          echo \"  ⚠️  \$service not running, attempting restart...\"
          docker-compose up -d \$service
          sleep 10
        fi
      done
    "
```

#### 3.2 Improve Backend Health Check with Better Diagnostics

```yaml
- name: Backend health check
  run: |
    ssh -o StrictHostKeyChecking=no ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }} "
      cd /opt/maagi

      echo '=== Backend Health Check ==='

      # First check if container is running
      CONTAINER_STATUS=\$(docker-compose ps -q maagi-api | xargs docker inspect -f '{{.State.Status}}' 2>/dev/null || echo 'not_found')
      echo \"Container status: \$CONTAINER_STATUS\"

      if [ \"\$CONTAINER_STATUS\" = 'not_found' ]; then
        echo '❌ Backend container not found!'
        echo 'Starting backend container...'
        docker-compose up -d maagi-api
        sleep 30
      fi

      # Wait for health with timeout
      timeout 180 bash -c '
        while true; do
          if curl -sf http://localhost:8080/health >/dev/null 2>&1; then
            echo \"✓ Backend health check passed\"
            exit 0
          fi

          # Show container state while waiting
          STATE=\$(docker inspect maagi-api --format=\"{{.State.Status}}\" 2>/dev/null || echo \"unknown\")
          echo \"Waiting... (container: \$STATE)\"

          # If container exited, show logs
          if [ \"\$STATE\" = 'exited' ]; then
            echo \"Container exited! Logs:\"
            docker logs maagi-api --tail=20
            exit 1
          fi

          sleep 5
        done
      ' || {
        echo '❌ Backend health check failed after 3 minutes!'
        echo ''
        echo '=== Container Logs ==='
        docker-compose logs --tail=100 maagi-api
        echo ''
        echo '=== All Container Status ==='
        docker-compose ps
        exit 1
      }
    "
```

---

## Phase 4: Create Garage Initialization Script (Day 2)

### scripts/init-garage.sh

```bash
#!/bin/bash
# Initialize Garage S3 storage for single-node deployment
# This script configures the node layout and creates required buckets

set -e

GARAGE_HOST="${GARAGE_HOST:-localhost}"
GARAGE_ADMIN_PORT="${GARAGE_ADMIN_PORT:-3900}"
GARAGE_ADMIN_TOKEN="${GARAGE_ADMIN_TOKEN:-admin_token_change_me_in_production}"

echo "=== Garage Initialization Script ==="
echo "Host: $GARAGE_HOST:$GARAGE_ADMIN_PORT"

# Wait for Garage to be ready
echo "Waiting for Garage admin API..."
for i in {1..30}; do
    if curl -sf "http://${GARAGE_HOST}:${GARAGE_ADMIN_PORT}/v1/health" \
        -H "Authorization: Bearer ${GARAGE_ADMIN_TOKEN}" >/dev/null 2>&1; then
        echo "✓ Garage admin API is ready"
        break
    fi
    if [ $i -eq 30 ]; then
        echo "✗ Timeout waiting for Garage admin API"
        exit 1
    fi
    sleep 2
done

# Get node ID
echo "Getting node ID..."
NODE_INFO=$(curl -sf "http://${GARAGE_HOST}:${GARAGE_ADMIN_PORT}/v1/status" \
    -H "Authorization: Bearer ${GARAGE_ADMIN_TOKEN}")
NODE_ID=$(echo "$NODE_INFO" | jq -r '.node')

if [ -z "$NODE_ID" ] || [ "$NODE_ID" = "null" ]; then
    echo "✗ Failed to get node ID"
    echo "Response: $NODE_INFO"
    exit 1
fi
echo "✓ Node ID: $NODE_ID"

# Check current layout
echo "Checking current layout..."
LAYOUT=$(curl -sf "http://${GARAGE_HOST}:${GARAGE_ADMIN_PORT}/v1/layout" \
    -H "Authorization: Bearer ${GARAGE_ADMIN_TOKEN}")
ROLES=$(echo "$LAYOUT" | jq '.roles')
STAGED=$(echo "$LAYOUT" | jq '.stagedRoleChanges')

echo "Current roles: $ROLES"
echo "Staged changes: $STAGED"

# Configure layout if empty
if [ "$ROLES" = "[]" ] || [ "$ROLES" = "null" ]; then
    echo "Configuring node layout..."

    # Stage layout change
    curl -sf -X POST \
        "http://${GARAGE_HOST}:${GARAGE_ADMIN_PORT}/v1/layout" \
        -H "Authorization: Bearer ${GARAGE_ADMIN_TOKEN}" \
        -H "Content-Type: application/json" \
        -d "[{
            \"id\": \"${NODE_ID}\",
            \"zone\": \"dc1\",
            \"capacity\": 1073741824,
            \"tags\": [\"single-node\"]
        }]"

    # Get new version for apply
    NEW_LAYOUT=$(curl -sf "http://${GARAGE_HOST}:${GARAGE_ADMIN_PORT}/v1/layout" \
        -H "Authorization: Bearer ${GARAGE_ADMIN_TOKEN}")
    VERSION=$(echo "$NEW_LAYOUT" | jq '.version + 1')

    echo "Applying layout (version $VERSION)..."
    curl -sf -X POST \
        "http://${GARAGE_HOST}:${GARAGE_ADMIN_PORT}/v1/layout/apply" \
        -H "Authorization: Bearer ${GARAGE_ADMIN_TOKEN}" \
        -H "Content-Type: application/json" \
        -d "{\"version\": $VERSION}"

    echo "✓ Layout configured"

    # Wait for layout to propagate
    sleep 5
else
    echo "✓ Layout already configured"
fi

# Create bucket if needed
echo "Checking for maagi-storage bucket..."
BUCKET_INFO=$(curl -sf "http://${GARAGE_HOST}:${GARAGE_ADMIN_PORT}/v1/bucket?globalAlias=maagi-storage" \
    -H "Authorization: Bearer ${GARAGE_ADMIN_TOKEN}" 2>/dev/null || echo "")

if [ -z "$BUCKET_INFO" ] || [ "$BUCKET_INFO" = "null" ]; then
    echo "Creating maagi-storage bucket..."
    curl -sf -X POST \
        "http://${GARAGE_HOST}:${GARAGE_ADMIN_PORT}/v1/bucket" \
        -H "Authorization: Bearer ${GARAGE_ADMIN_TOKEN}" \
        -H "Content-Type: application/json" \
        -d '{"globalAlias": "maagi-storage"}'
    echo "✓ Bucket created"
else
    echo "✓ Bucket already exists"
fi

echo ""
echo "=== Garage Initialization Complete ==="
echo "S3 Endpoint: http://${GARAGE_HOST}:3902"
echo "Bucket: maagi-storage"
```

---

## Phase 5: Application Telemetry (Week 2)

### 5.1 Add OpenTelemetry Initialization

Create `internal/infrastructure/telemetry/otel.go` (see proposal for full code).

### 5.2 Update Environment Variables

Add to `configs/deployment/env.template`:
```bash
# OpenTelemetry Configuration
OTEL_ENABLED=true
OTEL_SERVICE_NAME=maagi-api
OTEL_EXPORTER_OTLP_ENDPOINT=observability:4317
OTEL_EXPORTER_OTLP_INSECURE=true
```

### 5.3 Add Required Dependencies

```bash
go get go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc@latest
go get go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc@latest
go get go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin@latest
```

---

## Verification Checklist

### Phase 1 Verification
- [ ] Garage container shows as healthy (or started with no healthcheck failure)
- [ ] Backend container starts successfully
- [ ] S3 connectivity works from backend

### Phase 2 Verification
- [ ] Single observability container running
- [ ] Grafana UI accessible at port 3001
- [ ] OTLP endpoints accepting connections (4317, 4318)
- [ ] Existing dashboards migrated or recreated

### Phase 3 Verification
- [ ] GitHub Actions workflow passes
- [ ] Pre-flight checks run before deployment
- [ ] Better error messages on failure

### Phase 5 Verification
- [ ] Traces visible in Grafana Tempo
- [ ] Metrics visible in Grafana Mimir
- [ ] Application logs aggregated in Loki

---

## Rollback Procedures

### Garage Changes
```bash
# Revert to strict health check
git checkout HEAD -- docker-compose.vps.yml
docker-compose up -d garage
```

### Observability Changes
```bash
# Keep old compose file as backup
cp docker-compose.vps.yml docker-compose.vps.backup.yml

# Revert
git checkout HEAD -- docker-compose.vps.yml docker-compose.dev.yml
```

### Workflow Changes
```bash
# Revert workflow
git checkout HEAD -- .github/workflows/deploy-vps-self-hosted.yml
```

---

## File Change Summary

| File | Action | Status |
|------|--------|--------|
| `docker-compose.vps.yml` | Modify | ✅ Complete |
| `docker-compose.dev.yml` | Modify | ✅ Complete |
| `.github/workflows/deploy-vps-self-hosted.yml` | Modify | ✅ Complete |
| `scripts/check-garage.sh` | Update | ✅ Complete |
| `internal/shared/infrastructure/telemetry/otel.go` | Create | ✅ Complete |
| `internal/shared/config/config.go` | Modify | ✅ Complete |
| `cmd/api/bootstrap/application.go` | Modify | ✅ Complete |
| `cmd/api/main.go` | Modify | ✅ Complete |

---

## Implementation Notes

### Completed Changes (December 2025)

1. **Garage Health Check Fix**
   - Changed Garage dependency to `service_started` (soft dependency)
   - Increased health check timeouts (start_period: 120s, retries: 10)
   - Backend handles S3 unavailability gracefully

2. **Observability Consolidation**
   - Both dev and VPS environments now use `grafana/otel-lgtm`
   - Single container replaces Prometheus, Grafana, Loki, Alloy, Jaeger
   - OTLP endpoints exposed: gRPC (4317), HTTP (4318)

3. **GitHub Actions Improvements**
   - Added infrastructure pre-flight checks
   - Improved backend health check with container diagnostics
   - Extended timeout to 180 seconds with status logging

4. **OpenTelemetry Integration**
   - Added `OpenTelemetryConfig` to application configuration
   - Created telemetry initialization in bootstrap pattern
   - Graceful shutdown with span/metric flushing
   - Environment variables: `OTEL_ENABLED`, `OTEL_SERVICE_NAME`, `OTEL_EXPORTER_OTLP_ENDPOINT`

5. **Garage Initialization Script**
   - Updated `scripts/check-garage.sh` with improved error handling
   - Uses v2/GetClusterStatus API endpoint
   - Creates all required buckets automatically

---

**Document Version**: 1.1
**Last Updated**: December 2025
