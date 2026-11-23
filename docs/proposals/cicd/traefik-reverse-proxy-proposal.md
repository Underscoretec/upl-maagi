# Proposal: Traefik as Reverse Proxy for MAAGI Deployment

**Author**: Claude Code
**Date**: 2026-02-03
**Status**: Draft
**Target Environment**: VPS Production (docker-compose.vps.yml)

---

## Executive Summary

This proposal recommends replacing the current Nginx-based reverse proxy architecture with Traefik, a modern cloud-native edge router. The change aims to simplify certificate management, enable dynamic service discovery, improve deployment flexibility for our dual-frontend architecture, and provide better observability integration.

**Initial Phase**: Tailscale SSL certificates (no public domain required)
**Future Phase**: Let's Encrypt certificates when public domain is configured

---

## 1. Current Architecture Analysis

### 1.1 Existing Reverse Proxy Setup

**Technology**: Nginx (bundled with `maagi-frontend` container)

**Current Flow**:
```
Internet → :80/:443 → nginx (maagi-frontend container)
                          ├── /api/*    → maagi-api:8080
                          ├── /ws       → maagi-api:8080 (WebSocket)
                          ├── /v2/*     → maagi-frontend-final:80
                          └── /*        → static files (Vue SPA)
```

**Key Configuration Files**:
- `configs/deployment/nginx.conf` (302 lines) — Production reverse proxy
- `docker/frontend/nginx.conf` (65 lines) — Container-local config
- `docker/frontend-final/nginx.conf` (80 lines) — V2 frontend config

### 1.2 Current Limitations

| Limitation | Impact |
|------------|--------|
| **Static Configuration** | Nginx requires config file changes and container restart for routing updates |
| **Coupled Frontend/Proxy** | Nginx is embedded in the frontend container, mixing concerns |
| **Manual SSL Management** | Tailscale certs require manual renewal scripts in CI/CD |
| **No Native Service Discovery** | Hardcoded upstream addresses in nginx.conf |
| **Limited Observability** | Basic access logs only; no native metrics/tracing |
| **Complex Health Checks** | Custom health endpoints required per service |
| **Dual Frontend Complexity** | `/v2/` routing requires explicit proxy_pass rules |

### 1.3 Current Container Architecture

```yaml
Services (docker-compose.vps.yml):
├── maagi-frontend        # nginx + Vue.js SPA (ports 80, 443)
├── maagi-frontend-final  # nginx + V2 Vue.js SPA (internal only)
├── maagi-api             # Go backend (port 8080, internal)
├── postgres              # Database
├── redis                 # Cache
├── nats                  # Messaging
├── garage                # S3 storage
├── vault                 # Secrets
└── observability         # LGTM stack (Grafana, Loki, Tempo, Mimir)
```

---

## 2. Proposed Traefik Architecture

### 2.1 New Container Architecture

```yaml
Services (proposed):
├── traefik               # Edge router (ports 80, 443, 8080-dashboard)
├── maagi-frontend        # Vue.js SPA only (internal, no nginx proxy)
├── maagi-frontend-final  # V2 Vue.js SPA only (internal)
├── maagi-api             # Go backend (internal)
├── postgres              # Database
├── redis                 # Cache
├── nats                  # Messaging
├── garage                # S3 storage
├── vault                 # Secrets
└── observability         # LGTM stack
```

### 2.2 Proposed Traffic Flow

#### Phase 1: Tailscale SSL (No Public Domain)

Access via Tailscale network using machine's Tailscale hostname (e.g., `maagi-vps.tailnet-name.ts.net`):

```
Tailscale Network → :443 → Traefik (with Tailscale cert)
                              ├── PathPrefix: /api    → maagi-api:8080
                              ├── PathPrefix: /ws     → maagi-api:8080 (WebSocket)
                              ├── PathPrefix: /v2     → maagi-frontend-final:80
                              └── PathPrefix: /       → maagi-frontend:80
```

**Tailscale Benefits**:
- Automatic HTTPS certificates for `*.ts.net` domains
- No DNS configuration required
- Private network access only (secure by default)
- Certificates auto-renewed by Tailscale

#### Phase 2: Public Domain (Future)

When public domain is configured:

```
Internet → :80/:443 → Traefik (with Let's Encrypt cert)
                          ├── Host: app.maagi.io
                          │   ├── PathPrefix: /api    → maagi-api:8080
                          │   ├── PathPrefix: /ws     → maagi-api:8080 (WebSocket)
                          │   ├── PathPrefix: /v2     → maagi-frontend-final:80
                          │   └── PathPrefix: /       → maagi-frontend:80
                          │
                          ├── Host: api.maagi.io      → maagi-api:8080 (optional)
                          └── Host: admin.maagi.io    → maagi-frontend-final:80 (optional)
```

### 2.3 Traefik Configuration Approach

**Option A: Docker Labels (Recommended)**
- Zero-config service discovery via Docker labels
- Services self-declare their routing rules
- Dynamic updates without Traefik restart

**Option B: File Provider**
- Static YAML/TOML configuration
- More explicit, version-controlled routing
- Requires Traefik reload for changes

**Recommended**: Hybrid approach — Docker labels for services, file provider for middlewares/TLS.

---

## 3. Pros and Cons Analysis

### 3.1 Advantages of Traefik

| Category | Benefit | Details |
|----------|---------|---------|
| **Automatic SSL** | Let's Encrypt integration | Auto-renewal, ACME DNS/HTTP challenges, wildcard support |
| **Service Discovery** | Docker-native | Services auto-register via labels; no nginx.conf updates |
| **Dynamic Configuration** | Hot reload | Routing changes without container restart |
| **Dashboard** | Built-in UI | Real-time view of routes, services, middlewares |
| **Observability** | Native metrics | Prometheus metrics, OpenTelemetry tracing support |
| **Middleware Ecosystem** | Rich plugins | Rate limiting, circuit breakers, auth, compression built-in |
| **Health Checks** | Automatic | Configurable health probes per service |
| **Load Balancing** | Multiple algorithms | Round-robin, weighted, sticky sessions |
| **Canary Deployments** | Traffic splitting | Weighted routing for gradual rollouts |
| **WebSocket Support** | Native | No special configuration needed |
| **HTTP/2 & HTTP/3** | Built-in | Modern protocol support out of the box |

### 3.2 Disadvantages of Traefik

| Category | Concern | Mitigation |
|----------|---------|------------|
| **Learning Curve** | New DSL/concepts | Team training; comprehensive documentation |
| **Resource Usage** | Higher memory than nginx | ~50-100MB vs ~10-20MB; acceptable for VPS |
| **Configuration Complexity** | Label syntax | Use file provider for complex rules |
| **Debugging** | Less familiar tooling | Dashboard helps; structured logging |
| **Static File Serving** | Not optimal | Keep nginx in frontend containers for static files |
| **Community Size** | Smaller than nginx | Still large; excellent documentation |
| **Migration Risk** | Downtime during transition | Blue-green deployment strategy |

### 3.3 Comparison Matrix

| Feature | Nginx (Current) | Traefik (Proposed) | Winner |
|---------|-----------------|-------------------|--------|
| Static file serving | Excellent | Good (via file server) | Nginx |
| Dynamic routing | Manual reload | Automatic | Traefik |
| SSL/TLS management | Manual/scripted | Automatic (ACME) | Traefik |
| Service discovery | None | Docker-native | Traefik |
| Configuration | Files only | Labels + Files | Traefik |
| Dashboard | None (unless added) | Built-in | Traefik |
| Metrics/Tracing | Manual setup | Native | Traefik |
| Resource usage | Lower | Higher | Nginx |
| WebSocket | Config needed | Native | Traefik |
| Rate limiting | Module required | Built-in middleware | Traefik |
| Load balancing | Upstream blocks | Automatic | Traefik |
| Canary/Blue-Green | Complex | Native weighted routing | Traefik |

---

## 4. Frontend Optimization Opportunities

### 4.1 Current Frontend Issues

1. **Nginx coupled with SPA** — Frontend container includes both nginx and Vue.js dist
2. **No CDN layer** — Static assets served directly from origin
3. **Duplicate nginx configs** — Each frontend has its own nginx.conf
4. **No HTTP/3** — Modern browsers support it, but not configured
5. **Limited caching headers** — Basic cache-control only

### 4.2 Proposed Frontend Optimizations

#### A. Separate Static File Serving

**Current**:
```
maagi-frontend (nginx + dist files) → serves both proxy + static
```

**Proposed**:
```
traefik → routes to:
  ├── maagi-frontend (lightweight nginx, static files only)
  └── maagi-api (API requests)
```

#### B. Asset Optimization with Traefik

```yaml
# Compression middleware
http:
  middlewares:
    compress:
      compress:
        excludedContentTypes:
          - text/event-stream

    # Security headers
    security-headers:
      headers:
        browserXssFilter: true
        contentTypeNosniff: true
        frameDeny: true
        stsSeconds: 31536000
        stsIncludeSubdomains: true

    # Cache headers for static assets
    static-cache:
      headers:
        customResponseHeaders:
          Cache-Control: "public, max-age=31536000, immutable"
```

#### C. Frontend Container Simplification

**Proposed Dockerfile Changes**:

```dockerfile
# docker/frontend/Dockerfile (simplified)
FROM node:22-alpine AS builder
WORKDIR /app
COPY package*.json ./
RUN npm ci --cache /tmp/.npm
COPY . .
RUN npm run build

# Lightweight static server (not nginx)
FROM caddy:2-alpine
COPY --from=builder /app/dist /srv
COPY Caddyfile /etc/caddy/Caddyfile
EXPOSE 80
```

Or keep nginx but remove proxy configuration:

```dockerfile
# Keep nginx but only for static serving
FROM nginx:alpine
COPY --from=builder /app/dist /usr/share/nginx/html
COPY nginx-static-only.conf /etc/nginx/nginx.conf
EXPOSE 80
```

#### D. HTTP/3 (QUIC) Support

Traefik v3 supports HTTP/3:

```yaml
entryPoints:
  websecure:
    address: ":443"
    http3:
      advertisedPort: 443
```

#### E. Edge Caching Strategy

```yaml
# Traefik InFlightReq middleware for rate limiting
http:
  middlewares:
    api-ratelimit:
      rateLimit:
        average: 100
        burst: 50

    # In-flight request limiting
    inflight:
      inFlightReq:
        amount: 100
```

### 4.3 Frontend Build Pipeline Improvements

| Improvement | Current | Proposed |
|-------------|---------|----------|
| **Build Cache** | npm cache only | + Vite cache, shared across builds |
| **Asset Hashing** | Vite default | Explicit content hash for cache busting |
| **Bundle Analysis** | None | Add rollup-plugin-visualizer |
| **Compression** | gzip only | + Brotli pre-compression |
| **Image Optimization** | None | Add vite-plugin-imagemin |
| **Code Splitting** | Vite default | Route-based lazy loading audit |

---

## 5. Implementation Plan

### Phase 1: Preparation (Week 1)

1. **Create Traefik configuration files**
   - `configs/deployment/traefik/traefik.yml` — Static configuration with Tailscale resolver
   - `configs/deployment/traefik/dynamic/` — Dynamic file provider configs

2. **Configure Tailscale on VPS**
   - Install Tailscale on VPS if not already present
   - Ensure `tailscaled` socket is accessible (`/var/run/tailscale/tailscaled.sock`)
   - Note the machine's Tailscale hostname (e.g., `maagi-vps.tailnet-name.ts.net`)

3. **Update docker-compose.vps.yml**
   - Add Traefik service with Tailscale socket mount
   - Add labels to existing services
   - Keep nginx in frontend containers for static serving

4. **Update CI/CD workflows**
   - Add Traefik config deployment
   - Update health check endpoints

### Phase 2: Tailscale SSL Deployment (Week 2)

1. **Deploy Traefik with Tailscale certificates**
   - Traefik on ports :80/:443 (via Tailscale network only)
   - Access via `https://maagi-vps.tailnet-name.ts.net`
   - Automatic certificate provisioning via Tailscale

2. **Validate functionality**
   - API routing (`/api/*`)
   - WebSocket connections (`/ws`)
   - V2 frontend routing (`/v2/*`)
   - Health checks
   - Rate limiting

3. **Remove Nginx proxy configuration**
   - Keep nginx in frontend containers for static files only
   - Simplify nginx.conf to static serving

### Phase 3: Production Hardening (Week 3)

1. **Enable advanced features**
   - Metrics endpoint for Prometheus
   - Dashboard (Tailscale network access only)
   - Circuit breakers and rate limiting

2. **Observability integration**
   - Traefik → OpenTelemetry Collector → LGTM
   - Dashboard alerts

### Phase 4: Public Domain (Future - Optional)

When public domain access is required:

1. **Configure Let's Encrypt**
   - Add public domain DNS records
   - Switch certificate resolver from `tailscale` to `letsencrypt`
   - Configure HTTP challenge or DNS challenge

2. **Dual access mode**
   - Tailscale network: `https://maagi-vps.tailnet-name.ts.net`
   - Public internet: `https://app.maagi.io`

---

## 6. Proposed Configuration

### 6.1 Traefik Static Configuration

```yaml
# configs/deployment/traefik/traefik.yml
api:
  dashboard: true
  insecure: false  # Secure dashboard access

entryPoints:
  web:
    address: ":80"
    http:
      redirections:
        entryPoint:
          to: websecure
          scheme: https
  websecure:
    address: ":443"
    http:
      tls:
        certResolver: tailscale  # Use Tailscale certs (Phase 1)
    http3:
      advertisedPort: 443

providers:
  docker:
    endpoint: "unix:///var/run/docker.sock"
    exposedByDefault: false
    network: maagi-network
  file:
    directory: /etc/traefik/dynamic
    watch: true

# Certificate Resolvers
# Phase 1: Tailscale (default) - automatic certs for *.ts.net domains
# Phase 2: Let's Encrypt (future) - for public domain access
certificatesResolvers:
  tailscale:
    tailscale: {}  # Automatic certs via Tailscale daemon

  # Future: Uncomment when public domain is configured
  # letsencrypt:
  #   acme:
  #     email: admin@maagi.io
  #     storage: /etc/traefik/acme.json
  #     httpChallenge:
  #       entryPoint: web

log:
  level: INFO
  format: json

accessLog:
  format: json
  filters:
    statusCodes:
      - "400-599"

metrics:
  prometheus:
    entryPoint: metrics
    addEntryPointsLabels: true
    addServicesLabels: true

tracing:
  otlp:
    http:
      endpoint: "http://observability:4318/v1/traces"
```

**Tailscale Requirements**:
- Traefik must have access to Tailscale socket: `/var/run/tailscale/tailscaled.sock`
- VPS must be joined to Tailscale network
- HTTPS certificates are automatically provisioned for the machine's `*.ts.net` hostname

### 6.2 Docker Compose Service Labels

```yaml
# docker-compose.vps.yml (updated services)
services:
  traefik:
    image: traefik:v3.0
    container_name: traefik
    restart: unless-stopped
    security_opt:
      - no-new-privileges:true
    ports:
      - "80:80"
      - "443:443"
    volumes:
      - /var/run/docker.sock:/var/run/docker.sock:ro
      - ./configs/deployment/traefik:/etc/traefik:ro
      # Tailscale socket for automatic certificate provisioning
      - /var/run/tailscale/tailscaled.sock:/var/run/tailscale/tailscaled.sock:ro
    environment:
      # Ensure Traefik can communicate with Tailscale daemon
      - TS_PERMIT_CERT_UID=0  # Allow root to fetch certs (optional, depends on setup)
    networks:
      - maagi-network
    labels:
      - "traefik.enable=true"
      # Dashboard accessible only via Tailscale network
      - "traefik.http.routers.dashboard.rule=PathPrefix(`/api`) || PathPrefix(`/dashboard`)"
      - "traefik.http.routers.dashboard.service=api@internal"
      - "traefik.http.routers.dashboard.entrypoints=websecure"
      - "traefik.http.routers.dashboard.tls.certResolver=tailscale"
      - "traefik.http.routers.dashboard.middlewares=auth"

  maagi-api:
    # ... existing config ...
    labels:
      - "traefik.enable=true"
      - "traefik.http.routers.api.rule=PathPrefix(`/api`)"
      - "traefik.http.routers.api.entrypoints=websecure"
      - "traefik.http.routers.api.tls.certResolver=tailscale"
      - "traefik.http.routers.api.middlewares=api-ratelimit,security-headers"
      - "traefik.http.services.api.loadbalancer.server.port=8080"
      - "traefik.http.services.api.loadbalancer.healthcheck.path=/api/health"
      - "traefik.http.services.api.loadbalancer.healthcheck.interval=10s"
      # WebSocket route
      - "traefik.http.routers.ws.rule=PathPrefix(`/ws`)"
      - "traefik.http.routers.ws.entrypoints=websecure"
      - "traefik.http.routers.ws.tls.certResolver=tailscale"
      - "traefik.http.services.ws.loadbalancer.server.port=8080"

  maagi-frontend:
    # ... existing config ...
    labels:
      - "traefik.enable=true"
      - "traefik.http.routers.frontend.rule=PathPrefix(`/`)"
      - "traefik.http.routers.frontend.entrypoints=websecure"
      - "traefik.http.routers.frontend.tls.certResolver=tailscale"
      - "traefik.http.routers.frontend.priority=1"  # Lower priority than /api, /v2
      - "traefik.http.routers.frontend.middlewares=compress,security-headers"
      - "traefik.http.services.frontend.loadbalancer.server.port=80"

  maagi-frontend-final:
    # ... existing config ...
    labels:
      - "traefik.enable=true"
      - "traefik.http.routers.frontend-v2.rule=PathPrefix(`/v2`)"
      - "traefik.http.routers.frontend-v2.entrypoints=websecure"
      - "traefik.http.routers.frontend-v2.tls.certResolver=tailscale"
      - "traefik.http.routers.frontend-v2.middlewares=strip-v2,compress,security-headers"
      - "traefik.http.services.frontend-v2.loadbalancer.server.port=80"
      - "traefik.http.middlewares.strip-v2.stripprefix.prefixes=/v2"
```

**Tailscale Socket Access**:
- The Tailscale daemon socket must be mounted for certificate provisioning
- Traefik will automatically request certificates from Tailscale for the machine's hostname
- No volume needed for `acme.json` with Tailscale (certs managed by Tailscale daemon)

### 6.3 Middleware Configuration

```yaml
# configs/deployment/traefik/dynamic/middlewares.yml
http:
  middlewares:
    # Rate limiting for API
    api-ratelimit:
      rateLimit:
        average: 10
        burst: 20
        sourceCriterion:
          ipStrategy:
            depth: 1

    # Security headers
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

    # Basic auth for dashboard (generate with htpasswd)
    auth:
      basicAuth:
        users:
          - "admin:$apr1$..."  # Replace with actual hash

    # Circuit breaker for resilience
    circuit-breaker:
      circuitBreaker:
        expression: "NetworkErrorRatio() > 0.5 || ResponseCodeRatio(500, 600, 0, 600) > 0.5"
```

---

## 7. CI/CD Workflow Updates

### 7.1 Tailscale Verification (Pre-deployment)

```yaml
# In deploy-vps.yml / deploy-vps-self-hosted.yml
- name: Verify Tailscale prerequisites
  run: |
    ssh ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }} "
      # Check Tailscale is installed and running
      tailscale status --self || {
        echo 'ERROR: Tailscale not configured on VPS'
        exit 1
      }

      # Verify socket is accessible
      ls -la /var/run/tailscale/tailscaled.sock || {
        echo 'ERROR: Tailscale socket not found'
        exit 1
      }

      # Get the machine's Tailscale hostname for verification
      echo 'Tailscale hostname:' \$(tailscale status --self | awk '{print \$2}')
    "
```

### 7.2 New Files to Deploy

```yaml
- name: Copy Traefik configuration
  run: |
    scp -r configs/deployment/traefik ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/configs/
```

### 7.3 Health Check Updates

```yaml
- name: Verify Traefik health
  run: |
    ssh ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }} "
      # Traefik ping endpoint
      curl -sf http://localhost:8080/ping || exit 1

      # Verify routes are loaded
      curl -sf http://localhost:8080/api/http/routers | jq '.[] | select(.status==\"enabled\")' || exit 1

      # Verify Tailscale certificate is active (check via dashboard API)
      curl -sf http://localhost:8080/api/tls/certificates | jq '.[].domain' || echo 'Certificates pending'
    "
```

### 7.4 Rollback Strategy

```yaml
- name: Rollback to Nginx on failure
  if: failure()
  run: |
    ssh ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }} "
      cd /opt/maagi
      docker-compose stop traefik
      # Re-enable nginx ports in frontend container
      docker-compose up -d maagi-frontend
    "
```

---

## 8. Risk Assessment and Mitigation

| Risk | Likelihood | Impact | Mitigation |
|------|------------|--------|------------|
| **Downtime during migration** | Medium | High | Blue-green deployment; parallel running |
| **Tailscale socket access** | Low | High | Verify socket mount permissions; test locally first |
| **Tailscale not installed on VPS** | Low | High | Pre-requisite check in CI/CD; installation docs |
| **Routing misconfiguration** | Medium | High | Comprehensive testing in staging |
| **Performance regression** | Low | Medium | Benchmark before/after; monitor latency |
| **Team unfamiliarity** | Medium | Medium | Documentation; training session |
| **Docker socket security** | Low | High | Read-only mount; consider socket proxy |
| **Tailscale network connectivity** | Low | Medium | Ensure VPS remains connected to tailnet |

### 8.1 Tailscale Prerequisites Checklist

Before deploying Traefik with Tailscale certificates:

- [ ] Tailscale installed on VPS (`curl -fsSL https://tailscale.com/install.sh | sh`)
- [ ] VPS joined to tailnet (`tailscale up`)
- [ ] Tailscale daemon running (`systemctl status tailscaled`)
- [ ] Socket accessible (`ls -la /var/run/tailscale/tailscaled.sock`)
- [ ] Machine's Tailscale hostname known (`tailscale status --self`)
- [ ] HTTPS enabled for the machine in Tailscale admin console

---

## 9. Success Metrics

| Metric | Current Baseline | Target | Measurement |
|--------|------------------|--------|-------------|
| **SSL renewal** | Manual (CI/CD script) | Automatic | Zero manual interventions |
| **Config change deployment** | Container restart | Hot reload | No downtime for routing changes |
| **P99 latency** | TBD (measure) | ≤ current + 5ms | Traefik metrics |
| **Dashboard availability** | None | 99.9% | Traefik dashboard uptime |
| **Deployment time** | ~3 min | ~2 min | CI/CD timing |

---

## 10. Alternatives Considered

### 10.1 Keep Nginx (Enhanced)

**Approach**: Add nginx-prometheus-exporter, use consul-template for dynamic config

**Rejected because**: Still requires restarts for config changes; more operational complexity

### 10.2 Caddy

**Approach**: Replace Nginx with Caddy (automatic HTTPS, simpler config)

**Rejected because**: Less mature ecosystem; limited middleware options; no native Docker discovery

### 10.3 Envoy

**Approach**: Use Envoy as edge proxy (Kubernetes-style)

**Rejected because**: Overkill for current scale; complex xDS configuration; higher learning curve

### 10.4 HAProxy

**Approach**: Use HAProxy for load balancing

**Rejected because**: No automatic SSL; requires separate cert management; static configuration

---

## 11. Recommendation

**Proceed with Traefik implementation** using Tailscale SSL as the initial phase:

### Phase 1: Tailscale SSL (Recommended Starting Point)

1. **Immediate benefits**:
   - Automatic HTTPS certificates for `*.ts.net` domains
   - No DNS configuration or public domain required
   - Private network access only (secure by default)
   - Certificates auto-renewed by Tailscale daemon
   - Zero certificate management overhead

2. **Access model**: Users connect via Tailscale network to `https://maagi-vps.tailnet-name.ts.net`

3. **Risk level**: Low (Tailscale manages all certificate lifecycle)

4. **Effort estimate**: 1-2 weeks for initial deployment

### Phase 2: Public Domain (Future - When Required)

1. **Additional benefits**: Public internet access, custom domain branding
2. **Additional requirements**: DNS configuration, Let's Encrypt setup
3. **Effort estimate**: Additional 1 week when needed

### Key Advantages of Tailscale-First Approach

- **Simplified initial deployment**: No DNS, no ACME challenges, no certificate storage
- **Built-in security**: Only Tailscale network users can access the application
- **Gradual migration**: Can add public domain later without changing core architecture
- **Team access**: Easy to add/remove team members via Tailscale admin console

The frontend optimizations (HTTP/3, Brotli, simplified containers) can be implemented incrementally after the core Traefik migration is stable.

---

## 12. Appendix

### A. Traefik vs Nginx Feature Comparison

See Section 3.3.

### B. Example Label Configurations

See Section 6.2.

### C. Monitoring Dashboard Queries

```promql
# Request rate by service
sum(rate(traefik_service_requests_total[5m])) by (service)

# Error rate
sum(rate(traefik_service_requests_total{code=~"5.."}[5m])) by (service)
/ sum(rate(traefik_service_requests_total[5m])) by (service)

# P99 latency
histogram_quantile(0.99, sum(rate(traefik_service_request_duration_seconds_bucket[5m])) by (le, service))
```

### D. Tailscale Setup on VPS

```bash
# Install Tailscale
curl -fsSL https://tailscale.com/install.sh | sh

# Start Tailscale and authenticate
sudo tailscale up

# Verify connection
tailscale status

# Get machine's full hostname (needed for accessing MAAGI)
tailscale status --self
# Output example: 100.x.y.z  maagi-vps  linux  -

# Enable HTTPS in Tailscale Admin Console:
# 1. Go to https://login.tailscale.com/admin/dns
# 2. Enable "MagicDNS" if not already enabled
# 3. Enable "HTTPS Certificates" under DNS settings

# Test Tailscale HTTPS cert provisioning (optional)
tailscale cert maagi-vps.tailnet-name.ts.net
```

### E. References

- [Traefik Documentation](https://doc.traefik.io/traefik/)
- [Traefik Docker Provider](https://doc.traefik.io/traefik/providers/docker/)
- [Traefik Tailscale Integration](https://doc.traefik.io/traefik/https/tailscale/)
- [Tailscale HTTPS Certificates](https://tailscale.com/kb/1153/enabling-https)
- [Traefik Middlewares](https://doc.traefik.io/traefik/middlewares/overview/)
- [Let's Encrypt with Traefik](https://doc.traefik.io/traefik/https/acme/) (for future public domain phase)
