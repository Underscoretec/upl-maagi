# Documents Module HTTP API

This package provides REST API handlers for the Documents Module.

## Overview

The HTTP API layer exposes the Documents Module functionality via RESTful endpoints. It translates HTTP requests into Commands and Queries, following the CQRS pattern.

## Architecture

```
HTTP Request → Handler → Command/Query → Service Layer → Domain Layer
HTTP Response ← Handler ← Result ← Service Layer ← Domain Layer
```

## Components

### Handlers

- **DocumentHandler**: Manages document generation, retrieval, and lifecycle operations
- **TemplateHandler**: Manages templates and template versions
- **BrandSettingsHandler**: Manages tenant-specific branding configuration

### Helpers

- **extractTenantID()**: Extracts tenant ID from request context (set by auth middleware)
- **extractUserID()**: Extracts user ID from request context
- **extractPathParam()**: Extracts path parameters from URL
- **respondWithJSON()**: Sends JSON responses
- **respondWithError()**: Sends standardized error responses

## API Endpoints

### Documents

#### Generate Document
```http
POST /api/v1/documents/generate
Content-Type: application/json

{
  "document_type": "invoice",
  "template_id": "optional-template-uuid",
  "title": "Invoice #2024-001",
  "description": "Monthly service invoice",
  "language": "en",
  "data": {
    "customer": {
      "name": "John Doe",
      "email": "john@example.com"
    },
    "items": [...]
  },
  "related_entity": "invoice:uuid",
  "custom_branding": { ... }
}

Response (201):
{
  "document_id": "uuid",
  "document_number": "INV-2024-001",
  "pdf_path": "/uploads/documents/...",
  "html_preview": "<html>..."
}
```

#### List Documents
```http
GET /api/v1/documents?document_type=invoice&status=generated&limit=20&offset=0

Response (200):
{
  "documents": [...],
  "total": 150,
  "limit": 20,
  "offset": 0
}
```

#### Get Document
```http
GET /api/v1/documents/{id}

Response (200):
{
  "id": "uuid",
  "document_number": "INV-2024-001",
  "document_type": "invoice",
  ...
}
```

#### Get Document by Number
```http
GET /api/v1/documents/by-number/INV-2024-001

Response (200):
{
  "id": "uuid",
  "document_number": "INV-2024-001",
  ...
}
```

#### Regenerate Document
```http
POST /api/v1/documents/{id}/regenerate

Response (200):
{
  "document_id": "uuid",
  "document_number": "INV-2024-001",
  "pdf_path": "/uploads/documents/...",
  "html_preview": "<html>..."
}
```

#### Send Document
```http
POST /api/v1/documents/{id}/send
Content-Type: application/json

{
  "recipient": "john@example.com"
}

Response (200):
{
  "message": "document sent successfully"
}
```

#### Archive Document
```http
POST /api/v1/documents/{id}/archive

Response (200):
{
  "message": "document archived successfully"
}
```

### Templates

#### Create Template
```http
POST /api/v1/templates
Content-Type: application/json

{
  "name": "Modern Invoice",
  "document_type": "invoice",
  "description": "Clean, modern invoice template",
  "category": "business",
  "html_template": "<html>...",
  "css_content": ".invoice { ... }",
  "supported_languages": ["en", "es", "fr"],
  "based_on_template_id": "optional-uuid"
}

Response (201):
{
  "template_id": "uuid",
  "version_id": "uuid",
  "version_number": 1
}
```

#### List Templates
```http
GET /api/v1/templates?document_type=invoice&include_system_wide=true&active_only=true

Response (200):
{
  "templates": [...],
  "total": 25,
  "limit": 20,
  "offset": 0
}
```

#### Get Template
```http
GET /api/v1/templates/{id}

Response (200):
{
  "id": "uuid",
  "name": "Modern Invoice",
  ...
}
```

#### Update Template
```http
PUT /api/v1/templates/{id}
Content-Type: application/json

{
  "name": "Updated Invoice Template",
  "description": "Updated description"
}

Response (200):
{
  "message": "template updated successfully"
}
```

#### Create Template Version
```http
POST /api/v1/templates/{id}/versions
Content-Type: application/json

{
  "html_content": "<html>...",
  "css_content": ".invoice { ... }",
  "variables": [...],
  "change_notes": "Added new fields for taxes"
}

Response (201):
{
  "version_id": "uuid"
}
```

#### List Template Versions
```http
GET /api/v1/templates/{id}/versions?status=published

Response (200):
{
  "versions": [...],
  "total": 5
}
```

#### Get Template Version
```http
GET /api/v1/templates/{id}/versions/{versionId}

Response (200):
{
  "id": "uuid",
  "version_number": 3,
  ...
}
```

#### Publish Template
```http
POST /api/v1/templates/{id}/versions/{versionId}/publish

Response (200):
{
  "message": "template published successfully"
}
```

#### Set Default Template
```http
POST /api/v1/templates/{id}/set-default

Response (200):
{
  "message": "default template set successfully"
}
```

#### Clone Template
```http
POST /api/v1/templates/{id}/clone

Response (201):
{
  "template_id": "new-uuid"
}
```

#### Preview Template
```http
POST /api/v1/templates/{id}/preview
Content-Type: application/json

{
  "data": {
    "customer": { ... },
    "items": [ ... ]
  }
}

Response (200):
{
  "html_preview": "<html>...",
  "validation_errors": []
}
```

#### Get Default Template
```http
GET /api/v1/templates/default/invoice?language=en

Response (200):
{
  "id": "uuid",
  "name": "Default Invoice Template",
  ...
}
```

#### Delete Template
```http
DELETE /api/v1/templates/{id}

Response (200):
{
  "message": "template deleted successfully"
}
```

### Brand Settings

#### Get Brand Settings
```http
GET /api/v1/brand-settings

Response (200):
{
  "tenant_id": "uuid",
  "primary_color": "#1A73E8",
  "logo_url": "/uploads/logos/...",
  ...
}
```

#### Update Brand Settings
```http
PUT /api/v1/brand-settings
Content-Type: application/json

{
  "primary_color": "#FF6B35",
  "secondary_color": "#F5F5F5",
  "logo_url": "/uploads/logos/new-logo.png",
  "logo_width": 250,
  "font_family": "Inter",
  "watermark_text": "CONFIDENTIAL",
  "watermark_opacity": 0.15,
  "footer_text": "Company Name | Address | Phone"
}

Response (200):
{
  "message": "brand settings updated successfully"
}
```

#### Reset Brand Settings
```http
POST /api/v1/brand-settings/reset

Response (200):
{
  "message": "brand settings reset to defaults successfully"
}
```

## Error Responses

All error responses follow this format:

```json
{
  "error": "Bad Request",
  "message": "invalid document_type",
  "details": "error details here"
}
```

### HTTP Status Codes

- `200 OK`: Request successful
- `201 Created`: Resource created successfully
- `400 Bad Request`: Invalid request parameters
- `401 Unauthorized`: Missing or invalid authentication
- `404 Not Found`: Resource not found
- `500 Internal Server Error`: Server error

## Authentication & Multi-Tenancy

All endpoints require authentication and tenant context:

1. **Authentication Middleware** extracts and validates JWT token
2. **Tenant ID** is extracted from token and added to request context
3. **User ID** is extracted from token for audit trails
4. All queries automatically filter by tenant_id
5. System templates (tenant_id IS NULL) are accessible to all tenants

## Query Parameters

### Common Parameters

- `limit`: Maximum items to return (default: 20, max: 100)
- `offset`: Number of items to skip (default: 0)
- `sort_by`: Field to sort by
- `sort_order`: Sort direction (`asc` or `desc`)
- `search`: Full-text search query

### Document Filtering

- `document_type`: Filter by document type (invoice, statement, lease, etc.)
- `status`: Filter by status (draft, generated, sent, archived)
- `date_from`: Filter by date range start (ISO 8601)
- `date_to`: Filter by date range end (ISO 8601)
- `related_entity`: Filter by related entity ID

### Template Filtering

- `document_type`: Filter by document type
- `language`: Filter by language code
- `include_system_wide`: Include system-wide templates (default: false)
- `active_only`: Only return active templates (default: false)

## Integration Notes

### Router Integration

The HTTP handlers are designed to work with gorilla/mux but can be adapted to other routers:

```go
// Example with gorilla/mux
router := mux.NewRouter()
documentsRouter := NewRouter(documentHandler, templateHandler, brandHandler, logger)
documentsRouter.RegisterRoutes(router)
```

### Path Parameter Extraction

The `extractPathParam()` helper function currently has a simple implementation. You should replace it with your router's proper method:

```go
// For gorilla/mux:
func extractPathParam(r *http.Request, key string) string {
    return mux.Vars(r)[key]
}

// For chi:
func extractPathParam(r *http.Request, key string) string {
    return chi.URLParam(r, key)
}
```

### Context Values

The handlers expect these values in the request context:

- `tenant_id` (string): Tenant UUID from JWT token
- `user_id` (string): User UUID from JWT token

These should be set by authentication middleware before reaching the handlers.

## Testing

See the `examples/API_TESTING_GUIDE.md` for comprehensive API testing examples using curl, Postman, and Bruno.

## Security Considerations

1. **Multi-Tenant Isolation**: All queries enforce tenant_id filtering
2. **Input Validation**: All inputs are validated before processing
3. **Template Security**: Templates are validated for XSS and template injection
4. **HTML Sanitization**: User-provided HTML is sanitized using bluemonday
5. **File Upload Validation**: PDF files are validated after generation
6. **Audit Trails**: All mutations record user_id and timestamps

## Performance

- **Pagination**: Enforced on all list endpoints (max 100 items per request)
- **Caching**: Consider adding cache for:
  - System-wide templates (rarely change)
  - Brand settings (rarely change)
  - Published template versions (immutable)
- **Database Indexes**: Ensure indexes on:
  - `(tenant_id, document_type, created_at)`
  - `(tenant_id, document_number)`
  - `(tenant_id, status, created_at)`

## Future Enhancements

- [ ] Batch document generation endpoint
- [ ] Webhook callbacks for async document generation
- [ ] Document preview with custom branding endpoint
- [ ] Template marketplace endpoints
- [ ] Template validation endpoint (dry-run)
- [ ] Document download endpoint (serve PDF directly)
- [ ] Document metadata update endpoint
- [ ] Template import/export endpoints
- [ ] Version comparison endpoint
- [ ] Bulk operations (archive multiple documents)
