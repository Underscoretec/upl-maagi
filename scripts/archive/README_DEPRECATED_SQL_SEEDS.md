# Deprecated SQL Seeds Directory

**Date Archived**: September 5, 2025

## What was moved here

The `sql-seeds` directory contained legacy SQL scripts that were used before proper Goose migrations were implemented. These scripts have been replaced by proper migrations in the `internal/infrastructure/database/migrations/` directory.

## Migration to Goose Migrations

All seed data and schema changes have been consolidated into proper Goose migrations:

- **Schema Creation**: `20250828120000_infrastructure.sql` through `20250828120013_recreate_property_tables.sql`
- **Seed Data**: `20250828120011_seed_comprehensive_data.sql`
- **Property Code System**: `20250905120000_add_property_code_system.sql`
- **Property Code Seed Data**: `20250905121000_add_property_codes_to_seed_data.sql`

## Why these were deprecated

1. **Inconsistent State Management**: SQL scripts didn't track what had been run
2. **No Rollback Capability**: Migrations provide proper up/down functionality
3. **Order Dependencies**: Goose ensures migrations run in proper order
4. **Version Control**: Goose tracks migration state in the database
5. **Production Safety**: Goose migrations are safer for production deployments

## What to use instead

Use the Goose migrations in the proper migrations directory:

```bash
# Run all migrations
goose up

# Run specific migration
goose up-to 20250905121000

# Rollback migrations  
goose down

# Check migration status
goose status
```

## Contents of archived directory

- Various SQL seed scripts for different modules
- Docker initialization scripts (moved to docker-init/)
- Manual property seeding scripts (replaced by migrations)

## DO NOT USE

These scripts should not be used in any environment. They are kept for historical reference only.

If you need to reference the old logic, look at the corresponding Goose migrations which contain the updated and corrected versions of this functionality.