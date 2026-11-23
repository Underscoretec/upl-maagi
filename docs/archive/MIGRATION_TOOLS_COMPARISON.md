# Database Migration Tools Comparison for MAAGI

**Document Version**: 1.0  
**Date**: 2025-08-28  
**Status**: Analysis Complete

## Executive Summary

This document compares three database migration approaches for the MAAGI project:
1. **Current GORM Auto-Migration** (experiencing schema-qualified table name issues)
2. **Goose** (SQL + Go functions, embedded support)
3. **Golang-migrate** (Pure SQL, extensive database support)

**Recommendation**: Migrate to **Goose** for its balance of simplicity, Go integration, and schema-qualified table compatibility.

## Current GORM Approach Analysis

### Current Implementation
- Uses GORM's auto-migration based on Go struct tags
- Handles table creation/updates automatically
- Integrated with current domain models
- Issues with PostgreSQL schema-qualified table names (`tenant.organizations`)

### Critical Issue
```
pq: got 2 parameters but the statement requires 1
SELECT * FROM "tenant"."organizations" LIMIT 5
```

**Root Cause**: GORM treats `schema.table` as two parameters in PostgreSQL prepared statements, causing parameter binding failures.

### Pros
- ✅ Zero SQL migration files to maintain
- ✅ Type-safe migrations (Go structs)
- ✅ Automatic schema inference
- ✅ Handles indexes, foreign keys automatically

### Cons
- ❌ Parameter binding issues with schema-qualified names
- ❌ Limited control over migration sequence
- ❌ Difficult to handle complex data transformations
- ❌ No rollback support for data changes
- ❌ Black box - hard to debug migration issues

## Goose Migration Tool

### Overview
- Database migration tool supporting SQL migrations and Go functions
- Both CLI tool and Go library
- Created in 2012, actively maintained (3.2k+ GitHub stars)

### Key Features
- **Dual Migration Types**: SQL files + Go functions for complex operations
- **Embedded Migrations**: Compile migrations into binary
- **Schema Support**: Native PostgreSQL schema handling
- **Transaction Control**: Per-migration transaction control
- **Out-of-order Migrations**: Flexible migration ordering
- **Environment Variables**: Dynamic configuration in SQL

### Database Support
PostgreSQL, MySQL, SQLite, ClickHouse, MSSQL, Vertica, YDB

### Migration File Structure
```
migrations/
├── 20250828120000_create_schemas.sql
├── 20250828120001_create_tenant_tables.sql
├── 20250828120002_seed_permissions.go
└── 20250828120003_create_property_tables.sql
```

### Example SQL Migration
```sql
-- +goose Up
-- +goose StatementBegin
CREATE SCHEMA IF NOT EXISTS tenant;
CREATE TABLE tenant.organizations (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS tenant.organizations;
DROP SCHEMA IF EXISTS tenant CASCADE;
-- +goose StatementEnd
```

### Example Go Migration
```go
package migrations

import (
    "database/sql"
    "github.com/pressly/goose/v3"
)

func init() {
    goose.AddMigration(upSeedPermissions, downSeedPermissions)
}

func upSeedPermissions(tx *sql.Tx) error {
    // Complex data seeding with Go logic
    permissions := []struct{name, description string}{
        {"user:read", "Read user information"},
        {"user:write", "Write user information"},
    }
    
    for _, p := range permissions {
        if _, err := tx.Exec(`
            INSERT INTO user_management.permissions (name, description) 
            VALUES ($1, $2)
        `, p.name, p.description); err != nil {
            return err
        }
    }
    return nil
}

func downSeedPermissions(tx *sql.Tx) error {
    _, err := tx.Exec("DELETE FROM user_management.permissions")
    return err
}
```

### Pros
- ✅ Native PostgreSQL schema support
- ✅ Handles both SQL and complex Go-based migrations
- ✅ Embedded migrations (single binary deployment)
- ✅ Excellent transaction control
- ✅ Environment variable substitution
- ✅ Rollback support (up/down migrations)
- ✅ Active community and maintenance

### Cons
- ❌ Fewer database drivers than golang-migrate
- ❌ Migration files must be maintained manually
- ❌ Learning curve for SQL-based approach
- ❌ Requires careful migration ordering

## Golang-migrate Tool

### Overview
- Pure database migration tool (CLI + library)
- Created in 2014, very mature (10.3k+ GitHub stars)
- "Dumb" approach - simple, reliable, extensible

### Key Features
- **Extensive Database Support**: 15+ database drivers
- **Multiple Sources**: File system, remote URLs, embedded, S3, GCS
- **Graceful Stops**: Prevents database corruption
- **Thread-safe**: No goroutine leaks
- **Low Memory**: Uses io.Reader streams
- **URL-based Configuration**: Database connections via URLs

### Database Support
PostgreSQL, MySQL, SQLite, MongoDB, Cassandra, Neo4j, ClickHouse, Redshift, Google Cloud Spanner, and more

### Migration File Structure
```
migrations/
├── 000001_create_schemas.up.sql
├── 000001_create_schemas.down.sql
├── 000002_create_tenant_tables.up.sql
├── 000002_create_tenant_tables.down.sql
├── 000003_seed_permissions.up.sql
└── 000003_seed_permissions.down.sql
```

### Example Migration Files
```sql
-- 000001_create_schemas.up.sql
CREATE SCHEMA IF NOT EXISTS tenant;
CREATE SCHEMA IF NOT EXISTS user_management;
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- 000001_create_schemas.down.sql
DROP SCHEMA IF EXISTS tenant CASCADE;
DROP SCHEMA IF EXISTS user_management CASCADE;
```

### CLI Usage
```bash
# Create migration
migrate create -ext sql -dir migrations -seq create_tenant_tables

# Run migrations
migrate -path migrations -database "postgres://user:pass@localhost/db?sslmode=disable" up

# Rollback
migrate -path migrations -database "postgres://user:pass@localhost/db?sslmode=disable" down 1
```

### Pros
- ✅ Most extensive database support
- ✅ Battle-tested and mature
- ✅ Multiple migration sources
- ✅ Excellent CLI tooling
- ✅ Simple, predictable behavior
- ✅ Great for CI/CD pipelines

### Cons
- ❌ Pure SQL only (no Go functions)
- ❌ Complex data transformations require external scripts
- ❌ Less flexible than Goose for mixed approaches
- ❌ No embedded migration support

## Feature Comparison Matrix

| Feature | GORM Auto-migrate | Goose | Golang-migrate |
|---------|-------------------|-------|----------------|
| **Schema Support** | ❌ (binding issues) | ✅ Native | ✅ Native |
| **SQL Migrations** | ❌ | ✅ | ✅ |
| **Go Migrations** | ✅ (structs only) | ✅ (functions) | ❌ |
| **Rollback Support** | ❌ | ✅ | ✅ |
| **Complex Data Ops** | ❌ | ✅ | ❌ |
| **Embedded Support** | N/A | ✅ | ❌ |
| **Database Support** | PostgreSQL* | 7 drivers | 15+ drivers |
| **Transaction Control** | Limited | Full | Full |
| **Version Tracking** | ❌ | ✅ | ✅ |
| **CLI Tools** | ❌ | ✅ | ✅ |
| **Learning Curve** | Low | Medium | Medium |
| **Maintenance** | Low | Medium | Medium |

*PostgreSQL support has critical issues with schema-qualified names

## Integration Strategy for MAAGI

### Recommended Approach: Goose Migration

#### Phase 1: Setup and Preparation
```bash
# Install Goose
go install github.com/pressly/goose/v3/cmd/goose@latest

# Create migration directory structure
mkdir -p internal/database/migrations

# Add Goose dependency
go mod edit -require github.com/pressly/goose/v3@latest
```

#### Phase 2: Migration File Creation
Convert existing infrastructure SQL files to Goose format:

```bash
# Create infrastructure migration
goose -dir internal/database/migrations create infrastructure sql

# Create table migrations
goose -dir internal/database/migrations create tenant_tables sql
goose -dir internal/database/migrations create user_management_tables sql
goose -dir internal/database/migrations create property_tables sql
goose -dir internal/database/migrations create financial_tables sql
goose -dir internal/database/migrations create rental_tables sql
goose -dir internal/database/migrations create maintenance_tables sql
goose -dir internal/database/migrations create tax_tables sql
goose -dir internal/database/migrations create owner_tables sql

# Create data seeding migration (Go-based)
goose -dir internal/database/migrations create seed_permissions go
```

#### Phase 3: Application Integration
Update startup coordinator to use Goose:

```go
// internal/infrastructure/database/goose_migrator.go
package database

import (
    "database/sql"
    "embed"
    "github.com/pressly/goose/v3"
    _ "github.com/lib/pq"
)

//go:embed migrations/*.sql migrations/*.go
var embedMigrations embed.FS

type GooseMigrator struct {
    db *sql.DB
}

func NewGooseMigrator(db *sql.DB) *GooseMigrator {
    return &GooseMigrator{db: db}
}

func (gm *GooseMigrator) Run() error {
    goose.SetBaseFS(embedMigrations)
    
    if err := goose.SetDialect("postgres"); err != nil {
        return err
    }
    
    return goose.Up(gm.db, "migrations")
}

func (gm *GooseMigrator) Status() error {
    return goose.Status(gm.db, "migrations")
}

func (gm *GooseMigrator) Down() error {
    return goose.Down(gm.db, "migrations")
}
```

#### Phase 4: Update Startup Sequence
```go
// internal/infrastructure/database/startup.go
func (sc *StartupCoordinator) RunMigrations() error {
    log.Println("🔄 Starting Goose migrations...")
    
    sqlDB, err := sc.db.DB()
    if err != nil {
        return fmt.Errorf("failed to get underlying sql.DB: %w", err)
    }
    
    migrator := NewGooseMigrator(sqlDB)
    if err := migrator.Run(); err != nil {
        return fmt.Errorf("goose migration failed: %w", err)
    }
    
    log.Println("✅ Goose migrations completed")
    return nil
}
```

#### Phase 5: Docker Integration
Update docker-compose to remove SQL initialization:

```yaml
# docker-compose-goose.yml
services:
  postgres:
    image: postgres:15-alpine
    environment:
      POSTGRES_DB: maagi_db
      POSTGRES_USER: maagi_user
      POSTGRES_PASSWORD: maagi_password
    # Remove volumes mounting SQL scripts - Goose handles everything
  
  app:
    build: .
    depends_on:
      - postgres
    environment:
      - DB_MIGRATE_ON_START=true
      - GOOSE_MIGRATION_DIR=/app/internal/database/migrations
```

### Alternative Approach: Golang-migrate

If maximum database compatibility is required:

#### Setup
```bash
# Install golang-migrate
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Create migrations
migrate create -ext sql -dir internal/database/migrations -seq infrastructure
```

#### Integration
```go
// internal/infrastructure/database/migrate_migrator.go
package database

import (
    "github.com/golang-migrate/migrate/v4"
    "github.com/golang-migrate/migrate/v4/database/postgres"
    _ "github.com/golang-migrate/migrate/v4/source/file"
)

func (sc *StartupCoordinator) RunMigrations() error {
    driver, err := postgres.WithInstance(sc.sqlDB, &postgres.Config{})
    if err != nil {
        return err
    }
    
    m, err := migrate.NewWithDatabaseInstance(
        "file://internal/database/migrations",
        "postgres", driver)
    if err != nil {
        return err
    }
    
    return m.Up()
}
```

## Migration Path from Current GORM

### Step 1: Extract Table Definitions
Convert GORM models to SQL CREATE statements:

```sql
-- From tenant.go Tenant struct
CREATE TABLE tenant.organizations (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    name VARCHAR(255) NOT NULL,
    slug VARCHAR(255) UNIQUE NOT NULL,
    description TEXT,
    settings JSONB,
    status VARCHAR(50) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    created_by UUID,
    updated_by UUID
);
```

### Step 2: Data Migration Strategy
```go
// For complex data transformations in Goose
func upMigrateUserData(tx *sql.Tx) error {
    // Query existing data
    rows, err := tx.Query("SELECT * FROM old_user_table")
    if err != nil {
        return err
    }
    defer rows.Close()
    
    // Transform and insert into new schema
    for rows.Next() {
        // ... transformation logic
        _, err := tx.Exec(`
            INSERT INTO user_management.users (id, email, created_at) 
            VALUES ($1, $2, $3)
        `, id, email, createdAt)
        if err != nil {
            return err
        }
    }
    return nil
}
```

### Step 3: Validation
After migration, validate that all expected tables and data exist:

```sql
-- Validation queries
SELECT COUNT(*) FROM tenant.organizations;
SELECT COUNT(*) FROM user_management.users;
-- etc.
```

## Risk Assessment

### Low Risk: Goose Migration
- ✅ Schema-qualified table names work perfectly
- ✅ Gradual migration possible
- ✅ Rollback support
- ✅ Embedded migrations for deployment

### Medium Risk: Golang-migrate
- ⚠️ Requires pure SQL approach
- ⚠️ Complex data operations need external handling
- ✅ Excellent tooling and community

### High Risk: Continue with GORM
- ❌ Parameter binding issue unresolved
- ❌ Limited workarounds available
- ❌ May require extensive model refactoring

## Recommendation

**Choose Goose** for the following reasons:

1. **Immediate Issue Resolution**: Fixes schema-qualified table name problems
2. **Flexibility**: Supports both SQL and Go-based migrations
3. **MAAGI Compatibility**: Perfect fit for existing Docker + PostgreSQL setup
4. **Future-Proof**: Embedded migrations support single-binary deployment
5. **Learning Curve**: Moderate - team already knows SQL and Go

## Next Steps

1. **Proof of Concept**: Implement Goose with 2-3 critical tables
2. **Validate**: Ensure schema-qualified names work correctly
3. **Full Migration**: Convert all tables systematically
4. **Testing**: Comprehensive testing of migration up/down
5. **Production Deployment**: Rolling deployment with rollback plan

## Timeline Estimate

- **Proof of Concept**: 2-3 days
- **Full Implementation**: 1-2 weeks
- **Testing & Validation**: 1 week
- **Production Deployment**: 1 day

**Total**: 3-4 weeks for complete migration from GORM to Goose.