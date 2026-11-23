# Configuration Consolidation - Complete Implementation Guide

## Executive Summary

**Comprehensive guide for consolidating MAAGI configuration files into a single, well-organized structure.**

**Current State**: 4+ config directories with duplicates and confusion
**Target State**: 1 organized `configs/` directory + service-specific configs in `docker/`
**Total Impact**:
- ~35 files to move
- 7 Go files to update
- 3 docker-compose files to update
- 3 CI/CD workflows to update
- **Total: 22 file updates + 35 file moves**

**Risk Level**: MEDIUM (due to CI/CD workflow changes)
**Estimated Time**: 6-8 hours (including comprehensive testing)

---

## Table of Contents

1. [Target Directory Structure](#target-directory-structure)
2. [Configuration Organization Principles](#configuration-organization-principles)
3. [Complete File Migration Map](#complete-file-migration-map)
4. [Code Changes Required](#code-changes-required)
   - [Go Code Updates](#go-code-updates)
   - [Docker Compose Updates](#docker-compose-updates)
   - [CI/CD Workflow Updates](#cicd-workflow-updates)
5. [Step-by-Step Implementation](#step-by-step-implementation)
6. [Testing & Validation](#testing--validation)
7. [Rollback Procedures](#rollback-procedures)

---

## Target Directory Structure

### Shared Application & Infrastructure Configs → `configs/`

```
configs/                              # Single source of truth for shared configs
├── README.md                         # Configuration guide with CI/CD integration notes
│
├── app/                              # Application configuration
│   ├── development.yaml             # From /configs/
│   ├── production.yaml              # From /configs/
│   ├── staging-go-1.25.yaml         # From /configs/
│   ├── production-go-1.25.yaml      # From /configs/
│   └── .env.example                 # From /configs/
│
├── features/                         # Feature flags and toggles
│   ├── feature_flags.json           # From /configs/ (remove docker/config duplicate)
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
│   ├── nginx.conf                   # From /deployment/configs/  ⚠️ CI/CD IMPACT
│   ├── env.template                 # From /deployment/configs/  ⚠️ CI/CD IMPACT
│   ├── grafana-datasource.yml       # From /deployment/configs/  ⚠️ CI/CD IMPACT
│   ├── prometheus.yml               # From /deployment/configs/  ⚠️ CI/CD IMPACT
│   └── README.md                    # From /deployment/configs/
│
└── performance/                      # Performance tuning
    └── gc-config.yaml               # From /configs/performance/
```

### Service-Specific Configs → Stay in `docker/{service}/`

```
docker/
├── garage/
│   ├── Dockerfile
│   ├── garage.toml                  # ✅ KEEP HERE - Garage-specific, referenced by CI/CD
│   └── README.md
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
└── grpc/
    ├── Dockerfile
    ├── docker-compose.grpc.yml
    ├── monitoring/
    │   └── prometheus.yml           # ✅ KEEP HERE - gRPC-specific monitoring
    └── README.md
```

---

## Configuration Organization Principles

### Shared Configs → `configs/`
**Criteria**:
- Used by multiple services
- Application-level configuration
- Infrastructure shared across services
- Environment-specific settings (dev, staging, prod)

**Examples**: `development.yaml`, `feature_flags.json`, Grafana dashboards, event streams

### Service-Specific Configs → `docker/{service}/`
**Criteria**:
- Tightly coupled to one service
- Service deployment configuration
- Container-specific settings
- Not shared with other services

**Examples**: `garage.toml`, Frontend `nginx.conf`, gRPC Prometheus config

---

## Complete File Migration Map

### Files to Move (35 total)

#### Application Configs (5 files)
```bash
configs/development.yaml              → configs/app/development.yaml
configs/production.yaml               → configs/app/production.yaml
configs/staging-go-1.25.yaml          → configs/app/staging-go-1.25.yaml
configs/production-go-1.25.yaml       → configs/app/production-go-1.25.yaml
configs/.env.example                  → configs/app/.env.example
```

#### Feature Flags (2 files)
```bash
configs/feature_flags.json            → configs/features/feature_flags.json
configs/grpc_deployment.yaml          → configs/features/grpc_deployment.yaml

# DELETE DUPLICATE:
docker/config/feature_flags.json      → DELETE (use configs/features/feature_flags.json)
```

#### Event Streams (2 files)
```bash
configs/event_streams.json            → configs/events/event_streams.json
configs/event_streams.schema.json     → configs/events/event_streams.schema.json
```

#### Role Templates (3 files)
```bash
configs/role_templates/real-estate-enterprise.yaml      → configs/roles/real-estate-enterprise.yaml
configs/role_templates/real-estate-professional.yaml    → configs/roles/real-estate-professional.yaml
configs/role_templates/real-estate-starter.yaml         → configs/roles/real-estate-starter.yaml
```

#### Monitoring - Prometheus (2 files)
```bash
docker/config/prometheus/prometheus.dev.yml   → configs/monitoring/prometheus/prometheus.dev.yml
configs/prometheus-go-1.25.yml                → configs/monitoring/prometheus/prometheus-go-1.25.yml
```

#### Monitoring - Grafana (12 files)
```bash
# Provisioning configs
docker/config/grafana/provisioning/datasources/prometheus.yml  → configs/monitoring/grafana/provisioning/datasources/prometheus.yml
docker/config/grafana/provisioning/datasources/loki.yml        → configs/monitoring/grafana/provisioning/datasources/loki.yml
docker/config/grafana/provisioning/dashboards/dashboards.yml   → configs/monitoring/grafana/provisioning/dashboards/dashboards.yml

# Provisioned dashboards (automatically loaded)
docker/config/grafana/provisioning/dashboards/working-dashboard.json         → configs/monitoring/grafana/provisioning/dashboards/working-dashboard.json
docker/config/grafana/provisioning/dashboards/logs-dashboard.json            → configs/monitoring/grafana/provisioning/dashboards/logs-dashboard.json
docker/config/grafana/provisioning/dashboards/grpc-migration-dashboard.json  → configs/monitoring/grafana/provisioning/dashboards/grpc-migration-dashboard.json
docker/config/grafana/provisioning/dashboards/nats-events-dashboard.json     → configs/monitoring/grafana/provisioning/dashboards/nats-events-dashboard.json

# Standalone dashboards (manual import)
configs/grafana-dashboard-simple.json      → configs/monitoring/grafana/dashboards/grafana-dashboard-simple.json
configs/grafana-dashboard-grpc.json        → configs/monitoring/grafana/dashboards/grafana-dashboard-grpc.json
configs/grafana-dashboard-go-1.25.json     → configs/monitoring/grafana/dashboards/grafana-dashboard-go-1.25.json
configs/grafana-dashboard-nats-events.json → configs/monitoring/grafana/dashboards/grafana-dashboard-nats-events.json

# DELETE DUPLICATES:
docker/config/grafana-dashboard-*.json     → DELETE (duplicates of configs/ files)
```

#### Monitoring - Loki (1 file)
```bash
docker/config/loki/loki-config.yml    → configs/monitoring/loki/loki-config.yml
```

#### Monitoring - Alloy (1 file)
```bash
docker/config/alloy/config.alloy      → configs/monitoring/alloy/config.alloy
```

#### Deployment Configs (5 files)
```bash
deployment/configs/nginx.conf              → configs/deployment/nginx.conf
deployment/configs/env.template            → configs/deployment/env.template
deployment/configs/grafana-datasource.yml  → configs/deployment/grafana-datasource.yml
deployment/configs/prometheus.yml          → configs/deployment/prometheus.yml
deployment/configs/README.md               → configs/deployment/README.md
```

#### Performance (1 file)
```bash
configs/performance/gc-config.yaml    → configs/performance/gc-config.yaml  # Already in place
```

### Files to Keep in Place (4 files)

```bash
# ✅ NO CHANGE - Service-specific configs stay in docker/
docker/garage/garage.toml              # Garage S3 storage config (referenced by CI/CD)
docker/frontend/nginx.conf             # Frontend nginx config
docker/frontend-final/nginx.conf       # Frontend variant nginx config
docker/grpc/monitoring/prometheus.yml  # gRPC-specific Prometheus config
```

---

## Code Changes Required

### Go Code Updates

#### 1. `internal/shared/infrastructure/config/config.go`

**Purpose**: Update config file loading path

**Location**: Config file path setup

**Change**:
```go
// BEFORE
viper.AddConfigPath("./configs")

// AFTER
viper.AddConfigPath("./configs/app")
```

**Impact**: Application will load environment configs from new location

---

#### 2. `internal/shared/infrastructure/events/nats_event_bus.go`

**Purpose**: Update event streams config path

**Location**: Stream config loader initialization

**Change**:
```go
// BEFORE
configLoader: NewStreamConfigLoader("configs/event_streams.json", logger)

// AFTER
configLoader: NewStreamConfigLoader("configs/events/event_streams.json", logger)
```

**Impact**: NATS event bus will load stream configuration from new location

---

#### 3. `internal/modules/user/application/services/role_template_service.go`

**Purpose**: Update role templates directory path

**Location**: Role template service initialization

**Change**:
```go
// BEFORE
templateBaseDir: "configs/role_templates"

// AFTER
templateBaseDir: "configs/roles"
```

**Impact**: Role template service will load YAML templates from new location

---

#### 4. Search for Additional Config References

**Command to find all config references**:
```bash
# Search for hardcoded config paths
grep -r "configs/" internal/ cmd/ --include="*.go" | grep -v "configs/app" | grep -v "configs/events" | grep -v "configs/roles"

# Search for feature flags references
grep -r "feature_flags.json" internal/ cmd/ --include="*.go"

# Search for performance config references
grep -r "gc-config.yaml" internal/ cmd/ --include="*.go"
```

**Likely Additional Files** (verify with grep):
- Any code loading `configs/feature_flags.json` → update to `configs/features/feature_flags.json`
- Any code loading `configs/performance/gc-config.yaml` → update to `configs/performance/gc-config.yaml` (already correct)
- Any code loading `configs/grpc_deployment.yaml` → update to `configs/features/grpc_deployment.yaml`

---

### Docker Compose Updates

#### 1. `docker-compose.dev.yml`

**Purpose**: Development environment configuration

**Changes Required**:

```yaml
# PROMETHEUS SERVICE
services:
  prometheus:
    volumes:
      # BEFORE
      - ./docker/config/prometheus/prometheus.dev.yml:/etc/prometheus/prometheus.yml:ro
      # AFTER
      - ./configs/monitoring/prometheus/prometheus.dev.yml:/etc/prometheus/prometheus.yml:ro

# GRAFANA SERVICE
  grafana:
    volumes:
      # BEFORE
      - ./docker/config/grafana/provisioning:/etc/grafana/provisioning
      # AFTER
      - ./configs/monitoring/grafana/provisioning:/etc/grafana/provisioning

# LOKI SERVICE
  loki:
    volumes:
      # BEFORE
      - ./docker/config/loki/loki-config.yml:/etc/loki/local-config.yaml:ro
      # AFTER
      - ./configs/monitoring/loki/loki-config.yml:/etc/loki/local-config.yaml:ro

# ALLOY SERVICE
  alloy:
    volumes:
      # BEFORE
      - ./docker/config/alloy/config.alloy:/etc/alloy/config.alloy:ro
      # AFTER
      - ./configs/monitoring/alloy/config.alloy:/etc/alloy/config.alloy:ro

# GARAGE SERVICE - NO CHANGE
  garage:
    volumes:
      - ./docker/garage/garage.toml:/etc/garage.toml:ro  # ✅ KEEP AS IS
```

---

#### 2. `docker-compose.production-go-1.25.yml`

**Purpose**: Production Go 1.25 environment configuration

**Changes Required**:

```yaml
services:
  maagi-api:
    environment:
      # BEFORE
      - CONFIG_FILE=/app/configs/production-go-1.25.yaml
      # AFTER
      - CONFIG_FILE=/app/configs/app/production-go-1.25.yaml

    volumes:
      # NO CHANGE - Still mounts entire configs directory
      - ./configs:/app/configs:ro
```

---

#### 3. `docker-compose.vps.yml`

**Purpose**: VPS production deployment configuration

**Changes Required**:

```yaml
# GARAGE SERVICE - NO CHANGE (already correct)
services:
  garage:
    volumes:
      - ./storage/garage/garage.toml:/etc/garage.toml:ro  # ✅ KEEP AS IS
```

**Note**: VPS uses `./storage/garage/garage.toml` which is mounted from VPS filesystem, not repository. No change needed.

---

#### 4. `docker/grpc/docker-compose.grpc.yml`

**Purpose**: gRPC service development configuration

**Changes Required**:

```yaml
services:
  grafana:
    volumes:
      # BEFORE
      - ../config:/app/configs
      - ../config/grafana-dashboard-grpc.json:/etc/grafana/provisioning/dashboards/grpc-dashboard.json

      # AFTER
      - ../../configs:/app/configs
      - ../../configs/monitoring/grafana/dashboards/grafana-dashboard-grpc.json:/etc/grafana/provisioning/dashboards/grpc-dashboard.json
```

**Note**: Path changes from `../config` to `../../configs` because starting from `docker/grpc/`

---

### CI/CD Workflow Updates

#### 1. `.github/workflows/deploy-vps-self-hosted.yml`

**Purpose**: Primary VPS deployment workflow

**Location**: Lines 462-468 (Config file copy section)

**Changes Required**:

```yaml
# BEFORE (Lines 462-468)
- name: Copy configuration files
  run: |
    # Copy config templates
    scp deployment/configs/env.template ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/.env.template
    scp deployment/configs/prometheus.yml ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/monitoring/prometheus.yml
    scp deployment/configs/grafana-datasource.yml ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/monitoring/grafana/provisioning/datasources/prometheus.yml
    scp deployment/configs/nginx.conf ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/nginx/nginx.conf

    # Copy Garage S3 config
    scp docker/garage/garage.toml ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/storage/garage/garage.toml

# AFTER
- name: Copy configuration files
  run: |
    # Copy config templates
    scp configs/deployment/env.template ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/.env.template
    scp configs/deployment/prometheus.yml ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/monitoring/prometheus.yml
    scp configs/deployment/grafana-datasource.yml ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/monitoring/grafana/provisioning/datasources/prometheus.yml
    scp configs/deployment/nginx.conf ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/nginx/nginx.conf

    # Copy Garage S3 config (NO CHANGE - stays in docker/)
    scp docker/garage/garage.toml ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/storage/garage/garage.toml
```

**Summary**: 4 path changes from `deployment/configs/` → `configs/deployment/`, garage path unchanged

---

#### 2. `.github/workflows/deploy-vps-optimized.yml`

**Purpose**: Optimized VPS deployment workflow (parallel operations)

**Location**: Lines 192-195 (Parallel config file copy)

**Changes Required**:

```yaml
# BEFORE (Lines 192-195)
- name: Copy configuration files (parallel)
  run: |
    scp deployment/configs/env.template ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/.env.template &
    scp deployment/configs/prometheus.yml ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/monitoring/prometheus.yml &
    scp deployment/configs/grafana-datasource.yml ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/monitoring/grafana/provisioning/datasources/prometheus.yml &
    scp deployment/configs/nginx.conf ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/nginx/nginx.conf &
    wait

# AFTER
- name: Copy configuration files (parallel)
  run: |
    scp configs/deployment/env.template ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/.env.template &
    scp configs/deployment/prometheus.yml ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/monitoring/prometheus.yml &
    scp configs/deployment/grafana-datasource.yml ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/monitoring/grafana/provisioning/datasources/prometheus.yml &
    scp configs/deployment/nginx.conf ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/nginx/nginx.conf &
    wait
```

**Summary**: 4 path changes from `deployment/configs/` → `configs/deployment/`

---

#### 3. `.github/workflows/deploy-vps.yml`

**Purpose**: Standard VPS deployment workflow

**Location**: Lines 284-287 (Config file copy section)

**Changes Required**:

```yaml
# BEFORE (Lines 284-287)
- name: Copy configuration files
  run: |
    scp deployment/configs/env.template ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/.env.template
    scp deployment/configs/prometheus.yml ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/monitoring/prometheus.yml
    scp deployment/configs/grafana-datasource.yml ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/monitoring/grafana/provisioning/datasources/prometheus.yml
    scp deployment/configs/nginx.conf ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/nginx/nginx.conf

# AFTER
- name: Copy configuration files
  run: |
    scp configs/deployment/env.template ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/.env.template
    scp configs/deployment/prometheus.yml ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/monitoring/prometheus.yml
    scp configs/deployment/grafana-datasource.yml ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/monitoring/grafana/provisioning/datasources/prometheus.yml
    scp configs/deployment/nginx.conf ${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/opt/maagi/nginx/nginx.conf
```

**Summary**: 4 path changes from `deployment/configs/` → `configs/deployment/`

---

### Summary of All Code Changes

| File Category | Files to Update | Change Type |
|---------------|-----------------|-------------|
| **Go Code** | 3-4 files | Path string updates |
| **Docker Compose** | 4 files | Volume mount path updates |
| **CI/CD Workflows** | 3 files | scp path updates (12 total path changes) |
| **Documentation** | 2+ files | Update CLAUDE.md, README.md |
| **Total** | **12-13 files** | All non-breaking path updates |

---

## Step-by-Step Implementation

### Phase 1: Preparation (30 minutes)

#### 1.1: Create Feature Branch
```bash
git checkout main
git pull origin main
git checkout -b feat/consolidate-configs-complete
```

#### 1.2: Backup Current State
```bash
# Create backup of current configs (safety measure)
tar czf ~/maagi-config-backup-$(date +%Y%m%d-%H%M%S).tar.gz \
  configs/ config/ docker/config/ deployment/configs/
```

#### 1.3: Create New Directory Structure
```bash
# Create all subdirectories
mkdir -p configs/app
mkdir -p configs/features
mkdir -p configs/events
mkdir -p configs/roles
mkdir -p configs/monitoring/prometheus
mkdir -p configs/monitoring/grafana/provisioning/datasources
mkdir -p configs/monitoring/grafana/provisioning/dashboards
mkdir -p configs/monitoring/grafana/dashboards
mkdir -p configs/monitoring/loki
mkdir -p configs/monitoring/alloy
mkdir -p configs/deployment
mkdir -p configs/performance
```

#### 1.4: Verify Current CI/CD References
```bash
# Confirm baseline before changes
grep -n "deployment/configs" .github/workflows/deploy-vps*.yml

# Expected output: 12 references across 3 files
```

---

### Phase 2: Move Configuration Files (1 hour)

#### 2.1: Move Application Configs
```bash
# Move app configs
git mv configs/development.yaml configs/app/
git mv configs/production.yaml configs/app/
git mv configs/staging-go-1.25.yaml configs/app/
git mv configs/production-go-1.25.yaml configs/app/
git mv configs/.env.example configs/app/
```

#### 2.2: Move Feature Flags
```bash
# Move feature flags
git mv configs/feature_flags.json configs/features/
git mv configs/grpc_deployment.yaml configs/features/

# Delete duplicate in docker/config/
git rm docker/config/feature_flags.json
```

#### 2.3: Move Event Streams
```bash
# Move event configs
git mv configs/event_streams.json configs/events/
git mv configs/event_streams.schema.json configs/events/
```

#### 2.4: Move Role Templates
```bash
# Move role templates
git mv configs/role_templates/real-estate-enterprise.yaml configs/roles/
git mv configs/role_templates/real-estate-professional.yaml configs/roles/
git mv configs/role_templates/real-estate-starter.yaml configs/roles/

# Remove old directory
rmdir configs/role_templates/
```

#### 2.5: Move Monitoring Configs
```bash
# Prometheus
git mv docker/config/prometheus/prometheus.dev.yml configs/monitoring/prometheus/
git mv configs/prometheus-go-1.25.yml configs/monitoring/prometheus/

# Grafana - Provisioning
git mv docker/config/grafana/provisioning/datasources/prometheus.yml configs/monitoring/grafana/provisioning/datasources/
git mv docker/config/grafana/provisioning/datasources/loki.yml configs/monitoring/grafana/provisioning/datasources/
git mv docker/config/grafana/provisioning/dashboards/dashboards.yml configs/monitoring/grafana/provisioning/dashboards/

# Grafana - Provisioned dashboards
git mv docker/config/grafana/provisioning/dashboards/*.json configs/monitoring/grafana/provisioning/dashboards/

# Grafana - Standalone dashboards
git mv configs/grafana-dashboard-simple.json configs/monitoring/grafana/dashboards/
git mv configs/grafana-dashboard-grpc.json configs/monitoring/grafana/dashboards/
git mv configs/grafana-dashboard-go-1.25.json configs/monitoring/grafana/dashboards/
git mv configs/grafana-dashboard-nats-events.json configs/monitoring/grafana/dashboards/

# Delete duplicates
git rm docker/config/grafana-dashboard-*.json 2>/dev/null || true

# Loki
git mv docker/config/loki/loki-config.yml configs/monitoring/loki/

# Alloy
git mv docker/config/alloy/config.alloy configs/monitoring/alloy/
```

#### 2.6: Move Deployment Configs
```bash
# Move deployment configs
git mv deployment/configs/nginx.conf configs/deployment/
git mv deployment/configs/env.template configs/deployment/
git mv deployment/configs/grafana-datasource.yml configs/deployment/
git mv deployment/configs/prometheus.yml configs/deployment/
git mv deployment/configs/README.md configs/deployment/
```

#### 2.7: Verify File Moves
```bash
# Verify new structure
tree configs/ -L 3

# Verify service-specific configs stayed in place
test -f docker/garage/garage.toml && echo "✓ Garage config in place"
test -f docker/frontend/nginx.conf && echo "✓ Frontend config in place"
test -f docker/grpc/monitoring/prometheus.yml && echo "✓ gRPC config in place"
```

---

### Phase 3: Update Code References (2 hours)

#### 3.1: Update Go Code

**File 1: `internal/shared/infrastructure/config/config.go`**
```bash
# Find and update config path
sed -i.bak 's|AddConfigPath("./configs")|AddConfigPath("./configs/app")|g' \
  internal/shared/infrastructure/config/config.go

# Verify change
grep 'AddConfigPath' internal/shared/infrastructure/config/config.go
```

**File 2: `internal/shared/infrastructure/events/nats_event_bus.go`**
```bash
# Update event streams path
sed -i.bak 's|configs/event_streams.json|configs/events/event_streams.json|g' \
  internal/shared/infrastructure/events/nats_event_bus.go

# Verify change
grep 'event_streams.json' internal/shared/infrastructure/events/nats_event_bus.go
```

**File 3: `internal/modules/user/application/services/role_template_service.go`**
```bash
# Update role templates path
sed -i.bak 's|configs/role_templates|configs/roles|g' \
  internal/modules/user/application/services/role_template_service.go

# Verify change
grep 'templateBaseDir' internal/modules/user/application/services/role_template_service.go
```

**Find Additional References**
```bash
# Search for any remaining hardcoded config paths
grep -r "configs/feature_flags.json" internal/ cmd/ --include="*.go"
grep -r "configs/grpc_deployment.yaml" internal/ cmd/ --include="*.go"

# Update any found references:
# feature_flags.json → configs/features/feature_flags.json
# grpc_deployment.yaml → configs/features/grpc_deployment.yaml
```

#### 3.2: Update Docker Compose Files

**File 1: `docker-compose.dev.yml`**
```bash
# Update Prometheus path
sed -i.bak 's|./docker/config/prometheus/prometheus.dev.yml|./configs/monitoring/prometheus/prometheus.dev.yml|g' docker-compose.dev.yml

# Update Grafana path
sed -i.bak 's|./docker/config/grafana/provisioning|./configs/monitoring/grafana/provisioning|g' docker-compose.dev.yml

# Update Loki path
sed -i.bak 's|./docker/config/loki/loki-config.yml|./configs/monitoring/loki/loki-config.yml|g' docker-compose.dev.yml

# Update Alloy path
sed -i.bak 's|./docker/config/alloy/config.alloy|./configs/monitoring/alloy/config.alloy|g' docker-compose.dev.yml

# Verify garage config unchanged
grep 'garage.toml' docker-compose.dev.yml
# Should still show: ./docker/garage/garage.toml
```

**File 2: `docker-compose.production-go-1.25.yml`**
```bash
# Update CONFIG_FILE environment variable
sed -i.bak 's|CONFIG_FILE=/app/configs/production-go-1.25.yaml|CONFIG_FILE=/app/configs/app/production-go-1.25.yaml|g' \
  docker-compose.production-go-1.25.yml

# Verify change
grep 'CONFIG_FILE' docker-compose.production-go-1.25.yml
```

**File 3: `docker/grpc/docker-compose.grpc.yml`**
```bash
# Update paths (from ../config to ../../configs)
sed -i.bak 's|../config:|../../configs:|g' docker/grpc/docker-compose.grpc.yml
sed -i.bak 's|../config/grafana-dashboard-grpc.json|../../configs/monitoring/grafana/dashboards/grafana-dashboard-grpc.json|g' \
  docker/grpc/docker-compose.grpc.yml

# Verify changes
grep 'configs' docker/grpc/docker-compose.grpc.yml
```

#### 3.3: Update CI/CD Workflows

**File 1: `.github/workflows/deploy-vps-self-hosted.yml`**
```bash
# Update deployment/configs/ → configs/deployment/
sed -i.bak 's|deployment/configs/|configs/deployment/|g' \
  .github/workflows/deploy-vps-self-hosted.yml

# Verify garage path unchanged
grep 'docker/garage/garage.toml' .github/workflows/deploy-vps-self-hosted.yml

# Verify new paths
grep 'configs/deployment/' .github/workflows/deploy-vps-self-hosted.yml
```

**File 2: `.github/workflows/deploy-vps-optimized.yml`**
```bash
# Update deployment/configs/ → configs/deployment/
sed -i.bak 's|deployment/configs/|configs/deployment/|g' \
  .github/workflows/deploy-vps-optimized.yml

# Verify new paths
grep 'configs/deployment/' .github/workflows/deploy-vps-optimized.yml
```

**File 3: `.github/workflows/deploy-vps.yml`**
```bash
# Update deployment/configs/ → configs/deployment/
sed -i.bak 's|deployment/configs/|configs/deployment/|g' \
  .github/workflows/deploy-vps.yml

# Verify new paths
grep 'configs/deployment/' .github/workflows/deploy-vps.yml
```

#### 3.4: Verify All CI/CD Changes
```bash
# Verify all workflows updated
grep -n "configs/deployment" .github/workflows/deploy-vps*.yml

# Expected: 12 references (4 per workflow × 3 workflows)

# Verify garage path still correct
grep -n "docker/garage/garage.toml" .github/workflows/deploy-vps*.yml

# Expected: 1 reference in deploy-vps-self-hosted.yml
```

---

### Phase 4: Create Documentation (30 minutes)

#### 4.1: Create configs/README.md

```bash
cat > configs/README.md << 'EOF'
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
- `deploy-vps-self-hosted.yml`
- `deploy-vps-optimized.yml`
- `deploy-vps.yml`

---

### `performance/` - Performance Tuning
- `gc-config.yaml` - Go garbage collection tuning

**Used by**: Performance optimization scripts

---

## Service-Specific Configs (NOT in this directory)

These configs are tightly coupled to their services and remain in `docker/{service}/`:

- `docker/garage/garage.toml` - Garage S3 storage config (referenced by CI/CD)
- `docker/frontend/nginx.conf` - Frontend nginx config
- `docker/grpc/monitoring/prometheus.yml` - gRPC-specific monitoring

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

**Last Updated**: January 2025
**Consolidation Date**: January 2025
**Previous Locations**: `/config/`, `/configs/`, `/docker/config/`, `/deployment/configs/`
EOF
```

#### 4.2: Add Service README Files

**Create `docker/garage/README.md`**:
```bash
cat > docker/garage/README.md << 'EOF'
# Garage S3 Storage Configuration

## Files
- `garage.toml` - Garage S3-compatible storage configuration
- `Dockerfile` - Garage container definition

## Configuration Details

This config is **service-specific** and tightly coupled to the Garage container.

**Path**: `docker/garage/garage.toml`
**Deployment**: Copied by CI/CD to `/opt/maagi/storage/garage/garage.toml` on VPS
**Referenced by**: `.github/workflows/deploy-vps-self-hosted.yml`

## Documentation
See [S3 Storage Documentation](../../docs/implementation/s3-support/) for complete setup guide.

## Important Notes
- This file is **NOT** in the shared `configs/` directory
- It stays here because it's specific to the Garage service
- CI/CD workflows reference this file directly
EOF
```

**Create `docker/frontend/README.md`**:
```bash
cat > docker/frontend/README.md << 'EOF'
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
EOF
```

#### 4.3: Update CLAUDE.md

```bash
# Add section to CLAUDE.md about config consolidation
cat >> CLAUDE.md << 'EOF'

## Configuration Management

### Directory Structure

MAAGI uses a consolidated configuration structure:

**Shared Configs**: `configs/`
- `app/` - Application runtime configuration (development.yaml, production.yaml)
- `features/` - Feature flags and experimental features
- `events/` - Event streaming configuration (NATS)
- `roles/` - RBAC role templates
- `monitoring/` - Shared monitoring configs (Prometheus, Grafana, Loki, Alloy)
- `deployment/` - VPS deployment configs (used by CI/CD)
- `performance/` - Performance tuning

**Service-Specific Configs**: `docker/{service}/`
- `docker/garage/garage.toml` - Garage S3 storage (referenced by CI/CD)
- `docker/frontend/nginx.conf` - Frontend nginx
- `docker/grpc/monitoring/prometheus.yml` - gRPC-specific monitoring

### CI/CD Integration

Deployment configs in `configs/deployment/` are automatically copied by GitHub Actions workflows:
- `deploy-vps-self-hosted.yml`
- `deploy-vps-optimized.yml`
- `deploy-vps.yml`

Changes to these files affect production deployments.

### Configuration Loading

**Go Application**:
- Loads env configs from `configs/app/`
- Feature flags from `configs/features/feature_flags.json`
- Event streams from `configs/events/event_streams.json`
- Role templates from `configs/roles/`

**Docker Compose**:
- Mounts monitoring configs from `configs/monitoring/`
- Service-specific configs from `docker/{service}/`

See `configs/README.md` for complete documentation.
EOF
```

---

### Phase 5: Testing & Validation (2-3 hours)

#### 5.1: Validate File Structure
```bash
# Verify all files moved
echo "=== Checking new structure ==="
test -d configs/app && echo "✓ configs/app/ exists"
test -d configs/features && echo "✓ configs/features/ exists"
test -d configs/events && echo "✓ configs/events/ exists"
test -d configs/roles && echo "✓ configs/roles/ exists"
test -d configs/monitoring && echo "✓ configs/monitoring/ exists"
test -d configs/deployment && echo "✓ configs/deployment/ exists"

# Verify service configs stayed in place
echo "=== Checking service-specific configs ==="
test -f docker/garage/garage.toml && echo "✓ Garage config in place"
test -f docker/frontend/nginx.conf && echo "✓ Frontend config in place"

# Verify key files exist in new locations
echo "=== Checking key files ==="
test -f configs/app/development.yaml && echo "✓ development.yaml moved"
test -f configs/features/feature_flags.json && echo "✓ feature_flags.json moved"
test -f configs/events/event_streams.json && echo "✓ event_streams.json moved"
test -f configs/deployment/env.template && echo "✓ env.template moved"
test -f configs/monitoring/prometheus/prometheus.dev.yml && echo "✓ prometheus.dev.yml moved"
```

#### 5.2: Validate Docker Compose Syntax
```bash
# Validate docker-compose files
echo "=== Validating Docker Compose syntax ==="
docker-compose -f docker-compose.dev.yml config > /dev/null && echo "✓ docker-compose.dev.yml valid"
docker-compose -f docker-compose.production-go-1.25.yml config > /dev/null && echo "✓ docker-compose.production-go-1.25.yml valid"
docker-compose -f docker-compose.vps.yml config > /dev/null && echo "✓ docker-compose.vps.yml valid"
docker-compose -f docker/grpc/docker-compose.grpc.yml config > /dev/null && echo "✓ docker-compose.grpc.yml valid"
```

#### 5.3: Validate CI/CD Workflow Syntax
```bash
# Install actionlint (if not already installed)
brew install actionlint  # macOS
# OR: go install github.com/rhysd/actionlint/cmd/actionlint@latest

# Validate workflows
echo "=== Validating GitHub Actions workflows ==="
actionlint .github/workflows/deploy-vps-self-hosted.yml && echo "✓ deploy-vps-self-hosted.yml valid"
actionlint .github/workflows/deploy-vps-optimized.yml && echo "✓ deploy-vps-optimized.yml valid"
actionlint .github/workflows/deploy-vps.yml && echo "✓ deploy-vps.yml valid"
```

#### 5.4: Compile Go Code
```bash
# Ensure Go code compiles with new paths
echo "=== Compiling Go code ==="
go build -o /tmp/maagi-test ./cmd/api
if [ $? -eq 0 ]; then
  echo "✓ Go code compiles successfully"
  rm /tmp/maagi-test
else
  echo "✗ Go compilation failed!"
  exit 1
fi
```

#### 5.5: Run Unit Tests
```bash
# Run tests for modules with config path changes
echo "=== Running unit tests ==="
go test ./internal/shared/infrastructure/config/... -v
go test ./internal/shared/infrastructure/events/... -v
go test ./internal/modules/user/application/services/... -v
```

#### 5.6: Test Docker Compose Startup
```bash
# Start dev services with new paths
echo "=== Testing docker-compose.dev.yml ==="
docker-compose -f docker-compose.dev.yml up -d

# Wait for services to start
sleep 10

# Check all services are running
docker-compose -f docker-compose.dev.yml ps

# Verify Prometheus loaded config
docker-compose -f docker-compose.dev.yml logs prometheus | grep -i "config file"

# Verify Grafana provisioning
docker-compose -f docker-compose.dev.yml logs grafana | grep -i "provisioning"

# Verify Loki started
docker-compose -f docker-compose.dev.yml logs loki | grep -i "config"

# Stop services
docker-compose -f docker-compose.dev.yml down
```

#### 5.7: Test Application Startup
```bash
# Start application with new config paths
echo "=== Testing application startup ==="
go run ./cmd/api &
APP_PID=$!

# Wait for startup
sleep 5

# Check logs for config loading
# (Adjust log location based on your logging setup)

# Stop application
kill $APP_PID
```

#### 5.8: Verify CI/CD File Paths
```bash
# Verify all deployment files exist
echo "=== Verifying deployment files ==="
test -f configs/deployment/env.template && echo "✓ env.template exists"
test -f configs/deployment/prometheus.yml && echo "✓ prometheus.yml exists"
test -f configs/deployment/grafana-datasource.yml && echo "✓ grafana-datasource.yml exists"
test -f configs/deployment/nginx.conf && echo "✓ nginx.conf exists"
test -f docker/garage/garage.toml && echo "✓ garage.toml exists"

# Verify workflows reference correct paths
echo "=== Verifying workflow paths ==="
grep -q "configs/deployment/env.template" .github/workflows/deploy-vps-self-hosted.yml && echo "✓ Workflow references correct path"
```

---

### Phase 6: Cleanup (30 minutes)

#### 6.1: Remove Old Empty Directories
```bash
# Remove old config directories (after confirming everything works)
echo "=== Cleaning up old directories ==="

# Remove legacy /config/ directory
rm -rf config/

# Remove old /docker/config/ directory
rm -rf docker/config/

# Remove old /deployment/configs/ directory
rm -rf deployment/configs/

# Verify removal
! test -d config && echo "✓ Old config/ removed"
! test -d docker/config && echo "✓ Old docker/config/ removed"
! test -d deployment/configs && echo "✓ Old deployment/configs/ removed"
```

#### 6.2: Remove Backup Files
```bash
# Remove .bak files created by sed
find . -name "*.bak" -type f -delete
echo "✓ Backup files removed"
```

#### 6.3: Git Status Check
```bash
# Review all changes
git status

# Check for untracked files
git ls-files --others --exclude-standard

# Review staged changes
git diff --cached --stat
```

---

### Phase 7: Commit and Create PR (30 minutes)

#### 7.1: Commit Changes
```bash
# Add all changes
git add .

# Commit with comprehensive message
git commit -m "feat: consolidate configuration files into organized structure

BREAKING CHANGE: Configuration file paths have been reorganized

## Summary
- Consolidated 4 scattered config directories into single configs/ structure
- Organized by purpose: app/, features/, events/, roles/, monitoring/, deployment/
- Service-specific configs remain in docker/{service}/ directories
- Updated all code references and CI/CD workflows

## File Moves (35 files)
- Application configs → configs/app/
- Feature flags → configs/features/
- Event streams → configs/events/
- Role templates → configs/roles/
- Monitoring configs → configs/monitoring/
- Deployment configs → configs/deployment/

## Service-Specific Configs (unchanged)
- docker/garage/garage.toml (referenced by CI/CD)
- docker/frontend/nginx.conf
- docker/grpc/monitoring/prometheus.yml

## Code Updates
- Go: Updated 3 files (config loading paths)
- Docker Compose: Updated 4 files (volume mount paths)
- CI/CD: Updated 3 workflows (deployment paths)

## Testing
- ✓ All docker-compose files validated
- ✓ CI/CD workflows validated with actionlint
- ✓ Go code compiles successfully
- ✓ Unit tests pass
- ✓ Docker services start correctly

## Documentation
- Added comprehensive configs/README.md
- Added service-specific README files
- Updated CLAUDE.md with config structure

## Related Issues
- Eliminates config duplication
- Clarifies config organization
- Improves developer experience
- Maintains CI/CD compatibility

See docs/proposals/config-consolidation-implementation-guide.md for complete details."
```

#### 7.2: Push Branch and Create PR
```bash
# Push branch
git push origin feat/consolidate-configs-complete

# Create PR via GitHub CLI (if installed)
gh pr create \
  --title "feat: Consolidate configuration files into organized structure" \
  --body "$(cat <<EOF
## Overview
Consolidates scattered configuration files into a single, well-organized \`configs/\` directory while preserving service-specific configurations in \`docker/{service}/\` directories.

## Changes Summary
- **File Moves**: 35 config files reorganized by purpose
- **Code Updates**: 10 files updated (3 Go, 4 Docker Compose, 3 CI/CD workflows)
- **Risk Level**: MEDIUM (includes CI/CD workflow changes)
- **Testing**: Comprehensive validation completed

## Directory Structure
\`\`\`
configs/
├── app/              # Application runtime configs
├── features/         # Feature flags
├── events/           # Event streaming
├── roles/            # RBAC templates
├── monitoring/       # Prometheus, Grafana, Loki, Alloy
├── deployment/       # VPS deployment (CI/CD)
└── performance/      # Performance tuning
\`\`\`

## Key Benefits
✅ Single source of truth for shared configs
✅ Clear organization by purpose
✅ Eliminates duplicate files
✅ Service-specific configs clearly separated
✅ CI/CD workflows updated and tested

## CI/CD Impact
⚠️ **3 deployment workflows updated**:
- \`.github/workflows/deploy-vps-self-hosted.yml\`
- \`.github/workflows/deploy-vps-optimized.yml\`
- \`.github/workflows/deploy-vps.yml\`

All workflows validated with actionlint.

## Testing Completed
- ✓ Docker Compose syntax validated
- ✓ CI/CD workflow syntax validated
- ✓ Go code compiles successfully
- ✓ Unit tests pass
- ✓ Docker services start correctly
- ✓ Config files accessible in new locations

## Documentation
- 📄 Complete implementation guide: \`docs/proposals/config-consolidation-implementation-guide.md\`
- 📄 Configuration README: \`configs/README.md\`
- 📄 Service READMEs added to \`docker/{service}/\` directories
- 📄 CLAUDE.md updated with new structure

## Rollback Plan
Simple git revert if any issues arise. All changes are non-breaking path updates.

## Reviewer Checklist
- [ ] Review file move strategy (shared vs service-specific)
- [ ] Verify CI/CD workflow path changes
- [ ] Check docker-compose volume mount updates
- [ ] Review Go code config path changes
- [ ] Validate documentation completeness

---

**Related**: Previous proposals v1, v2, v3
**Implementation Time**: ~6 hours
**Files Changed**: 45 total (35 moves + 10 updates)
EOF
)"
```

---

## Testing & Validation Checklist

### Pre-Merge Testing

- [ ] **File Structure**
  - [ ] All 35 files moved to correct locations
  - [ ] Service-specific configs remained in place (garage, frontend, grpc)
  - [ ] No duplicate files remain
  - [ ] Old directories removed

- [ ] **Code Compilation**
  - [ ] Go code compiles without errors
  - [ ] No import path errors
  - [ ] No config loading errors

- [ ] **Unit Tests**
  - [ ] Config loader tests pass
  - [ ] Event bus tests pass
  - [ ] Role template tests pass

- [ ] **Docker Compose**
  - [ ] `docker-compose.dev.yml` validates
  - [ ] `docker-compose.vps.yml` validates
  - [ ] `docker-compose.production-go-1.25.yml` validates
  - [ ] `docker/grpc/docker-compose.grpc.yml` validates
  - [ ] All services start successfully
  - [ ] Volume mounts work correctly

- [ ] **CI/CD Workflows**
  - [ ] All 3 workflows pass actionlint validation
  - [ ] File paths updated correctly (12 total changes)
  - [ ] Garage config path unchanged
  - [ ] Workflow syntax valid

- [ ] **Documentation**
  - [ ] `configs/README.md` created
  - [ ] Service README files added
  - [ ] CLAUDE.md updated
  - [ ] Implementation guide complete

### Post-Merge Testing

- [ ] **Application Startup**
  - [ ] Development environment starts
  - [ ] Production config loads correctly
  - [ ] Feature flags load
  - [ ] Event streams initialize
  - [ ] Role templates accessible

- [ ] **CI/CD Deployment**
  - [ ] Test deployment to staging (if available)
  - [ ] Verify config files copied correctly
  - [ ] Monitor first production deployment
  - [ ] Verify VPS services start after deployment

- [ ] **Monitoring**
  - [ ] Prometheus loads configuration
  - [ ] Grafana provisions datasources
  - [ ] Grafana loads dashboards
  - [ ] Loki starts with correct config
  - [ ] Alloy telemetry working

---

## Rollback Procedures

### If Issues Discovered Before Merge

```bash
# Simple branch reset
git checkout main
git branch -D feat/consolidate-configs-complete

# Start over if needed
git checkout -b feat/consolidate-configs-complete
# Re-run implementation from Phase 1
```

### If Issues Discovered After Merge

#### Option 1: Git Revert (Recommended)
```bash
# Revert the consolidation commit
git revert <consolidation-commit-sha>
git push origin main

# This automatically restores old paths
# CI/CD workflows will use old paths again
```

#### Option 2: Manual Rollback (Emergency)
```bash
# Restore from backup tarball created in Phase 1.2
cd /path/to/maagi
tar xzf ~/maagi-config-backup-YYYYMMDD-HHMMSS.tar.gz

# Commit restored files
git add configs/ config/ docker/config/ deployment/configs/
git commit -m "revert: Restore previous config structure"
git push origin main
```

#### Option 3: Emergency VPS Fix
```bash
# If VPS deployment fails, configs are already on VPS
# SSH to VPS and verify files
ssh user@vps "ls -la /opt/maagi/monitoring/prometheus.yml"

# Files were copied during deployment, so services should work
# Only repository paths changed, not VPS paths
```

### Rollback Verification

After rollback:
```bash
# Verify old structure restored
test -d config/ && echo "✓ Old config/ restored"
test -d docker/config/ && echo "✓ Old docker/config/ restored"
test -d deployment/configs/ && echo "✓ Old deployment/configs/ restored"

# Verify application starts
go run ./cmd/api

# Verify docker-compose works
docker-compose -f docker-compose.dev.yml up -d
```

---

## Risk Assessment & Mitigation

### Risk Matrix

| Risk | Likelihood | Impact | Mitigation |
|------|------------|--------|------------|
| Config file not found at runtime | Medium | High | Comprehensive testing phase, keep backups |
| Docker volume mount failures | Low | Medium | Validate all docker-compose files |
| CI/CD deployment breaks | Medium | High | Validate with actionlint, test staging first |
| Go compilation errors | Low | Low | Caught immediately, easy to fix |
| Service startup failures | Low | High | Test all services before merge |

### Mitigation Strategies

1. **Comprehensive Testing** (Phase 5)
   - Test every service startup
   - Validate all docker-compose files
   - Run full test suite

2. **CI/CD Validation**
   - Use actionlint on all workflows
   - Verify file paths exist
   - Test staging deployment first

3. **Backup & Rollback**
   - Create backup tarball before starting
   - Document rollback procedures
   - Keep PR open for review

4. **Gradual Deployment**
   - Merge to main after testing
   - Monitor first production deployment
   - Be ready to revert if issues arise

---

## Timeline & Effort Estimate

| Phase | Duration | Effort | Dependencies |
|-------|----------|--------|--------------|
| Phase 1: Preparation | 30 min | Low | None |
| Phase 2: File Migration | 1 hour | Medium | Phase 1 |
| Phase 3: Code Updates | 2 hours | Medium | Phase 2 |
| Phase 4: Documentation | 30 min | Low | Phase 3 |
| Phase 5: Testing | 2-3 hours | High | Phase 4 |
| Phase 6: Cleanup | 30 min | Low | Phase 5 |
| Phase 7: PR Creation | 30 min | Low | Phase 6 |
| **Total** | **6-8 hours** | **Medium** | Sequential |

### Breakdown by Activity

- **Mechanical work** (moving files, updating paths): 3 hours
- **Testing & validation**: 2-3 hours
- **Documentation**: 1 hour
- **Code review & merge**: 1-2 hours

---

## Success Criteria

Implementation is considered successful when:

✅ All 35 files moved to correct locations
✅ All 10 code files updated correctly
✅ Go code compiles without errors
✅ All unit tests pass
✅ All docker-compose files validate
✅ All CI/CD workflows validate
✅ All services start successfully
✅ Configuration files load correctly
✅ Documentation complete and accurate
✅ No duplicate configuration files remain
✅ Service-specific configs stayed in place
✅ CI/CD deployments work correctly

---

## Post-Implementation

### Immediate Follow-Up (Within 24 hours)

1. Monitor first production deployment closely
2. Verify all services start correctly on VPS
3. Check application logs for config loading errors
4. Validate monitoring dashboards load

### Short-Term Follow-Up (Within 1 week)

1. Update team documentation/wiki
2. Communicate changes to team
3. Update onboarding documentation
4. Review any issues that arose

### Long-Term Maintenance

1. Keep configs/README.md up to date
2. Document new config files as they're added
3. Follow decision matrix for new configs
4. Maintain separation of shared vs service-specific configs

---

## Frequently Asked Questions

### Q: Why not use `/config/` instead of `/configs/`?
**A**: `/configs/` is already the primary directory referenced by most code and docker-compose files. Less disruption to consolidate there.

### Q: What about secrets and sensitive configs?
**A**: Continue using environment variables and `.env.local` for secrets. Never commit sensitive data to `/configs/`.

### Q: Will this affect production deployments?
**A**: Minimal impact. CI/CD workflows updated to reference new paths. Files are copied to same VPS locations.

### Q: Why keep Garage config in docker/garage/?
**A**: It's service-specific and tightly coupled to the Garage container. Follows Docker best practices to keep config with service.

### Q: Can we do this incrementally?
**A**: Not recommended. Better to do it all at once to avoid prolonged confusion. The migration is straightforward enough for a single PR.

### Q: What if I need to add a new config file?
**A**: Refer to the decision matrix in `configs/README.md`. Shared configs go in `configs/`, service-specific in `docker/{service}/`.

### Q: How do I test my changes locally?
**A**: Run `docker-compose -f docker-compose.dev.yml up` and verify all services start. Run `go run ./cmd/api` and check logs.

### Q: What if CI/CD deployment fails?
**A**: Config files are already on VPS (copied during deployment). Revert the PR and redeploy. VPS services should continue working with existing configs.

---

## Appendix: File Reference Table

### Complete File Mapping

| Original Path | New Path | Type |
|---------------|----------|------|
| `configs/development.yaml` | `configs/app/development.yaml` | Move |
| `configs/production.yaml` | `configs/app/production.yaml` | Move |
| `configs/feature_flags.json` | `configs/features/feature_flags.json` | Move |
| `docker/config/feature_flags.json` | DELETED | Delete |
| `configs/event_streams.json` | `configs/events/event_streams.json` | Move |
| `configs/role_templates/*.yaml` | `configs/roles/*.yaml` | Move |
| `docker/config/prometheus/prometheus.dev.yml` | `configs/monitoring/prometheus/prometheus.dev.yml` | Move |
| `docker/config/grafana/provisioning/**` | `configs/monitoring/grafana/provisioning/**` | Move |
| `docker/config/loki/loki-config.yml` | `configs/monitoring/loki/loki-config.yml` | Move |
| `deployment/configs/*.{conf,yml,template}` | `configs/deployment/*.{conf,yml,template}` | Move |
| `docker/garage/garage.toml` | `docker/garage/garage.toml` | No Change |
| `docker/frontend/nginx.conf` | `docker/frontend/nginx.conf` | No Change |

---

## Appendix: Code Reference Table

### All Code Changes

| File | Line(s) | Change | Type |
|------|---------|--------|------|
| `internal/shared/infrastructure/config/config.go` | ~50 | `./configs` → `./configs/app` | Go |
| `internal/shared/infrastructure/events/nats_event_bus.go` | ~80 | `configs/event_streams.json` → `configs/events/event_streams.json` | Go |
| `internal/modules/user/application/services/role_template_service.go` | ~40 | `configs/role_templates` → `configs/roles` | Go |
| `docker-compose.dev.yml` | Multiple | Monitoring volume paths updated | YAML |
| `docker-compose.production-go-1.25.yml` | ~30 | `CONFIG_FILE` env var path updated | YAML |
| `docker/grpc/docker-compose.grpc.yml` | Multiple | Config volume paths updated | YAML |
| `.github/workflows/deploy-vps-self-hosted.yml` | 462-468 | 4 deployment paths updated | YAML |
| `.github/workflows/deploy-vps-optimized.yml` | 192-195 | 4 deployment paths updated | YAML |
| `.github/workflows/deploy-vps.yml` | 284-287 | 4 deployment paths updated | YAML |

---

**Document Version**: 1.0
**Created**: January 2025
**Status**: Ready for Implementation
**Prepared By**: Claude Code (AI Assistant)
**Based On**: Config Consolidation Proposals v1, v2, v3

**IMPORTANT**: This is the definitive implementation guide. All previous proposals are superseded by this document.
