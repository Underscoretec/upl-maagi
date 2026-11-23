# Deployment Health Checks and Frontend Verification

## Overview

This document explains the health check architecture, endpoint design decisions, and comprehensive deployment verification implemented for the MAAGI VPS deployment.

## Health Endpoint Architecture

### Design Decision: Keep `/health` Separate from API Routes

**Decision**: Health endpoints remain at `/health` (root level), NOT under `/api/v1/health`

**Rationale**:
1. **Industry Standard**: Infrastructure health checks are not API endpoints
   - Kubernetes probes expect `/health`, `/healthz`, `/ready`
   - Load balancers and monitoring tools expect root-level health endpoints
   - Docker healthchecks use simple paths without versioning

2. **Not Business Logic**: Health checks serve infrastructure, not application features
   - No authentication required
   - No versioning needed (health checks don't change with API versions)
   - Separate from business API surface

3. **Tool Compatibility**: Most monitoring and orchestration tools expect:
   - `/health` - General health status
   - `/ready` - Readiness probe
   - `/live` - Liveness probe

4. **Separation of Concerns**:
   - Infrastructure monitoring vs. application APIs
   - Different consumers (DevOps tools vs. API clients)
   - Different SLA requirements

### Health Endpoint Map

#### Backend Health Endpoints

| Endpoint | Purpose | Location | Authentication |
|----------|---------|----------|----------------|
| `/health` | Main system health | Root level | None |
| `/ready` | Readiness probe | Root level | None |
| `/live` | Liveness probe | Root level | None |
| `/health/db` | Database health | Root level | None |

#### Module-Specific Health Endpoints (Optional)

| Endpoint | Purpose | Authentication |
|----------|---------|----------------|
| `/api/v1/notifications/health` | Notification service health | Optional |
| `/api/v1/financial/health` | Financial service health | Optional |
| `/api/v1/tax/health` | Tax service health | Optional |
| `/api/v1/reporting/health` | Reporting service health | Optional |

### Nginx Health Routing

The nginx configuration handles two types of health checks:

1. **Nginx Own Health** (`/health`):
   - Returns `200 OK` with "nginx healthy"
   - Verifies nginx is running
   - Used by Docker healthcheck
   - No backend dependency

2. **Backend API Health** (`/api/health`):
   - Proxied to backend `/health` endpoint
   - Verifies backend is running and healthy
   - Tests full stack (nginx → backend → database)
   - Useful for external monitoring

```nginx
# Nginx health (fast, no backend dependency)
location = /health {
    return 200 "nginx healthy\n";
}

# Backend API health (full stack test)
location = /api/health {
    proxy_pass http://maagi_api/health;
}
```

## Port Exposure Strategy

### Backend API Port 8080

**Configuration**: Exposed to localhost only
```yaml
ports:
  - "127.0.0.1:8080:8080"  # Only accessible locally
```

**Rationale**:
- **Security**: Not publicly accessible, only available on VPS host
- **Debugging**: Allows SSH access for health checks and troubleshooting
- **Monitoring**: Enables direct health checks without going through nginx
- **Consistency**: Matches PostgreSQL, Redis, and NATS patterns

**Access Patterns**:
```bash
# From VPS host (via SSH)
curl http://localhost:8080/health

# From outside (through nginx proxy)
curl http://yourserver/api/health

# From Docker network (container-to-container)
curl http://maagi-api:8080/health
```

### Other Service Ports

| Service | Port Binding | Accessibility | Purpose |
|---------|-------------|---------------|---------|
| PostgreSQL | 127.0.0.1:5432:5432 | Localhost only | Database debugging |
| Redis | 127.0.0.1:6379:6379 | Localhost only | Cache debugging |
| NATS | 127.0.0.1:4222:4222 | Localhost only | Messaging debugging |
| Prometheus | 127.0.0.1:9091:9090 | Localhost only | Metrics access |
| Grafana | 127.0.0.1:3001:3000 | Localhost only | Dashboard access |
| Frontend | 80:80, 443:443 | Public | Web server |

**Public Access Flow**:
```
Internet → Port 80/443 → Nginx → Backend/Frontend
                              ↓
                    Proxy to maagi-api:8080
```

## Deployment Verification

### Comprehensive Health Checks

The deployment workflow includes multi-level verification:

#### 1. Backend API Health

```bash
# Direct backend health check (requires port 8080 exposed)
curl -f http://localhost:8080/health
```

**Verifies**:
- Backend API is running
- Database connection is healthy
- All critical services initialized

#### 2. Frontend Health

```bash
# Nginx health check
curl -f http://localhost/health
```

**Verifies**:
- Nginx is running
- Configuration is valid
- Can serve requests

#### 3. Frontend Asset Verification

```bash
# Check index.html exists
docker exec maagi-frontend test -f /usr/share/nginx/html/index.html

# Check assets directory
docker exec maagi-frontend test -d /usr/share/nginx/html/assets

# Verify HTML content
curl -s http://localhost/ | grep '<!DOCTYPE html>'

# Check Vue app mount point
curl -s http://localhost/ | grep 'id="app"'
```

**Verifies**:
- Vue.js build completed successfully
- Static assets copied to nginx
- HTML contains Vue app structure
- Frontend is serving actual content (not error pages)

#### 4. Proxy Health Checks

```bash
# Backend API through nginx proxy
curl -f http://localhost/api/health

# API v1 endpoints through proxy
curl -f http://localhost/api/v1/notifications/health
```

**Verifies**:
- Nginx proxy configuration is correct
- Backend is accessible through nginx
- API routing works properly

### Vue.js Build Verification Details

The frontend Dockerfile builds Vue.js assets using Vite:

```dockerfile
# Build stage
FROM node:22-alpine AS build
WORKDIR /app
COPY frontend/maagi-ui/package*.json ./
RUN npm ci
COPY frontend/maagi-ui/ ./
RUN npm run build-only

# Production stage
FROM nginx:alpine
COPY --from=build /app/dist /usr/share/nginx/html
```

**Build Output Structure**:
```
/usr/share/nginx/html/
├── index.html           # Main HTML entry point
├── assets/              # Bundled JS/CSS
│   ├── index-[hash].js  # Main application bundle
│   ├── index-[hash].css # Compiled styles
│   └── ...              # Other chunks and assets
├── favicon.ico
└── ...                  # Other static files
```

**What Gets Verified**:
1. `index.html` exists (confirms build completed)
2. `assets/` directory exists (confirms bundling worked)
3. HTML contains `<!DOCTYPE html>` (valid HTML structure)
4. HTML contains `id="app"` (Vue mount point exists)
5. Can load page from nginx (nginx serving correctly)

**Common Issues Detected**:
- Build failures during Docker build (caught before deployment)
- Missing assets (detected by assets directory check)
- Nginx misconfiguration (detected by page load test)
- Vue initialization problems (detected by mount point check)

## Workflow Health Check Steps

The deployment workflow performs health checks in this order:

1. **Wait Period**: 30 seconds for services to initialize
2. **Backend Direct**: `curl localhost:8080/health`
3. **Frontend Direct**: `curl localhost/health`
4. **Frontend Assets**: Docker exec verification
5. **Proxy Health**: `curl localhost/api/health`
6. **API Proxy**: `curl localhost/api/v1/notifications/health`

**Exit on Failure**: Each check exits immediately on failure with logs

**Success Criteria**: All checks pass = deployment successful

## Troubleshooting Guide

### Backend Health Check Fails

**Symptoms**:
```
✗ Backend API health check failed
```

**Debug Steps**:
```bash
# SSH into VPS
ssh user@vps

# Check backend logs
cd /opt/maagi
docker-compose logs --tail=100 maagi-api

# Check database connectivity
docker-compose exec maagi-api curl http://localhost:8080/health/db

# Verify environment variables
docker-compose exec maagi-api env | grep DB_

# Check database is running
docker-compose ps postgres
```

### Frontend Assets Not Found

**Symptoms**:
```
✗ Frontend index.html not found!
```

**Debug Steps**:
```bash
# Check if frontend container is running
docker ps | grep maagi-frontend

# Inspect container filesystem
docker exec maagi-frontend ls -la /usr/share/nginx/html/

# Check frontend build logs
docker logs maagi-frontend

# Verify nginx configuration
docker exec maagi-frontend nginx -t
```

### Vue App Not Initializing

**Symptoms**:
```
⚠️  Vue app mount point not found
```

**Possible Causes**:
1. Build used wrong environment variables
2. Frontend config mismatch
3. JavaScript errors preventing mount

**Debug Steps**:
```bash
# Check browser console for errors
curl -s http://localhost/ > index.html
cat index.html | grep -i error

# Check if JS files are loading
curl -I http://localhost/assets/index-[hash].js

# View nginx access logs
docker logs maagi-frontend | grep "GET /assets"
```

### Proxy Not Working

**Symptoms**:
```
⚠️  Backend API health not accessible through frontend proxy
```

**Debug Steps**:
```bash
# Check nginx config
docker exec maagi-frontend cat /etc/nginx/nginx.conf | grep -A 10 "location /api"

# Test direct backend connection
docker exec maagi-frontend curl http://maagi-api:8080/health

# Check Docker network
docker network inspect maagi_maagi-network
```

## Best Practices

### 1. Always Use Root-Level Health Endpoints

✅ **Good**:
```go
router.GET("/health", healthHandler)
router.GET("/ready", readinessHandler)
router.GET("/live", livenessHandler)
```

❌ **Avoid**:
```go
v1 := router.Group("/api/v1")
v1.GET("/health", healthHandler)  // Don't version health checks
```

### 2. Include Dependency Checks

✅ **Good**:
```go
func healthCheck() {
    dbStatus := checkDatabase()
    redisStatus := checkRedis()
    natsStatus := checkNATS()

    return {
        "status": "healthy",
        "dependencies": {
            "database": dbStatus,
            "redis": redisStatus,
            "nats": natsStatus
        }
    }
}
```

### 3. Use Appropriate HTTP Status Codes

- **200 OK**: Service is healthy
- **503 Service Unavailable**: Service is unhealthy
- **429 Too Many Requests**: Rate limited (optional)

### 4. Keep Health Checks Fast

- **Target**: < 100ms response time
- **Timeout**: 3-5 seconds maximum
- **No Heavy Operations**: Don't run migrations, cleanup, etc.

### 5. Expose Ports Securely

```yaml
# ✅ Good - localhost only
ports:
  - "127.0.0.1:8080:8080"

# ❌ Avoid - publicly accessible
ports:
  - "8080:8080"
```

## Summary

### Implemented Solution

1. **Backend Health**: `/health` at root level, port 8080 exposed to localhost
2. **Frontend Health**:
   - Nginx health at `/health`
   - Backend proxy at `/api/health`
3. **Verification**: Comprehensive asset and functionality checks
4. **Security**: All service ports localhost-only except public web ports

### Key Benefits

- **Standard Compliance**: Follows industry conventions
- **Tool Compatibility**: Works with Docker, K8s, monitoring tools
- **Debugging Friendly**: Direct access via SSH for troubleshooting
- **Secure**: No unnecessary public port exposure
- **Comprehensive**: Multi-level verification catches issues early

### Endpoints Summary

| Endpoint | Method | Returns | Purpose |
|----------|--------|---------|---------|
| `/health` | GET | Nginx status | Frontend container health |
| `/api/health` | GET | Backend status | Full stack health via proxy |
| `localhost:8080/health` | GET | Backend status | Direct backend health (SSH only) |
| `/api/v1/*` | ALL | API responses | Business logic endpoints |

### Access Patterns

```bash
# From internet (public)
curl https://yourdomain.com/              # Frontend
curl https://yourdomain.com/api/v1/users  # API through proxy

# From VPS host (SSH only)
curl http://localhost/health              # Nginx health
curl http://localhost/api/health          # Backend via proxy
curl http://localhost:8080/health         # Backend direct
curl http://localhost:5432                # PostgreSQL (for psql)
curl http://localhost:9091                # Prometheus UI

# From Docker network (container-to-container)
curl http://maagi-api:8080/health         # Backend from frontend
curl http://postgres:5432                 # Database from API
```
