# Prospect Bulk Import Documentation

This directory contains all documentation related to bulk CSV import functionality for rental prospects.

## Files

### 📘 [USER_GUIDE.md](./USER_GUIDE.md)
Complete user guide for using the prospect bulk import feature.

**For**: Agency staff, property managers
**Contents**:
- Quick start guide with examples
- CSV file format specifications
- Import configuration options
- Progress tracking and monitoring
- Error handling and troubleshooting
- Real-world use cases
- Complete API reference

### 🔧 [IMPLEMENTATION_GUIDE.md](./IMPLEMENTATION_GUIDE.md)
Technical implementation guide for developers.

**For**: Backend developers
**Contents**:
- Architecture overview
- Service implementation details
- Integration steps required
- Database schema (already exists!)
- Validation rules
- Testing checklist
- Security considerations

### 📄 [prospect-import-sample.csv](./prospect-import-sample.csv)
Sample CSV file with example prospect data.

**Usage**:
- Download as template for imports
- Reference for correct CSV format
- Test file for development

## Quick Links

### Related Documentation
- **Prospect API**: `bruno/MAAGI_REST_APIs/MAAGI_REST_APIs/Prospects/README.md`
- **Prospect OpenAPI**: `docs/api/rental-prospects-openapi.yaml`
- **General Bulk Import**: `docs/features/BULK_IMPORT_FEATURE_GUIDE.md`
- **Bulk Import API**: `docs/api/bulk-import-module-openapi.yaml`

### Implementation Files
- **Service**: `internal/modules/rental/application/import_services/prospect_bulk_import_service.go`
- **Database Migration**: `internal/infrastructure/database/migrations/20250913000004_create_bulk_import_tables.sql`
- **Routes**: `internal/shared/presentation/routes/bulk_import_routes.go`

## Getting Started

### For Users
1. Read [USER_GUIDE.md](./USER_GUIDE.md)
2. Download [prospect-import-sample.csv](./prospect-import-sample.csv) as template
3. Prepare your CSV file
4. Follow Quick Start section in user guide

### For Developers
1. Read [IMPLEMENTATION_GUIDE.md](./IMPLEMENTATION_GUIDE.md)
2. Review service implementation code
3. Follow integration steps
4. Run tests from testing checklist

## CSV Format Quick Reference

**Required columns:**
```csv
email,first_name,last_name
```

**Optional columns:**
```csv
phone_number,source,interested_properties,tags,notes
```

**Example:**
```csv
email,first_name,last_name,phone_number,source,tags
john.doe@example.com,John,Doe,+1234567890,website,"urgent,qualified"
```

## API Endpoints

```bash
# Base URL
/api/v1/imports

# Create import job
POST /jobs (multipart/form-data with CSV file)

# Start processing
POST /jobs/{job_id}/process

# Get status
GET /jobs/{job_id}

# Download template
GET /templates/prospects

# WebSocket progress
ws://localhost:8080/api/v1/imports/progress/{job_id}
```

## Status

- **Database**: ✅ Ready (migration includes `prospect_import` type)
- **Service**: ✅ Implemented
- **Documentation**: ✅ Complete
- **Integration**: ⏳ Pending (see IMPLEMENTATION_GUIDE.md)
- **Testing**: ⏳ Pending

## Support

For questions or issues:
1. Check [USER_GUIDE.md](./USER_GUIDE.md) troubleshooting section
2. Review [IMPLEMENTATION_GUIDE.md](./IMPLEMENTATION_GUIDE.md)
3. Examine CSV sample: [prospect-import-sample.csv](./prospect-import-sample.csv)

---

**Last Updated**: 2025-10-31
**Version**: 1.0.0
**Module**: Rental/Prospects Bulk Import
