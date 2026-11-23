# Database Initialization Strategy: GORM & Docker Sequencing

**Document Version**: 1.0  
**Date**: 2025-08-26  
**Status**: Proposed Architecture

## Executive Summary

This document outlines the recommended approach for coordinating database initialization between Docker container startup and GORM auto-migration, ensuring proper schema creation, data seeding, and avoiding conflicts.

## Current Challenges

### 1. **Duplicate Table Creation**
- SQL scripts create tables that GORM also attempts to create
- Risk of schema conflicts and migration failures
- Maintenance burden of keeping SQL and Go models synchronized

### 2. **Initialization Race Conditions**
- Docker creates tables/data before application starts
- GORM auto-migration runs when application starts
- Potential conflicts when both try to modify schema

### 3. **Schema Evolution Complexity**
- Changes require updates in multiple places (SQL scripts + Go models)
- Risk of schema drift between environments
- Difficult to track migration history

## Recommended Architecture

### **Separation of Concerns Principle**

```
┌─────────────────────────────────────────────────────────────┐
│                     Docker Initialization                     │
│                  (docker-entrypoint-initdb.d)                │
├─────────────────────────────────────────────────────────────┤
│  Responsibility: Infrastructure & Bootstrap Data Only         │
│  • Create database                                           │
│  • Create schemas                                            │
│  • Create extensions                                         │
│  • Create custom types/enums                                 │
│  • Create initial permissions                                │
│  • Create initial roles                                      │
│  • Create demo/seed data (for development)                  │
└─────────────────────────────────────────────────────────────┘
                              ↓
┌─────────────────────────────────────────────────────────────┐
│                      GORM Auto-Migration                      │
│                   (Application Startup)                       │
├─────────────────────────────────────────────────────────────┤
│  Responsibility: Table Structure Management                   │
│  • Create all tables based on Go models                      │
│  • Add/modify columns                                        │
│  • Create indexes                                            │
│  • Create foreign key constraints                            │
│  • Handle schema evolution                                   │
└─────────────────────────────────────────────────────────────┘
```

## Implementation Strategy

### Phase 1: Docker Initialization (Database Bootstrap)

**Purpose**: Prepare database environment and essential infrastructure

```sql
-- 01-init-infrastructure.sql
-- Creates database foundation that GORM cannot handle

-- 1. Enable Extensions
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "btree_gin";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- 2. Create Schemas (namespaces for tables)
CREATE SCHEMA IF NOT EXISTS auth;
CREATE SCHEMA IF NOT EXISTS tenant;
CREATE SCHEMA IF NOT EXISTS user_management;
CREATE SCHEMA IF NOT EXISTS property;
CREATE SCHEMA IF NOT EXISTS owner;
CREATE SCHEMA IF NOT EXISTS financial;
CREATE SCHEMA IF NOT EXISTS maintenance;
CREATE SCHEMA IF NOT EXISTS tax;
CREATE SCHEMA IF NOT EXISTS rental;
CREATE SCHEMA IF NOT EXISTS notifications;
CREATE SCHEMA IF NOT EXISTS reporting;

-- 3. Create Custom Types (GORM cannot create these)
CREATE TYPE financial.payment_status AS ENUM ('pending', 'completed', 'failed');
CREATE TYPE property.property_type AS ENUM ('house', 'apartment', 'land');
-- ... other custom types

-- 4. Set Search Path
ALTER DATABASE ${DB_NAME} SET search_path TO public,auth,tenant,user_management,...;

-- 5. Grant Schema Permissions
GRANT ALL PRIVILEGES ON ALL SCHEMAS TO ${DB_USER};
```

**What NOT to include in Docker scripts:**
- ❌ CREATE TABLE statements (let GORM handle this)
- ❌ ALTER TABLE for columns (GORM domain)
- ❌ Index creation (unless performance critical from day 1)
- ❌ Foreign key constraints (GORM will create these)

### Phase 2: GORM Auto-Migration (Application Startup)

**Purpose**: Create and maintain table structures based on Go models

```go
// internal/infrastructure/database/migration.go
package database

import (
    "gorm.io/gorm"
    "maagi/internal/modules/owner/domain"
    "maagi/internal/modules/property/domain"
    // ... other domains
)

type Migrator struct {
    db *gorm.DB
}

func (m *Migrator) AutoMigrate() error {
    // GORM will create tables if they don't exist
    // and update schema based on model changes
    
    models := []interface{}{
        // User Management Module
        &user.User{},
        &user.Role{},
        &user.Permission{},
        &user.UserActivity{},
        
        // Property Module
        &property.Property{},
        &property.Document{},
        &property.Image{},
        
        // Financial Module
        &financial.Invoice{},
        &financial.Payment{},
        &financial.Transaction{},
        &financial.Commission{},
        
        // Owner Module
        &owner.Owner{},
        &owner.BankAccount{},
        &owner.Statement{},
        
        // ... other models
    }
    
    for _, model := range models {
        if err := m.db.AutoMigrate(model); err != nil {
            return fmt.Errorf("failed to migrate %T: %w", model, err)
        }
    }
    
    return nil
}

func (m *Migrator) CreateIndexes() error {
    // Create performance-critical indexes
    // that weren't created by GORM tags
    
    indexes := []string{
        `CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_financial_invoices_status_due 
         ON financial.invoices(status, due_date) 
         WHERE status IN ('sent', 'overdue')`,
         
        `CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_property_location 
         ON property.properties USING gist(point(latitude, longitude))`,
    }
    
    for _, idx := range indexes {
        if err := m.db.Exec(idx).Error; err != nil {
            return err
        }
    }
    
    return nil
}
```

### Phase 3: Data Seeding (Conditional)

**Purpose**: Load initial/demo data based on environment

```sql
-- 02-seed-data.sql
-- Only runs in development/demo environments

DO $$
BEGIN
    -- Check if we're in development mode
    IF current_setting('app.environment', true) = 'development' THEN
        
        -- Check if data already exists to make seeding idempotent
        IF NOT EXISTS (SELECT 1 FROM user_management.users) THEN
            
            -- Seed permissions (reference data)
            INSERT INTO user_management.permissions (...) VALUES (...);
            
            -- Seed roles
            INSERT INTO user_management.roles (...) VALUES (...);
            
            -- Seed demo users
            INSERT INTO user_management.users (...) VALUES (...);
            
            -- Seed demo properties
            INSERT INTO property.properties (...) VALUES (...);
            
        END IF;
    END IF;
END $$;
```

## Execution Sequence

### Container Startup Flow

```mermaid
sequenceDiagram
    participant Docker
    participant PostgreSQL
    participant InitScripts
    participant Application
    participant GORM
    
    Docker->>PostgreSQL: Start PostgreSQL container
    PostgreSQL->>PostgreSQL: Initialize database cluster
    
    PostgreSQL->>InitScripts: Execute /docker-entrypoint-initdb.d/*
    InitScripts->>PostgreSQL: Create schemas, types, extensions
    InitScripts->>PostgreSQL: Set permissions
    InitScripts->>PostgreSQL: Seed reference data (if dev)
    
    PostgreSQL-->>Docker: Database ready
    
    Docker->>Application: Start application container
    Application->>GORM: Initialize ORM connection
    
    GORM->>PostgreSQL: Check existing schema
    GORM->>PostgreSQL: AutoMigrate models
    GORM->>PostgreSQL: Create/update tables
    GORM->>PostgreSQL: Create indexes
    GORM->>PostgreSQL: Create foreign keys
    
    Application->>Application: Run custom migrations
    Application->>Application: Verify schema integrity
    
    Application-->>Docker: Application ready
```

## File Structure Reorganization

```
scripts/
├── docker-init/                    # Docker initialization only
│   ├── 01-infrastructure.sql       # Schemas, extensions, types
│   ├── 02-permissions.sql          # Permission reference data
│   └── 03-seed-demo.sql           # Demo data (dev only)
│
├── migrations/                      # Version-controlled migrations
│   ├── 000001_initial_schema.up.sql
│   ├── 000001_initial_schema.down.sql
│   ├── 000002_add_tax_module.up.sql
│   └── 000002_add_tax_module.down.sql
│
└── performance/                     # Performance optimizations
    ├── create-indexes.sql
    ├── analyze-tables.sql
    └── partition-tables.sql
```

## Docker Compose Configuration

```yaml
services:
  postgres:
    image: postgres:17-alpine
    environment:
      POSTGRES_DB: ${DB_NAME}
      POSTGRES_USER: ${DB_USER}
      POSTGRES_PASSWORD: ${DB_PASSWORD}
      # Pass environment for conditional seeding
      POSTGRES_INITDB_ARGS: "-c app.environment=${APP_ENV:-development}"
    volumes:
      # Mount only infrastructure scripts
      - ./scripts/docker-init:/docker-entrypoint-initdb.d:ro
    
  app:
    build: .
    environment:
      DB_AUTO_MIGRATE: "true"  # Enable GORM auto-migration
      DB_SEED_DATA: "false"     # Disable app-level seeding (Docker handles it)
    depends_on:
      postgres:
        condition: service_healthy
```

## Migration Safety Checks

### Pre-Migration Validation

```go
func (m *Migrator) ValidateSchema() error {
    // Ensure required schemas exist
    schemas := []string{"auth", "tenant", "user_management", "property", "owner", "financial"}
    
    for _, schema := range schemas {
        var exists bool
        query := `SELECT EXISTS(
            SELECT schema_name FROM information_schema.schemata 
            WHERE schema_name = ?
        )`
        
        if err := m.db.Raw(query, schema).Scan(&exists).Error; err != nil {
            return err
        }
        
        if !exists {
            return fmt.Errorf("required schema %s does not exist", schema)
        }
    }
    
    return nil
}
```

### Post-Migration Verification

```go
func (m *Migrator) VerifyMigration() error {
    // Check critical tables exist
    criticalTables := map[string]string{
        "user_management.users": "User management",
        "property.properties": "Property management",
        "financial.invoices": "Financial module",
        "owner.owners": "Owner management",
    }
    
    for table, module := range criticalTables {
        var exists bool
        if err := m.db.Raw("SELECT EXISTS(SELECT FROM information_schema.tables WHERE table_schema || '.' || table_name = ?)", table).Scan(&exists).Error; err != nil {
            return fmt.Errorf("failed to check %s table: %w", module, err)
        }
        
        if !exists {
            return fmt.Errorf("%s table %s not created", module, table)
        }
    }
    
    return nil
}
```

## Benefits of This Approach

### 1. **Clear Separation of Concerns**
- Docker: Infrastructure and bootstrap data
- GORM: Table structure and schema evolution
- No duplicate definitions

### 2. **Maintainability**
- Single source of truth for table structure (Go models)
- SQL scripts only for database-level concerns
- Easier to track changes through Git

### 3. **Development Flexibility**
- Developers can drop/recreate tables without losing infrastructure
- GORM auto-migration handles incremental changes
- Schema changes automatically applied on deployment

### 4. **Production Safety**
- Infrastructure scripts are idempotent
- GORM migrations are non-destructive by default
- Clear audit trail of schema changes

### 5. **Testing Isolation**
- Test databases get same infrastructure
- Can reset data without losing schemas
- Parallel test execution with separate schemas

## Migration Path from Current State

### Step 1: Audit Current Scripts
- Identify table creation statements to remove
- Identify infrastructure elements to keep
- Document data dependencies

### Step 2: Create New Infrastructure Scripts
- Extract schema, type, extension creation
- Remove all CREATE TABLE statements
- Keep only essential seed data

### Step 3: Update GORM Models
- Ensure all tables have corresponding models
- Add proper tags for constraints
- Verify TableName() methods use correct schemas

### Step 4: Test Migration Process
1. Start fresh database with new scripts
2. Run application with auto-migration
3. Verify all tables created correctly
4. Test with existing database

### Step 5: Update Documentation
- Document new initialization process
- Update developer onboarding
- Create troubleshooting guide

## Rollback Strategy

If issues arise during migration:

1. **Immediate Rollback**
   - Restore original SQL scripts
   - Disable GORM auto-migration
   - Deploy previous application version

2. **Data Recovery**
   - Backup database before migration
   - Have rollback scripts ready
   - Test rollback in staging first

3. **Gradual Migration**
   - Migrate one module at a time
   - Keep hybrid approach temporarily
   - Monitor for issues before proceeding

## Monitoring and Validation

### Health Checks

```sql
-- Script to validate schema integrity
SELECT 
    n.nspname as schema,
    count(*) as table_count
FROM pg_class c
JOIN pg_namespace n ON n.oid = c.relnamespace
WHERE c.relkind = 'r'
AND n.nspname IN ('auth', 'tenant', 'user_management', 'property', 'owner', 'financial')
GROUP BY n.nspname
ORDER BY n.nspname;
```

### Migration Metrics

- Track migration duration
- Monitor table counts
- Validate foreign key integrity
- Check index usage

## Conclusion

This approach provides a clean, maintainable, and scalable solution for database initialization that:
- Leverages Docker for infrastructure setup
- Uses GORM for table management
- Eliminates duplication and conflicts
- Provides clear migration path
- Ensures production safety

The separation of concerns between Docker and GORM creates a robust system that can evolve with the application while maintaining database integrity.

---

**Next Steps**:
1. Review and approve this strategy
2. Create implementation plan with timeline
3. Set up staging environment for testing
4. Begin incremental migration
5. Document lessons learned