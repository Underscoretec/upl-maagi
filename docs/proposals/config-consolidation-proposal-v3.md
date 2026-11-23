# Configuration Consolidation Proposal v3 - CI/CD Impact Analysis

## Executive Summary

Consolidate scattered configuration files into a single, well-organized `configs/` directory while preserving service-specific configurations alongside their Dockerfiles.

**Current State**: 4+ config directories with duplicates and confusion
**Proposed State**: 1 organized `configs/` directory + service-specific configs in `docker/`
**Impact**: ~35 file moves, **18 reference updates (including 3 CI/CD workflows)**
**Risk**: Medium (includes CI/CD workflow updates)
**CI/CD Files Affected**: 3 deployment workflows

---

## **NEW: CI/CD Pipeline Impact**

### Workflows Affected

The following GitHub Actions workflows reference `deployment/configs/` and must be updated:

1. `.github/workflows/deploy-vps-self-hosted.yml` (Lines 462-468)
2. `.github/workflows/deploy-vps-optimized.yml` (Lines 192-195)
3. `.github/workflows/deploy-vps.yml` (Lines 284-287)

### Current CI/CD References

All workflows copy 4 config files during VPS deployment:

```bash
# Current paths (WILL BREAK after consolidation)
scp deployment/configs/env.template → /opt/maagi/.env.template
scp deployment/configs/prometheus.yml → /opt/maagi/monitoring/prometheus.yml
scp deployment/configs/grafana-datasource.yml → /opt/maagi/monitoring/grafana/.../prometheus.yml
scp deployment/configs/nginx.conf → /opt/maagi/nginx/nginx.conf

# Garage config (recently added to deploy-vps-self-hosted.yml)
scp docker/garage/garage.toml → /opt/maagi/storage/garage/garage.toml  ✅ NO CHANGE
```

### Required CI/CD Updates

**Change**: Update all 3 workflows to use new paths

```bash
# New paths (after consolidation)
scp configs/deployment/env.template → /opt/maagi/.env.template
scp configs/deployment/prometheus.yml → /opt/maagi/monitoring/prometheus.yml
scp configs/deployment/grafana-datasource.yml → /opt/maagi/monitoring/grafana/.../prometheus.yml
scp configs/deployment/nginx.conf → /opt/maagi/nginx/nginx.conf

# Garage config - STAYS THE SAME
scp docker/garage/garage.toml → /opt/maagi/storage/garage/garage.toml  ✅ NO CHANGE
```

### Specific Line Changes

#### 1. `deploy-vps-self-hosted.yml` (Lines 462-468)

**Before**:
```yaml
# Copy config templates
scp deployment/configs/env.template ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/.env.template
scp deployment/configs/prometheus.yml ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/monitoring/prometheus.yml
scp deployment/configs/grafana-datasource.yml ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/monitoring/grafana/provisioning/datasources/prometheus.yml
scp deployment/configs/nginx.conf ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/nginx/nginx.conf

# Copy Garage S3 config
scp docker/garage/garage.toml ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/storage/garage/garage.toml
```

**After**:
```yaml
# Copy config templates
scp configs/deployment/env.template ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/.env.template
scp configs/deployment/prometheus.yml ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/monitoring/prometheus.yml
scp configs/deployment/grafana-datasource.yml ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/monitoring/grafana/provisioning/datasources/prometheus.yml
scp configs/deployment/nginx.conf ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/nginx/nginx.conf

# Copy Garage S3 config (NO CHANGE - stays in docker/)
scp docker/garage/garage.toml ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/storage/garage/garage.toml
```

#### 2. `deploy-vps-optimized.yml` (Lines 192-195)

**Before**:
```yaml
scp deployment/configs/env.template ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/.env.template &
scp deployment/configs/prometheus.yml ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/monitoring/prometheus.yml &
scp deployment/configs/grafana-datasource.yml ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/monitoring/grafana/provisioning/datasources/prometheus.yml &
scp deployment/configs/nginx.conf ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/nginx/nginx.conf &
```

**After**:
```yaml
scp configs/deployment/env.template ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/.env.template &
scp configs/deployment/prometheus.yml ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/monitoring/prometheus.yml &
scp configs/deployment/grafana-datasource.yml ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/monitoring/grafana/provisioning/datasources/prometheus.yml &
scp configs/deployment/nginx.conf ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/nginx/nginx.conf &
```

#### 3. `deploy-vps.yml` (Lines 284-287)

Same changes as `deploy-vps-optimized.yml` above.

### VPS Deployment Garage Config

**IMPORTANT**: The Garage configuration path is correct and requires NO changes:

```yaml
# ✅ CORRECT - Already uses docker/garage/ path (service-specific)
scp docker/garage/garage.toml ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/storage/garage/garage.toml

# docker-compose.vps.yml (ALSO CORRECT)
volumes:
  - ./storage/garage/garage.toml:/etc/garage.toml:ro  # Mounts from VPS storage
```

**Why this is correct**:
1. `docker/garage/garage.toml` is the **source file** in the repository (service-specific)
2. CI/CD copies it to `/opt/maagi/storage/garage/garage.toml` on VPS (deployment location)
3. docker-compose.vps.yml mounts `./storage/garage/garage.toml` (relative to /opt/maagi/)
4. This follows the v3 principle: service-specific configs stay in `docker/{service}/`

---

## Updated Proposed Structure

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
│   ├── nginx.conf                   # From /deployment/configs/  ⚠️ CI/CD UPDATE
│   ├── env.template                 # From /deployment/configs/  ⚠️ CI/CD UPDATE
│   ├── grafana-datasource.yml       # From /deployment/configs/  ⚠️ CI/CD UPDATE
│   ├── prometheus.yml               # From /deployment/configs/  ⚠️ CI/CD UPDATE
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
│   ├── garage.toml                  # ✅ KEEP HERE - Garage-specific
│   └── README.md                    # ✅ Referenced by CI/CD (NO CHANGE)
│
├── frontend/
│   ├── Dockerfile
│   ├── nginx.conf                   # ✅ KEEP HERE - Frontend nginx
│   └── README.md
│
├── frontend-final/
│   ├── Dockerfile
│   ├── nginx.conf                   # ✅ KEEP HERE - Frontend variant
│   └── README.md
│
├── grpc/
│   ├── Dockerfile
│   ├── docker-compose.grpc.yml
│   ├── monitoring/
│   │   └── prometheus.yml           # ✅ KEEP HERE - gRPC-specific monitoring
│   └── README.md
│
└── ... (other services)
```

---

## Updated Migration Plan

### Phase 1: Preparation & Validation

#### 1.1: Create Feature Branch
```bash
git checkout -b feat/consolidate-configs-v3
```

#### 1.2: Create New Directory Structure
```bash
mkdir -p configs/{app,features,events,roles,monitoring/{prometheus,grafana/{provisioning/{datasources,dashboards},dashboards},loki,alloy},deployment,performance}
```

#### 1.3: Validate CI/CD Current State
```bash
# Verify all deployment workflows reference deployment/configs/
grep -n "deployment/configs" .github/workflows/deploy-vps*.yml

# Expected: 12 references across 3 files
# deploy-vps-self-hosted.yml: 4 references (lines 462-465)
# deploy-vps-optimized.yml: 4 references (lines 192-195)
# deploy-vps.yml: 4 references (lines 284-287)
```

### Phase 2: Move Shared Configs

#### 2.1: Move Deployment Configs (⚠️ CI/CD Impact)
```bash
# Move deployment configs
mv deployment/configs/env.template configs/deployment/
mv deployment/configs/prometheus.yml configs/deployment/
mv deployment/configs/grafana-datasource.yml configs/deployment/
mv deployment/configs/nginx.conf configs/deployment/
mv deployment/configs/README.md configs/deployment/

# Verify old directory is now empty (except .gitkeep if any)
ls -la deployment/configs/
```

#### 2.2: Move Monitoring Configs
```bash
# Prometheus
mv docker/config/prometheus/prometheus.dev.yml configs/monitoring/prometheus/
mv configs/prometheus-go-1.25.yml configs/monitoring/prometheus/

# Grafana
mv docker/config/grafana/provisioning configs/monitoring/grafana/
mv configs/grafana-dashboard-*.json configs/monitoring/grafana/dashboards/

# Loki
mv docker/config/loki/loki-config.yml configs/monitoring/loki/

# Alloy
mv docker/config/alloy/config.alloy configs/monitoring/alloy/
```

#### 2.3: Move Application Configs
```bash
# App configs
mv configs/development.yaml configs/app/
mv configs/production.yaml configs/app/
mv configs/staging-go-1.25.yaml configs/app/
mv configs/production-go-1.25.yaml configs/app/
mv configs/.env.example configs/app/

# Feature flags
mv configs/feature_flags.json configs/features/
mv configs/grpc_deployment.yaml configs/features/

# Event streams
mv configs/event_streams.json configs/events/
mv configs/event_streams.schema.json configs/events/

# Role templates
mv configs/role_templates/* configs/roles/

# Performance
mv configs/performance/gc-config.yaml configs/performance/
```

### Phase 3: Update CI/CD Workflows (⚠️ CRITICAL)

#### 3.1: Update deploy-vps-self-hosted.yml
```bash
# Edit .github/workflows/deploy-vps-self-hosted.yml
# Lines 462-465: Change deployment/configs/ → configs/deployment/

# BEFORE:
scp deployment/configs/env.template ...
scp deployment/configs/prometheus.yml ...
scp deployment/configs/grafana-datasource.yml ...
scp deployment/configs/nginx.conf ...

# AFTER:
scp configs/deployment/env.template ...
scp configs/deployment/prometheus.yml ...
scp configs/deployment/grafana-datasource.yml ...
scp configs/deployment/nginx.conf ...

# Line 468: Garage config STAYS THE SAME
scp docker/garage/garage.toml ...  # NO CHANGE
```

#### 3.2: Update deploy-vps-optimized.yml
```bash
# Edit .github/workflows/deploy-vps-optimized.yml
# Lines 192-195: Change deployment/configs/ → configs/deployment/

# Same changes as deploy-vps-self-hosted.yml
```

#### 3.3: Update deploy-vps.yml
```bash
# Edit .github/workflows/deploy-vps.yml
# Lines 284-287: Change deployment/configs/ → configs/deployment/

# Same changes as deploy-vps-self-hosted.yml
```

#### 3.4: Verify CI/CD Updates
```bash
# Verify new paths
grep -n "configs/deployment" .github/workflows/deploy-vps*.yml

# Expected: 12 references across 3 files (same count as before)

# Verify garage.toml still references docker/
grep -n "docker/garage/garage.toml" .github/workflows/deploy-vps*.yml

# Expected: 1 reference in deploy-vps-self-hosted.yml
```

### Phase 4: Update Docker Compose Files

#### 4.1: Update docker-compose.dev.yml
```yaml
services:
  # Prometheus - update path
  prometheus:
    volumes:
      - ./configs/monitoring/prometheus/prometheus.dev.yml:/etc/prometheus/prometheus.yml:ro

  # Grafana - update path
  grafana:
    volumes:
      - ./configs/monitoring/grafana/provisioning:/etc/grafana/provisioning

  # Loki - update path
  loki:
    volumes:
      - ./configs/monitoring/loki/loki-config.yml:/etc/loki/local-config.yaml:ro

  # Alloy - update path
  alloy:
    volumes:
      - ./configs/monitoring/alloy/config.alloy:/etc/alloy/config.alloy:ro

  # Garage - NO CHANGE (already correct)
  garage:
    volumes:
      - ./docker/garage/garage.toml:/etc/garage.toml:ro  # KEEP AS IS
```

#### 4.2: Update docker-compose.vps.yml
```yaml
# Garage config - NO CHANGE (already uses ./storage/garage/garage.toml)
garage:
  volumes:
    - ./storage/garage/garage.toml:/etc/garage.toml:ro  # KEEP AS IS
```

### Phase 5: Update Application Code

#### 5.1: Update Config Loading Paths
```bash
# Update Go code that loads configs
# Search for old paths
grep -r "configs/development.yaml" internal/ cmd/
grep -r "configs/production.yaml" internal/ cmd/
grep -r "configs/feature_flags.json" internal/ cmd/

# Update to:
# configs/app/development.yaml
# configs/app/production.yaml
# configs/features/feature_flags.json
```

### Phase 6: Create Documentation

#### 6.1: Update configs/README.md
```markdown
# MAAGI Configuration

## Directory Structure

### Shared Application & Infrastructure Configs
This directory contains shared configuration used across services and environments.

**DO NOT** put service-specific configs here. Service configs belong in `docker/{service}/`.

### Directory Guide

- `app/`: Application runtime (development.yaml, production.yaml)
- `features/`: Feature flags and experimental features
- `events/`: Event streaming and messaging
- `roles/`: RBAC role templates
- `monitoring/`: Shared monitoring (Prometheus, Grafana, Loki, Alloy)
- `deployment/`: **VPS deployment configs (used by CI/CD)**
- `performance/`: Performance tuning

### Service-Specific Configs

Located in `docker/{service}/`:
- `docker/garage/garage.toml` - Garage S3 storage (referenced by CI/CD)
- `docker/frontend/nginx.conf` - Frontend nginx
- `docker/grpc/monitoring/prometheus.yml` - gRPC-specific monitoring

### CI/CD Integration

The following configs are copied by GitHub Actions workflows during VPS deployment:
- `configs/deployment/env.template` → VPS .env file
- `configs/deployment/prometheus.yml` → VPS monitoring config
- `configs/deployment/grafana-datasource.yml` → VPS Grafana config
- `configs/deployment/nginx.conf` → VPS nginx config
- `docker/garage/garage.toml` → VPS Garage config (service-specific)

See `.github/workflows/deploy-vps-*.yml` for deployment automation.
```

#### 6.2: Add Service README Files
```bash
# Already covered in v2 proposal
```

### Phase 7: Testing & Validation

#### 7.1: Local Testing
```bash
# Test docker-compose with new paths
docker-compose -f docker-compose.dev.yml config > /dev/null
echo "✓ docker-compose.dev.yml is valid"

# Start services to verify volume mounts
docker-compose -f docker-compose.dev.yml up -d
docker-compose ps  # Check all services are running
docker-compose down
```

#### 7.2: CI/CD Testing
```bash
# Validate workflow syntax
docker run --rm -v "${PWD}:/repo" rhysd/actionlint:latest -color /repo/.github/workflows/deploy-vps-self-hosted.yml
docker run --rm -v "${PWD}:/repo" rhysd/actionlint:latest -color /repo/.github/workflows/deploy-vps-optimized.yml
docker run --rm -v "${PWD}:/repo" rhysd/actionlint:latest -color /repo/.github/workflows/deploy-vps.yml
```

#### 7.3: Manual Deployment Test
```bash
# Test file paths exist before triggering workflow
test -f configs/deployment/env.template && echo "✓ env.template exists"
test -f configs/deployment/prometheus.yml && echo "✓ prometheus.yml exists"
test -f configs/deployment/grafana-datasource.yml && echo "✓ grafana-datasource.yml exists"
test -f configs/deployment/nginx.conf && echo "✓ nginx.conf exists"
test -f docker/garage/garage.toml && echo "✓ garage.toml exists"
```

#### 7.4: Trigger Test Deployment
```bash
# Option 1: Push to feature branch and manually dispatch workflow
git push origin feat/consolidate-configs-v3

# Option 2: Merge to main (after PR approval)
# Automatic deployment will test the changes
```

---

## Migration Impact (Updated for v3)

### Files to Move: ~35 files
(Same as v2 - keeping service-specific configs in place)

### **Code Updates: 18 total (increased from 9 due to CI/CD)**

#### CI/CD Workflows: **3 files** (NEW)
- `.github/workflows/deploy-vps-self-hosted.yml` - 4 path updates (lines 462-465)
- `.github/workflows/deploy-vps-optimized.yml` - 4 path updates (lines 192-195)
- `.github/workflows/deploy-vps.yml` - 4 path updates (lines 284-287)

#### Go Code: 4 files (same as v2)
- Update config loading paths for app configs, feature flags, event streams

#### Docker Compose: 3 files (same as v2)
- `docker-compose.dev.yml` - monitoring path updates
- `docker-compose.vps.yml` - verify garage path (already correct)

#### Documentation: 2 files (same as v2)
- `configs/README.md` - create/update with CI/CD section
- Service README files in docker/ subdirectories

### **Risk Level: MEDIUM** (increased from LOW)

#### Why Medium Risk?
- ⚠️ **CI/CD workflows affected**: 3 deployment pipelines must be updated
- ⚠️ **Production deployment impact**: Incorrect paths will cause deployment failures
- ⚠️ **Testing required**: Must test workflows before merging to main
- ✅ **Mitigation**: Validate file paths before triggering deployment
- ✅ **Rollback**: Simple to revert (just git revert)

#### Risk Mitigation
1. ✅ Test workflow syntax with actionlint
2. ✅ Verify file paths exist before deployment
3. ✅ Test on staging environment first
4. ✅ Manual deployment verification
5. ✅ Keep PR open for review before merging

---

## Comparison: v2 vs v3

| Aspect | v2 Proposal | v3 Proposal (CI/CD Analysis) |
|--------|-------------|------------------------------|
| Garage config | Keep in docker/garage/ | Keep in docker/garage/ ✓ |
| Deployment configs | Move to configs/deployment/ | Move to configs/deployment/ ✓ |
| **CI/CD workflows** | **Not analyzed** | **3 workflows need updates** ⚠️ |
| **CI/CD path changes** | **Not documented** | **12 path updates documented** ⚠️ |
| **Testing plan** | Basic | **Includes CI/CD validation** ✓ |
| **Risk level** | Low | **Medium (CI/CD impact)** ⚠️ |
| Migration phases | 4 phases | **7 phases (includes CI/CD)** ✓ |

**Key Addition**: v3 adds comprehensive CI/CD impact analysis and workflow update procedures.

---

## Benefits of v3 Approach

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
✅ **CI/CD workflows reference correct paths**

### For CI/CD Integration
✅ **Clear documentation of CI/CD dependencies**
✅ **Deployment configs consolidated in one location**
✅ **Service-specific configs remain stable (no CI/CD changes)**
✅ **Testing plan includes workflow validation**

---

## Rollback Plan

If issues arise after deployment:

### Quick Rollback (Git)
```bash
# Revert the consolidation commit
git revert <consolidation-commit-sha>
git push origin main

# Workflows will automatically use old paths
# No manual intervention needed
```

### Manual Rollback (Emergency)
```bash
# On VPS, configs are already in place (copied during deployment)
# No action needed on VPS side

# Repository rollback
git reset --hard <previous-commit>
git push --force origin main  # Use with caution!
```

---

## Checklist for Implementation

### Pre-Migration
- [ ] Create feature branch `feat/consolidate-configs-v3`
- [ ] Create new `configs/` directory structure
- [ ] Verify CI/CD workflows reference deployment/configs/

### Migration
- [ ] Move shared configs to `configs/`
- [ ] Update CI/CD workflows (all 3 files)
- [ ] Update docker-compose files
- [ ] Update Go code config paths
- [ ] Create configs/README.md with CI/CD section
- [ ] Add service README files

### Testing
- [ ] Validate docker-compose syntax
- [ ] Validate workflow syntax with actionlint
- [ ] Verify all config file paths exist
- [ ] Test local docker-compose startup
- [ ] Manual workflow dispatch test

### Deployment
- [ ] Create PR with detailed changes
- [ ] Code review (focus on CI/CD changes)
- [ ] Test deployment to staging (if available)
- [ ] Merge to main
- [ ] Monitor first production deployment
- [ ] Verify VPS services after deployment

### Post-Migration
- [ ] Remove old empty directories
- [ ] Update any external documentation
- [ ] Create rollback plan documentation
- [ ] Update team wiki/docs

---

## Updated Recommendation

**Proceed with v3 consolidation approach** with the following priorities:

### High Priority (CI/CD Critical)
1. ✅ Update all 3 deployment workflows with new paths
2. ✅ Test workflow syntax before merging
3. ✅ Verify file paths exist before deployment

### Medium Priority (Code Updates)
4. ✅ Update docker-compose volume mounts
5. ✅ Update Go code config loading paths
6. ✅ Create comprehensive configs/README.md

### Low Priority (Documentation)
7. ✅ Add service README files
8. ✅ Update external documentation

**Rationale**:
- CI/CD changes are critical - deployment will fail if paths are wrong
- Must test workflows before merging to main
- Service configs correctly stay in docker/ (no CI/CD impact)
- Shared configs centralized in configs/ (CI/CD needs updates)
- Comprehensive testing plan reduces deployment risk

---

## Next Steps

1. ✅ Review v3 proposal (with CI/CD analysis)
2. ✅ Approve approach and understand CI/CD risks
3. Create branch: `feat/consolidate-configs-v3`
4. Execute Phases 1-7 (including CI/CD updates)
5. **Test CI/CD workflows before merging**
6. Create PR with CI/CD changes highlighted
7. Manual deployment test to staging
8. Merge after approval
9. Monitor production deployment

---

**Prepared By**: Claude Code (AI Assistant)
**Date**: January 16, 2025
**Version**: 3.0
**Status**: Proposal - Ready for Implementation
**Changes from v2**: Added comprehensive CI/CD impact analysis, workflow update procedures, and testing plan
**Risk Assessment**: MEDIUM (CI/CD workflow changes)
