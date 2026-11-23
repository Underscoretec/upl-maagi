# MAAGI Real Estate API Reference

## Table of Contents
- [Authentication](#authentication)
- [Properties API](#properties-api)
- [Listings API](#listings-api)
- [Viewings API](#viewings-api)
- [Financial API](#financial-api)
- [Common Patterns](#common-patterns)
- [Error Handling](#error-handling)
- [Rate Limiting](#rate-limiting)

## Authentication

All API endpoints require Bearer token authentication unless otherwise specified.

### Login
```http
POST /api/v1/auth/login
Content-Type: application/json

{
  "email": "admin@maagi-demo.com",
  "password": "password123"
}
```

**Response:**
```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "user": {
      "id": "550e8400-e29b-41d4-a716-446655440300",
      "email": "admin@maagi-demo.com",
      "first_name": "Admin",
      "last_name": "User",
      "user_type": "system_admin",
      "roles": [...]
    },
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "expires_in": 3600
  }
}
```

### Register User
```http
POST /api/v1/auth/register
Content-Type: application/json

{
  "email": "newuser@example.com",
  "password": "securepassword123",
  "first_name": "Jane",
  "last_name": "Doe",
  "phone": "+221771234567",
  "user_type": "owner",
  "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
  "role_names": ["Property Owner"]
}
```

**Request Body Parameters:**
- `email` (string, required): User's email address (must be unique)
- `password` (string, required): User's password (minimum 8 characters)
- `first_name` (string, required): User's first name
- `last_name` (string, required): User's last name
- `phone` (string, optional): User's phone number in international format
- `user_type` (string, required): User type - one of: `system_admin`, `agency_admin`, `manager`, `owner`, `tenant`
- `tenant_id` (string, required): UUID of the tenant/agency the user belongs to
- `role_names` (array, optional): Array of role names to assign to the user

**Response (Success - 201 Created):**
```json
{
  "success": true,
  "message": "User registered successfully",
  "data": {
    "user_id": "550e8400-e29b-41d4-a716-446655440100",
    "email": "newuser@example.com",
    "first_name": "Jane",
    "last_name": "Doe",
    "user_type": "owner",
    "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
    "status": "active",
    "created_at": "2024-01-15T10:30:00Z"
  }
}
```

**Response (Error - 409 Conflict):**
```json
{
  "success": false,
  "error": "Conflict",
  "message": "User already exists with this email"
}
```

**Response (Error - 400 Bad Request):**
```json
{
  "success": false,
  "error": "Bad Request",
  "message": "Email is required"
}
```

### Using Bearer Token
```http
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

## Properties API

### List Properties
```http
GET /api/v1/properties
Authorization: Bearer <token>
```

**Query Parameters:**
- `limit` (int): Number of results (default: 10)
- `offset` (int): Pagination offset (default: 0)
- `property_type` (string): Filter by type (house, apartment, villa, etc.)
- `city` (string): Filter by city
- `min_price` (int): Minimum price in cents
- `max_price` (int): Maximum price in cents
- `has_active_engagement` (string, one of `rental`, `sales`, `tax`): Restrict to properties with at least one active engagement of the given type. Used by the lease wizard to hide properties without an active rental mandate, which the backend would otherwise reject with `ErrNoActiveRentalEngagement`.
- `has_available_unit` (bool): Restrict to properties with at least one unit currently in `available` status. Used by the lease wizard to hide properties with no leasable unit.

**Response:**
```json
{
  "success": true,
  "message": "Properties retrieved successfully",
  "data": {
    "properties": [
      {
        "id": "92345678-1234-1234-1234-123456789012",
        "title": "Villa Moderne Almadies",
        "description": "Luxurious modern villa...",
        "property_type": "villa",
        "address": {
          "street": "Route des Almadies",
          "city": "Dakar",
          "district": "Almadies",
          "postal_code": "12500",
          "country": "Senegal"
        },
        "characteristics": {
          "total_area": 450.0,
          "bedrooms": 4,
          "bathrooms": 3,
          "floors": 2,
          "parking_spaces": 2,
          "condition": "excellent",
          "furnishing": "unfurnished"
        },
        "images": [
          {
            "id": "img1",
            "url": "https://example.com/villa1-main.jpg",
            "alt_text": "Main facade",
            "is_primary": true
          }
        ],
        "created_at": "2024-01-15T10:30:00Z",
        "updated_at": "2024-01-15T10:30:00Z"
      }
    ],
    "total": 5,
    "page": 1,
    "page_size": 10
  }
}
```

### Get Property Details
```http
GET /api/v1/properties/{id}
Authorization: Bearer <token>
```

### Create Property
```http
POST /api/v1/properties
Authorization: Bearer <token>
Content-Type: application/json

{
  "title": "Modern Apartment Plateau",
  "description": "Beautiful modern apartment in Plateau district",
  "property_type": "apartment",
  "address": {
    "street": "Avenue Pompidou",
    "city": "Dakar",
    "district": "Plateau",
    "postal_code": "10001",
    "country": "Senegal"
  },
  "characteristics": {
    "total_area": 120.0,
    "bedrooms": 2,
    "bathrooms": 2,
    "floors": 1,
    "parking_spaces": 1,
    "condition": "good",
    "furnishing": "furnished"
  },
  "owner_id": "550e8400-e29b-41d4-a716-446655440302"
}
```

## Listings API

### List Sales Listings
```http
GET /api/v1/listings/sales
Authorization: Bearer <token>
```

**Response:**
```json
{
  "success": true,
  "message": "Sales listings retrieved successfully", 
  "data": {
    "listings": [
      {
        "id": "listing-123",
        "property_id": "92345678-1234-1234-1234-123456789012",
        "listing_type": "sale",
        "status": "active",
        "price": {
          "amount": 3800000000000,
          "currency": "XOF"
        },
        "description": "Luxury villa for sale in prime location",
        "contact_info": {
          "contact_name": "John Agent",
          "phone": "+221771234567",
          "email": "agent@example.com"
        },
        "viewing_rules": {
          "viewing_days": "Monday,Wednesday,Saturday",
          "viewing_start_time": "09:00",
          "viewing_end_time": "18:00",
          "notice_required": 24,
          "max_group_size": 4
        },
        "marketing_channels": ["MLS", "Website", "Social Media"],
        "property": {
          "title": "Villa Moderne Almadies",
          "property_type": "villa",
          "address": {...},
          "images": [...]
        }
      }
    ],
    "total": 3,
    "page": 1,
    "page_size": 10
  }
}
```

### List Rental Listings  
```http
GET /api/v1/listings/rentals
Authorization: Bearer <token>
```

### Create Sales Listing
```http
POST /api/v1/listings/sales
Authorization: Bearer <token>
Content-Type: application/json

{
  "property_id": "92345678-1234-1234-1234-123456789012",
  "listing_type": "sale",
  "price": {
    "amount": 2500000000,
    "currency": "XOF"
  },
  "description": "Beautiful property for sale",
  "commission_rate": 6.0,
  "contact_info": {
    "contact_name": "Agent Name",
    "phone": "+221771234567",
    "email": "agent@example.com",
    "preferred_contact": "email"
  },
  "viewing_rules": {
    "viewing_days": "Monday,Tuesday,Wednesday,Thursday,Friday",
    "viewing_start_time": "09:00",
    "viewing_end_time": "18:00",
    "notice_required": 24,
    "max_group_size": 4
  },
  "marketing_channels": ["MLS", "Website"]
}
```

### Create Rental Listing
```http
POST /api/v1/listings/rentals
Authorization: Bearer <token>
Content-Type: application/json

{
  "property_id": "92345678-1234-1234-1234-123456789013",
  "listing_type": "rental",
  "monthly_rent": {
    "amount": 50000000,
    "currency": "XOF"  
  },
  "description": "Modern apartment for rent",
  "min_lease_term": 12,
  "max_lease_term": 24,
  "security_deposit": {
    "amount": 100000000,
    "currency": "XOF"
  },
  "utilities_included": ["Water", "Electricity"],
  "pets_allowed": true,
  "smoking_allowed": false,
  "contact_info": {
    "contact_name": "Property Manager",
    "phone": "+221771234568",
    "email": "manager@example.com"
  }
}
```

## Viewings API

### Schedule Viewing
```http
POST /api/v1/viewings
Authorization: Bearer <token>
Content-Type: application/json

{
  "listing_id": "listing-123",
  "viewer_name": "John Buyer",
  "viewer_phone": "+221771234569",
  "viewer_email": "buyer@example.com",
  "scheduled_at": "2025-08-15T14:00:00Z",
  "duration": 60,
  "viewing_type": "in_person",
  "group_size": 2,
  "special_requests": "Please have all lights on"
}
```

### List Viewings by Listing
```http
GET /api/v1/listings/{listing_id}/viewings
Authorization: Bearer <token>
```

### Confirm Viewing
```http
PUT /api/v1/viewings/{id}/confirm
Authorization: Bearer <token>
```

### Complete Viewing
```http
PUT /api/v1/viewings/{id}/complete
Authorization: Bearer <token>
Content-Type: application/json

{
  "rating": 5,
  "feedback": "Great property, very interested!"
}
```

## Analytics — Agency Roll-Up Reports

Async, agency-wide financial roll-up reports. One submission endpoint dispatched by `report_type` covers per-renter / per-owner / per-bearer aggregations with optional yearly breakdown. Detail mode emits raw line items as CSV. Frontend never polls — completion events are pushed through SSE. See the design rationale in [`docs/proposals/agency/reporting/agency-financial-rollup-reports.md`](../proposals/agency/reporting/agency-financial-rollup-reports.md).

### Endpoints

| Method | Path | Purpose |
|--------|------|---------|
| `POST` | `/api/v1/analytics/agency/reports` | Submit a job. Returns 202 + job_id, OR 200 + inlined `result_data` (fast path), OR 429 + `Retry-After: 30` (concurrency cap) |
| `GET`  | `/api/v1/analytics/agency/reports` | Paginated list of the caller's submissions (used by reconnect reconciliation) |
| `GET`  | `/api/v1/analytics/agency/reports/{job_id}` | Status snapshot |
| `GET`  | `/api/v1/analytics/agency/reports/{job_id}/result` | Result download. Returns inline JSON, OR 302 redirect to file storage for CSV, OR 410 Gone if already downloaded |
| `GET`  | `/api/v1/analytics/agency/reports/catalogue` | Static catalogue listing the 3 supported `report_type`s with i18n keys (`display_name_key`, `description_key`) for the frontend |
| `GET`  | `/api/v1/realtime/sse/reports` | SSE channel — pushes `report_completed` / `report_failed` events for the caller's tenant. Replaces polling. |

All endpoints require `reports:view` permission.

### Submission Body

```json
{
  "report_type": "renter_balances" | "owner_disbursements" | "expenses_by_bearer",
  "granularity": "rollup" | "detail",          // optional; default "rollup"
  "format":      "json" | "csv",               // optional; default "json"
  "params":      { /* type-specific — see catalogue endpoint or proposal */ }
}
```

### Lifecycle

```
submit ──► POST /reports
              ├── ≤ 3 s: 200 OK + inlined result_data (fast path, UI never enters IN PROGRESS)
              └── > 3 s: 202 Accepted + { job_id, status: "queued" }
                            │
                            └── SSE event arrives on /realtime/sse/reports
                                    │
                                    └── frontend fetches GET /reports/{job_id}/result
```

### Decisions in effect

- **Inline-completion threshold:** 3 seconds.
- **Result TTL:** 7 days from `completed_at`. The binary blob is purged from file storage; the metadata row stays for audit.
- **Once-only download:** the first successful fetch of `/result` succeeds; subsequent fetches return `410 Gone`. Re-running a report is a fresh submission.
- **Concurrency cap:** at most 5 in-flight jobs per tenant; 6th submission gets `429 Too Many Requests` with `Retry-After: 30`.
- **Off-session notification:** jobs that took > 3 s AND used `format=csv` also fire an in-app + email notification via the notifications module so users who closed their tab still know the report is ready.
- **Detail-mode JSON pagination:** default `page_size=50`, hard ceiling `500`. CSV streams from storage and has no size cap.
- **i18n strategy:** the catalogue endpoint returns key references (`display_name_key`, `description_key`); the frontend resolves them via vue-i18n in EN + FR. Backend never returns localized strings.

### Deprecation Note

`GET /api/v1/expenses/statistics` is **deprecated** in favor of submitting `report_type="expenses_by_bearer"` to this endpoint. The legacy endpoint signals deprecation via `Deprecation: true`, `Sunset`, and `Link` headers per RFC 8594. Removal slated for ~6 months out.

---

## Financial API

### Create Invoice
```http
POST /api/v1/invoices
Authorization: Bearer <token>
Content-Type: application/json

{
  "client_id": "550e8400-e29b-41d4-a716-446655440302",
  "client_name": "Amadou Diop",
  "client_email": "amadou.diop@example.com",
  "title": "Property Sale Invoice - Villa Moderne",
  "description": "Invoice for property sale commission",
  "due_date": "2025-09-30T23:59:59Z",
  "currency": "XOF",
  "tax_rate": 5.0,
  "items": [
    {
      "description": "Property Sale Commission",
      "quantity": 1,
      "unit_price": 1000000,
      "tax_rate": 5.0
    }
  ],
  "notes": "Payment due within 30 days",
  "terms": "Standard real estate transaction terms"
}
```

**Response:**
```json
{
  "success": true,
  "message": "Invoice created successfully",
  "data": {
    "id": "e97fad5e-64a7-4386-8307-33eeb31a624a",
    "invoice_number": "INV_1754954500_2C4E9004",
    "client_id": "550e8400-e29b-41d4-a716-446655440302",
    "client_name": "Amadou Diop",
    "title": "Property Sale Invoice - Villa Moderne",
    "status": "draft",
    "currency": "XOF",
    "subtotal_amount": 1000000,
    "tax_amount": 50000,
    "total_amount": 1050000,
    "items": [
      {
        "id": "item-id",
        "description": "Property Sale Commission",
        "quantity": 1,
        "unit_price": 1000000,
        "total_price": 1000000,
        "tax_rate": 5,
        "tax_amount": 50000
      }
    ],
    "due_date": "2025-09-30T23:59:59Z",
    "created_at": "2025-08-11T23:21:40Z"
  }
}
```

### List Invoices
```http
GET /api/v1/invoices
Authorization: Bearer <token>
```

### Get Invoice
```http
GET /api/v1/invoices/{id}
Authorization: Bearer <token>
```

### Update Invoice Status
```http
PUT /api/v1/invoices/{id}/status
Authorization: Bearer <token>
Content-Type: application/json

{
  "status": "sent",
  "notes": "Invoice sent to client"
}
```

### Process Payment
```http
POST /api/v1/payments
Authorization: Bearer <token>
Content-Type: application/json

{
  "amount": {
    "amount": 1050000,
    "currency": "XOF"
  },
  "payment_method": "bank_transfer",
  "invoice_id": "e97fad5e-64a7-4386-8307-33eeb31a624a",
  "description": "Payment for property sale commission"
}
```

## Common Patterns

### Money Format
All monetary amounts are represented in smallest currency units (cents/centimes):
```json
{
  "amount": 1050000,  // 10,500 XOF in cents
  "currency": "XOF"
}
```

### Pagination
```json
{
  "total": 25,
  "page": 1, 
  "page_size": 10
}
```

### UUID Format
All IDs use UUID v4 format:
```
550e8400-e29b-41d4-a716-446655440300
```

### Timestamps
All timestamps use ISO 8601 format with UTC timezone:
```
2025-08-11T23:21:40.058778Z
```

## Error Handling

### Standard Error Response
```json
{
  "success": false,
  "error": "Bad Request",
  "message": "Invalid request data",
  "details": "Field 'email' is required"
}
```

### Common HTTP Status Codes
- `200 OK`: Successful GET requests
- `201 Created`: Successful POST requests
- `400 Bad Request`: Invalid request data
- `401 Unauthorized`: Missing or invalid authentication
- `403 Forbidden`: Insufficient permissions
- `404 Not Found`: Resource not found
- `409 Conflict`: Resource conflict (duplicate data)
- `422 Unprocessable Entity`: Validation errors
- `500 Internal Server Error`: Server errors

### Authentication Errors
```json
{
  "success": false,
  "error": "Unauthorized",
  "message": "Invalid or expired token"
}
```

### Validation Errors
```json
{
  "success": false,
  "error": "Validation Error",
  "message": "Invalid input data",
  "details": {
    "email": "Invalid email format",
    "price": "Price must be greater than 0"
  }
}
```

## Rate Limiting

### Default Limits
- **Authenticated requests**: 1000 requests per hour
- **Login attempts**: 5 attempts per 15 minutes
- **File uploads**: 10 uploads per hour

### Rate Limit Headers
```http
X-RateLimit-Limit: 1000
X-RateLimit-Remaining: 999
X-RateLimit-Reset: 1609459200
```

### Rate Limit Exceeded Response
```json
{
  "success": false,
  "error": "Rate Limit Exceeded", 
  "message": "Too many requests. Please try again later.",
  "retry_after": 3600
}
```

## Sample Data

### Test Users
- **Admin**: admin@maagi-demo.com (password: password123)
- **Manager**: manager@maagi-demo.com (password: password123)
- **Agent**: ibrahima.ndiaye@maagi-demo.com (password: password123)
- **Owner**: amadou.diop@example.com (password: password123)

### Sample Property IDs
- Villa Moderne: `92345678-1234-1234-1234-123456789012`
- Apartment Plateau: `92345678-1234-1234-1234-123456789013`
- House Parcelle: `92345678-1234-1234-1234-123456789014`

---

*This API reference is current as of the Go 1.24 upgrade and JSONB integration improvements.*