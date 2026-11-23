# Frontend Nginx Configuration

## Files
- `nginx.conf` - Nginx reverse proxy configuration for Vue.js frontend
- `Dockerfile` - Frontend container definition

## Configuration Purpose
This nginx config handles:
- Static file serving for Vue.js SPA
- API proxy to backend (`/api/*`)
- WebSocket support for real-time features
- gzip compression
- Security headers

## Path
**Path**: `docker/frontend/nginx.conf`
**Used by**: `docker-compose.dev.yml`, `docker-compose.vps.yml`

## Why Here?
This config is **service-specific** to the frontend container and not shared with other services.

## Testing Changes
```bash
# Test nginx config syntax
docker run --rm -v $(pwd)/nginx.conf:/etc/nginx/nginx.conf:ro nginx nginx -t

# Test with docker-compose
docker-compose -f docker-compose.dev.yml up frontend
```
