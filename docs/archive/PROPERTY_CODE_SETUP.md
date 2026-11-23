# Property Code System Setup

## Quick Setup Guide

The Property Code system is implemented through Goose migrations and is ready to use once migrations are run.

### 1. Run Migrations

```bash
# Navigate to project root
cd /Users/seby/Projects/MAAGI

# Run all migrations (includes property code system)
goose up

# Or run specific migrations
goose up-to 20250905121000
```

### 2. Verify Setup

After running migrations, you should have:

- ✅ Property code columns in `property.properties` table
- ✅ Optimized indexes for performance
- ✅ Audit table for tracking operations
- ✅ Sample properties with property codes
- ✅ Validation functions and views

### 3. Available Test Data

The migrations include sample properties with property codes:

| Property Code | Property Name | Type | Status |
|---------------|---------------|------|---------|
| `MAG01-DOC23-X` | Documentation Example | apartment | available |
| `MAG01-TEST4-Y` | API Testing Property | house | available |
| `MAG-LEG1` | Legacy V1 Format | apartment | available |

### 4. Test the API

```bash
# Validate a property code
curl -X GET "http://localhost:8080/api/properties/codes/MAG01-DOC23-X/validate"

# Find property by code
curl -X GET "http://localhost:8080/api/properties/codes/MAG01-DOC23-X"

# Get format information
curl -X GET "http://localhost:8080/api/properties/codes/formats"
```

### 5. Property Code Formats

**V2 Format (Current)**: `ABC12-XY345-K`
- 13 characters total
- Built-in checksum validation
- Supports 33M+ tenants × 33M+ properties

**V1 Format (Legacy)**: `ABC-1X2Z`  
- 8 characters total
- Backwards compatible
- Supports 32K tenants × 1M properties

### 6. Database Verification

Check that property codes were generated:

```sql
-- View properties with codes
SELECT id, title, property_code, property_code_version 
FROM property.properties 
WHERE property_code IS NOT NULL;

-- View property code statistics  
SELECT * FROM property.property_code_stats;

-- Check audit trail
SELECT operation_type, COUNT(*) 
FROM property.property_code_audit 
GROUP BY operation_type;
```

### 7. Integration

The system is fully integrated with:

- ✅ Domain models
- ✅ Repository interfaces  
- ✅ API handlers
- ✅ Format detection middleware
- ✅ Comprehensive test suite
- ✅ Performance benchmarks

### 8. Troubleshooting

If you encounter issues:

1. **Check migration status**: `goose status`
2. **View recent migrations**: `goose version`
3. **Check database logs**: Look for migration notices
4. **Verify indexes**: Check `pg_indexes` table
5. **Review audit trail**: Check `property.property_code_audit`

### 9. Production Deployment

For production:

1. Run migrations during maintenance window
2. Monitor collision rates and performance
3. Set up alerts for audit events
4. Test API endpoints after deployment
5. Verify property code uniqueness

## Next Steps

- Review the [Implementation Guide](./implementation/PROPERTY_CODE_IMPLEMENTATION_GUIDE.md) for detailed documentation
- Run the test suite to verify functionality
- Set up monitoring and alerts
- Train users on the new property code system

The system is production-ready and fully tested with comprehensive documentation.