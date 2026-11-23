# SQL Scripts Systematic Review & Gap Analysis Report

**Date:** August 29, 2025  
**Author:** Claude Code Analysis  
**Project:** MAAGI Real Estate Management System

## Executive Summary

After conducting a comprehensive comparison between the `scripts/sql-seeds/` files and the Goose migrations in `internal/infrastructure/database/migrations/`, this report identifies **critical schema inconsistencies** that pose significant risks to data integrity and application stability.

## 🚨 Critical Issues Found

### 1. **Schema Structural Inconsistencies**

**Gap:** Different table structures for same entities
- **Scripts/sql-seeds**: Uses manual table creation with different column names and types
- **Goose migrations**: Uses standardized GORM-compatible structures
- **Impact**: Data incompatibility, potential data loss during migration

### 2. **Missing GORM Compliance**
**Gap:** Scripts don't align with GORM domain models
- **Scripts**: Use custom column names (`gen_random_uuid()` vs `uuid_generate_v4()`)  
- **Goose**: Uses GORM-compatible Entity/AggregateRoot patterns
- **Impact**: ORM mapping failures, application runtime errors

### 3. **Enum Type Mismatches**
**Gap:** Different enum definitions for same types
- **Scripts**: `property_type AS ENUM ('house', 'apartment', 'land', 'commercial', 'office')`
- **Goose**: `property_type AS ENUM ('residential', 'commercial', 'industrial', 'land', 'mixed_use')`
- **Impact**: Data validation failures, insert/update errors

## 📋 Detailed Gap Analysis

| Component | Scripts/sql-seeds Issue | Goose Migration Standard | Recommendation |
|-----------|------------------------|--------------------------|----------------|
| **Schema Creation** | Creates schemas with custom types | Uses standardized enum types | ✅ Adopt Goose schema structure |
| **Property Tables** | Manual CREATE TABLE with different column names | GORM-compatible with Entity fields | ❌ Significant rework needed |
| **Financial Tables** | Custom table structure, incompatible field names | Standardized financial schema | ❌ Major restructuring required |
| **Owner Tables** | Two different approaches (scripts/19-create-owner-tables.sql vs seeds) | Single standardized owner schema | ⚠️ Consolidation needed |
| **Permissions Data** | Uses `resource`, `action` columns | Should match GORM Permission model | ⚠️ Model alignment needed |
| **User Data Seeding** | Uses different password hash format | Standardized bcrypt format | ✅ Already aligned |

## 🔍 Specific File Issues

### 1. Property Management
**File**: `scripts/sql-seeds/08-seed-properties.sql`
**Issues**:
- Creates `property.properties` table manually vs using Goose migration
- Column name differences: `property_type` values don't match enum in Goose
- Missing GORM Entity fields (`created_by`, `updated_by`, `version`)

**Code Comparison:**
```sql
-- scripts/sql-seeds/08-seed-properties.sql
CREATE TABLE IF NOT EXISTS property.properties (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    property_type VARCHAR(50) NOT NULL,  -- Incompatible with enum
    -- Missing Entity fields
);

-- internal/infrastructure/database/migrations/20250828120004_property_tables.sql  
CREATE TABLE property.properties (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    property_type property.property_type NOT NULL,  -- Uses proper enum
    created_by UUID NOT NULL,  -- GORM Entity field
    updated_by UUID,           -- GORM Entity field
    -- Full GORM compatibility
);
```

### 2. Financial Management  
**File**: `scripts/sql-seeds/06-create-financial-tables.sql`
**Issues**:
- Incompatible with Goose financial schema (`20250828120006_financial_tables.sql`)
- Different table relationships and constraints
- Uses `gen_random_uuid()` vs `uuid_generate_v4()`

**Schema Conflicts:**
```sql
-- scripts/sql-seeds/06-create-financial-tables.sql
CREATE TABLE IF NOT EXISTS financial.invoices (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),  -- Different UUID function
    subtotal_amount BIGINT NOT NULL DEFAULT 0,      -- Different naming
    total_amount BIGINT NOT NULL DEFAULT 0,
    -- Custom structure
);

-- Goose migration 20250828120006_financial_tables.sql
CREATE TABLE financial.invoices (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),  -- Standard UUID
    subtotal DECIMAL(15, 2) NOT NULL,               -- Different naming/type
    total_amount DECIMAL(15, 2) NOT NULL,
    -- GORM compatible structure
);
```

### 3. Owner Management
**Conflicts**: 
- `scripts/sql-seeds/19-create-owner-tables.sql` 
- `scripts/sql-seeds/22-seed-owners.sql`
- vs Goose `20250828120005_owner_tables.sql`

**Issues**:
- Completely different table structures
- Different relationship modeling
- Incompatible field names and types

### 4. Permissions/Users Seeding
**Files**: `scripts/sql-seeds/02-seed-permissions.sql`, `04-seed-tenant-and-roles.sql` 
**Issues**:
- Uses old table structure (`resource`, `action` columns)
- Should match current GORM models in `user_management` schema
- Permission data format needs updating

**Example Mismatch:**
```sql
-- scripts/sql-seeds/02-seed-permissions.sql (OUTDATED)
INSERT INTO user_management.permissions (name, resource, action, description, scope) VALUES 
('users.create', 'users', 'create', 'Create new users', 'tenant');

-- Current GORM Permission model expects different structure
-- Should align with user_management.permissions table in Goose migrations
```

## ⚠️ Architectural Conflicts

### 1. **Dual Schema Approach**
- **Scripts**: Creates manual tables then seeds data
- **Goose**: Single migration approach with embedded seed data
- **Conflict**: Two sources of truth for schema definition

### 2. **Data Consistency**  
- **Scripts**: Uses different ID formats and relationships
- **Goose**: Uses standardized UUID relationships with proper foreign keys
- **Risk**: Data integrity issues, orphaned records

### 3. **GORM vs Raw SQL**
- **Scripts**: Raw SQL optimized for PostgreSQL
- **Goose**: GORM-compatible structures for Go application
- **Problem**: ORM won't work with custom table structures

## 📋 Recommendations

### 🎯 Priority 1 - Critical Actions (Immediate)

1. **☠️ Deprecate scripts/sql-seeds/ Approach**
   - Stop using manual table creation scripts
   - Use only Goose migrations as single source of truth
   - Archive existing scripts to `scripts/archived/`

2. **🔄 Schema Standardization**
   - Update all enum definitions to match Goose migrations
   - Ensure all tables use GORM Entity/AggregateRoot patterns
   - Standardize UUID generation to `uuid_generate_v4()`

3. **📊 Data Migration Strategy**
   - Create migration scripts to move existing data to Goose schema format
   - Validate data integrity after migration
   - Test GORM model compatibility

### 🎯 Priority 2 - Structural Improvements (Short-term)

1. **🏗️ Consolidate Owner Management**
   - Choose one owner table approach (recommend Goose version)
   - Update seed data to match chosen schema
   - Remove redundant owner creation scripts

2. **💰 Financial Schema Alignment**  
   - Update financial seed data to match Goose financial tables
   - Ensure proper foreign key relationships
   - Test invoice/payment workflows

3. **🏠 Property Data Consistency**
   - Align property types with Goose enum definitions  
   - Update existing property seed data format
   - Validate property-owner relationships

### 🎯 Priority 3 - Process Optimization (Medium-term)

1. **📝 Documentation Updates**
   - Update deployment documentation to use only Goose migrations
   - Create migration guides for existing data
   - Document seed data formats and requirements

2. **🧪 Testing Strategy**
   - Create comprehensive tests for migration process
   - Validate GORM model compatibility
   - Test API functionality with new schema

3. **🔧 Tooling Improvements**
   - Create scripts to validate schema consistency
   - Add automated checks for GORM compatibility
   - Implement schema diff tools

## 🚨 Immediate Action Required

**CRITICAL**: The current dual-schema approach will cause data corruption and application failures. The project must choose **one** authoritative schema definition immediately.

**Recommendation**: **Adopt Goose migrations as the single source of truth** because:
- ✅ GORM compatible (required for Go application)  
- ✅ Includes proper Entity/AggregateRoot patterns
- ✅ Has comprehensive seed data (`20250828120011_seed_comprehensive_data.sql`)
- ✅ Already tested and working with current authentication system

## Current Status

As of the analysis completion, there is still an ongoing issue with the roles table missing the `version` column:

```
pq: column "version" of relation "roles" does not exist
```

This confirms the critical need to ensure all tables match the GORM domain model expectations.

## Next Steps

1. **Immediate**: Fix remaining schema issues (roles table version column)
2. **Short-term**: Archive `scripts/sql-seeds/` directory  
3. **Medium-term**: Use only Goose migrations for all database operations
4. **Long-term**: Update deployment scripts and documentation

## Files Reviewed

### Scripts/sql-seeds Directory:
- `01-create-schemas.sql` - Schema creation with custom types
- `02-seed-permissions.sql` - Permission data with old structure  
- `04-seed-tenant-and-roles.sql` - Tenant and role creation
- `05-seed-users.sql` - User seed data (compatible)
- `06-create-financial-tables.sql` - Financial tables (incompatible)
- `07-seed-financial-data.sql` - Financial seed data
- `08-seed-properties.sql` - Property tables and data (incompatible)
- `19-create-owner-tables.sql` - Owner management tables (conflicting)
- `22-seed-owners.sql` - Owner seed data

### Goose Migrations:
- `20250828120000_infrastructure.sql` - Infrastructure setup
- `20250828120002_user_management_tables.sql` - User management schema
- `20250828120004_property_tables.sql` - Property schema (authoritative)
- `20250828120005_owner_tables.sql` - Owner schema (authoritative) 
- `20250828120006_financial_tables.sql` - Financial schema (authoritative)
- `20250828120010_auth_tables.sql` - Authentication schema
- `20250828120011_seed_comprehensive_data.sql` - Comprehensive seed data

---

**Conclusion**: The analysis reveals fundamental architectural conflicts requiring immediate resolution. The Goose migration approach provides the most stable foundation for continued development and should be adopted as the exclusive schema management system.