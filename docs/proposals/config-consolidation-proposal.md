# Configuration Consolidation Proposal

## Revision History

| Date | Change |
|------|--------|
| 2026-08-08 | Status corrected after code-verification — the header had drifted (was "Proposal - Awaiting Approval"). Evidence: consolidated configs/ tree on disk. Tracked in docs/BACKLOG.md §B. |

## Executive Summary

Consolidate 4 scattered configuration directories into a single, well-organized `configs/` directory as the single source of truth for all MAAGI configuration files.

**Current State**: 4 config directories with duplicates and confusion
**Proposed State**: 1 organized `configs/` directory with clear subdirectories
**Impact**: ~40 file moves, ~15 reference updates
**Risk**: Low (all changes are file moves and path updates)

---

## Current State Analysis

### Directory Inventory

#### 1. `/config/` (Root Config - Legacy)
```
config/
├── grafana/
│   └── provisioning/
│       ├── datasources/prometheus.yml
│       ├── dashboards/dashboards.yml
│       └── dashboards/grpc-migration-dashboard.json
└── prometheus.dev.yml
```
**Purpose**: Legacy Grafana provisioning
**Status**: Duplicates exist in `/docker/config/`
**Used By**: Old docker-compose references (partially deprecated)

#### 2. `/configs/` (Main Config - Current Primary)
```
configs/
├── .env.example
├── development.yaml
├── production.yaml
├── staging-go-1.25.yaml
├── production-go-1.25.yaml
├── event_streams.json
├── event_streams.schema.json
├── feature_flags.json
├── grpc_deployment.yaml
├── prometheus-go-1.25.yml
├── grafana-dashboard-*.json (4 dashboards)
├── performance/
│   └── gc-config.yaml
└── role_templates/
    ├── real-estate-enterprise.yaml
    ├── real-estate-professional.yaml
    └── real-estate-starter.yaml
```
**Purpose**: Main application configuration
**Status**: Primary config directory, referenced by Go code
**Used By**: Application code, docker-compose.production-go-1.25.yml

#### 3. `/deployment/configs/` (Deployment Config)
```
deployment/configs/
├── env.template
├── grafana-datasource.yml
├── nginx.conf
├── prometheus.yml
├── README.md
```
**Purpose**: VPS deployment configurations
**Status**: Deployment-specific configs
**Used By**: Deployment scripts, manual deployment

#### 4. `/docker/config/` (Docker Config)
```
docker/config/
├── feature_flags.json (DUPLICATE)
├── development.yaml (DUPLICATE)
├── production.yaml (DUPLICATE)
├── grpc_deployment.yaml (DUPLICATE)
├── grafana-dashboard-*.json (DUPLICATES)
├── loki/
│   └── loki-config.yml
├── alloy/
│   └── config.alloy
├── grafana/
│   └── provisioning/
│       ├── datasources/ (loki.yml, prometheus.yml)
│       └── dashboards/ (logs-dashboard.json, working-dashboard.json, etc.)
└── prometheus/
    └── prometheus.dev.yml
```
**Purpose**: Docker-specific service configurations
**Status**: Mix of duplicates and unique configs
**Used By**: docker-compose.dev.yml

---

## Problems Identified

### 1. Duplication
- `feature_flags.json`: exists in both `/configs/` and `/docker/config/`
- `development.yaml`, `production.yaml`: duplicated across `/configs/` and `/docker/config/`
- `grpc_deployment.yaml`: duplicated
- Grafana dashboards: duplicated across directories
- Prometheus configs: scattered across 3 locations

### 2. Confusion
- Developers don't know which config to update
- Inconsistent sync between duplicates
- No clear ownership or purpose per directory

### 3. Inconsistent References
- Go code references `./configs`
- docker-compose.dev.yml references `./docker/config/*`
- docker-compose.production-go-1.25.yml references `./configs/*`
- Different patterns for different environments

### 4. Poor Organization
- Flat structure in `/configs/` makes it hard to navigate
- No logical grouping (application vs infrastructure vs deployment)

---

## Proposed Solution

### New Directory Structure

```
configs/                              # Single source of truth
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
├── monitoring/                       # Monitoring & observability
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
├── deployment/                       # Deployment configurations
│   ├── nginx.conf                   # From /deployment/configs/
│   ├── env.template                 # From /deployment/configs/
│   ├── grafana-datasource.yml       # From /deployment/configs/
│   ├── prometheus.yml               # From /deployment/configs/
│   └── README.md                    # From /deployment/configs/
│
└── performance/                      # Performance tuning
    └── gc-config.yaml               # From /configs/performance/
```

### Organization Principles

1. **Purpose-Based Grouping**
   - `app/`: Application runtime configuration
   - `features/`: Feature flags and experimental features
   - `events/`: Event streaming and messaging
   - `roles/`: RBAC role templates
   - `monitoring/`: Observability (Prometheus, Grafana, Loki, Alloy)
   - `deployment/`: Production deployment configs
   - `performance/`: Performance tuning

2. **Technology-Specific Subdirectories**
   - Within `monitoring/`: separate folders for Prometheus, Grafana, Loki, Alloy
   - Clear separation of concerns

3. **No Duplication**
   - Single copy of each configuration file
   - Symlinks or volume mounts point to canonical location

---

## Migration Plan

### Phase 1: Create New Structure (No Breaking Changes)

```bash
# Create new directory structure
mkdir -p configs/app
mkdir -p configs/features
mkdir -p configs/events
mkdir -p configs/roles
mkdir -p configs/monitoring/{prometheus,grafana/provisioning/{datasources,dashboards},grafana/dashboards,loki,alloy}
mkdir -p configs/deployment
mkdir -p configs/performance

# Copy files to new locations (keep originals for now)
# App configs
cp configs/development.yaml configs/app/
cp configs/production.yaml configs/app/
cp configs/staging-go-1.25.yaml configs/app/
cp configs/production-go-1.25.yaml configs/app/
cp configs/.env.example configs/app/

# Feature flags
cp configs/feature_flags.json configs/features/
cp configs/grpc_deployment.yaml configs/features/

# Events
cp configs/event_streams.json configs/events/
cp configs/event_streams.schema.json configs/events/

# Roles
cp configs/role_templates/*.yaml configs/roles/

# Monitoring - Prometheus
cp docker/config/prometheus/prometheus.dev.yml configs/monitoring/prometheus/
cp configs/prometheus-go-1.25.yml configs/monitoring/prometheus/

# Monitoring - Grafana
cp -r docker/config/grafana/provisioning/* configs/monitoring/grafana/provisioning/
cp configs/grafana-dashboard-*.json configs/monitoring/grafana/dashboards/

# Monitoring - Loki
cp docker/config/loki/loki-config.yml configs/monitoring/loki/

# Monitoring - Alloy
cp docker/config/alloy/config.alloy configs/monitoring/alloy/

# Deployment
cp deployment/configs/* configs/deployment/

# Performance
cp configs/performance/gc-config.yaml configs/performance/
```

### Phase 2: Update References

#### Go Code Updates

**File**: `internal/shared/infrastructure/config/config.go`
```go
// Before
viper.AddConfigPath("./configs")

// After
viper.AddConfigPath("./configs/app")
```

**File**: `internal/shared/infrastructure/events/nats_event_bus.go`
```go
// Before
configLoader: NewStreamConfigLoader("configs/event_streams.json", logger)

// After
configLoader: NewStreamConfigLoader("configs/events/event_streams.json", logger)
```

**File**: `internal/modules/user/application/services/role_template_service.go`
```go
// Before
templateBaseDir: "configs/role_templates"

// After
templateBaseDir: "configs/roles"
```

#### Docker Compose Updates

**File**: `docker-compose.dev.yml`
```yaml
# Prometheus
- ./docker/config/prometheus/prometheus.dev.yml:/etc/prometheus/prometheus.yml:ro
# Change to:
- ./configs/monitoring/prometheus/prometheus.dev.yml:/etc/prometheus/prometheus.yml:ro

# Grafana
- ./docker/config/grafana/provisioning:/etc/grafana/provisioning
# Change to:
- ./configs/monitoring/grafana/provisioning:/etc/grafana/provisioning

# Loki
- ./docker/config/loki/loki-config.yml:/etc/loki/local-config.yaml:ro
# Change to:
- ./configs/monitoring/loki/loki-config.yml:/etc/loki/local-config.yaml:ro

# Alloy
- ./docker/config/alloy/config.alloy:/etc/alloy/config.alloy:ro
# Change to:
- ./configs/monitoring/alloy/config.alloy:/etc/alloy/config.alloy:ro
```

**File**: `docker-compose.production-go-1.25.yml`
```yaml
# Environment
- CONFIG_FILE=/app/configs/production-go-1.25.yaml
# Change to:
- CONFIG_FILE=/app/configs/app/production-go-1.25.yaml

# Volumes
- ./configs:/app/configs:ro
# No change needed (still mounts entire configs directory)
```

**File**: `docker/grpc/docker-compose.grpc.yml`
```yaml
# Before
- ../config:/app/configs
- ../config/grafana-dashboard-grpc.json:/etc/grafana/provisioning/dashboards/grpc-dashboard.json

# After
- ../configs:/app/configs
- ../configs/monitoring/grafana/dashboards/grafana-dashboard-grpc.json:/etc/grafana/provisioning/dashboards/grpc-dashboard.json
```

### Phase 3: Testing

```bash
# Test application starts with new config paths
make run-local

# Test docker compose works
docker-compose -f docker-compose.dev.yml up -d

# Test config loading in Go
go test ./internal/shared/infrastructure/config/...
go test ./internal/shared/infrastructure/events/...
go test ./internal/modules/user/application/services/...

# Verify all services can access their configs
docker-compose -f docker-compose.dev.yml ps
docker-compose -f docker-compose.dev.yml logs prometheus | grep "config file"
docker-compose -f docker-compose.dev.yml logs grafana | grep "provisioning"
```

### Phase 4: Cleanup

```bash
# Remove old directories (after confirming everything works)
rm -rf config/
rm -rf docker/config/
rm -rf deployment/configs/

# Remove duplicate files from root configs/
rm -f configs/development.yaml
rm -f configs/production.yaml
rm -f configs/feature_flags.json
# ... etc (all files now in subdirectories)

# Update .gitignore if needed
echo "# Config directories consolidated to configs/" >> .gitignore
```

---

## Impact Analysis

### Files to Move: ~40 files

**Breaking Changes**: None (if migration done carefully)

**Non-Breaking Changes**:
- Path updates in Go code (4 files)
- Path updates in docker-compose files (3 files)
- Documentation updates (CLAUDE.md, README.md)

### Risk Assessment

| Risk | Likelihood | Impact | Mitigation |
|------|------------|--------|------------|
| Config not found at runtime | Medium | High | Thorough testing phase, keep old files until verified |
| Docker volume mount failures | Low | Medium | Test all docker-compose files |
| CI/CD pipeline breaks | Low | High | Update CI/CD configs, test in staging |
| Go code compilation errors | Low | Low | Easy to fix, caught by compiler |

---

## Benefits

### 1. Single Source of Truth
- One location for all configuration
- No confusion about which file to edit
- No duplicate files to keep in sync

### 2. Better Organization
- Logical grouping by purpose
- Easy to find relevant configs
- Clear separation of concerns

### 3. Easier Maintenance
- Update once, works everywhere
- Clear ownership per directory
- Easier onboarding for new developers

### 4. Reduced Errors
- No duplicate file sync issues
- Clear naming conventions
- Consistent paths

### 5. Better Documentation
- README per subdirectory explaining purpose
- Clear configuration guide
- Examples and templates organized

---

## Alternative Considered

### Alternative 1: Keep Multiple Directories
**Pros**: No migration needed
**Cons**: Continues confusion, duplicates remain
**Decision**: Rejected - doesn't solve the problem

### Alternative 2: Use Environment-Based Structure
```
configs/
├── dev/
├── staging/
└── prod/
```
**Pros**: Environment separation
**Cons**: Duplicates configs across environments, harder to manage shared configs
**Decision**: Rejected - purpose-based grouping is clearer

### Alternative 3: Keep Docker Configs Separate
**Pros**: Clear separation between app and infrastructure
**Cons**: Still have duplication, confusing for feature flags
**Decision**: Rejected - better to consolidate with subdirectories

---

## Rollback Plan

If issues are discovered after migration:

```bash
# Restore from git (before cleanup phase)
git checkout HEAD -- config/
git checkout HEAD -- docker/config/
git checkout HEAD -- deployment/configs/
git checkout HEAD -- configs/

# Revert code changes
git checkout HEAD -- internal/shared/infrastructure/config/config.go
git checkout HEAD -- internal/shared/infrastructure/events/nats_event_bus.go
git checkout HEAD -- internal/modules/user/application/services/role_template_service.go
git checkout HEAD -- docker-compose.dev.yml
git checkout HEAD -- docker-compose.production-go-1.25.yml
```

---

## Timeline

| Phase | Duration | Description |
|-------|----------|-------------|
| Phase 1: Create Structure | 30 minutes | Create directories, copy files |
| Phase 2: Update References | 1 hour | Update code and docker-compose files |
| Phase 3: Testing | 2 hours | Comprehensive testing all services |
| Phase 4: Cleanup | 30 minutes | Remove old directories |
| **Total** | **4 hours** | End-to-end migration |

---

## Post-Migration Checklist

- [ ] All services start successfully
- [ ] Application loads correct config per environment
- [ ] Docker Compose works for dev environment
- [ ] Docker Compose works for production environment
- [ ] Prometheus loads configuration
- [ ] Grafana provisions datasources and dashboards
- [ ] Loki starts with correct config
- [ ] Feature flags load correctly
- [ ] Event streams configuration loads
- [ ] Role templates load correctly
- [ ] CI/CD pipeline passes
- [ ] Documentation updated (CLAUDE.md, README.md)
- [ ] Old directories removed
- [ ] Git history cleaned (optional)

---

## Recommendation

**Proceed with consolidation to `configs/` with proposed subdirectory structure.**

**Rationale**:
1. Eliminates confusion and duplicates
2. Clear organization by purpose
3. Low risk with proper testing
4. Long-term maintainability benefits
5. 4-hour migration time is reasonable

**Next Steps**:
1. Review and approve this proposal
2. Create feature branch: `feat/consolidate-configs`
3. Execute Phase 1 (create structure)
4. Execute Phase 2 (update references)
5. Execute Phase 3 (comprehensive testing)
6. Execute Phase 4 (cleanup)
7. Create PR for review
8. Merge to main after approval

---

## Questions & Answers

**Q: Why not just use `/config/` instead of `/configs/`?**
A: `/configs/` is already the primary directory referenced by Go code and most docker-compose files. Less disruption to consolidate there.

**Q: What about secrets and sensitive configs?**
A: Continue using environment variables and `.env.local` for secrets. Never commit sensitive data to `/configs/`.

**Q: Will this affect production deployments?**
A: Minimal impact. Update deployment scripts to reference new paths. Test in staging first.

**Q: Can we do this incrementally?**
A: Yes, but recommend doing it all at once to avoid prolonged confusion. The migration is straightforward enough for a single PR.

---

**Prepared By**: Claude Code (AI Assistant)
**Date**: January 2025
**Status**: Shipped — code-verified 2026-08-08 (see docs/BACKLOG.md §B).
