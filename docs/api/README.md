# MAAGI API Documentation

This directory contains comprehensive OpenAPI 3.0.3 specifications for all MAAGI Real Estate Management System API endpoints.

## Overview

The MAAGI API is organized into modular OpenAPI specifications, with each module having its own spec file, plus a consolidated master specification.

### Architecture

- **Domain-Driven Design (DDD)**: Clear separation of business domains
- **Multi-tenancy**: All endpoints respect tenant boundaries via JWT authentication
- **Role-Based Access Control (RBAC)**: 7 distinct UI profiles with granular permissions
- **Event-Driven**: Built on NATS JetStream for reliable cross-module integration
- **RESTful Design**: Follows REST principles with consistent response formats

## File Structure

### Master Specifications
- **`openapi.yaml`** - Consolidated OpenAPI 3.0.3 specification (336.6 KB)
- **`api-blueprint.apib`** - API Blueprint format specification (427.9 KB)

### Module Specifications

Each module has its own OpenAPI specification file following the naming convention: `{module-name}-module-openapi.yaml`

| Module | File | Description | Endpoints |
|--------|------|-------------|-----------|
| **Auth** | `auth-module-openapi.yaml` | Authentication, authorization, user sessions | 20 |
| **Property** | `property-module-openapi.yaml` | Property CRUD, listings, viewings, code management | 36 |
| **Tenant** | `tenant-module-openapi.yaml` | Multi-tenancy, tenant onboarding, management | 22 |
| **Owner** | `owner-module-openapi.yaml` | Owner management, financial operations, portal | 57 |
| **User** | `user-module-openapi.yaml` | User management, roles, permissions, preferences, onboarding | 54 |
| **Financial** | `financial-module-openapi.yaml` | Invoices, payments, revenue tracking, recurring schedules | 38 |
| **Rental** | `rental-module-openapi.yaml` | Lease management, rental payments, tenant profiles | 43 |
| **Maintenance** | `maintenance-module-openapi.yaml` | Work orders, contractors, preventive maintenance | 72 |
| **Notifications** | `notifications-module-openapi.yaml` | Notification delivery, preferences, templates | 19 |
| **Search** | `search-module-openapi.yaml` | Universal search, full-text search, suggestions | 15 |
| **Reporting** | `reporting-module-openapi.yaml` | Reports, dashboards, widgets, analytics | 28 |
| **Tax** | `tax-module-openapi.yaml` | Tax accounts, property tax assessments | 11 |
| **Health** | `health-module-openapi.yaml` | System health monitoring, outbox metrics | 1 |
| **Files** | `files-module-openapi.yaml` | File upload, storage, serving, thumbnails | 11 |
| **Realtime** | `realtime-module-openapi.yaml` | WebSocket, SSE, real-time notifications | 7 |
| **Bulk Import** | `bulk-import-module-openapi.yaml` | CSV import, job management, templates | 7 |
| **Events** | `events-module-openapi.yaml` | Event catalog, discovery, streams, health | 9 |
| **Invoice** | `invoice-module-openapi.yaml` | Invoice health monitoring, event processing | 2 |

**Total API Endpoints**: 452 across 18 modules (392 unique paths)

## API Conventions

### Base URL

```
Development:  http://localhost:8080/api/v1
Production:   https://api.maagi.com/v1
```

### Authentication

All authenticated endpoints require a JWT bearer token:

```http
Authorization: Bearer {jwt_token}
```

Obtain tokens from the `/auth/login` endpoint.

### Standard Response Format

All API responses follow a consistent structure:

```json
{
  "success": true,
  "message": "Operation completed successfully",
  "data": {
    // Response data specific to the endpoint
  },
  "meta": {
    // Optional metadata (pagination, etc.)
  }
}
```

### Error Response Format

```json
{
  "success": false,
  "message": "Error description",
  "error": {
    "code": "ERROR_CODE",
    "details": "Detailed error information"
  }
}
```

### Pagination

List endpoints support pagination with query parameters:

```
GET /api/v1/properties?page=1&limit=20
```

Response includes pagination metadata:

```json
{
  "data": {
    "properties": [...],
    "pagination": {
      "page": 1,
      "limit": 20,
      "total": 150,
      "pages": 8
    }
  }
}
```

### Filtering & Searching

Most list endpoints support filtering:

```
GET /api/v1/properties?property_type=apartment&status=available&city=Dakar
```

Advanced search with POST requests:

```http
POST /api/v1/search/properties
Content-Type: application/json

{
  "property_types": ["apartment", "house"],
  "min_price": 100000,
  "max_price": 500000,
  "city": "Dakar"
}
```

## Using the OpenAPI Specifications

### Swagger UI

View and interact with the API documentation using Swagger UI:

```bash
# Using Docker
docker run -p 8081:8080 -e SWAGGER_JSON=/docs/openapi.yaml -v $(pwd)/docs/api:/docs swaggerapi/swagger-ui

# Access at http://localhost:8081
```

### API Blueprint Tools

The API Blueprint format (`api-blueprint.apib`) can be used with various tools:

#### Aglio - Beautiful HTML Documentation

Generate beautiful static HTML documentation:

```bash
# Install Aglio
npm install -g aglio

# Generate HTML documentation
cd docs/api
aglio -i api-blueprint.apib -o api-docs.html

# Generate with custom theme
aglio -i api-blueprint.apib --theme-template triple -o api-docs.html

# Serve with live preview
aglio -i api-blueprint.apib -s
# Access at http://localhost:3000
```

#### Dredd - API Testing

Test your API implementation against the blueprint:

```bash
# Install Dredd
npm install -g dredd

# Run API tests
dredd docs/api/api-blueprint.apib http://localhost:8080

# With configuration file
dredd --config dredd.yml
```

#### Apiary

Upload to Apiary for hosted documentation:

1. Create account at https://apiary.io/
2. Create new API project
3. Copy contents of `api-blueprint.apib` to the editor
4. Get shareable documentation URL

### Postman

Import any of the OpenAPI YAML files into Postman:
1. Open Postman
2. Click "Import" > "Upload Files"
3. Select the desired OpenAPI YAML file
4. Postman will generate a collection with all endpoints

### Code Generation

Generate client libraries using OpenAPI Generator:

```bash
# TypeScript/JavaScript client
openapi-generator-cli generate \
  -i docs/api/openapi.yaml \
  -g typescript-axios \
  -o frontend/api-client

# Python client
openapi-generator-cli generate \
  -i docs/api/openapi.yaml \
  -g python \
  -o clients/python

# Go client
openapi-generator-cli generate \
  -i docs/api/openapi.yaml \
  -g go \
  -o clients/go
```

## API Module Highlights

### Property Module
- Comprehensive property management (CRUD)
- Property code generation and validation
- Image and document management
- Ownership transfer
- Sales and rental listings
- Viewing scheduling

### Owner Module
- Owner profile management
- Bank account management
- Financial statements generation
- Property owner portal endpoints (`/owners/me/*`)
- RESTful property routes (`/owners/:id/properties`)

### Financial Module
- Invoice management and tracking
- Payment processing with multiple providers
- Revenue tracking and analytics
- Recurring invoice schedules
- Payment webhooks

### Maintenance Module
- Maintenance request lifecycle
- Work order management
- Contractor onboarding and management
- Preventive maintenance scheduling
- Route optimization for contractors

### Rental Module
- Lease agreement management
- Rental payment processing
- Tenant profile and verification
- Lease renewal workflows

## Role-Based Access Control

The API implements a unified RBAC system with 7 UI profiles:

| UI Profile | Role Category | Primary Use Case |
|------------|---------------|------------------|
| `ADMIN_DASHBOARD` | System | Platform-wide administration |
| `AGENCY_DASHBOARD` | Agency | Agency management and operations |
| `PROPERTY_DASHBOARD` | Agency | Property-focused operations |
| `FINANCIAL_DASHBOARD` | Agency | Financial oversight and reporting |
| `OWNER_PORTAL` | External | Property owner self-service |
| `VENDOR_PORTAL` | External | Contractor/vendor workbench |
| `RENTER_PORTAL` | External | Tenant self-service |

### Permission System

Granular permissions control access to specific operations:

- `properties.read` - View properties
- `properties.write` - Create/update properties
- `financial.read` - View financial data
- `financial.create` - Create invoices/payments
- `system.admin` - System-wide administrative access
- `reports.view` - Access to reporting and analytics

## Multi-Tenancy

All endpoints are tenant-scoped via JWT authentication:

```json
{
  "user_id": "550e8400-e29b-41d4-a716-446655440000",
  "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
  "roles": ["Agency Administrator"],
  "permissions": ["properties.read", "properties.write"]
}
```

- **System Admin**: Can access all tenants via `/api/v1/tenants` endpoints
- **Agency Users**: Automatically scoped to their tenant via JWT
- **Data Isolation**: All queries filtered by `tenant_id`

## API Deprecations

Some endpoints have been deprecated in favor of more RESTful alternatives:

### Deprecated Property Owner Routes

**Old (Deprecated)**:
```
GET /api/v1/properties/owner/:owner_id
GET /api/v1/properties/owner/:owner_id/stats
```

**New (Recommended)**:
```
GET /api/v1/owners/:id/properties
GET /api/v1/owners/:id/properties/stats
```

The deprecated endpoints include deprecation headers:
- `Deprecation: true`
- `Sunset: Sun, 27 Apr 2026 00:00:00 GMT`
- `Link: <new_endpoint>; rel="successor-version"`

## Real-time Communication

The API supports real-time updates via:

### WebSocket
```javascript
const ws = new WebSocket('ws://localhost:8080/ws');
ws.onmessage = (event) => {
  const data = JSON.parse(event.data);
  console.log('Real-time update:', data);
};
```

### Server-Sent Events (SSE)
```javascript
const eventSource = new EventSource('http://localhost:8080/api/v1/sse/notifications');
eventSource.onmessage = (event) => {
  const notification = JSON.parse(event.data);
  console.log('Notification:', notification);
};
```

## Testing the API

### Health Check

Verify API availability:

```bash
curl http://localhost:8080/api/v1/health/outbox
```

### Authentication Flow

```bash
# 1. Login
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@maagi-demo.com","password":"password123"}'

# 2. Use the returned token
export TOKEN="eyJhbGciOiJIUzI1..."

# 3. Make authenticated requests
curl http://localhost:8080/api/v1/properties \
  -H "Authorization: Bearer $TOKEN"
```

### Test Users

Default test accounts (password: `password123`):

- `sysadmin@maagi.com` - System Administrator
- `admin@maagi-demo.com` - Agency Administrator
- `agency@maagi-demo.com` - Agency Manager
- `finance@maagi-demo.com` - Finance Manager
- `owner@maagi-demo.com` - Property Owner
- `vendor@maagi-demo.com` - Service Provider
- `renter@maagi-demo.com` - Tenant

## Generating Updated Specifications

To regenerate the API specifications after API changes:

### Regenerate OpenAPI Specifications

```bash
# Consolidate all module specs into master openapi.yaml
python3 scripts/consolidate-openapi-specs.py

# This will create/update:
# - The consolidated openapi.yaml file from all module specs
```

### Regenerate API Blueprint

```bash
# Convert OpenAPI to API Blueprint format
python3 scripts/convert-openapi-to-blueprint.py

# This will create/update:
# - The api-blueprint.apib file from openapi.yaml
```

### Full Regeneration Workflow

```bash
# 1. Consolidate OpenAPI specs
python3 scripts/consolidate-openapi-specs.py

# 2. Generate API Blueprint
python3 scripts/convert-openapi-to-blueprint.py

# 3. Generate HTML documentation (optional)
cd docs/api
aglio -i api-blueprint.apib -o api-docs.html
```

## Additional Resources

- **API Testing Guide**: `docs/api/API_TESTING_GUIDE.md`
- **API Reference**: `docs/api/API_REFERENCE.md`
- **Real-time WebSocket API**: `docs/api/realtime-websocket-api.md`
- **Financial API Details**: `docs/api/financial-api.md`
- **Owner Module API**: `docs/api/owner-module-api.md`
- **Rental API**: `docs/api/rental-api.md`
- **Tax Module API**: `docs/api/tax-module-api.md`
- **User Management API**: `docs/api/user-management-api-v2.md`

## Support

For API support or to report issues:
- Email: support@maagi.com
- Documentation: http://docs.maagi.com
- GitHub Issues: https://github.com/maagi/api/issues

## Changelog

See `docs/api/CHANGELOG.md` for API version history and changes.

---

**Last Updated**: October 28, 2025
**API Version**: 1.0.0
**OpenAPI Version**: 3.0.3
**Total Documented Endpoints**: 441 (383 unique paths)
