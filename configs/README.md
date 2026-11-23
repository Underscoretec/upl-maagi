# MAAGI Configuration

## Directory Structure

This directory (`configs/`) contains **shared configuration** used across multiple services and environments.

**IMPORTANT**: Do NOT put service-specific configs here. Service-specific configs belong in `docker/{service}/`.

---

## Directory Guide

### `app/` - Application Runtime Configuration
- `development.yaml` - Development environment settings
- `production.yaml` - Production environment settings
- `staging-go-1.25.yaml` - Staging with Go 1.25
- `production-go-1.25.yaml` - Production with Go 1.25
- `.env.example` - Environment variable template

**Used by**: Go application, loaded via Viper config

---

### `features/` - Feature Flags & Experimental Features
- `feature_flags.json` - Application-wide feature toggles
- `grpc_deployment.yaml` - gRPC migration configuration

**Used by**: Feature flag service, gRPC gradual rollout

---

### `events/` - Event Streaming & Messaging
- `event_streams.json` - NATS JetStream configuration
- `event_streams.schema.json` - Event stream schema validation

**Used by**: NATS event bus, domain event publishing

---

### `roles/` - RBAC Role Templates
- `real-estate-enterprise.yaml` - Enterprise tier role template
- `real-estate-professional.yaml` - Professional tier role template
- `real-estate-starter.yaml` - Starter tier role template

**Used by**: Role template service, tenant onboarding

---

### `monitoring/` - Shared Monitoring & Observability

#### `monitoring/prometheus/`
- `prometheus.dev.yml` - Development Prometheus config
- `prometheus-go-1.25.yml` - Production Prometheus config

**Used by**: Prometheus service (docker-compose)

#### `monitoring/grafana/`
- `provisioning/datasources/` - Grafana datasource configs (Prometheus, Loki)
- `provisioning/dashboards/` - Auto-provisioned dashboards
- `dashboards/` - Standalone dashboards for manual import

**Used by**: Grafana service (docker-compose)

#### `monitoring/loki/`
- `loki-config.yml` - Loki log aggregation config

**Used by**: Loki service (docker-compose)

#### `monitoring/alloy/`
- `config.alloy` - Grafana Alloy telemetry config

**Used by**: Alloy service (docker-compose)

---

### `deployment/` - VPS Deployment Configurations

⚠️ **CRITICAL**: These files are used by CI/CD workflows!

- `env.template` - VPS environment variable template
- `prometheus.yml` - VPS Prometheus configuration
- `grafana-datasource.yml` - VPS Grafana datasource config
- `nginx.conf` - VPS nginx reverse proxy config
- `README.md` - Deployment documentation

**Used by**: GitHub Actions workflows (`.github/workflows/deploy-vps-*.yml`)

**CI/CD Workflows Reference These Files**:
- `deploy-vps-self-hosted.yml` (staging on rpi5-01, on push to `main`; GitHub environment `staging`)
- `deploy-production-hetzner.yml` (production: Hetzner app + DB servers, manual; GitHub environment `production`)

---

### `performance/` - Performance Tuning
- `gc-config.yaml` - Go garbage collection tuning

**Used by**: Performance optimization scripts

---

## Service-Specific Configs (NOT in this directory)

These configs are tightly coupled to their services and remain in `docker/{service}/`:

- `docker/garage/garage.toml` - Garage S3 storage config (referenced by CI/CD)
- `docker/frontend/nginx.conf` - Frontend nginx config

See individual service README files for details.

---

## Configuration Decision Matrix

**Where should a new config file go?**

| Question | If YES → | If NO → |
|----------|----------|---------|
| Used by multiple services? | `configs/` | ↓ Next question |
| Service-specific (1 service only)? | `docker/{service}/` | ↓ Next question |
| Environment config (dev/prod)? | `configs/app/` | ↓ Next question |
| Feature flag or experiment? | `configs/features/` | ↓ Next question |
| Monitoring (shared dashboards)? | `configs/monitoring/` | Ask team |

**Examples**:
- `development.yaml` → Used by all services → `configs/app/`
- `garage.toml` → Only Garage uses it → `docker/garage/`
- `feature_flags.json` → Application-level → `configs/features/`
- Frontend `nginx.conf` → Only frontend uses → `docker/frontend/`

---

## CI/CD Integration

The following configs are **automatically copied** by GitHub Actions workflows during VPS deployment:

```bash
# From this repository → To VPS
configs/deployment/env.template           → /opt/maagi/.env.template
configs/deployment/prometheus.yml         → /opt/maagi/monitoring/prometheus.yml
configs/deployment/grafana-datasource.yml → /opt/maagi/monitoring/grafana/.../prometheus.yml
configs/deployment/nginx.conf             → /opt/maagi/nginx/nginx.conf

# Service-specific (also copied)
docker/garage/garage.toml                 → /opt/maagi/storage/garage/garage.toml
```

**IMPORTANT**: Changes to files in `configs/deployment/` will affect production deployments!

---

## Configuration Best Practices

1. **Never commit secrets** - Use environment variables and `.env.local`
2. **Update all environments** - Keep dev, staging, prod configs in sync
3. **Document changes** - Update this README when adding new configs
4. **Test locally first** - Verify configs work in docker-compose before committing
5. **Validate YAML/JSON** - Check syntax before pushing (breaks deployments)

---

## Troubleshooting

### Config Not Found
```bash
# Verify file exists in correct location
ls -la configs/app/development.yaml
ls -la configs/monitoring/prometheus/prometheus.dev.yml
```

### Docker Volume Mount Issues
```bash
# Test docker-compose volume mounts
docker-compose -f docker-compose.dev.yml config | grep -A 5 volumes
```

### CI/CD Deployment Failures
```bash
# Verify deployment configs exist
test -f configs/deployment/env.template && echo "✓ env.template exists"
test -f configs/deployment/prometheus.yml && echo "✓ prometheus.yml exists"
```

---

**Last Updated**: January 18, 2025
**Consolidation Date**: January 18, 2025
**Previous Locations**: `/config/`, `/configs/`, `/docker/config/`, `/deployment/configs/`
