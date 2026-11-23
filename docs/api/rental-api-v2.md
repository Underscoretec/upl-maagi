# Rental Module API Documentation

## Version History

| Version | Date       | Author | Changes                                                                                                                                                              |
| ------- | ---------- | ------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 2.2     | 2026-01-22 | System | Added lease cancellation, lease validation, lease party management, bulk status operations, renter identity management, renter CSV export, renter invoices endpoints |
| 2.1     | 2025-12    | System | Updated terminology from tenant_profile to renter, deprecated /renter-profiles routes                                                                                |
| 2.0     | 2025-11    | System | Major overhaul with comprehensive renter management, quality scoring, status tracking                                                                                |
| 1.1     | 2025-09    | System | Added payment management, lease lifecycle endpoints                                                                                                                  |
| 1.0     | 2025-07    | System | Initial API documentation                                                                                                                                            |

---

## Table of Contents

- [Overview](#overview)
- [Authentication & Security](#authentication--security)
- [Base URL & Versioning](#base-url--versioning)
- [Common Response Formats](#common-response-formats)
- [Error Handling](#error-handling)
- [Health Check API](#health-check-api)
- [Lease Management API](#lease-management-api)
- [Lease Party Management API](#lease-party-management-api)
- [Payment Management API](#payment-management-api)
- [Renter Management API](#renter-management-api)
- [Renter Identity Management API](#renter-identity-management-api)
- [Prospect Management API](#prospect-management-api)
- [Document Management API](#document-management-api)
- [Data Models](#data-models)
- [Business Rules & Validation](#business-rules--validation)
- [Rate Limiting & Quotas](#rate-limiting--quotas)

## Overview

The Rental Module API provides comprehensive functionality for managing rental properties, lease agreements, renter profiles, and payment processing in Senegal's real estate market. The API follows RESTful principles and includes features for:

- **Lease Management**: Create, manage, and track lease agreements throughout their lifecycle with enhanced status transitions
- **Payment Processing**: Handle rent payments, late fees, refunds, and financial reporting with multiple payment statuses
- **Renter Management**: Comprehensive renter profile management with verification workflows, quality scoring, and status tracking
- **Prospect Management**: Convert prospects to verified renters through integrated workflow
- **Document Management**: PDF generation and document upload capabilities
- **Multi-tenant Architecture**: Secure tenant isolation with row-level security
- **Financial Reporting**: Advanced analytics and financial summaries

## Authentication & Security

### Authentication Method

All API endpoints require **Bearer Token Authentication** using JWT (JSON Web Tokens).

```http
Authorization: Bearer <your_jwt_token>
```

### Security Headers Required

```http
Authorization: Bearer <jwt_token>
Content-Type: application/json
Accept: application/json
```

### Token Lifecycle

- **Token Expiry**: Tokens expire after 24 hours
- **Refresh Process**: Use the `/api/v1/auth/refresh` endpoint to refresh tokens
- **Token Revocation**: Tokens are automatically revoked on logout

### Multi-Tenant Security

- **Tenant Isolation**: All data is automatically filtered by tenant context
- **Row-Level Security**: Database-level security ensures data isolation
- **User Context**: All operations are tracked with user audit trails

### Security Features

- **HTTPS Only**: All API communication must use HTTPS in production
- **Rate Limiting**: API requests are rate-limited per tenant
- **Input Validation**: All inputs are validated and sanitized
- **SQL Injection Protection**: GORM ORM provides SQL injection protection
- **CORS Configuration**: Properly configured CORS headers

## Base URL & Versioning

### Base URL

```
Production: https://api.maagi.sn/api/v1/rental
Staging: https://staging-api.maagi.sn/api/v1/rental
Development: http://localhost:8080/api/v1/rental
```

### API Versioning

- Current Version: **v1**
- Version Header: `Accept: application/vnd.maagi.v1+json`
- URL Versioning: `/api/v1/rental`

## Common Response Formats

### Success Response

```json
{
  "success": true,
  "message": "Operation completed successfully",
  "data": {
    // Response data
  }
}
```

### Error Response

```json
{
  "error": "Bad Request",
  "message": "Invalid request payload",
  "details": "Validation error details",
  "code": "VALIDATION_ERROR"
}
```

### Paginated Response

```json
{
  "data": [...],
  "total": 150,
  "page": 1,
  "page_size": 10,
  "total_pages": 15
}
```

## Error Handling

### HTTP Status Codes

- **200 OK**: Successful operation
- **201 Created**: Resource created successfully
- **204 No Content**: Successful deletion
- **400 Bad Request**: Invalid request payload
- **401 Unauthorized**: Authentication required
- **403 Forbidden**: Insufficient permissions
- **404 Not Found**: Resource not found
- **409 Conflict**: Resource conflict (duplicate, invalid state)
- **422 Unprocessable Entity**: Validation failed
- **500 Internal Server Error**: Server error

### Error Code Mapping

| HTTP Status | Error Type           | Description                     |
| ----------- | -------------------- | ------------------------------- |
| 400         | VALIDATION_ERROR     | Request validation failed       |
| 401         | AUTHENTICATION_ERROR | Invalid or missing token        |
| 403         | AUTHORIZATION_ERROR  | Insufficient permissions        |
| 404         | NOT_FOUND            | Resource not found              |
| 409         | CONFLICT             | Resource conflict               |
| 422         | BUSINESS_RULE_ERROR  | Business rule validation failed |

---

# Health Check API

## Health Check Endpoint

### `GET /health`

Returns the health status of the rental module. This endpoint is **not authenticated** and can be used for monitoring and load balancer health checks.

**Security Requirements:**

- Authentication: Not Required
- Public endpoint for monitoring

**Response (200 OK):**

```json
{
  "success": true,
  "message": "Rental module is healthy",
  "data": {
    "status": "healthy",
    "service": "rental",
    "version": "1.0.0"
  }
}
```

**Use Cases:**

- Application monitoring and alerting
- Load balancer health checks
- Service discovery and availability verification
- Deployment verification

---

# Lease Management API

## Endpoints Overview

| Method | Endpoint                         | Description                               |
| ------ | -------------------------------- | ----------------------------------------- |
| POST   | `/leases`                        | Create a new lease                        |
| GET    | `/leases`                        | List leases with pagination and filtering |
| GET    | `/leases/{id}`                   | Get lease by ID                           |
| PUT    | `/leases/{id}`                   | Update lease details                      |
| POST   | `/leases/{id}/sign`              | Sign a lease                              |
| POST   | `/leases/{id}/activate`          | Activate a signed lease                   |
| POST   | `/leases/{id}/terminate`         | Terminate an active lease                 |
| POST   | `/leases/{id}/cancel`            | Cancel a draft or pending lease           |
| POST   | `/leases/{id}/renew`             | Renew an expiring lease                   |
| POST   | `/leases/{id}/validate`          | Validate lease data and rules             |
| GET    | `/leases/active`                 | Get active leases                         |
| GET    | `/leases/expiring`               | Get expiring leases                       |
| POST   | `/leases/search`                 | Search leases with criteria               |
| POST   | `/leases/bulk/status`            | Bulk update lease statuses                |
| GET    | `/leases/{id}/payments`          | Get lease payments                        |
| POST   | `/leases/{id}/parties`           | Add a party to a lease                    |
| GET    | `/leases/{id}/parties`           | Get all parties for a lease               |
| PATCH  | `/leases/{id}/parties/{partyId}` | Update a lease party                      |
| DELETE | `/leases/{id}/parties/{partyId}` | Remove a party from a lease               |

## Create Lease

### `POST /leases`

Creates a new lease agreement.

**Security Requirements:**

- Authentication: Required
- Permissions: `lease:create`
- Tenant Context: Required

**Request Body:**

```json
{
  "property_id": "uuid",
  "renter_id": "uuid",
  "landlord_id": "uuid",
  "monthly_rent": {
    "amount": 500000,
    "currency": "XOF"
  },
  "security_deposit": {
    "amount": 1000000,
    "currency": "XOF"
  },
  "start_date": "2024-01-01T00:00:00Z",
  "end_date": "2024-12-31T23:59:59Z",
  "lease_terms": {
    "payment_day": 1,
    "grace_period_days": 5,
    "late_fee_percentage": 500,
    "renewable": true,
    "renewal_notice_period_days": 30,
    "max_occupants": 4,
    "auto_renewal": false,
    "pets_allowed": false,
    "smoking_allowed": false,
    "utilities_included": ["water", "electricity"],
    "early_termination_allowed": true,
    "termination_notice_days": 30
  },
  "rental_conditions": {
    "pet_deposit": {
      "amount": 100000,
      "currency": "XOF"
    },
    "parking_included": true,
    "parking_spaces": 1,
    "storage_included": false,
    "quiet_hours": "22:00-07:00",
    "guest_policy": "Guests allowed with 24h notice"
  }
}
```

> **Note**: The `renter_id` field references the Renter entity ID. For backward compatibility, `tenant_user_id` is also accepted but deprecated.

**Response (201 Created):**

```json
{
  "success": true,
  "message": "Lease created successfully",
  "data": {
    "lease": {
      "id": "uuid",
      "property_id": "uuid",
      "renter_id": "uuid",
      "landlord_id": "uuid",
      "status": "draft",
      "monthly_rent": {
        "amount": 500000,
        "currency": "XOF"
      },
      "security_deposit": {
        "amount": 1000000,
        "currency": "XOF"
      },
      "start_date": "2024-01-01T00:00:00Z",
      "end_date": "2024-12-31T23:59:59Z",
      "signed_date": null,
      "move_in_date": null,
      "move_out_date": null,
      "contract_url": null,
      "signed_contract_url": null,
      "lease_terms": {
        "payment_day": 1,
        "grace_period_days": 5,
        "late_fee_percentage": 500,
        "renewable": true,
        "renewal_notice_period_days": 30,
        "max_occupants": 4,
        "auto_renewal": false,
        "pets_allowed": false,
        "smoking_allowed": false,
        "utilities_included": ["water", "electricity"],
        "early_termination_allowed": true,
        "termination_notice_days": 30
      },
      "rental_conditions": {
        "pet_deposit": {
          "amount": 100000,
          "currency": "XOF"
        },
        "parking_included": true,
        "parking_spaces": 1,
        "storage_included": false,
        "quiet_hours": "22:00-07:00",
        "guest_policy": "Guests allowed with 24h notice"
      },
      "created_at": "2024-01-01T10:00:00Z",
      "updated_at": "2024-01-01T10:00:00Z",
      "created_by": "uuid",
      "updated_by": "uuid"
    }
  }
}
```

**Business Rules:**

- Renter profile must be verified before lease creation
- Property must not have an active lease
- Start date must not be in the past
- End date must be after start date
- Monthly rent must be positive
- Security deposit cannot be negative
- Lease terms must be valid (grace period, notice periods, etc.)
- Only one active lease per property allowed

## Sign Lease

### `POST /leases/{id}/sign`

Marks a lease as signed with contract URL.

**Security Requirements:**

- Authentication: Required
- Permissions: `lease:sign`
- Resource Access: Lease must belong to user's tenant

**Request Body:**

```json
{
  "signed_contract_url": "https://storage.example.com/contracts/lease-123-signed.pdf"
}
```

**Response (200 OK):**

```json
{
  "success": true,
  "message": "Lease signed successfully",
  "data": {
    "lease": {
      "id": "uuid",
      "status": "pending",
      "signed_date": "2024-01-01T12:00:00Z",
      "signed_contract_url": "https://storage.example.com/contracts/lease-123-signed.pdf",
      "updated_at": "2024-01-01T12:00:00Z",
      "updated_by": "uuid"
    }
  }
}
```

**Business Rules:**

- Lease must be in "draft" or "pending" status
- Contract URL must be valid and accessible
- Cannot sign already signed lease
- Status transitions to "pending" after signing for final approval

## Activate Lease

### `POST /leases/{id}/activate`

Activates a signed lease, making it active.

**Security Requirements:**

- Authentication: Required
- Permissions: `lease:activate`
- Resource Access: Lease must belong to user's tenant

**Response (200 OK):**

```json
{
  "success": true,
  "message": "Lease activated successfully",
  "data": {
    "lease": {
      "id": "uuid",
      "status": "active",
      "move_in_date": "2024-01-01T14:00:00Z",
      "updated_at": "2024-01-01T14:00:00Z",
      "updated_by": "uuid"
    }
  }
}
```

**Business Rules:**

- Lease must be signed before activation
- Lease start date must be today or in the past
- Current date must be within lease period (not expired)
- Only one active lease per property allowed
- Move-in date is automatically set to activation date if not already set

## Terminate Lease

### `POST /leases/{id}/terminate`

Terminates an active lease before its natural expiration.

**Security Requirements:**

- Authentication: Required
- Permissions: `lease:terminate`
- Resource Access: Lease must belong to user's tenant

**Request Body:**

```json
{
  "reason": "Tenant requested early termination",
  "termination_date": "2024-06-30T23:59:59Z",
  "notice_days": 30
}
```

**Response (200 OK):**

```json
{
  "success": true,
  "message": "Lease terminated successfully",
  "data": {
    "lease": {
      "id": "uuid",
      "status": "terminated",
      "termination_date": "2024-06-30T23:59:59Z",
      "termination_reason": "Tenant requested early termination",
      "termination_notice_days": 30,
      "move_out_date": "2024-06-30T23:59:59Z",
      "updated_at": "2024-06-01T10:00:00Z",
      "updated_by": "uuid"
    }
  }
}
```

**Business Rules:**

- Lease must be active to terminate
- Termination date cannot be in the past
- Notice period requirements must be met (based on lease terms)
- Move-out date is set to termination date
- Termination reason is required
- Domain events are published for payment handling

## Renew Lease

### `POST /leases/{id}/renew`

Renews an expiring lease with new lease terms.

**Security Requirements:**

- Authentication: Required
- Permissions: `lease:renew`
- Resource Access: Lease must belong to user's tenant

**Request Body:**

```json
{
  "new_lease_id": "uuid",
  "new_end_date": "2025-12-31T23:59:59Z",
  "monthly_rent": {
    "amount": 550000,
    "currency": "XOF"
  },
  "updated_terms": {
    "renewable": true,
    "renewal_notice_period_days": 60
  }
}
```

**Response (200 OK):**

```json
{
  "success": true,
  "message": "Lease renewed successfully",
  "data": {
    "lease": {
      "id": "uuid",
      "status": "renewed",
      "renewed_to_lease_id": "new-lease-uuid",
      "updated_at": "2024-11-01T10:00:00Z",
      "updated_by": "uuid"
    }
  }
}
```

**Business Rules:**

- Lease must be active or expired to renew
- Lease must be renewable according to lease terms
- Renewal end date must be after current end date
- Creates a new lease linked to the original
- Original lease status becomes "renewed"
- New lease inherits original terms with updates

## Cancel Lease

### `POST /leases/{id}/cancel`

Cancels a draft or pending lease before it becomes active.

**Security Requirements:**

- Authentication: Required
- Permissions: `lease:cancel`
- Resource Access: Lease must belong to user's tenant

**Request Body:**

```json
{
  "reason": "Renter withdrew application",
  "notes": "Optional additional notes about the cancellation"
}
```

**Response (200 OK):**

```json
{
  "success": true,
  "message": "Lease cancelled successfully",
  "data": {
    "lease": {
      "id": "uuid",
      "status": "cancelled",
      "cancellation_reason": "Renter withdrew application",
      "cancellation_notes": "Optional additional notes about the cancellation",
      "cancelled_at": "2024-01-15T10:00:00Z",
      "updated_at": "2024-01-15T10:00:00Z",
      "updated_by": "uuid"
    }
  }
}
```

**Business Rules:**

- Only draft or pending leases can be cancelled
- Active, terminated, expired, or renewed leases cannot be cancelled
- Reason is required
- Cancellation creates an audit trail entry

## Validate Lease

### `POST /leases/{id}/validate`

Validates a lease and returns any errors or warnings.

**Security Requirements:**

- Authentication: Required
- Permissions: `lease:read`
- Resource Access: Lease must belong to user's tenant

**Response (200 OK):**

```json
{
  "success": true,
  "message": "Lease validation completed",
  "data": {
    "valid": true,
    "errors": [],
    "warnings": [
      {
        "code": "EXPIRING_SOON",
        "message": "Lease expires within 30 days",
        "field": "end_date"
      }
    ],
    "checks": {
      "renter_verified": true,
      "property_available": true,
      "dates_valid": true,
      "rent_amount_valid": true,
      "terms_complete": true,
      "signatures_required": false
    }
  }
}
```

**Validation Checks:**

- Renter profile verification status
- Property availability (no conflicting active leases)
- Date validity (start date, end date, overlap checks)
- Rent amount validation
- Terms completeness
- Required signatures

## Bulk Update Lease Status

### `POST /leases/bulk/status`

Updates the status of multiple leases in a single operation.

**Security Requirements:**

- Authentication: Required
- Permissions: `lease:update`
- Tenant Context: All leases must belong to user's tenant

**Request Body:**

```json
{
  "lease_ids": ["uuid-1", "uuid-2", "uuid-3"],
  "target_status": "active",
  "reason": "Batch activation after document verification",
  "skip_validation": false
}
```

**Response (200 OK):**

```json
{
  "success": true,
  "message": "Bulk status update completed",
  "data": {
    "total": 3,
    "successful": 2,
    "failed": 1,
    "results": [
      {
        "lease_id": "uuid-1",
        "success": true,
        "new_status": "active"
      },
      {
        "lease_id": "uuid-2",
        "success": true,
        "new_status": "active"
      },
      {
        "lease_id": "uuid-3",
        "success": false,
        "error": "Lease is not in a valid state for activation"
      }
    ]
  }
}
```

**Business Rules:**

- Maximum 100 leases per bulk operation
- All leases must belong to the same tenant
- Invalid transitions are skipped (not rolled back)
- Returns detailed results for each lease
- Reason is required for audit trail

## List Leases

### `GET /leases`

Retrieves a paginated list of leases with optional filters. Returns enriched lease data including property name, property code, and renter name.

**Security Requirements:**

- Authentication: Required
- Permissions: `lease:read`
- Tenant Context: Results filtered by tenant

**Query Parameters:**

- `page` (integer): Page number (default: 1)
- `page_size` (integer): Items per page (default: 10, max: 100)
- `status` (string, optional): Filter by status (draft, pending, active, terminated, expired, renewed, cancelled)
- `property_id` (string, optional): Filter by property ID
- `renter_id` (string, optional): Filter by renter ID
- `search` (string, optional): Search by lease number, property name/code, or renter name/email
- `sort_by` (string, optional): Sort field (leaseNumber, startDate, endDate, rentAmount, status, propertyName, renterName)
- `sort_order` (string, optional): Sort order (asc, desc) - default: desc

**Response (200 OK):**

```json
{
  "success": true,
  "message": "Leases retrieved successfully",
  "data": {
    "leases": [
      {
        "id": "uuid",
        "lease_number": "LEASE-2024-001",
        "property_id": "uuid",
        "property_name": "Villa Mermoz",
        "property_code": "PROP-001",
        "renter_id": "uuid",
        "renter_name": "Amadou Diallo",
        "status": "active",
        "monthly_rent": {
          "amount": 500000,
          "currency": "XOF"
        },
        "start_date": "2024-01-01T00:00:00Z",
        "end_date": "2024-12-31T23:59:59Z",
        "created_at": "2024-01-01T10:00:00Z"
      }
    ],
    "total": 25,
    "page": 1,
    "page_size": 10,
    "total_pages": 3
  }
}
```

**Note**: The response includes enriched fields (`property_name`, `property_code`, `renter_name`) for display purposes without requiring additional API calls.

## Search Leases

### `POST /leases/search`

Searches leases using complex criteria.

**Security Requirements:**

- Authentication: Required
- Permissions: `lease:read`
- Tenant Context: Automatically applied

**Request Body:**

```json
{
  "status": "active",
  "property_id": "uuid",
  "renter_id": "uuid",
  "landlord_id": "uuid",
  "start_date_from": "2024-01-01T00:00:00Z",
  "start_date_to": "2024-12-31T23:59:59Z",
  "min_rent": 400000,
  "max_rent": 800000,
  "currency": "XOF",
  "offset": 0,
  "limit": 20,
  "sort_by": "created_at",
  "sort_order": "desc"
}
```

---

# Lease Party Management API

## Overview

The Lease Party Management API enables multi-party leases where additional parties (co-renters, guarantors, etc.) can be associated with a lease agreement.

## Endpoints Overview

| Method | Endpoint                         | Description                 |
| ------ | -------------------------------- | --------------------------- |
| POST   | `/leases/{id}/parties`           | Add a party to a lease      |
| GET    | `/leases/{id}/parties`           | Get all parties for a lease |
| PATCH  | `/leases/{id}/parties/{partyId}` | Update a lease party        |
| DELETE | `/leases/{id}/parties/{partyId}` | Remove a party from a lease |

## Add Lease Party

### `POST /leases/{id}/parties`

Adds a renter as a party to a lease (co-renter, guarantor, etc.).

**Security Requirements:**

- Authentication: Required
- Permissions: `lease:update`
- Resource Access: Lease must belong to user's tenant

**Request Body:**

```json
{
  "renter_id": "uuid",
  "role": "co_renter",
  "responsibility_percentage": 50,
  "is_primary": false,
  "signing_required": true,
  "notes": "Spouse added as co-renter"
}
```

**Party Roles:**

- `primary_renter`: Main renter on the lease
- `co_renter`: Additional renter sharing responsibility
- `guarantor`: Financial guarantor for the lease
- `occupant`: Person living in property but not on lease
- `emergency_contact`: Emergency contact (not financially responsible)

**Response (201 Created):**

```json
{
  "success": true,
  "message": "Party added to lease successfully",
  "data": {
    "party": {
      "id": "uuid",
      "lease_id": "uuid",
      "renter_id": "uuid",
      "role": "co_renter",
      "responsibility_percentage": 50,
      "is_primary": false,
      "signing_required": true,
      "has_signed": false,
      "signed_at": null,
      "is_active": true,
      "notes": "Spouse added as co-renter",
      "renter": {
        "id": "uuid",
        "first_name": "Fatou",
        "last_name": "Diallo",
        "email": "fatou.diallo@example.com"
      },
      "created_at": "2024-01-01T10:00:00Z",
      "created_by": "uuid"
    }
  }
}
```

**Business Rules:**

- Renter must exist and be verified
- Only one primary renter per lease
- Renter cannot be added twice to the same lease
- Total responsibility percentage should not exceed 100%
- Guarantors are not included in responsibility percentage

## Get Lease Parties

### `GET /leases/{id}/parties`

Retrieves all parties associated with a lease.

**Security Requirements:**

- Authentication: Required
- Permissions: `lease:read`
- Resource Access: Lease must belong to user's tenant

**Response (200 OK):**

```json
{
  "success": true,
  "message": "Lease parties retrieved successfully",
  "data": {
    "parties": [
      {
        "id": "uuid-1",
        "lease_id": "uuid",
        "renter_id": "uuid-renter-1",
        "role": "primary_renter",
        "responsibility_percentage": 50,
        "is_primary": true,
        "signing_required": true,
        "has_signed": true,
        "signed_at": "2024-01-01T12:00:00Z",
        "is_active": true,
        "renter": {
          "id": "uuid-renter-1",
          "first_name": "Amadou",
          "last_name": "Diallo",
          "email": "amadou.diallo@example.com"
        }
      },
      {
        "id": "uuid-2",
        "lease_id": "uuid",
        "renter_id": "uuid-renter-2",
        "role": "co_renter",
        "responsibility_percentage": 50,
        "is_primary": false,
        "signing_required": true,
        "has_signed": false,
        "signed_at": null,
        "is_active": true,
        "renter": {
          "id": "uuid-renter-2",
          "first_name": "Fatou",
          "last_name": "Diallo",
          "email": "fatou.diallo@example.com"
        }
      }
    ],
    "total": 2,
    "all_signed": false
  }
}
```

## Update Lease Party

### `PATCH /leases/{id}/parties/{partyId}`

Updates a party's details (role, signing status, etc.).

**Security Requirements:**

- Authentication: Required
- Permissions: `lease:update`
- Resource Access: Lease must belong to user's tenant

**Request Body:**

```json
{
  "role": "co_renter",
  "responsibility_percentage": 40,
  "signing_required": true,
  "has_signed": true,
  "notes": "Updated responsibility split"
}
```

**Response (200 OK):**

```json
{
  "success": true,
  "message": "Lease party updated successfully",
  "data": {
    "party": {
      "id": "uuid",
      "lease_id": "uuid",
      "renter_id": "uuid",
      "role": "co_renter",
      "responsibility_percentage": 40,
      "has_signed": true,
      "signed_at": "2024-01-02T10:00:00Z",
      "updated_at": "2024-01-02T10:00:00Z",
      "updated_by": "uuid"
    }
  }
}
```

## Remove Lease Party

### `DELETE /leases/{id}/parties/{partyId}`

Removes a party from a lease (soft delete - marks as inactive).

**Security Requirements:**

- Authentication: Required
- Permissions: `lease:update`
- Resource Access: Lease must belong to user's tenant

**Query Parameters:**

- `reason` (string, optional): Reason for removal

**Response (200 OK):**

```json
{
  "success": true,
  "message": "Party removed from lease successfully",
  "data": null
}
```

**Business Rules:**

- Primary renter cannot be removed if lease is active
- Removal is a soft delete (is_active set to false)
- Removal reason is recorded in audit trail
- Party history is preserved for compliance

---

# Payment Management API

## Endpoints Overview

| Method | Endpoint                      | Description                    |
| ------ | ----------------------------- | ------------------------------ |
| POST   | `/payments`                   | Create a payment record        |
| GET    | `/payments`                   | List payments. Wave 2: `?clearance_status=pending|cleared|reversed` filter. |
| GET    | `/payments/{id}`              | Get payment by ID. Wave 2: includes 11 new clearance + pending fields. |
| GET    | `/payments/{id}/events`       | **Wave 2** — Per-transition audit log (timeline drawer). |
| PATCH  | `/payments/{id}`              | **Wave 2** — Dispatcher: `{action: clear|reverse|process|apply_late_fee|refund, ...}`. |
| POST   | `/payments/{id}/process`      | **DEPRECATED — sunset 2026-07-31.** Use PATCH with `action=process`. |
| POST   | `/payments/{id}/late-fee`     | **DEPRECATED — sunset 2026-07-31.** Use PATCH with `action=apply_late_fee`. |
| POST   | `/payments/{id}/refund`       | **DEPRECATED — sunset 2026-07-31.** Use PATCH with `action=refund`. |
| POST   | `/payments/{id}/mark-overdue` | Mark payment as overdue        |
| POST   | `/payments/{id}/cancel`       | Cancel a payment               |
| GET    | `/payments/overdue`           | Get overdue payments           |
| GET    | `/payments/pending`           | Get pending payments           |
| GET    | `/payments/due-in-range`      | Get payments due in range      |
| POST   | `/payments/search`            | Search payments                |
| GET    | `/payments/financial-summary` | Get financial summary          |
| POST   | `/payments/process-overdue`   | Batch process overdue payments |

## Create Payment

### `POST /payments`

Creates a new payment record for a lease.

**Security Requirements:**

- Authentication: Required
- Permissions: `payment:create`
- Resource Access: Lease must belong to user's tenant

**Request Body:**

```json
{
  "lease_id": "uuid",
  "amount_due": {
    "amount": 500000,
    "currency": "XOF"
  },
  "due_date": "2024-02-01T00:00:00Z"
}
```

**Response (201 Created):**

```json
{
  "success": true,
  "message": "Payment created successfully",
  "data": {
    "payment": {
      "id": "uuid",
      "lease_id": "uuid",
      "amount_due": {
        "amount": 500000,
        "currency": "XOF"
      },
      "amount_paid": {
        "amount": 0,
        "currency": "XOF"
      },
      "due_date": "2024-02-01T00:00:00Z",
      "paid_date": null,
      "status": "pending",
      "payment_method": null,
      "late_fee_amount": {
        "amount": 0,
        "currency": "XOF"
      },
      "late_fee_applied": false,
      "external_transaction_id": null,
      "processor_response": null,
      "failure_reason": null,
      "payment_notes": null,
      "created_at": "2024-01-01T10:00:00Z",
      "updated_at": "2024-01-01T10:00:00Z",
      "created_by": "uuid",
      "updated_by": "uuid"
    }
  }
}
```

**Business Rules:**

- Lease must exist and be active
- Amount due must be positive
- Due date cannot be in the past (for manual creation)
- Currency must match lease currency
- Payment is automatically created with "pending" status
- Late fee amount initializes to zero

## Process Payment

### `POST /payments/{id}/process`

Records a payment as received and processed.

**Security Requirements:**

- Authentication: Required
- Permissions: `payment:process`
- Resource Access: Payment must belong to user's tenant

**Request Body:**

```json
{
  "amount_paid": {
    "amount": 500000,
    "currency": "XOF"
  },
  "payment_method": "bank_transfer",
  "transaction_id": "TXN123456789",
  "processor_response": "Payment processed successfully",
  "payment_notes": "Monthly rent payment for February 2024"
}
```

**Response (200 OK):**

```json
{
  "success": true,
  "message": "Payment processed successfully",
  "data": {
    "payment": {
      "id": "uuid",
      "status": "paid",
      "amount_paid": {
        "amount": 500000,
        "currency": "XOF"
      },
      "payment_method": "bank_transfer",
      "transaction_id": "TXN123456789",
      "paid_date": "2024-02-01T10:30:00Z",
      ...
    }
  }
}
```

**Business Rules:**

- Payment must be in "pending" or "partial" status
- Amount paid must be positive
- Payment currency must match due amount currency
- Payment method must be valid (bank_transfer, mobile_money, cash, check)
- Transaction ID must be unique
- Cannot exceed total due amount (amount due + late fees)
- Status automatically updates to "paid" or "partial" based on amount
- Payment date is set to current timestamp

## Apply Late Fee

### `POST /payments/{id}/late-fee`

Applies a late fee to an overdue payment.

**Security Requirements:**

- Authentication: Required
- Permissions: `payment:late_fee`
- Resource Access: Payment must belong to user's tenant

**Request Body:**

```json
{
  "late_fee_amount": {
    "amount": 25000,
    "currency": "XOF"
  }
}
```

**Response (200 OK):**

```json
{
  "success": true,
  "message": "Late fee applied successfully",
  "data": {
    "payment": {
      "id": "uuid",
      "late_fee_applied": true,
      "late_fee_amount": {
        "amount": 25000,
        "currency": "XOF"
      },
      "amount_due": {
        "amount": 525000,
        "currency": "XOF"
      },
      "status": "overdue",
      ...
    }
  }
}
```

**Business Rules:**

- Late fee can only be applied once per payment
- Late fee amount cannot be negative
- Late fee currency must match payment currency
- Status automatically updates to "overdue" if currently "pending"
- Late fee is added to total amount due
- Can be applied to any payment status except "paid"

## Process Refund

### `POST /payments/{id}/refund`

Processes a refund for a previously paid payment.

**Security Requirements:**

- Authentication: Required
- Permissions: `payment:refund`
- Resource Access: Payment must belong to user's tenant

**Request Body:**

```json
{
  "refund_amount": {
    "amount": 250000,
    "currency": "XOF"
  },
  "refund_reason": "Overpayment correction"
}
```

**Response (200 OK):**

```json
{
  "success": true,
  "message": "Refund processed successfully",
  "data": {
    "payment": {
      "id": "uuid",
      "status": "partial",
      "amount_paid": {
        "amount": 250000,
        "currency": "XOF"
      },
      "payment_notes": "Overpayment correction",
      "updated_at": "2024-02-15T10:30:00Z",
      "updated_by": "uuid"
    }
  }
}
```

**Business Rules:**

- Can only refund "paid" or "partial" payments
- Refund amount must be positive
- Refund amount cannot exceed paid amount
- Status updates to "refunded" if full refund, "partial" if partial refund
- Refund reason is required and stored in payment notes

## Get Financial Summary

### `GET /payments/financial-summary`

Provides financial summary for payments within a date range.

**Security Requirements:**

- Authentication: Required
- Permissions: `payment:read_financial`
- Tenant Context: Results filtered by tenant

**Query Parameters:**

- `start_date` (string, required): Start date (YYYY-MM-DD)
- `end_date` (string, required): End date (YYYY-MM-DD)

**Response (200 OK):**

```json
{
  "success": true,
  "message": "Financial summary retrieved successfully",
  "data": {
    "total_collected": {
      "amount": 5000000,
      "currency": "XOF"
    },
    "total_outstanding": {
      "amount": 1000000,
      "currency": "XOF"
    },
    "collection_rate": 0.85,
    "period_start": "2024-01-01",
    "period_end": "2024-03-31"
  }
}
```

---

# Renter Management API

## Route Information

**Preferred Routes (New):**

- All endpoints use `/api/v1/rental/renters/*`

**Deprecated Routes (Backward Compatibility):**

- `/api/v1/rental/renter-profiles/*` routes remain functional but are deprecated

## Endpoints Overview

| Method | Endpoint                         | Description                         |
| ------ | -------------------------------- | ----------------------------------- |
| POST   | `/renters`                       | Create renter profile               |
| GET    | `/renters`                       | List renter profiles                |
| GET    | `/renters/export`                | Export renters as CSV               |
| GET    | `/renters/{id}`                  | Get renter profile                  |
| PUT    | `/renters/{id}`                  | Update renter profile               |
| DELETE | `/renters/{id}`                  | Delete renter profile               |
| GET    | `/renters/by-user/{user_id}`     | Get profile by user ID              |
| PUT    | `/renters/{id}/employment`       | Set employment info                 |
| PUT    | `/renters/{id}/financial`        | Set financial info                  |
| PUT    | `/renters/{id}/preferences`      | Set rental preferences              |
| POST   | `/renters/{id}/rental-history`   | Add rental history                  |
| POST   | `/renters/{id}/references`       | Add reference                       |
| POST   | `/renters/{id}/documents`        | Upload document                     |
| POST   | `/renters/{id}/verify`           | Verify renter                       |
| POST   | `/renters/{id}/reject`           | Reject renter                       |
| GET    | `/renters/pending-verification`  | Get pending verification            |
| GET    | `/renters/verified`              | Get verified renters                |
| POST   | `/renters/search`                | Search renter profiles              |
| GET    | `/renters/{id}/verify-for-lease` | Verify for lease qualification      |
| GET    | `/renters/{id}/invoices`         | Get renter's invoices               |
| GET    | `/renters/{id}/identity`         | Get masked identity information     |
| GET    | `/renters/{id}/identity/full`    | Get full identity (with decryption) |
| PUT    | `/renters/{id}/identity`         | Update identity information         |
| POST   | `/renters/{id}/identity/verify`  | Verify identity documents           |
| POST   | `/renters/{id}/identity/reject`  | Reject identity verification        |

## Create Renter Profile

### `POST /renters`

Creates a new renter profile.

**Security Requirements:**

- Authentication: Required
- Permissions: `renter_profile:create`
- Tenant Context: Required

**Request Body:**

```json
{
  "user_id": "uuid",
  "first_name": "Amadou",
  "last_name": "Diallo",
  "email": "amadou.diallo@example.com",
  "phone": "771234567",
  "date_of_birth": "1990-05-15T00:00:00Z",
  "government_id": "1234567890123",
  "government_id_type": "national_id"
}
```

> **Note**: The `user_id` field links the renter profile to a user account.

**Response (201 Created):**

```json
{
  "success": true,
  "message": "Renter profile created successfully",
  "data": {
    "renter": {
      "id": "uuid",
      "user_id": "uuid",
      "prospect_id": null,
      "first_name": "Amadou",
      "last_name": "Diallo",
      "full_name": "Amadou Diallo",
      "email": "amadou.diallo@example.com",
      "phone": "771234567",
      "phone_number": "771234567",
      "date_of_birth": "1990-05-15T00:00:00Z",
      "government_id": "1234567890123",
      "government_id_type": "national_id",
      "verification_status": "pending",
      "verified_at": null,
      "verification_notes": null,
      "status": "active",
      "quality_score": 45.0,
      "score_updated_at": "2024-01-01T10:00:00Z",
      "last_active_date": null,
      "converted_from_prospect": false,
      "conversion_date": null,
      "background_check_status": "pending",
      "background_check_date": null,
      "emergency_contact": {},
      "employment_info": {},
      "monthly_income": null,
      "credit_score": null,
      "bank_info": {},
      "rental_history": [],
      "references": [],
      "documents": {},
      "rental_preferences": {
        "currency": "XOF"
      },
      "status_history": [
        {
          "from_status": "",
          "to_status": "active",
          "reason": "Initial profile creation",
          "changed_at": "2024-01-01T10:00:00Z",
          "changed_by": "uuid"
        }
      ],
      "created_at": "2024-01-01T10:00:00Z",
      "updated_at": "2024-01-01T10:00:00Z",
      "created_by": "uuid",
      "updated_by": "uuid"
    }
  }
}
```

**Business Rules:**

- Email must be unique within tenant
- Phone must be unique within tenant
- Email must be valid format
- Phone must be valid Senegalese format
- Only one profile per user allowed

## List Renter Profiles

### `GET /renters`

Retrieves a paginated list of renter profiles.

**Security Requirements:**

- Authentication: Required
- Permissions: `renter_profile:read`
- Tenant Context: Results filtered by tenant

**Query Parameters:**

- `page` (integer): Page number (default: 1)
- `page_size` (integer): Items per page (default: 10, max: 100)

**Response (200 OK):**

```json
{
  "success": true,
  "message": "Renters retrieved successfully",
  "data": {
    "renters": [
      {
        "id": "uuid",
        "user_id": "uuid",
        "first_name": "Amadou",
        "last_name": "Diallo",
        "email": "amadou.diallo@example.com",
        "verification_status": "verified",
        ...
      }
    ],
    "total": 25,
    "page": 1,
    "page_size": 10
  }
}
```

## Set Employment Info

### `PUT /renters/{id}/employment`

Updates employment information for a renter profile.

**Security Requirements:**

- Authentication: Required
- Permissions: `renter_profile:update`
- Resource Access: Profile must belong to user's tenant

**Request Body:**

```json
{
  "employer_name": "Sonatel",
  "job_title": "Software Engineer",
  "employment_type": "full_time",
  "start_date": "2020-01-15T00:00:00Z",
  "employer_contact": "hr@sonatel.sn",
  "employer_address": "Immeuble Fahd, Dakar",
  "years_employed": 4,
  "is_current_job": true
}
```

**Business Rules:**

- Employer name and job title are required
- Employment type must be valid (full_time, part_time, contract, self_employed)
- Start date must be in the past
- Years employed must match date calculation

## Set Financial Info

### `PUT /renters/{id}/financial`

Updates financial information for income qualification.

**Security Requirements:**

- Authentication: Required
- Permissions: `renter_profile:update`
- Resource Access: Profile must belong to user's tenant

**Request Body:**

```json
{
  "monthly_income": {
    "amount": 1500000,
    "currency": "XOF"
  },
  "credit_score": 750,
  "bank_info": {
    "bank_name": "Banque de l'Habitat du Sénégal",
    "account_type": "checking",
    "account_exists": true
  }
}
```

**Business Rules:**

- Monthly income must be positive if provided
- Credit score must be between 300-850 if provided
- Bank information is optional but recommended

## Upload Document

### `POST /renters/{id}/documents`

Uploads a verification document for renter profile.

**Security Requirements:**

- Authentication: Required
- Permissions: `renter_profile:update`
- Resource Access: Profile must belong to user's tenant

**Request Body:**

```json
{
  "document_type": "identity",
  "document_url": "https://storage.example.com/docs/identity-123.pdf"
}
```

**Document Types:**

- `identity`: National ID or passport
- `income_proof`: Salary slips or income statement
- `employment_letter`: Employment verification letter
- `bank_statement`: Recent bank statements
- `rental_history`: Previous rental references
- `credit_report`: Credit report document

**Business Rules:**

- Document URL must be accessible
- Document must be in supported format (PDF, JPG, PNG)
- File size limits apply (max 10MB)

## Verify Renter

### `POST /renters/{id}/verify`

Marks a renter profile as verified after review.

**Security Requirements:**

- Authentication: Required
- Permissions: `renter_profile:verify`
- Resource Access: Profile must belong to user's tenant

**Request Body:**

```json
{
  "notes": "All documents verified successfully. Income and employment confirmed."
}
```

**Response (200 OK):**

```json
{
  "success": true,
  "message": "Renter verified successfully",
  "data": {
    "renter": {
      "id": "uuid",
      "verification_status": "verified",
      "verified_at": "2024-01-02T14:30:00Z",
      "verification_notes": "All documents verified successfully...",
      ...
    }
  }
}
```

**Business Rules:**

- Profile must be in "pending" status
- Cannot verify already verified profile
- Verification notes are optional but recommended

## Verify for Lease

### `GET /renters/{id}/verify-for-lease`

Checks if a renter qualifies for a specific lease amount.

**Security Requirements:**

- Authentication: Required
- Permissions: `renter_profile:read`
- Resource Access: Profile must belong to user's tenant

**Query Parameters:**

- `monthly_rent` (integer, required): Monthly rent amount in minor currency units
- `currency` (string, optional): Currency code (default: XOF)

**Response (200 OK):**

```json
{
  "success": true,
  "message": "Lease verification completed",
  "data": {
    "renter": { ... },
    "income_qualified": true,
    "income_to_rent_ratio": 3.0,
    "required_documents": [
      "identity_document",
      "income_proof",
      "employment_letter",
      "bank_statement"
    ],
    "missing_documents": [
      "employment_letter"
    ],
    "years_rental_history": 5
  }
}
```

**Qualification Criteria:**

- **Income Ratio**: Minimum 3x monthly rent
- **Required Documents**: Identity, income proof, employment letter, bank statement
- **Verification Status**: Must be verified
- **Credit Score**: Minimum 600 (if provided)

## Export Renters CSV

### `GET /renters/export`

Exports renter profiles as a CSV file.

**Security Requirements:**

- Authentication: Required
- Permissions: `renter_profile:export`
- Tenant Context: Results filtered by tenant

**Query Parameters:**

- `status` (string, optional): Filter by status (active, inactive, etc.)
- `verification_status` (string, optional): Filter by verification status
- `include_sensitive` (boolean, optional): Include sensitive fields (default: false)

**Response (200 OK):**
Returns a CSV file with headers:

```
Content-Type: text/csv
Content-Disposition: attachment; filename="renters_export_2024-01-01.csv"
```

**CSV Columns:**

- id, first_name, last_name, email, phone, status, verification_status, quality_score, created_at, etc.

**Business Rules:**

- Sensitive data (government_id) is masked unless include_sensitive=true
- Export limited to 10,000 records
- Rate limited to 10 exports per hour

## Get Renter Invoices

### `GET /renters/{id}/invoices`

Retrieves all invoices associated with a renter.

**Security Requirements:**

- Authentication: Required
- Permissions: `renter_profile:read`, `invoice:read`
- Resource Access: Renter must belong to user's tenant

**Query Parameters:**

- `status` (string, optional): Filter by invoice status (pending, paid, overdue)
- `page` (integer): Page number (default: 1)
- `page_size` (integer): Items per page (default: 10, max: 100)

**Response (200 OK):**

```json
{
  "success": true,
  "message": "Renter invoices retrieved successfully",
  "data": {
    "invoices": [
      {
        "id": "uuid",
        "invoice_number": "INV-2024-001",
        "lease_id": "uuid",
        "property_name": "Villa Mermoz",
        "amount": {
          "amount": 500000,
          "currency": "XOF"
        },
        "due_date": "2024-02-01T00:00:00Z",
        "status": "pending",
        "created_at": "2024-01-15T10:00:00Z"
      }
    ],
    "total": 12,
    "page": 1,
    "page_size": 10
  }
}
```

---

# Renter Identity Management API

## Overview

The Renter Identity Management API handles sensitive identity information with encryption at rest. This includes government IDs, passport numbers, and other personally identifiable information (PII). The API provides masked access by default and full access for authorized users.

## Security Considerations

- **Encryption at Rest**: All identity data is encrypted using AES-256
- **Masked by Default**: Standard access returns masked data (e.g., `****5678`)
- **Full Access**: Requires elevated permissions (`renter_identity:read_full`)
- **Audit Trail**: All identity access is logged

## Endpoints Overview

| Method | Endpoint                        | Description                     |
| ------ | ------------------------------- | ------------------------------- |
| GET    | `/renters/{id}/identity`        | Get masked identity information |
| GET    | `/renters/{id}/identity/full`   | Get full decrypted identity     |
| PUT    | `/renters/{id}/identity`        | Update identity information     |
| POST   | `/renters/{id}/identity/verify` | Verify identity documents       |
| POST   | `/renters/{id}/identity/reject` | Reject identity verification    |

## Get Masked Identity

### `GET /renters/{id}/identity`

Retrieves identity information with sensitive fields masked.

**Security Requirements:**

- Authentication: Required
- Permissions: `renter_profile:read`
- Resource Access: Renter must belong to user's tenant

**Response (200 OK):**

```json
{
  "success": true,
  "message": "Identity information retrieved successfully",
  "data": {
    "renter_id": "uuid",
    "identity": {
      "government_id_type": "national_id",
      "government_id": "****5678",
      "passport_number": "****1234",
      "date_of_birth": "1990-05-15T00:00:00Z",
      "nationality": "SN",
      "place_of_birth": "Dakar",
      "identity_verified": true,
      "identity_verified_at": "2024-01-02T14:30:00Z",
      "identity_verified_by": "uuid",
      "documents": {
        "id_front_url": "https://storage.example.com/docs/id-front-masked.jpg",
        "id_back_url": "https://storage.example.com/docs/id-back-masked.jpg"
      }
    }
  }
}
```

## Get Full Identity

### `GET /renters/{id}/identity/full`

Retrieves full decrypted identity information. Requires elevated permissions.

**Security Requirements:**

- Authentication: Required
- Permissions: `renter_identity:read_full`
- Resource Access: Renter must belong to user's tenant
- Audit: Access is logged for compliance

**Response (200 OK):**

```json
{
  "success": true,
  "message": "Full identity information retrieved successfully",
  "data": {
    "renter_id": "uuid",
    "identity": {
      "government_id_type": "national_id",
      "government_id": "1234567890123",
      "passport_number": "AB1234567",
      "date_of_birth": "1990-05-15T00:00:00Z",
      "nationality": "SN",
      "place_of_birth": "Dakar",
      "identity_verified": true,
      "identity_verified_at": "2024-01-02T14:30:00Z",
      "identity_verified_by": "uuid",
      "documents": {
        "id_front_url": "https://storage.example.com/docs/id-front.jpg",
        "id_back_url": "https://storage.example.com/docs/id-back.jpg"
      }
    },
    "access_logged": true
  }
}
```

**Business Rules:**

- Access is logged for compliance and audit purposes
- Users with this permission should be limited (e.g., agency managers, compliance officers)
- Access logs include user_id, timestamp, reason (if provided)

## Update Identity

### `PUT /renters/{id}/identity`

Updates identity information for a renter.

**Security Requirements:**

- Authentication: Required
- Permissions: `renter_identity:update`
- Resource Access: Renter must belong to user's tenant

**Request Body:**

```json
{
  "government_id_type": "national_id",
  "government_id": "1234567890123",
  "passport_number": "AB1234567",
  "date_of_birth": "1990-05-15T00:00:00Z",
  "nationality": "SN",
  "place_of_birth": "Dakar"
}
```

**Response (200 OK):**

```json
{
  "success": true,
  "message": "Identity information updated successfully",
  "data": {
    "renter_id": "uuid",
    "identity_updated": true,
    "identity_verified": false,
    "verification_required": true
  }
}
```

**Business Rules:**

- Identity updates reset verification status
- Previous identity data is preserved in history
- Encryption is applied automatically

## Verify Identity

### `POST /renters/{id}/identity/verify`

Marks identity as verified after document review.

**Security Requirements:**

- Authentication: Required
- Permissions: `renter_identity:verify`
- Resource Access: Renter must belong to user's tenant

**Request Body:**

```json
{
  "verification_method": "document_review",
  "notes": "All identity documents verified successfully",
  "verified_documents": ["national_id", "proof_of_address"]
}
```

**Response (200 OK):**

```json
{
  "success": true,
  "message": "Identity verified successfully",
  "data": {
    "renter_id": "uuid",
    "identity_verified": true,
    "identity_verified_at": "2024-01-02T14:30:00Z",
    "identity_verified_by": "uuid",
    "verification_method": "document_review"
  }
}
```

## Reject Identity

### `POST /renters/{id}/identity/reject`

Rejects identity verification with reason.

**Security Requirements:**

- Authentication: Required
- Permissions: `renter_identity:verify`
- Resource Access: Renter must belong to user's tenant

**Request Body:**

```json
{
  "reason": "Documents are expired or illegible",
  "required_actions": [
    "Provide current national ID",
    "Provide recent proof of address"
  ]
}
```

**Response (200 OK):**

```json
{
  "success": true,
  "message": "Identity verification rejected",
  "data": {
    "renter_id": "uuid",
    "identity_verified": false,
    "rejection_reason": "Documents are expired or illegible",
    "required_actions": [
      "Provide current national ID",
      "Provide recent proof of address"
    ],
    "rejected_at": "2024-01-02T14:30:00Z",
    "rejected_by": "uuid"
  }
}
```

---

# Prospect Management API

## Overview

The Prospect Management API handles the workflow of converting prospects into verified renters. This system integrates with the renter profile management and vetting workflow to provide a seamless onboarding experience.

## Prospect Status Flow

```
new → contacted → application_submitted → in_vetting → approved → converted
                                                    ↘ rejected
```

## Endpoints Overview

| Method | Endpoint                             | Description                     |
| ------ | ------------------------------------ | ------------------------------- |
| POST   | `/prospects`                         | Create a new prospect           |
| GET    | `/prospects`                         | List prospects with filtering   |
| GET    | `/prospects/{id}`                    | Get prospect by ID              |
| PUT    | `/prospects/{id}`                    | Update prospect information     |
| DELETE | `/prospects/{id}`                    | Delete prospect (soft delete)   |
| POST   | `/prospects/{id}/submit-application` | Submit rental application       |
| POST   | `/prospects/{id}/approve`            | Approve prospect for conversion |
| POST   | `/prospects/{id}/reject`             | Reject prospect                 |
| GET    | `/prospects/{id}/vetting-status`     | Get vetting workflow status     |

## Create Prospect

### `POST /prospects`

Creates a new rental prospect with initial contact information.

**Security Requirements:**

- Authentication: Required
- Permissions: `prospect:create`
- Tenant Context: Required

**Request Body:**

```json
{
  "first_name": "Amadou",
  "last_name": "Diallo",
  "email": "amadou.diallo@example.com",
  "phone": "+221771234567",
  "source": "website",
  "interested_property_id": "uuid",
  "notes": "Found us through property listing",
  "preferred_contact_method": "email",
  "preferred_move_in_date": "2024-03-01T00:00:00Z"
}
```

**Source Options:**

- `website`: Came through website
- `agent`: Referred by agent
- `referral`: Customer referral
- `walk_in`: Walk-in inquiry

**Response (201 Created):**

```json
{
  "success": true,
  "message": "Prospect created successfully",
  "data": {
    "prospect": {
      "id": "uuid",
      "first_name": "Amadou",
      "last_name": "Diallo",
      "email": "amadou.diallo@example.com",
      "phone": "+221771234567",
      "status": "new",
      "source": "website",
      "interested_property_id": "uuid",
      "notes": "Found us through property listing",
      "preferred_contact_method": "email",
      "preferred_move_in_date": "2024-03-01T00:00:00Z",
      "created_at": "2024-01-01T10:00:00Z",
      "created_by": "uuid"
    }
  }
}
```

**Business Rules:**

- Email must be unique within tenant
- Phone must be unique within tenant
- Email and phone format validation
- Status defaults to "new"

## Get Prospect

### `GET /prospects/{id}`

Retrieves detailed information about a specific prospect.

**Security Requirements:**

- Authentication: Required
- Permissions: `prospect:read`
- Resource Access: Prospect must belong to user's tenant

**Response (200 OK):**

```json
{
  "success": true,
  "message": "Prospect retrieved successfully",
  "data": {
    "prospect": {
      "id": "uuid",
      "first_name": "Amadou",
      "last_name": "Diallo",
      "email": "amadou.diallo@example.com",
      "phone": "+221771234567",
      "status": "in_vetting",
      "source": "website",
      "interested_property_id": "uuid",
      "application_submitted_at": "2024-01-02T14:00:00Z",
      "application_data": {
        "employment_info": { ... },
        "references": [ ... ],
        "documents": { ... }
      },
      "vetting_progress": 75,
      "created_at": "2024-01-01T10:00:00Z",
      "updated_at": "2024-01-02T14:00:00Z"
    }
  }
}
```

## List Prospects

### `GET /prospects`

Lists all prospects with optional filtering and pagination.

**Security Requirements:**

- Authentication: Required
- Permissions: `prospect:read`
- Tenant Context: Results filtered by tenant

**Query Parameters:**

- `status` (string, optional): Filter by status (new, contacted, application_submitted, in_vetting, approved, rejected, converted)
- `source` (string, optional): Filter by source (website, agent, referral, walk_in)
- `property_id` (string, optional): Filter by interested property ID
- `email` (string, optional): Filter by email (partial match)
- `phone` (string, optional): Filter by phone (partial match)
- `page` (integer): Page number (default: 1)
- `limit` (integer): Items per page (default: 20, max: 100)

**Response (200 OK):**

```json
{
  "success": true,
  "message": "Prospects retrieved successfully",
  "data": {
    "prospects": [
      {
        "id": "uuid",
        "first_name": "Amadou",
        "last_name": "Diallo",
        "email": "amadou.diallo@example.com",
        "status": "new",
        "source": "website",
        "created_at": "2024-01-01T10:00:00Z"
      }
    ],
    "total": 45,
    "page": 1,
    "limit": 20
  }
}
```

## Submit Application

### `POST /prospects/{id}/submit-application`

Submits a complete rental application with personal info, employment, references, and documents.

**Security Requirements:**

- Authentication: Required
- Permissions: `prospect:update`
- Resource Access: Prospect must belong to user's tenant

**Request Body:**

```json
{
  "personal_info": {
    "date_of_birth": "1990-05-15T00:00:00Z",
    "government_id_type": "national_id",
    "government_id": "1234567890123",
    "nationality": "SN",
    "marital_status": "single"
  },
  "employment_info": {
    "employer_name": "Sonatel",
    "job_title": "Software Engineer",
    "employment_type": "full_time",
    "start_date": "2020-01-15T00:00:00Z",
    "monthly_income": {
      "amount": 1500000,
      "currency": "XOF"
    },
    "employer_contact": "hr@sonatel.sn"
  },
  "references": [
    {
      "name": "Dr. Aminata Fall",
      "relationship": "Former Supervisor",
      "phone": "+221775555555",
      "email": "aminata.fall@example.com"
    }
  ],
  "documents": {
    "identity_document_url": "https://storage.example.com/docs/id-123.pdf",
    "income_proof_url": "https://storage.example.com/docs/income-123.pdf"
  },
  "rental_preferences": {
    "max_rent": 800000,
    "preferred_areas": ["Plateau", "Mermoz"],
    "min_bedrooms": 2
  }
}
```

**Response (200 OK):**

```json
{
  "success": true,
  "message": "Application submitted successfully",
  "data": {
    "prospect": {
      "id": "uuid",
      "status": "application_submitted",
      "application_submitted_at": "2024-01-02T14:00:00Z",
      "vetting_started": true
    }
  }
}
```

**Business Rules:**

- Prospect status must be "new" or "contacted"
- Application can only be submitted once
- Required fields: personal_info, employment_info
- Status transitions to "application_submitted"
- Vetting workflow starts automatically

## Approve Prospect

### `POST /prospects/{id}/approve`

Approves a prospect after successful vetting.

**Security Requirements:**

- Authentication: Required
- Permissions: `prospect:approve`
- Resource Access: Prospect must belong to user's tenant

**Request Body:**

```json
{
  "notes": "All verification checks passed. Ready for conversion.",
  "auto_convert": false,
  "conversion_user_id": "uuid"
}
```

**Response (200 OK):**

```json
{
  "success": true,
  "message": "Prospect approved successfully",
  "data": {
    "prospect": {
      "id": "uuid",
      "status": "approved",
      "approved_at": "2024-01-05T10:00:00Z",
      "approved_by": "uuid",
      "approval_notes": "All verification checks passed. Ready for conversion."
    }
  }
}
```

**Business Rules:**

- Prospect must be in **"applicant"** or **"in_vetting"** status (backend does not use "application_submitted" as a status; submit-application sets status to "applicant")
- Application must have been submitted (status is then "applicant")
- If auto_convert is true, creates renter profile automatically

## Reject Prospect

### `POST /prospects/{id}/reject`

Rejects a prospect after vetting or review.

**Security Requirements:**

- Authentication: Required
- Permissions: `prospect:reject`
- Resource Access: Prospect must belong to user's tenant

**Request Body:**

```json
{
  "reason": "Failed background check",
  "notes": "Criminal record found during background verification",
  "allow_reapplication": false
}
```

**Response (200 OK):**

```json
{
  "success": true,
  "message": "Prospect rejected successfully",
  "data": {
    "prospect": {
      "id": "uuid",
      "status": "rejected",
      "rejected_at": "2024-01-05T10:00:00Z",
      "rejected_by": "uuid",
      "rejection_reason": "Failed background check"
    }
  }
}
```

## Get Vetting Status

### `GET /prospects/{id}/vetting-status`

Gets detailed vetting workflow status and progress.

**Security Requirements:**

- Authentication: Required
- Permissions: `prospect:read`
- Resource Access: Prospect must belong to user's tenant

**Response (200 OK):**

```json
{
  "success": true,
  "message": "Vetting status retrieved successfully",
  "data": {
    "prospect_id": "uuid",
    "vetting_status": "in_progress",
    "overall_progress": 75,
    "checks": [
      {
        "check_type": "identity_verification",
        "status": "passed",
        "completed_at": "2024-01-03T10:00:00Z",
        "notes": "National ID verified"
      },
      {
        "check_type": "employment_verification",
        "status": "passed",
        "completed_at": "2024-01-03T14:00:00Z",
        "notes": "Employment confirmed with Sonatel HR"
      },
      {
        "check_type": "reference_check",
        "status": "in_progress",
        "started_at": "2024-01-04T09:00:00Z"
      },
      {
        "check_type": "background_check",
        "status": "pending"
      }
    ],
    "estimated_completion": "2024-01-06T00:00:00Z"
  }
}
```

**Check Types:**

- `identity_verification`: ID document verification
- `employment_verification`: Employment history check
- `reference_check`: Reference contacts verification
- `background_check`: Criminal and credit background check
- `income_verification`: Income documentation review

## Convert Prospect to Renter

### `POST /prospects/{id}/convert`

Converts an approved prospect into a verified renter profile.

**Security Requirements:**

- Authentication: Required
- Permissions: `prospect:convert`
- Resource Access: Prospect must belong to user's tenant

**Request Body:**

```json
{
  "user_id": "uuid",
  "conversion_notes": "Prospect approved after background check and document verification",
  "auto_verify": true
}
```

**Response (200 OK):**

```json
{
  "success": true,
  "message": "Prospect converted to renter successfully",
  "data": {
    "renter": {
      "id": "uuid",
      "prospect_id": "original-prospect-uuid",
      "user_id": "uuid",
      "converted_from_prospect": true,
      "conversion_date": "2024-01-02T14:30:00Z",
      "conversion_notes": "Prospect approved after background check...",
      "verification_status": "verified",
      "verified_at": "2024-01-02T14:30:00Z",
      "status": "active",
      "background_check_status": "passed",
      "quality_score": 85.0
    }
  }
}
```

**Business Rules:**

- Prospect must have status "approved" before conversion
- Creates new renter profile linked to prospect
- Auto-verification available for approved prospects
- Inherits prospect data (employment, references, documents)
- Calculates initial quality score based on prospect completeness
- Original prospect remains in system for audit trail

---

# Document Management API

## Overview

The Document Management API handles PDF generation, document uploads, and document verification for leases, payments, and renter profiles.

## Endpoints Overview

| Method | Endpoint                                  | Description                         |
| ------ | ----------------------------------------- | ----------------------------------- |
| POST   | `/documents/lease/{lease_id}/contract`    | Generate lease contract PDF         |
| POST   | `/documents/payment/{payment_id}/receipt` | Generate payment receipt PDF        |
| POST   | `/documents/renter/{renter_id}/summary`   | Generate renter profile summary PDF |
| POST   | `/documents/upload`                       | Upload document with metadata       |
| GET    | `/documents/{id}`                         | Download document                   |
| DELETE | `/documents/{id}`                         | Delete document                     |
| GET    | `/documents/lease/{lease_id}`             | Get all lease documents             |
| GET    | `/documents/renter/{renter_id}`           | Get all renter documents            |

## Generate Lease Contract PDF

### `POST /documents/lease/{lease_id}/contract`

Generates a PDF contract for a lease agreement.

**Security Requirements:**

- Authentication: Required
- Permissions: `document:generate`
- Resource Access: Lease must belong to user's tenant

**Request Body:**

```json
{
  "template": "standard_lease_contract",
  "language": "fr",
  "include_terms": true,
  "include_signatures": false
}
```

**Response (200 OK):**

```json
{
  "success": true,
  "message": "Lease contract generated successfully",
  "data": {
    "document": {
      "id": "uuid",
      "lease_id": "uuid",
      "document_type": "lease_contract",
      "file_url": "https://storage.example.com/contracts/lease-123.pdf",
      "file_name": "lease_contract_2024_01_01.pdf",
      "file_size": 1048576,
      "mime_type": "application/pdf",
      "generated_at": "2024-01-01T10:00:00Z",
      "expires_at": "2024-02-01T10:00:00Z"
    }
  }
}
```

**Business Rules:**

- Lease must exist and be in valid status
- Generated PDFs have expiration dates for security
- Templates support multiple languages (French, English)
- Document URLs are signed with temporary access
- Audit trail maintained for all document generation

---

# Data Models

## Lease Model

```json
{
  "id": "uuid",
  "property_id": "uuid",
  "renter_id": "uuid",
  "landlord_id": "uuid",
  "status": "draft|pending|active|expired|terminated|renewed|cancelled",
  "lease_number": "LEASE-2024-001",
  "monthly_rent": {
    "amount": 500000,
    "currency": "XOF"
  },
  "security_deposit": {
    "amount": 1000000,
    "currency": "XOF"
  },
  "start_date": "2024-01-01T00:00:00Z",
  "end_date": "2024-12-31T23:59:59Z",
  "signed_date": "2024-01-01T12:00:00Z",
  "move_in_date": "2024-01-01T14:00:00Z",
  "move_out_date": "2024-06-30T23:59:59Z",
  "termination_date": "2024-06-30T23:59:59Z",
  "termination_reason": "Early termination requested",
  "termination_notice_days": 30,
  "contract_url": "https://storage.example.com/contracts/lease-123.pdf",
  "signed_contract_url": "https://storage.example.com/contracts/lease-123-signed.pdf",
  "renewed_from_lease_id": null,
  "renewed_to_lease_id": null,
  "renter": {
    "id": "uuid",
    "first_name": "Amadou",
    "last_name": "Diallo",
    "email": "amadou.diallo@example.com"
  },
  "lease_terms": {
    "payment_day": 1,
    "grace_period_days": 5,
    "late_fee_percentage": 500,
    "renewal_notice_period_days": 30,
    "max_occupants": 4,
    "auto_renewal": false,
    "pets_allowed": false,
    "smoking_allowed": false,
    "utilities_included": ["water", "electricity"],
    "early_termination_allowed": true,
    "termination_notice_days": 30,
    "renewable": true,
    "renter_responsibilities": ["lawn_care", "minor_repairs"]
  },
  "rental_conditions": {
    "pet_deposit": {
      "amount": 100000,
      "currency": "XOF"
    },
    "parking_included": true,
    "parking_spaces": 1,
    "storage_included": false,
    "quiet_hours": "22:00-07:00",
    "guest_policy": "Guests allowed with 24h notice"
  },
  "tenant_id": "uuid",
  "created_by": "uuid",
  "updated_by": "uuid",
  "created_at": "2024-01-01T10:00:00Z",
  "updated_at": "2024-01-01T10:00:00Z"
}
```

## Lease Party Model

```json
{
  "id": "uuid",
  "lease_id": "uuid",
  "renter_id": "uuid",
  "role": "primary_renter|co_renter|guarantor|occupant|emergency_contact",
  "responsibility_percentage": 50,
  "is_primary": false,
  "signing_required": true,
  "has_signed": false,
  "signed_at": "2024-01-01T12:00:00Z",
  "is_active": true,
  "notes": "Spouse added as co-renter",
  "renter": {
    "id": "uuid",
    "first_name": "Fatou",
    "last_name": "Diallo",
    "email": "fatou.diallo@example.com"
  },
  "created_at": "2024-01-01T10:00:00Z",
  "created_by": "uuid",
  "updated_at": "2024-01-01T10:00:00Z",
  "updated_by": "uuid"
}
```

## Payment Model

```json
{
  "id": "uuid",
  "lease_id": "uuid",
  "amount_due": {
    "amount": 500000,
    "currency": "XOF"
  },
  "amount_paid": {
    "amount": 500000,
    "currency": "XOF"
  },
  "due_date": "2024-02-01T00:00:00Z",
  "paid_date": "2024-02-01T10:30:00Z",
  "status": "pending|paid|overdue|partial|cancelled|refunded|failed",
  "payment_method": "bank_transfer|mobile_money|cash|check",
  "transaction_id": "TXN123456789",
  "processor_response": "Payment processed successfully",
  "late_fee_applied": true,
  "late_fee_amount": {
    "amount": 25000,
    "currency": "XOF"
  },
  "financial_transaction_id": "uuid",
  "external_transaction_id": "TXN123456789",
  "failure_reason": null,
  "payment_notes": "Monthly rent payment for February 2024",
  "tenant_id": "uuid",
  "created_by": "uuid",
  "updated_by": "uuid",
  "created_at": "2024-01-15T10:00:00Z",
  "updated_at": "2024-02-01T10:30:00Z"
}
```

## Renter Model

```json
{
  "id": "uuid",
  "prospect_id": "uuid",
  "user_id": "uuid",
  "first_name": "Amadou",
  "last_name": "Diallo",
  "full_name": "Amadou Diallo",
  "email": "amadou.diallo@example.com",
  "phone": "771234567",
  "phone_number": "771234567",
  "date_of_birth": "1990-05-15T00:00:00Z",
  "government_id": "1234567890123",
  "government_id_type": "national_id",
  "emergency_contact": {
    "name": "Fatou Diallo",
    "relationship": "Sister",
    "phone": "771234568",
    "email": "fatou.diallo@example.com"
  },
  "employment_info": {
    "employer_name": "Sonatel",
    "job_title": "Software Engineer",
    "employment_type": "full_time",
    "start_date": "2020-01-15T00:00:00Z",
    "employer_contact": "hr@sonatel.sn",
    "employer_address": "Immeuble Fahd, Dakar",
    "years_employed": 4,
    "is_current_job": true
  },
  "monthly_income": {
    "amount": 1500000,
    "currency": "XOF"
  },
  "credit_score": 750,
  "bank_info": {
    "bank_name": "Banque de l'Habitat du Sénégal",
    "account_type": "checking",
    "account_exists": true
  },
  "rental_history": [
    {
      "property_address": "Rue 10, Mermoz",
      "landlord_name": "Ousmane Sow",
      "landlord_contact": "ousmane.sow@example.com",
      "start_date": "2018-01-01T00:00:00Z",
      "end_date": "2019-12-31T23:59:59Z",
      "monthly_rent": 400000,
      "currency": "XOF",
      "reason_for_leaving": "Found better opportunity",
      "can_contact": true
    }
  ],
  "references": [
    {
      "name": "Dr. Aminata Fall",
      "relationship": "Former Supervisor",
      "phone": "775555555",
      "email": "aminata.fall@example.com",
      "years_known": 3
    }
  ],
  "documents": {
    "identity_document_url": "https://storage.example.com/docs/id-123.pdf",
    "income_proof_url": "https://storage.example.com/docs/income-123.pdf",
    "employment_letter_url": "https://storage.example.com/docs/employment-123.pdf",
    "bank_statement_url": "https://storage.example.com/docs/bank-123.pdf",
    "rental_history_url": "https://storage.example.com/docs/history-123.pdf",
    "credit_report_url": "https://storage.example.com/docs/credit-123.pdf",
    "additional_documents": []
  },
  "verification_status": "pending|verified|rejected|incomplete|expired",
  "verified_at": "2024-01-02T14:30:00Z",
  "verification_notes": "All documents verified successfully",
  "status": "active|inactive|suspended|blacklisted|former",
  "status_history": [
    {
      "from_status": "",
      "to_status": "active",
      "reason": "Initial profile creation",
      "changed_at": "2024-01-01T10:00:00Z",
      "changed_by": "uuid",
      "notes": "Profile created successfully"
    }
  ],
  "last_active_date": "2024-01-02T14:30:00Z",
  "quality_score": 85.0,
  "score_updated_at": "2024-01-02T14:30:00Z",
  "converted_from_prospect": true,
  "conversion_date": "2024-01-01T12:00:00Z",
  "conversion_notes": "Converted from approved prospect",
  "rental_preferences": {
    "max_rent": 800000,
    "currency": "XOF",
    "preferred_areas": ["Plateau", "Mermoz", "Almadies"],
    "min_bedrooms": 2,
    "min_bathrooms": 1,
    "pet_friendly": false,
    "furnished_required": false,
    "parking_required": true,
    "preferred_move_in": "2024-03-01T00:00:00Z"
  },
  "background_check_status": "pending|passed|failed",
  "background_check_date": "2024-01-03T10:00:00Z",
  "background_check_provider": "CheckSenegal",
  "tenant_id": "uuid",
  "created_by": "uuid",
  "updated_by": "uuid",
  "created_at": "2024-01-01T10:00:00Z",
  "updated_at": "2024-01-02T14:30:00Z"
}
```

## Prospect Model

```json
{
  "id": "uuid",
  "first_name": "Amadou",
  "last_name": "Diallo",
  "email": "amadou.diallo@example.com",
  "phone": "+221771234567",
  "status": "new|contacted|application_submitted|in_vetting|approved|rejected|converted",
  "source": "website|agent|referral|walk_in",
  "interested_property_id": "uuid",
  "preferred_contact_method": "email|phone|whatsapp",
  "preferred_move_in_date": "2024-03-01T00:00:00Z",
  "notes": "Found us through property listing",
  "application_submitted_at": "2024-01-02T14:00:00Z",
  "application_data": {
    "personal_info": {
      "date_of_birth": "1990-05-15T00:00:00Z",
      "government_id_type": "national_id",
      "government_id": "1234567890123",
      "nationality": "SN"
    },
    "employment_info": {
      "employer_name": "Sonatel",
      "job_title": "Software Engineer",
      "monthly_income": {
        "amount": 1500000,
        "currency": "XOF"
      }
    },
    "references": [
      {
        "name": "Dr. Aminata Fall",
        "phone": "+221775555555",
        "relationship": "Former Supervisor"
      }
    ],
    "documents": {
      "identity_document_url": "https://...",
      "income_proof_url": "https://..."
    }
  },
  "vetting_progress": 75,
  "approved_at": "2024-01-05T10:00:00Z",
  "approved_by": "uuid",
  "approval_notes": "All checks passed",
  "rejected_at": null,
  "rejected_by": null,
  "rejection_reason": null,
  "converted_to_renter_id": null,
  "converted_at": null,
  "tenant_id": "uuid",
  "created_by": "uuid",
  "updated_by": "uuid",
  "created_at": "2024-01-01T10:00:00Z",
  "updated_at": "2024-01-05T10:00:00Z"
}
```

## Business Rules & Validation

### Lease Business Rules

1. **Lease Creation**:
   - Renter profile must be verified
   - Property must not have active lease
   - Start date must not be in the past
   - End date must be after start date
   - Monthly rent > 0 and security deposit ≥ 0
   - Lease terms must be validated (grace period, notice periods)
   - Only one active lease per property allowed

2. **Lease Status Transitions**:
   - `draft` → `pending` (when signed)
   - `draft` → `cancelled` (cancellation before signing)
   - `pending` → `active` (when activated)
   - `pending` → `cancelled` (cancellation after signing)
   - `active` → `expired` (natural expiration)
   - `active` → `terminated` (early termination)
   - `active` → `renewed` (lease renewal)
   - `expired` → `renewed` (renewal after expiration)
   - `renewed` → `active` (new lease becomes active)

3. **Lease Lifecycle**:
   - Must be signed before activation (sets signed_date and signed_contract_url)
   - Can only activate if start date ≤ today and end date > today
   - Termination must respect notice periods defined in lease terms
   - Termination sets move_out_date to termination_date
   - Renewal creates new lease linking to old one via renewed_to_lease_id
   - Move-in date automatically set on activation if not already set

### Payment Business Rules

1. **Payment Creation**:
   - Lease must exist and be active
   - Amount due must be positive
   - Due date cannot be in the past (for manual creation)
   - Currency must match lease currency
   - Payment initializes with "pending" status
   - Late fee amount initializes to zero

2. **Payment Processing**:
   - Can only process "pending" or "partial" payments
   - Amount paid must be positive
   - Payment currency must match due amount currency
   - Transaction ID must be unique if provided
   - Payment method must be valid (bank_transfer, mobile_money, cash, check)
   - Cannot exceed total due amount (amount due + late fees)
   - Status automatically updates to "paid" or "partial" based on amount
   - Payment date set to current timestamp

3. **Late Fees**:
   - Can only be applied once per payment
   - Late fee amount cannot be negative
   - Late fee currency must match payment currency
   - Status automatically updates to "overdue" if currently "pending"
   - Late fee added to total amount due
   - Can be applied to any status except "paid"

4. **Payment Status Transitions**:
   - `pending` → `paid` (full payment received)
   - `pending` → `partial` (partial payment received)
   - `pending` → `overdue` (due date passed or late fee applied)
   - `pending` → `cancelled` (payment cancelled)
   - `partial` → `paid` (remaining amount received)
   - `partial` → `refunded` (partial refund processed)
   - `paid` → `refunded` (full refund processed)
   - `paid` → `partial` (partial refund processed)
   - `overdue` → `paid` (overdue payment received)
   - `overdue` → `partial` (partial overdue payment received)

5. **Financial Rules**:
   - All amounts in minor currency units (e.g., CFA francs)
   - Support for multiple currencies with validation
   - Automatic currency validation between related amounts
   - Exchange rate handling for reporting
   - Audit trail for all payment state changes
   - Integration with financial module via financial_transaction_id

### Renter Profile Business Rules

1. **Profile Creation**:
   - Email must be unique per tenant organization
   - Phone must be unique per tenant organization
   - One profile per user allowed
   - Email and phone format validation (Senegalese phone numbers)
   - Government ID validation if provided
   - Full name automatically computed from first and last name
   - Initial status set to "active" with status history tracking
   - Quality score automatically calculated on creation

2. **Profile from Prospect Conversion**:
   - Prospect must have "approved" status before conversion
   - Auto-verification available for approved prospects
   - Inherits prospect data (employment, references, documents)
   - Conversion creates audit trail with prospect_id linkage
   - Background check status can be inherited
   - Quality score calculated based on inherited completeness

3. **Verification Workflow**:
   - Profile must be complete before verification
   - Required documents: identity, income proof, employment letter, bank statement
   - Verification can be done multiple times (re-verification)
   - Rejected profiles can be re-submitted with updates
   - Verification status transitions: pending → verified/rejected → incomplete → verified
   - Verification notes required for rejection

4. **Status Management**:
   - Valid status transitions enforced (active ↔ inactive ↔ suspended → blacklisted)
   - Status change requires reason and creates history entry
   - Blacklisted status is terminal (no transitions out)
   - Former renters can be reactivated
   - Last active date tracked for active status

5. **Income Qualification**:
   - Minimum 3x rent-to-income ratio (configurable)
   - Credit score minimum of 600 if provided
   - Employment verification through employment_info
   - Bank account verification through bank_info
   - Monthly income must be positive if provided
   - Credit score must be between 300-850 if provided

6. **Quality Score System**:
   - Automatically calculated based on completeness and verification
   - Factors: basic info (20%), verification (20%), employment (15%), financial (15%), documents (15%), rental history (10%), references (5%)
   - Score range: 0-100
   - Updated automatically when profile data changes
   - Score timestamp tracked for monitoring

7. **Document Management**:
   - Supported formats: PDF, JPG, PNG
   - Maximum file size: 10MB per document
   - Document URLs must be accessible
   - Document types: identity, income_proof, employment_letter, bank_statement, rental_history, credit_report
   - Additional documents supported via array
   - Document encryption at rest
   - Audit trail for document access

## Rate Limiting & Quotas

### Rate Limits (per tenant)

| Endpoint Category | Requests per Minute | Requests per Hour |
| ----------------- | ------------------- | ----------------- |
| Authentication    | 5                   | 20                |
| Read Operations   | 100                 | 1000              |
| Write Operations  | 30                  | 300               |
| Search Operations | 20                  | 200               |
| File Uploads      | 10                  | 50                |
| Batch Operations  | 5                   | 20                |

### Resource Quotas (per tenant)

| Resource           | Limit | Description             |
| ------------------ | ----- | ----------------------- |
| Active Leases      | 1000  | Maximum active leases   |
| Renter Profiles    | 5000  | Maximum renter profiles |
| Payments per Month | 10000 | Monthly payment records |
| Document Storage   | 10GB  | Total document storage  |
| API Calls per Day  | 50000 | Daily API call limit    |

### Headers for Rate Limiting

```http
X-RateLimit-Limit: 100
X-RateLimit-Remaining: 95
X-RateLimit-Reset: 1609459200
X-RateLimit-RetryAfter: 60
```

### Rate Limit Exceeded Response (429)

```json
{
  "error": "Too Many Requests",
  "message": "Rate limit exceeded",
  "details": "You have exceeded the rate limit for this endpoint",
  "code": "RATE_LIMIT_EXCEEDED",
  "retry_after": 60
}
```

---

## Testing & Development

### Test Environments

| Environment | URL                          | Purpose                |
| ----------- | ---------------------------- | ---------------------- |
| Development | http://localhost:8080        | Local development      |
| Staging     | https://staging-api.maagi.sn | Pre-production testing |
| Production  | https://api.maagi.sn         | Live production API    |

### Authentication for Testing

```bash
# Get authentication token
curl -X POST https://api.maagi.sn/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "testpassword"
  }'

# Use token in requests
curl -H "Authorization: Bearer $TOKEN" \
     https://api.maagi.sn/api/v1/rental/leases
```

### Postman Collection

A comprehensive Postman collection is available at `/bruno/MAAGI_REST_APIs/` with pre-configured requests for all endpoints.

---

## Support & Contact

- **API Documentation**: https://docs.maagi.sn
- **Developer Support**: dev-support@maagi.sn
- **Security Issues**: security@maagi.sn
- **Status Page**: https://status.maagi.sn

---

## Terminology Changes (December 2024)

### Summary

The rental module terminology has been updated to use clearer, more consistent naming:

| Old Term           | New Term    | Context                      |
| ------------------ | ----------- | ---------------------------- |
| `tenant_user_id`   | `renter_id` | Lease references             |
| `tenant_profile`   | `renter`    | API response key             |
| `tenant_profiles`  | `renters`   | API response key (list)      |
| `/renter-profiles` | `/renters`  | API endpoints                |
| `TenantOrgID`      | `TenantID`  | Event payload (organization) |

### Backward Compatibility

- Old field names (`tenant_user_id`, `tenant_profile`) are still accepted in requests
- Old endpoints (`/renter-profiles/*`) still work but are deprecated
- API responses now use new field names (`renter_id`, `renter`, `renters`)

### Migration Guide

1. Update API calls to use `/renters` instead of `/renter-profiles`
2. Update request payloads to use `renter_id` instead of `tenant_user_id`
3. Update response parsing to expect `renter`/`renters` instead of `tenant_profile`/`tenant_profiles`

---

## Future Enhancements

### Reminder Management API (Planned)

The following reminder management endpoints are planned for future releases:

- `POST /reminders` - Create payment reminders
- `GET /reminders` - List active reminders
- `PUT /reminders/{id}` - Update reminder settings
- `DELETE /reminders/{id}` - Cancel reminder
- `POST /reminders/batch` - Batch create reminders for overdue payments
- `GET /reminders/due` - Get reminders due for sending

### Notification Integration

Integration with the notification module for:

- Email reminders for due payments
- SMS notifications for overdue payments
- Push notifications for mobile app users
- Webhook notifications for third-party integrations

### Enhanced Reporting

- Monthly financial reports generation
- Renter performance analytics
- Lease renewal predictions
- Portfolio performance metrics

---

_Last Updated: January 2026_
_API Version: v1.2.0_
_Documentation Version: 2.2_
_Implementation Status: Added lease party management, identity management, bulk operations, cancellation, and validation endpoints_
