# Container Startup & GORM Migration Fix Strategy

**Date**: 2025-01-27  
**Status**: Ready for Implementation

## Problem Summary

### Current Issues Identified:
1. **Race Condition**: Seed data SQL scripts may execute before GORM creates tables
2. **Duplicate Table Creation**: Both SQL scripts and GORM try to create the same tables
3. **Wrong Docker Compose**: Production still uses old `docker-compose.yml` with legacy SQL seeds
4. **Double Migration**: `main.go` runs both `NewMigrator()` AND legacy `db.AutoMigrate()`
5. **No Coordination**: Application doesn't wait for infrastructure before running migrations

## Solution Architecture

### Component Responsibilities:

#### 1. Docker/PostgreSQL (Infrastructure Only)
- Creates schemas, extensions, types, functions
- Loads permission reference data
- Conditionally loads demo data (dev/test only)

#### 2. GORM (Application Tables)
- Creates all application tables
- Manages schema evolution
- Handles indexes and constraints

#### 3. Startup Coordinator (New)
- Ensures proper initialization sequence
- Prevents race conditions
- Provides health checks

## Implementation Steps

### Step 1: Clean Up main.go (Remove Duplication)

**File**: `cmd/api/main.go`

**Current Issue** (Lines 784-850): Legacy AutoMigrate after NewMigrator
```go
// Line 230-238: Good - Uses NewMigrator ✅
migrator := migrationDatabase.NewMigrator(db, nil)

// Line 784+: Bad - Duplicate AutoMigrate ❌
if err := db.AutoMigrate(&userDomain.User{}, ...)
```

**Fix**: Remove the legacy AutoMigrate block (lines 784-850)

### Step 2: Implement Startup Coordinator in main.go

**Replace current migration code (lines 229-239) with**:
```go
// Initialize startup coordinator
coordinator := migrationDatabase.NewStartupCoordinator(db, nil)

// Execute coordinated startup sequence
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
defer cancel()

if err := coordinator.ExecuteStartupSequence(ctx); err != nil {
    log.Fatalf("Database initialization failed: %v", err)
}

// Log detailed status
status := coordinator.GetStartupStatus()
log.Printf("📊 Database Status: %+v", status)
```

### Step 3: Update Docker Compose

**Switch to optimized version**:
```bash
# Backup current compose
cp docker-compose.yml docker-compose.yml.backup

# Use optimized version
cp docker-compose-optimized.yml docker-compose.yml
```

### Step 4: Create Migration Script

**File**: `scripts/migrate.sh`
```bash
#!/bin/bash
set -e

echo "🔄 MAAGI Database Migration Script"
echo "=================================="

# Check environment
ENV=${APP_ENV:-development}
echo "Environment: $ENV"

# Step 1: Stop services
echo "⏹️  Stopping services..."
podman-compose down || docker-compose down

# Step 2: Backup database (if exists)
if podman-compose exec postgres pg_isready &>/dev/null; then
    echo "💾 Creating backup..."
    podman-compose exec postgres pg_dump -U maagi_user maagi_db > backup_$(date +%Y%m%d_%H%M%S).sql
fi

# Step 3: Clean volumes (DEVELOPMENT ONLY)
if [ "$ENV" = "development" ]; then
    echo "🗑️  Cleaning development volumes..."
    podman volume rm maagi_postgres_data_vol 2>/dev/null || true
    docker volume rm maagi_postgres_data_vol 2>/dev/null || true
fi

# Step 4: Start with new configuration
echo "🚀 Starting services with optimized configuration..."
podman-compose up -d postgres nats redis || docker-compose up -d postgres nats redis

# Step 5: Wait for PostgreSQL
echo "⏳ Waiting for PostgreSQL..."
for i in {1..30}; do
    if podman-compose exec postgres pg_isready -U maagi_user &>/dev/null || \
       docker-compose exec postgres pg_isready -U maagi_user &>/dev/null; then
        echo "✅ PostgreSQL is ready"
        break
    fi
    sleep 2
done

# Step 6: Start application (will run migrations)
echo "🎯 Starting application with migrations..."
podman-compose up -d app || docker-compose up -d app

# Step 7: Check migration status
echo "📊 Checking migration status..."
sleep 10
podman-compose logs app | tail -20 || docker-compose logs app | tail -20

echo "✅ Migration complete!"
```

### Step 5: Testing Procedure

#### 5.1 Development Environment Test
```bash
# Clean test
export APP_ENV=development
chmod +x scripts/migrate.sh
./scripts/migrate.sh

# Verify tables created
psql -h localhost -U maagi_user -d maagi_db -c "
SELECT table_schema, COUNT(*) as tables 
FROM information_schema.tables 
WHERE table_schema NOT IN ('pg_catalog', 'information_schema')
GROUP BY table_schema
ORDER BY table_schema;"

# Test API endpoints
curl http://localhost:8080/health
```

#### 5.2 Verify No Race Conditions
```bash
# Check logs for proper sequence
podman-compose logs app | grep -E "(infrastructure|migration|seed)"

# Expected order:
# 1. "Database infrastructure is ready"
# 2. "Starting GORM auto-migrations"
# 3. "Migration completed: XX tables"
# 4. "Seed data is present" (or warning if not)
```

### Step 6: Rollback Plan

If issues occur:
```bash
# Quick rollback
podman-compose down
cp docker-compose.yml.backup docker-compose.yml
psql -h localhost -U maagi_user -d maagi_db < backup_YYYYMMDD_HHMMSS.sql
podman-compose up -d
```

## Validation Checklist

### Pre-Implementation
- [ ] Backup existing database
- [ ] Review startup.go implementation
- [ ] Test in isolated environment

### During Implementation
- [ ] Remove duplicate AutoMigrate from main.go
- [ ] Add StartupCoordinator to main.go
- [ ] Update docker-compose.yml
- [ ] Run migration script

### Post-Implementation
- [ ] All schemas created (9 total)
- [ ] All critical tables exist
- [ ] No "table already exists" errors
- [ ] API endpoints responding
- [ ] Seed data loaded (dev only)

## Expected Benefits

### Immediate
- ✅ Eliminates race conditions
- ✅ Prevents duplicate table creation errors
- ✅ Ensures proper startup sequence
- ✅ Provides clear migration status

### Long-term
- ✅ Single source of truth (GORM models)
- ✅ Easier schema updates
- ✅ Better error handling
- ✅ Consistent environments

## Monitoring

### Key Log Messages to Watch
```
✅ Success indicators:
- "Database infrastructure is ready"
- "Migration completed: XX tables in 9 schemas"
- "Database initialization completed successfully!"

⚠️ Warning indicators:
- "No seed data found (this is OK in production)"
- "Non-critical tables missing"

❌ Error indicators:
- "timeout waiting for database infrastructure"
- "critical tables missing"
- "migration failed"
```

### Health Check Endpoints
```bash
# Application health
curl http://localhost:8080/health

# Database status (if implemented)
curl http://localhost:8080/api/v1/admin/db-status
```

## Timeline

### Phase 1: Development (Today)
- Implement startup.go ✅
- Test in development environment
- Document any issues

### Phase 2: Staging (Tomorrow)
- Deploy to staging
- Run integration tests
- Monitor for 24 hours

### Phase 3: Production (After Validation)
- Schedule maintenance window
- Execute migration
- Monitor closely

## Support

For issues during implementation:
1. Check logs: `podman-compose logs app`
2. Verify infrastructure: `psql -h localhost -U maagi_user -d maagi_db -c '\dn'`
3. Check table creation: Review migrator.go logs
4. Rollback if needed: Use backup restoration

---

**Ready to proceed?** Start with Step 1: Clean up main.go