# Migration Guide: From Legacy to Optimized Database Structure

**Document Version**: 1.0  
**Date**: 2025-08-26  
**Status**: Ready for Implementation

## Overview

This guide provides step-by-step instructions for migrating from the current mixed SQL/GORM approach to the optimized separation of concerns architecture where Docker handles infrastructure and GORM handles tables.

## Current vs. Optimized Structure

### Current Structure (Legacy)
```
scripts/sql-seeds/
├── 01-create-schemas.sql          # Schemas + types
├── 02-seed-permissions.sql        # Permissions data
├── 03-create-tenant-schema.sql    # Tenant tables + schema
├── 04-seed-tenant-and-roles.sql   # Tenant/role data
├── 05-seed-users.sql              # User data
├── 06-create-financial-tables.sql # ❌ Creates tables (duplicates GORM)
├── 07-seed-financial-data.sql     # Financial data
├── 08-seed-properties.sql         # ❌ Creates property tables + data
├── 09-seed-listings.sql           # Listing data
├── 11-create-rental-tables.sql    # ❌ Creates rental tables
├── 12-create-tax-schema.sql       # Tax schema
├── 13-create-tax-tables.sql       # ❌ Creates tax tables
├── 14-create-tax-views-functions.sql
├── 15-create-tax-country-configs.sql
├── 16-create-user-activities-table.sql # ❌ Creates table
├── 17-create-maintenance-tables.sql    # ❌ Creates tables
├── 19-create-owner-tables.sql          # ❌ Creates tables
├── 20-move-owner-tables-to-schema.sql
└── 21-create-owner-financial-tables.sql # ❌ Creates tables
```

### Optimized Structure (New)
```
scripts/docker-init/
├── 01-infrastructure.sql  # ONLY schemas, extensions, types, functions
├── 02-permissions.sql     # ONLY permission reference data
└── 03-seed-demo.sql       # ONLY demo data (conditional on environment)

+ GORM auto-migration handles ALL table creation
```

## Migration Steps

### Phase 1: Preparation (Development Environment)

#### 1.1 Backup Current Database
```bash
# Create backup of current database
pg_dump -h localhost -U maagi_user -d maagi_db > backup_$(date +%Y%m%d_%H%M%S).sql
```

#### 1.2 Review New Files Created
- ✅ `/scripts/docker-init/01-infrastructure.sql` - Infrastructure setup
- ✅ `/scripts/docker-init/02-permissions.sql` - Permission data
- ✅ `/scripts/docker-init/03-seed-demo.sql` - Demo data
- ✅ `/docker-compose-optimized.yml` - New Docker configuration
- ✅ `/internal/infrastructure/database/migrator.go` - GORM migration manager

#### 1.3 Update Application Startup Code

Add to your main application initialization:

```go
// cmd/api/main.go or similar
package main

import (
    "log"
    "maagi/internal/infrastructure/database"
)

func initializeDatabase(db *gorm.DB) error {
    // Create migrator with configuration
    migrator := database.NewMigrator(db, nil) // Uses default config from env vars
    
    // Run migrations
    if err := migrator.Run(); err != nil {
        return fmt.Errorf("database migration failed: %w", err)
    }
    
    // Get status for logging
    status, _ := migrator.GetMigrationStatus()
    log.Printf("Migration completed: %v tables in %v schemas", 
        status["total_tables"], len(status["schemas"].([]string)))
    
    return nil
}
```

### Phase 2: Testing New Structure

#### 2.1 Stop Current Services
```bash
docker-compose down
```

#### 2.2 Clean Database Volume (Development Only!)
```bash
# WARNING: This deletes all data
docker volume rm maagi_postgres_data_vol
```

#### 2.3 Start with New Configuration
```bash
# Use the optimized configuration
docker-compose -f docker-compose-optimized.yml up -d
```

#### 2.4 Verify Database Initialization
```bash
# Check PostgreSQL logs
docker logs maggi-postgres

# Should see:
# - "Database infrastructure setup completed successfully!"
# - "Permission reference data loaded successfully!"
# - "Demo data seeding completed successfully!" (if in dev mode)
```

#### 2.5 Verify Application Migration
```bash
# Check application logs
docker logs maggi-app

# Should see:
# - "Starting database migration..."
# - "Prerequisites validated successfully"
# - "Auto-migration completed successfully"
# - "Migration completed: XX tables in 9 schemas"
```

### Phase 3: Validation

#### 3.1 Check Schema Structure
```sql
-- Connect to database
psql -h localhost -U maagi_user -d maagi_db

-- List all schemas
\dn

-- Check tables per schema
SELECT 
    schemaname,
    COUNT(*) as table_count
FROM pg_tables
WHERE schemaname NOT IN ('pg_catalog', 'information_schema')
GROUP BY schemaname
ORDER BY schemaname;
```

Expected output:
```
    schemaname    | table_count
------------------+-------------
 auth             | 2+
 financial        | 7+
 maintenance      | 4+
 owner            | 9+
 property         | 3+
 rental           | 4+
 tax              | 6+
 tenant           | 2+
 user_management  | 6+
```

#### 3.2 Test Application Endpoints
```bash
# Health check
curl http://localhost:8080/health

# API endpoints (requires authentication)
curl -H "Authorization: Bearer $TOKEN" http://localhost:8080/api/v1/properties
curl -H "Authorization: Bearer $TOKEN" http://localhost:8080/api/v1/owners
```

### Phase 4: Production Migration

#### 4.1 Pre-Production Checklist
- [ ] Tested in development environment
- [ ] Tested in staging environment  
- [ ] Database backup created
- [ ] Rollback plan documented
- [ ] Maintenance window scheduled
- [ ] Team notified

#### 4.2 Production Deployment Steps

1. **Set Production Environment Variables**
```bash
export APP_ENV=production
export DB_AUTO_MIGRATE=true
export DB_MIGRATE_SAFE=true  # Safe mode - won't delete columns
export DB_SEED_DATA=false    # No demo data in production
```

2. **Deploy New Docker Configuration**
```bash
# Update docker-compose.yml to use new structure
cp docker-compose-optimized.yml docker-compose.yml

# Deploy with zero-downtime strategy
docker-compose up -d --no-deps postgres
# Wait for PostgreSQL to be healthy
docker-compose up -d app
```

3. **Monitor Migration**
```bash
# Watch application logs
docker logs -f maggi-app

# Check for any errors
docker-compose ps
```

### Phase 5: Cleanup

#### 5.1 Archive Old Scripts
```bash
# Create archive of old scripts
tar -czf sql-seeds-legacy-$(date +%Y%m%d).tar.gz scripts/sql-seeds/

# Remove old scripts (after confirmation)
rm -rf scripts/sql-seeds/
```

#### 5.2 Update Documentation
- Update README with new database initialization process
- Update developer onboarding guide
- Update CI/CD pipelines if needed

## Rollback Plan

If issues occur during migration:

### Immediate Rollback (< 5 minutes)
```bash
# Stop services
docker-compose down

# Restore database
psql -h localhost -U postgres -d postgres -c "DROP DATABASE IF EXISTS maagi_db;"
psql -h localhost -U postgres -d postgres -c "CREATE DATABASE maagi_db OWNER maagi_user;"
psql -h localhost -U maagi_user -d maagi_db < backup_YYYYMMDD_HHMMSS.sql

# Use old docker-compose
docker-compose -f docker-compose.yml.backup up -d
```

### Partial Rollback (Keep some changes)
```bash
# Keep infrastructure changes but revert to SQL table creation
# Modify docker-compose to include old table creation scripts
# This allows gradual migration
```

## Troubleshooting

### Common Issues and Solutions

#### Issue: "required schema 'X' does not exist"
**Solution**: Ensure `01-infrastructure.sql` runs first and creates all schemas.

#### Issue: "Table already exists" errors
**Solution**: This is normal if tables were created by SQL before. GORM will skip existing tables.

#### Issue: Permission denied errors
**Solution**: Check that infrastructure.sql grants proper permissions to `maagi_user`.

#### Issue: Demo data not loading
**Solution**: Verify `APP_ENV=development` is set in docker-compose.yml.

#### Issue: Slow migration
**Solution**: Index creation can be slow. Use `DB_CREATE_INDEXES=false` initially, then create indexes separately.

## Benefits After Migration

### Immediate Benefits
- ✅ Single source of truth for table structure (Go models)
- ✅ Faster development iteration (change model, auto-migrate)
- ✅ Cleaner separation of concerns
- ✅ Reduced maintenance burden

### Long-term Benefits
- ✅ Easier schema evolution
- ✅ Better version control (code vs. SQL)
- ✅ Type-safe migrations
- ✅ Automatic rollback capabilities
- ✅ Better testing isolation

## Performance Considerations

### Index Creation Strategy
```go
// For large databases, create indexes after data load
migrator := database.NewMigrator(db, &database.MigrationConfig{
    AutoMigrate:   true,
    CreateIndexes: false, // Create indexes separately
})

// After migration, create indexes
db.Exec("CREATE INDEX CONCURRENTLY ...") // Non-blocking index creation
```

### Migration Timing
- Development: Full migration on every start (~5-10 seconds)
- Staging: Migration on deployment (~10-20 seconds)
- Production: Migration during maintenance window (~1-2 minutes for large databases)

## Monitoring

### Key Metrics to Track
- Migration duration
- Number of tables created/updated
- Index creation time
- Database size growth
- Query performance post-migration

### Logging
```bash
# Enable detailed logging
export DB_LOG_SQL=true
export LOG_LEVEL=debug

# Check logs
docker logs maggi-app | grep -i migration
```

## Conclusion

This migration modernizes the database initialization process by:
1. Eliminating duplicate table definitions
2. Leveraging GORM's powerful auto-migration
3. Maintaining clean separation between infrastructure and application concerns
4. Providing better maintainability and evolution capabilities

The migration can be done gradually in development/staging before production deployment, minimizing risk while maximizing benefits.

---

**Support**: For issues or questions, contact the development team or create an issue in the repository.