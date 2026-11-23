# Traefik Reverse Proxy Implementation

**Status**: Ready for Implementation
**Date**: 2026-02-03
**Related Proposal**: [../../../docs/proposals/cicd/traefik-reverse-proxy-proposal.md](../../proposals/cicd/traefik-reverse-proxy-proposal.md)

---

## Overview

This document provides step-by-step implementation instructions for replacing Nginx reverse proxy with Traefik v3.6, using Tailscale SSL certificates (already configured on VPS).

### Prerequisites

- [x] Tailscale installed and running on VPS
- [x] VPS joined to tailnet
- [x] HTTPS certificates enabled in Tailscale admin console
- [x] Tailscale socket permissions set (`chmod 666 /var/run/tailscale/tailscaled.sock`)
- [ ] Traefik configuration files deployed
- [ ] docker-compose.vps.yml updated

### Critical: Tailscale Socket Permissions

For Traefik to provision SSL certificates via Tailscale, it needs read-write access to the Tailscale socket:

```bash
# Fix socket permissions (run on VPS)
sudo chmod 666 /var/run/tailscale/tailscaled.sock

# If socket is in /tmp (some Tailscale installations)
sudo mkdir -p /var/run/tailscale
sudo ln -sf /tmp/tailscaled.sock /var/run/tailscale/tailscaled.sock
sudo chmod 666 /var/run/tailscale/tailscaled.sock
```

**Note:** The socket must be mounted as `:rw` (not `:ro`) in docker-compose.yml

---

## 1. New Files to Create

### 1.1 Traefik Static Configuration

**File**: `configs/deployment/traefik/traefik.yml`

```yaml
# Traefik v3.6 Static Configuration
# Uses Tailscale for automatic HTTPS certificates

api:
  dashboard: true
  insecure: false

# Entry points
entryPoints:
  web:
    address: ":80"
    http:
      redirections:
        entryPoint:
          to: websecure
          scheme: https
          permanent: true
  websecure:
    address: ":443"
    http3:
      advertisedPort: 443

# Providers
providers:
  docker:
    endpoint: "unix:///var/run/docker.sock"
    exposedByDefault: false
    network: maagi-network
  file:
    directory: /etc/traefik/dynamic
    watch: true

# Tailscale certificate resolver (primary)
certificatesResolvers:
  tailscale:
    tailscale: {}

# Logging
log:
  level: INFO
  format: json

accessLog:
  format: json
  filters:
    statusCodes:
      - "400-599"
  fields:
    headers:
      names:
        User-Agent: keep
        X-Forwarded-For: keep

# Metrics for observability
metrics:
  prometheus:
    addEntryPointsLabels: true
    addServicesLabels: true
    addRoutersLabels: true

# Tracing (connect to LGTM stack)
tracing:
  otlp:
    http:
      endpoint: "http://observability:4318/v1/traces"

# Ping endpoint for health checks
ping:
  entryPoint: web
```

### 1.2 Traefik Dynamic Configuration (Middlewares)

**File**: `configs/deployment/traefik/dynamic/middlewares.yml`

```yaml
# Dynamic middleware configuration
http:
  middlewares:
    # Rate limiting for API endpoints
    api-ratelimit:
      rateLimit:
        average: 10
        burst: 20
        sourceCriterion:
          ipStrategy:
            depth: 1

    # Security headers (applied to all routes)
    security-headers:
      headers:
        browserXssFilter: true
        contentTypeNosniff: true
        frameDeny: true
        stsSeconds: 31536000
        stsIncludeSubdomains: true
        stsPreload: true
        customResponseHeaders:
          X-Robots-Tag: "noindex, nofollow"
          Referrer-Policy: "strict-origin-when-cross-origin"

    # Compression
    compress:
      compress:
        excludedContentTypes:
          - text/event-stream

    # Strip /v2 prefix for frontend-final
    strip-v2:
      stripPrefix:
        prefixes:
          - "/v2"

    # Basic auth for dashboard (optional - access via Tailscale already secure)
    dashboard-auth:
      basicAuth:
        users:
          # Generate with: htpasswd -nb admin <password>
          # Default: admin:maagi-admin (CHANGE IN PRODUCTION)
          - "admin:$apr1$H6uskkkW$IgXLP6ewTrSuBkTrqE8wj."
```

### 1.3 Simplified Frontend Nginx Configuration

**File**: `configs/deployment/nginx-static-only.conf`

```nginx
# Simplified nginx config for static file serving only
# Traefik handles all reverse proxy, SSL, and routing

user nginx;
worker_processes auto;
error_log /var/log/nginx/error.log warn;
pid /var/run/nginx.pid;

events {
    worker_connections 1024;
}

http {
    include /etc/nginx/mime.types;
    default_type application/octet-stream;

    log_format main '$remote_addr - $remote_user [$time_local] "$request" '
                    '$status $body_bytes_sent "$http_referer" '
                    '"$http_user_agent"';

    access_log /var/log/nginx/access.log main;

    sendfile on;
    tcp_nopush on;
    keepalive_timeout 65;

    # Gzip (Traefik also compresses, but this helps for internal traffic)
    gzip on;
    gzip_vary on;
    gzip_min_length 1000;
    gzip_types text/plain text/css text/javascript application/json application/javascript;

    server {
        listen 80;
        server_name _;

        root /usr/share/nginx/html;
        index index.html;

        # Health check
        location = /health {
            access_log off;
            return 200 "healthy\n";
            add_header Content-Type text/plain;
        }

        # SPA routing - serve index.html for all routes
        location / {
            try_files $uri $uri/ /index.html;
        }

        # Cache static assets
        location ~* \.(js|css|png|jpg|jpeg|gif|ico|svg|woff|woff2|ttf|eot)$ {
            expires 1y;
            add_header Cache-Control "public, immutable";
        }
    }
}
```

---

## 2. Docker Compose Changes

### 2.1 Add Traefik Service

Add to `docker-compose.vps.yml`:

```yaml
  # Traefik Reverse Proxy
  traefik:
    image: traefik:v3.6
    container_name: maagi-traefik
    restart: unless-stopped
    security_opt:
      - no-new-privileges:true
    ports:
      - "80:80"
      - "443:443"
    volumes:
      - /var/run/docker.sock:/var/run/docker.sock:ro
      # IMPORTANT: Tailscale socket needs :rw access for certificate provisioning
      - /var/run/tailscale/tailscaled.sock:/var/run/tailscale/tailscaled.sock:rw
      - ./configs/deployment/traefik/traefik.yml:/etc/traefik/traefik.yml:ro
      - ./configs/deployment/traefik/dynamic:/etc/traefik/dynamic:ro
    networks:
      - maagi-network
    healthcheck:
      test: ["CMD", "traefik", "healthcheck", "--ping"]
      interval: 30s
      timeout: 10s
      retries: 3
      start_period: 10s
    labels:
      # Dashboard route (accessible via Tailscale network)
      - "traefik.enable=true"
      - "traefik.http.routers.dashboard.rule=PathPrefix(`/traefik`) || PathPrefix(`/api`)"
      - "traefik.http.routers.dashboard.service=api@internal"
      - "traefik.http.routers.dashboard.entrypoints=websecure"
      - "traefik.http.routers.dashboard.tls.certResolver=tailscale"
      - "traefik.http.routers.dashboard.middlewares=dashboard-auth@file"
      # Strip /traefik prefix for dashboard
      - "traefik.http.middlewares.strip-traefik.stripprefix.prefixes=/traefik"
```

### 2.2 Update maagi-api Service

Replace existing `maagi-api` configuration:

```yaml
  maagi-api:
    image: ghcr.io/your-org/maagi/backend:latest
    container_name: maagi-api
    restart: unless-stopped
    environment:
      # ... existing environment variables ...
    env_file:
      - .env
    volumes:
      - ./storage:/var/app/storage
      - ./logs:/var/log/maagi
      - ./configs/events/event_streams.json:/home/appuser/configs/events/event_streams.json:ro
    # Remove ports - Traefik handles external access
    # ports:
    #   - "127.0.0.1:8080:8080"
    depends_on:
      postgres:
        condition: service_healthy
      redis:
        condition: service_healthy
      nats:
        condition: service_started
      vault:
        condition: service_healthy
      garage:
        condition: service_started
    networks:
      - maagi-network
    healthcheck:
      test: ["CMD", "curl", "-f", "http://localhost:8080/health"]
      interval: 30s
      timeout: 10s
      retries: 3
      start_period: 40s
    labels:
      - "traefik.enable=true"
      # API routes
      - "traefik.http.routers.api.rule=PathPrefix(`/api`)"
      - "traefik.http.routers.api.entrypoints=websecure"
      - "traefik.http.routers.api.tls.certResolver=tailscale"
      - "traefik.http.routers.api.middlewares=api-ratelimit@file,security-headers@file"
      - "traefik.http.routers.api.priority=20"
      - "traefik.http.services.api.loadbalancer.server.port=8080"
      - "traefik.http.services.api.loadbalancer.healthcheck.path=/health"
      - "traefik.http.services.api.loadbalancer.healthcheck.interval=10s"
      # WebSocket routes
      - "traefik.http.routers.ws.rule=PathPrefix(`/ws`)"
      - "traefik.http.routers.ws.entrypoints=websecure"
      - "traefik.http.routers.ws.tls.certResolver=tailscale"
      - "traefik.http.routers.ws.priority=30"
      - "traefik.http.services.ws.loadbalancer.server.port=8080"
```

### 2.3 Update maagi-frontend Service

Replace existing `maagi-frontend` configuration:

```yaml
  maagi-frontend:
    image: ghcr.io/your-org/maagi/frontend:latest
    container_name: maagi-frontend
    restart: unless-stopped
    # Remove ports - Traefik handles external access
    # ports:
    #   - "80:80"
    #   - "443:443"
    volumes:
      # Use simplified nginx config (static files only)
      - ./configs/deployment/nginx-static-only.conf:/etc/nginx/nginx.conf:ro
      - nginx-logs:/var/log/nginx
    depends_on:
      maagi-api:
        condition: service_healthy
    networks:
      - maagi-network
    healthcheck:
      test: ["CMD", "curl", "-f", "http://localhost/health"]
      interval: 30s
      timeout: 3s
      retries: 3
    labels:
      - "traefik.enable=true"
      - "traefik.http.routers.frontend.rule=PathPrefix(`/`)"
      - "traefik.http.routers.frontend.entrypoints=websecure"
      - "traefik.http.routers.frontend.tls.certResolver=tailscale"
      - "traefik.http.routers.frontend.priority=1"
      - "traefik.http.routers.frontend.middlewares=compress@file,security-headers@file"
      - "traefik.http.services.frontend.loadbalancer.server.port=80"
```

### 2.4 Update maagi-frontend-final Service

Replace existing `maagi-frontend-final` configuration:

```yaml
  maagi-frontend-final:
    image: ghcr.io/your-org/maagi/frontend-final:latest
    container_name: maagi-frontend-final
    restart: unless-stopped
    volumes:
      # Use simplified nginx config (static files only)
      - ./configs/deployment/nginx-static-only.conf:/etc/nginx/nginx.conf:ro
    depends_on:
      maagi-api:
        condition: service_healthy
    networks:
      - maagi-network
    healthcheck:
      test: ["CMD", "curl", "-f", "http://localhost/health"]
      interval: 30s
      timeout: 3s
      retries: 3
      start_period: 40s
    labels:
      - "traefik.enable=true"
      - "traefik.http.routers.frontend-v2.rule=PathPrefix(`/v2`)"
      - "traefik.http.routers.frontend-v2.entrypoints=websecure"
      - "traefik.http.routers.frontend-v2.tls.certResolver=tailscale"
      - "traefik.http.routers.frontend-v2.priority=10"
      - "traefik.http.routers.frontend-v2.middlewares=strip-v2@file,compress@file,security-headers@file"
      - "traefik.http.services.frontend-v2.loadbalancer.server.port=80"
```

---

## 3. CI/CD Workflow Updates

### 3.1 Add Traefik Config Deployment

Add to `.github/workflows/deploy-vps.yml` and `deploy-vps-self-hosted.yml`:

```yaml
      - name: Verify Tailscale on VPS
        run: |
          ssh -o StrictHostKeyChecking=no ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }} "
            tailscale status --self || {
              echo 'ERROR: Tailscale not configured'
              exit 1
            }
            ls /var/run/tailscale/tailscaled.sock || {
              echo 'ERROR: Tailscale socket not found'
              exit 1
            }
          "

      - name: Deploy Traefik configuration
        run: |
          # Create Traefik config directories
          ssh ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }} "
            mkdir -p /opt/maagi/configs/deployment/traefik/dynamic
          "

          # Copy Traefik configs
          scp configs/deployment/traefik/traefik.yml \
            ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/configs/deployment/traefik/
          scp configs/deployment/traefik/dynamic/middlewares.yml \
            ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/configs/deployment/traefik/dynamic/
          scp configs/deployment/nginx-static-only.conf \
            ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/configs/deployment/
```

### 3.2 Update Health Checks

Replace nginx health check with Traefik:

```yaml
      - name: Verify deployment health
        run: |
          ssh ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }} "
            # Wait for Traefik to be ready
            sleep 10

            # Check Traefik health
            curl -sf http://localhost/ping || {
              echo 'Traefik health check failed'
              exit 1
            }

            # Check API routing
            curl -sf -k https://localhost/api/health || {
              echo 'API health check failed'
              exit 1
            }

            echo 'All health checks passed'
          "
```

---

## 4. Deployment Steps

### Step 1: Create Configuration Files

```bash
# On local machine
mkdir -p configs/deployment/traefik/dynamic

# Create traefik.yml (copy from section 1.1)
# Create dynamic/middlewares.yml (copy from section 1.2)
# Create nginx-static-only.conf (copy from section 1.3)
```

### Step 2: Update docker-compose.vps.yml

Apply changes from Section 2 to `docker-compose.vps.yml`.

### Step 3: Deploy to VPS

```bash
# SSH to VPS
ssh user@maagi-vps

# Navigate to deployment directory
cd /opt/maagi

# Create Traefik directories
mkdir -p configs/deployment/traefik/dynamic

# Pull latest changes (or manually copy files)
git pull origin main

# Stop current services (brief downtime)
docker-compose down

# Start with Traefik
docker-compose up -d

# Verify Traefik is running
docker logs maagi-traefik

# Test access via Tailscale hostname
curl -sf https://maagi-vps.tailnet-name.ts.net/api/health
```

### Step 4: Verify Routes

```bash
# Check Traefik dashboard (via Tailscale)
# Access: https://maagi-vps.tailnet-name.ts.net/traefik/dashboard/

# Verify API routing
curl -sf https://maagi-vps.tailnet-name.ts.net/api/health

# Verify frontend
curl -sf https://maagi-vps.tailnet-name.ts.net/

# Verify v2 frontend
curl -sf https://maagi-vps.tailnet-name.ts.net/v2/
```

---

## 5. Rollback Procedure

If issues occur:

```bash
# SSH to VPS
ssh user@maagi-vps
cd /opt/maagi

# Stop services
docker-compose down

# Revert docker-compose.vps.yml to previous version
git checkout HEAD~1 -- docker-compose.vps.yml

# Restore original nginx config
cp configs/deployment/nginx.conf.backup configs/deployment/nginx.conf

# Restart with nginx
docker-compose up -d
```

---

## 6. Post-Migration Cleanup

After successful migration and verification (1-2 weeks):

1. **Remove unused files**:
   - `ssl/` directory (Traefik handles certs)
   - `nginx/nginx.conf` mount in docker-compose

2. **Update documentation**:
   - Architecture diagrams
   - Deployment runbooks

3. **Remove old nginx config** (keep backup):
   ```bash
   mv configs/deployment/nginx.conf configs/deployment/nginx.conf.deprecated
   ```

---

## 7. Monitoring

### Traefik Metrics (Prometheus)

Add to Prometheus scrape config:

```yaml
scrape_configs:
  - job_name: 'traefik'
    static_configs:
      - targets: ['traefik:8080']
```

### Key Metrics to Monitor

- `traefik_entrypoint_requests_total` - Request count by entrypoint
- `traefik_service_requests_total` - Request count by service
- `traefik_service_request_duration_seconds` - Latency histogram
- `traefik_tls_certs_not_after` - Certificate expiration

### Grafana Dashboard

Import Traefik official dashboard: ID `17346`

---

## 8. File Checklist

| File | Status | Purpose |
|------|--------|---------|
| `configs/deployment/traefik/traefik.yml` | To create | Static config |
| `configs/deployment/traefik/dynamic/middlewares.yml` | To create | Middleware config |
| `configs/deployment/nginx-static-only.conf` | To create | Simplified nginx |
| `docker-compose.vps.yml` | To update | Add Traefik, update labels |
| `.github/workflows/deploy-vps.yml` | To update | Deploy Traefik configs |
| `.github/workflows/deploy-vps-self-hosted.yml` | To update | Deploy Traefik configs |

---

## 9. Expected Benefits

| Benefit | Before (Nginx) | After (Traefik) |
|---------|----------------|-----------------|
| SSL certificates | Manual Tailscale cert copy | Automatic via Tailscale resolver |
| Routing changes | Edit nginx.conf, restart | Docker labels, hot reload |
| Service discovery | Static upstream blocks | Automatic via Docker provider |
| Dashboard | None | Built-in web UI |
| Metrics | Manual nginx exporter | Native Prometheus metrics |
| WebSocket support | Manual config | Native support |
