# Configuration Consolidation Proposal v2

## Revision History

| Date | Change |
|------|--------|
| 2026-08-08 | Status corrected after code-verification — the header had drifted (was "Proposal - Awaiting Approval"). Evidence: consolidated configs/ tree on disk (app/features/events/roles/monitoring/deployment). Tracked in docs/BACKLOG.md §B. |

## Executive Summary

Consolidate scattered configuration files into a single, well-organized `configs/` directory while preserving service-specific configurations alongside their Dockerfiles.

**Current State**: 4+ config directories with duplicates and confusion
**Proposed State**: 1 organized `configs/` directory + service-specific configs in `docker/`
**Impact**: ~40 file moves, ~15 reference updates
**Risk**: Low (all changes are file moves and path updates)

---

## Updated Analysis: Service-Specific Configs

### Additional Configs Found

#### Service-Specific Configurations (Keep with Services)
```
docker/
├── garage/
│   ├── Dockerfile
│   └── garage.toml                    # Garage S3 storage config
├── frontend/
│   ├── Dockerfile
│   └── nginx.conf                     # Frontend nginx config
├── frontend-final/
│   ├── Dockerfile
│   └── nginx.conf                     # Frontend nginx config (variant)
└── grpc/
    ├── Dockerfile
    ├── docker-compose.grpc.yml
    └── monitoring/
        └── prometheus.yml              # gRPC-specific Prometheus config
```

**Decision**: Keep these WITH their services in `docker/` subdirectories
**Rationale**:
- Tightly coupled to service deployment
- Service-specific, not shared configuration
- Better developer experience (config near Dockerfile)
- Follows Docker best practices

---

## Revised Proposed Structure

### Application & Infrastructure Configs → `configs/`

```
configs/                              # Single source of truth for shared configs
├── README.md                         # Configuration guide
│
├── app/                              # Application configuration
│   ├── development.yaml             # From /configs/
│   ├── production.yaml              # From /configs/
│   ├── staging-go-1.25.yaml         # From /configs/
│   ├── production-go-1.25.yaml      # From /configs/
│   └── .env.example                 # From /configs/
│
├── features/                         # Feature flags and toggles
│   ├── feature_flags.json           # From /configs/ (remove duplicate)
│   └── grpc_deployment.yaml         # From /configs/
│
├── events/                           # Event streaming configuration
│   ├── event_streams.json           # From /configs/
│   └── event_streams.schema.json    # From /configs/
│
├── roles/                            # Role templates
│   ├── real-estate-enterprise.yaml  # From /configs/role_templates/
│   ├── real-estate-professional.yaml
│   └── real-estate-starter.yaml
│
├── monitoring/                       # Monitoring & observability (shared)
│   ├── prometheus/
│   │   ├── prometheus.dev.yml       # From /docker/config/prometheus/
│   │   └── prometheus-go-1.25.yml   # From /configs/
│   ├── grafana/
│   │   ├── provisioning/
│   │   │   ├── datasources/
│   │   │   │   ├── prometheus.yml   # From /docker/config/grafana/
│   │   │   │   └── loki.yml         # From /docker/config/grafana/
│   │   │   └── dashboards/
│   │   │       ├── dashboards.yml   # From /docker/config/grafana/
│   │   │       ├── working-dashboard.json
│   │   │       ├── logs-dashboard.json
│   │   │       ├── grpc-migration-dashboard.json
│   │   │       └── nats-events-dashboard.json
│   │   └── dashboards/              # Standalone dashboards (for import)
│   │       ├── grafana-dashboard-simple.json
│   │       ├── grafana-dashboard-grpc.json
│   │       ├── grafana-dashboard-go-1.25.json
│   │       └── grafana-dashboard-nats-events.json
│   ├── loki/
│   │   └── loki-config.yml          # From /docker/config/loki/
│   └── alloy/
│       └── config.alloy              # From /docker/config/alloy/
│
├── deployment/                       # VPS deployment configurations
│   ├── nginx.conf                   # From /deployment/configs/
│   ├── env.template                 # From /deployment/configs/
│   ├── grafana-datasource.yml       # From /deployment/configs/
│   ├── prometheus.yml               # From /deployment/configs/
│   └── README.md                    # From /deployment/configs/
│
└── performance/                      # Performance tuning
    └── gc-config.yaml               # From /configs/performance/
```

### Service-Specific Configs → Keep in `docker/{service}/`

```
docker/
├── garage/
│   ├── Dockerfile
│   ├── garage.toml                  # KEEP HERE - Garage-specific
│   └── README.md                    # Document Garage setup
│
├── frontend/
│   ├── Dockerfile
│   ├── nginx.conf                   # KEEP HERE - Frontend nginx
│   └── README.md
│
├── frontend-final/
│   ├── Dockerfile
│   ├── nginx.conf                   # KEEP HERE - Frontend variant
│   └── README.md
│
├── grpc/
│   ├── Dockerfile
│   ├── docker-compose.grpc.yml
│   ├── monitoring/
│   │   └── prometheus.yml           # KEEP HERE - gRPC-specific monitoring
│   └── README.md
│
└── ... (other services)
```

---

## Configuration Organization Principles

### Shared Configs → `configs/`
**Criteria**:
- Used by multiple services
- Application-level configuration
- Infrastructure shared across services (Prometheus, Grafana)
- Environment-specific settings (dev, staging, prod)

**Examples**:
- `development.yaml`, `production.yaml`
- `feature_flags.json`
- Grafana dashboards (shared across environments)
- Event stream configurations

### Service-Specific Configs → `docker/{service}/`
**Criteria**:
- Tightly coupled to one service
- Service deployment configuration
- Container-specific settings
- Not shared with other services

**Examples**:
- `garage.toml` (only used by Garage container)
- Frontend `nginx.conf` (specific to frontend deployment)
- gRPC monitoring config (gRPC-specific)

---

## Updated Migration Plan

### Phase 1: Create New Structure

```bash
# Create configs/ subdirectories (as before)
mkdir -p configs/{app,features,events,roles,monitoring/{prometheus,grafana/{provisioning/{datasources,dashboards},dashboards},loki,alloy},deployment,performance}

# Move shared configs to configs/
# (Same as v1 proposal)

# Add README files to service-specific directories
cat > docker/garage/README.md << 'EOF'
# Garage S3 Storage Configuration

## Files
- `garage.toml`: Garage storage configuration
- `Dockerfile`: Garage container definition

## Configuration
See [S3 Storage Documentation](../../docs/implementation/s3-support/) for details.
EOF

cat > docker/frontend/README.md << 'EOF'
# Frontend Nginx Configuration

## Files
- `nginx.conf`: Nginx reverse proxy configuration for Vue.js frontend
- `Dockerfile`: Frontend container definition

## Configuration
This nginx config handles:
- Static file serving
- API proxy to backend
- WebSocket support
- gzip compression
EOF

# Similar READMEs for frontend-final/ and grpc/
```

### Phase 2: Update References

#### Docker Compose Updates

**docker-compose.dev.yml** - Update to use new paths:
```yaml
services:
  # Garage - no changes needed (already mounts docker/garage/)
  garage:
    volumes:
      - ./docker/garage/garage.toml:/etc/garage.toml:ro  # KEEP AS IS

  # Prometheus - update path
  prometheus:
    volumes:
      - ./configs/monitoring/prometheus/prometheus.dev.yml:/etc/prometheus/prometheus.yml:ro  # CHANGED

  # Grafana - update path
  grafana:
    volumes:
      - ./configs/monitoring/grafana/provisioning:/etc/grafana/provisioning  # CHANGED

  # Frontend - no changes needed (already uses docker/frontend/)
  frontend:
    volumes:
      - ./docker/frontend/nginx.conf:/etc/nginx/nginx.conf:ro  # KEEP AS IS
```

### Phase 3: Document Service Configs

Create `configs/README.md`:
```markdown
# MAAGI Configuration

## Directory Structure

### Shared Application & Infrastructure Configs
This directory (`configs/`) contains shared configuration files used across multiple services and environments.

**DO NOT** put service-specific configs here. Service configs belong in `docker/{service}/`.

### Directory Guide

- `app/`: Application runtime configuration (development.yaml, production.yaml)
- `features/`: Feature flags and experimental features
- `events/`: Event streaming and messaging configuration
- `roles/`: RBAC role templates
- `monitoring/`: Shared monitoring configs (Prometheus, Grafana, Loki, Alloy)
- `deployment/`: VPS deployment configurations
- `performance/`: Performance tuning configs

### Service-Specific Configs

Located in `docker/{service}/`:
- `docker/garage/garage.toml` - Garage S3 storage configuration
- `docker/frontend/nginx.conf` - Frontend nginx configuration
- `docker/grpc/monitoring/prometheus.yml` - gRPC-specific monitoring

See individual service README files for details.
```

---

## Comparison: v1 vs v2

| Aspect | v1 Proposal | v2 Proposal (Revised) |
|--------|-------------|----------------------|
| Garage config | Move to configs/monitoring/ | **Keep in docker/garage/** |
| Frontend nginx | Move to configs/deployment/ | **Keep in docker/frontend/** |
| gRPC Prometheus | Move to configs/monitoring/ | **Keep in docker/grpc/monitoring/** |
| Shared Grafana | Move to configs/monitoring/ | Move to configs/monitoring/ ✓ |
| Shared Prometheus | Move to configs/monitoring/ | Move to configs/monitoring/ ✓ |
| App configs | Move to configs/app/ | Move to configs/app/ ✓ |

**Key Change**: Service-specific configs stay with their services in `docker/` subdirectories.

---

## Benefits of v2 Approach

### For Shared Configs
✅ Single source of truth for application configs
✅ No duplicates of shared configurations
✅ Clear organization by purpose
✅ Easy to update across environments

### For Service Configs
✅ Config lives with the service that uses it
✅ Easy to find (next to Dockerfile)
✅ Self-documenting (clear ownership)
✅ Follows Docker best practices
✅ Easier to copy/move entire service

### Developer Experience
✅ Clear separation: shared vs service-specific
✅ Obvious where to put new configs
✅ README files guide configuration
✅ Less moving of service-specific files

---

## Files That Stay in Place

**Keep in `docker/` subdirectories**:
- `/docker/garage/garage.toml` ← Garage-specific
- `/docker/frontend/nginx.conf` ← Frontend-specific
- `/docker/frontend-final/nginx.conf` ← Frontend variant
- `/docker/grpc/monitoring/prometheus.yml` ← gRPC-specific
- `/docker/grpc/docker-compose.grpc.yml` ← gRPC deployment

**Reason**: These are tightly coupled to their services and not shared.

---

## Migration Impact (Updated)

### Files to Move: ~35 files
(Reduced from 40 - keeping 5 service-specific configs in place)

### Code Updates: Same as v1
- Go code: 4 files
- docker-compose: 3 files
- Documentation: 2 files

### Risk: Lower than v1
- Fewer files moving
- Service configs stay stable
- Only shared configs consolidate

---

## Decision Matrix: Where Should a Config Go?

```
┌─────────────────────────────────────┬─────────────────┬──────────────────┐
│ Question                            │ If YES          │ If NO            │
├─────────────────────────────────────┼─────────────────┼──────────────────┤
│ Used by multiple services?          │ → configs/      │ ↓ Next question  │
│ Service-specific (1 service only)?  │ → docker/{svc}/ │ ↓ Next question  │
│ Environment config (dev/prod)?      │ → configs/app/  │ ↓ Next question  │
│ Feature flag or experiment?         │ → configs/features/ │ ↓ Next question │
│ Monitoring (shared dashboards)?     │ → configs/monitoring/ │ → Ask team │
└─────────────────────────────────────┴─────────────────┴──────────────────┘
```

**Examples**:
- `development.yaml` → Used by all services → `configs/app/`
- `garage.toml` → Only Garage uses it → `docker/garage/`
- `feature_flags.json` → Application-level → `configs/features/`
- Frontend `nginx.conf` → Only frontend uses → `docker/frontend/`
- Grafana dashboards → Shared monitoring → `configs/monitoring/grafana/`

---

## Updated Recommendation

**Proceed with v2 consolidation approach.**

**Changes from v1**:
1. ✅ Keep `docker/garage/garage.toml` in place
2. ✅ Keep `docker/frontend/nginx.conf` in place
3. ✅ Keep `docker/frontend-final/nginx.conf` in place
4. ✅ Keep `docker/grpc/monitoring/prometheus.yml` in place
5. ✅ Add README files to service directories
6. ✅ Update main `configs/README.md` with decision matrix

**Rationale**:
- Better separation of concerns
- Follows Docker best practices
- Easier to understand and maintain
- Service configs live with their services
- Shared configs centralized in `configs/`

---

## Next Steps

1. ✅ Review v2 proposal
2. ✅ Approve approach (shared in `configs/`, service-specific in `docker/`)
3. Create branch: `feat/consolidate-configs-v2`
4. Execute migration (Phases 1-4)
5. Test thoroughly
6. Create PR
7. Merge after approval

---

**Prepared By**: Claude Code (AI Assistant)
**Date**: January 2025
**Version**: 2.0
**Status**: Shipped — code-verified 2026-08-08 (see docs/BACKLOG.md §B).
**Changes from v1**: Added service-specific config handling, clearer decision matrix
