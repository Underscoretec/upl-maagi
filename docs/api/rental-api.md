# Rental Module API Documentation

## Table of Contents
- [Overview](#overview)
- [Authentication & Security](#authentication--security)
- [Base URL & Versioning](#base-url--versioning)
- [Common Response Formats](#common-response-formats)
- [Error Handling](#error-handling)
- [Lease Management API](#lease-management-api)
- [Payment Management API](#payment-management-api)
- [Tenant Profile Management API](#tenant-profile-management-api)
- [Data Models](#data-models)
- [Business Rules & Validation](#business-rules--validation)
- [Rate Limiting & Quotas](#rate-limiting--quotas)

## Overview

The Rental Module API provides comprehensive functionality for managing rental properties, lease agreements, tenant profiles, and payment processing in Senegal's real estate market. The API follows RESTful principles and includes features for:

- **Lease Management**: Create, manage, and track lease agreements throughout their lifecycle
- **Payment Processing**: Handle rent payments, late fees, refunds, and financial reporting
- **Tenant Management**: Comprehensive tenant profile management with verification workflows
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
| HTTP Status | Error Type | Description |
|-------------|------------|-------------|
| 400 | VALIDATION_ERROR | Request validation failed |
| 401 | AUTHENTICATION_ERROR | Invalid or missing token |
| 403 | AUTHORIZATION_ERROR | Insufficient permissions |
| 404 | NOT_FOUND | Resource not found |
| 409 | CONFLICT | Resource conflict |
| 422 | BUSINESS_RULE_ERROR | Business rule validation failed |

---

# Lease Management API

## Endpoints Overview

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/leases` | Create a new lease |
| GET | `/leases` | List leases with pagination |
| GET | `/leases/{id}` | Get lease by ID |
| PUT | `/leases/{id}` | Update lease details |
| POST | `/leases/{id}/sign` | Sign a lease |
| POST | `/leases/{id}/activate` | Activate a signed lease |
| POST | `/leases/{id}/terminate` | Terminate an active lease |
| POST | `/leases/{id}/renew` | Renew an expiring lease |
| GET | `/leases/active` | Get active leases |
| GET | `/leases/expiring` | Get expiring leases |
| POST | `/leases/search` | Search leases with criteria |
| GET | `/leases/{lease_id}/payments` | Get lease payments |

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
  "tenant_user_id": "uuid",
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
    "max_occupants": 4,
    "pets_allowed": false,
    "smoking_allowed": false,
    "utilities_included": ["water", "electricity"]
  }
}
```

**Response (201 Created):**
```json
{
  "lease": {
    "id": "uuid",
    "property_id": "uuid",
    "tenant_user_id": "uuid",
    "landlord_id": "uuid",
    "status": "pending",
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
    "lease_terms": { ... },
    "created_at": "2024-01-01T10:00:00Z",
    "updated_at": "2024-01-01T10:00:00Z"
  }
}
```

**Business Rules:**
- Tenant profile must be verified before lease creation
- Property must not have an active lease
- Start date must be in the future
- End date must be after start date
- Monthly rent must be positive
- Security deposit must be positive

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
  "lease": {
    "id": "uuid",
    "status": "pending",
    "signed_date": "2024-01-01T12:00:00Z",
    "signed_contract_url": "https://storage.example.com/contracts/lease-123-signed.pdf",
    ...
  }
}
```

**Business Rules:**
- Lease must be in "draft" or "pending" status
- Contract URL must be valid and accessible
- Cannot sign already signed lease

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
  "lease": {
    "id": "uuid",
    "status": "active",
    "activated_date": "2024-01-01T14:00:00Z",
    ...
  }
}
```

**Business Rules:**
- Lease must be signed before activation
- Lease start date must be today or in the past
- Only one active lease per property allowed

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
  "lease": {
    "id": "uuid",
    "status": "terminated",
    "termination_date": "2024-06-30T23:59:59Z",
    "termination_reason": "Tenant requested early termination",
    ...
  }
}
```

**Business Rules:**
- Lease must be active to terminate
- Termination date must be after today
- Pending payments are automatically cancelled
- Notice period requirements must be met

## List Leases

### `GET /leases`

Retrieves a paginated list of leases.

**Security Requirements:**
- Authentication: Required
- Permissions: `lease:read`
- Tenant Context: Results filtered by tenant

**Query Parameters:**
- `page` (integer): Page number (default: 1)
- `page_size` (integer): Items per page (default: 10, max: 100)

**Response (200 OK):**
```json
{
  "leases": [
    {
      "id": "uuid",
      "property_id": "uuid",
      "status": "active",
      "monthly_rent": {
        "amount": 500000,
        "currency": "XOF"
      },
      ...
    }
  ],
  "total": 25,
  "page": 1,
  "page_size": 10
}
```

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

# Payment Management API

## Endpoints Overview

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/payments` | Create a payment record |
| GET | `/payments` | List payments with pagination. Filter by `?clearance_status=pending|cleared|reversed` (Wave 2). |
| GET | `/payments/{id}` | Get payment by ID. Response now includes the 11 Wave 2 clearance + pending fields. |
| GET | `/payments/{id}/events` | **Wave 2** — Per-transition audit log driving the timeline drawer. |
| PATCH | `/payments/{id}` | **Wave 2** — Single dispatcher for state transitions. `action` in body selects: `clear`, `reverse`, `process`, `apply_late_fee`, `refund`. |
| POST | `/payments/{id}/process` | **DEPRECATED — sunset 2026-07-31.** Migrate to `PATCH /payments/{id}` with `{"action":"process"}`. |
| POST | `/payments/{id}/late-fee` | **DEPRECATED — sunset 2026-07-31.** Migrate to `PATCH /payments/{id}` with `{"action":"apply_late_fee"}`. |
| POST | `/payments/{id}/refund` | **DEPRECATED — sunset 2026-07-31.** Migrate to `PATCH /payments/{id}` with `{"action":"refund"}`. |
| GET | `/payments/overdue` | Get overdue payments |
| GET | `/payments/pending` | Get pending payments |
| GET | `/payments/due-in-range` | Get payments due in range |
| POST | `/payments/search` | Search payments |
| GET | `/payments/financial-summary` | Get financial summary |
| POST | `/payments/process-overdue` | Batch process overdue payments |

### Async clearance workflow (Wave 2)

When the `async_payment_clearance_enabled` feature flag is on, cheque /
`bank_transfer` / `bank_deposit` payments enter a **pending clearance** state
on record:

- `clearance_status` becomes `pending`, `pending_amount` holds the cheque
  amount, the cheque metadata is captured in `pending_payment_method` /
  `pending_transaction_id`.
- The invoice balance is **unchanged** — `status` and `amount_paid` stay as
  they were, no ledger entries fire, owner statements exclude the payment.
- Operator confirms clearance via `PATCH /payments/{id}` with
  `{"action":"clear", "clearance_reference":"…"}`. The pending amount moves
  into `amount_paid`, `status` recomputes (paid / partial / overpaid), the
  same `PaymentReceivedEvent` the sync path uses is published (settles
  invoice + posts ledger).
- A reverse via `{"action":"reverse", "reason":"…"}` undoes the payment;
  when the reversed payment was in an issued owner statement, a corrected
  revision is generated automatically.
- Multiple pending cheques on the same row accumulate `pending_amount`
  (last-write-wins for the method/transaction_id metadata).
- Sync methods (cash / mobile money / card) stay synchronous — recorded
  with `clearance_status='cleared'` immediately and the ledger posts as before.

Permissions: `lease:payment:clear` + `lease:payment:reverse` are granted to
`finance_manager`, `agency_owner`, and `agency_admin`. **Platform Admin is
explicitly excluded** from financial transitions on agency tenants.

### Timeline events

`GET /payments/{id}/events` returns one entry per real state change. Event
types: `payment_recorded` (sync method), `pending_recorded` (async stage),
`cleared`, `reversed`, `refunded`, `late_fee_applied`. Each carries amount,
currency, payment_method, transaction_id, cheque metadata, clearance
reference / reversal reason / notes, actor_id, and occurred_at. Empty for
payments recorded before Wave 2 audit landed.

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
    "status": "pending",
    "late_fee_applied": false,
    "created_at": "2024-01-01T10:00:00Z"
  }
}
```

**Business Rules:**
- Lease must exist and be active
- Amount due must be positive
- Due date must be in the future
- Currency must match lease currency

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
  "processor_response": "Payment processed successfully"
}
```

**Response (200 OK):**
```json
{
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
```

**Business Rules:**
- Payment must be in "pending" status
- Amount paid must be positive
- Payment method must be valid
- Transaction ID must be unique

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
```

**Business Rules:**
- Payment must be overdue
- Late fee can only be applied once
- Late fee amount must be positive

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
```

---

# Tenant Profile Management API

## Endpoints Overview

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/tenant-profiles` | Create tenant profile |
| GET | `/tenant-profiles` | List tenant profiles |
| GET | `/tenant-profiles/{id}` | Get tenant profile |
| PUT | `/tenant-profiles/{id}` | Update tenant profile |
| DELETE | `/tenant-profiles/{id}` | Delete tenant profile |
| GET | `/tenant-profiles/by-user/{user_id}` | Get profile by user ID |
| PUT | `/tenant-profiles/{id}/employment` | Set employment info |
| PUT | `/tenant-profiles/{id}/financial` | Set financial info |
| PUT | `/tenant-profiles/{id}/preferences` | Set rental preferences |
| POST | `/tenant-profiles/{id}/rental-history` | Add rental history |
| POST | `/tenant-profiles/{id}/references` | Add reference |
| POST | `/tenant-profiles/{id}/documents` | Upload document |
| POST | `/tenant-profiles/{id}/verify` | Verify tenant |
| POST | `/tenant-profiles/{id}/reject` | Reject tenant |
| GET | `/tenant-profiles/pending-verification` | Get pending verification |
| GET | `/tenant-profiles/verified` | Get verified tenants |
| POST | `/tenant-profiles/search` | Search tenant profiles |
| GET | `/tenant-profiles/{id}/verify-for-lease` | Verify for lease qualification |

## Create Tenant Profile

### `POST /tenant-profiles`

Creates a new tenant profile.

**Security Requirements:**
- Authentication: Required
- Permissions: `tenant_profile:create`
- Tenant Context: Required

**Request Body:**
```json
{
  "tenant_user_id": "uuid",
  "first_name": "Amadou",
  "last_name": "Diallo",
  "email": "amadou.diallo@example.com",
  "phone": "771234567",
  "date_of_birth": "1990-05-15T00:00:00Z"
}
```

**Response (201 Created):**
```json
{
  "tenant_profile": {
    "id": "uuid",
    "tenant_user_id": "uuid",
    "first_name": "Amadou",
    "last_name": "Diallo",
    "email": "amadou.diallo@example.com",
    "phone": "771234567",
    "verification_status": "pending",
    "created_at": "2024-01-01T10:00:00Z",
    ...
  }
}
```

**Business Rules:**
- Email must be unique within tenant
- Phone must be unique within tenant
- Email must be valid format
- Phone must be valid Senegalese format
- Only one profile per user allowed

## Set Employment Info

### `PUT /tenant-profiles/{id}/employment`

Updates employment information for a tenant profile.

**Security Requirements:**
- Authentication: Required
- Permissions: `tenant_profile:update`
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

### `PUT /tenant-profiles/{id}/financial`

Updates financial information for income qualification.

**Security Requirements:**
- Authentication: Required
- Permissions: `tenant_profile:update`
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

### `POST /tenant-profiles/{id}/documents`

Uploads a verification document for tenant profile.

**Security Requirements:**
- Authentication: Required
- Permissions: `tenant_profile:update`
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

## Verify Tenant

### `POST /tenant-profiles/{id}/verify`

Marks a tenant profile as verified after review.

**Security Requirements:**
- Authentication: Required
- Permissions: `tenant_profile:verify`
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
  "tenant_profile": {
    "id": "uuid",
    "verification_status": "verified",
    "verified_at": "2024-01-02T14:30:00Z",
    "verification_notes": "All documents verified successfully...",
    ...
  }
}
```

**Business Rules:**
- Profile must be in "pending" status
- Cannot verify already verified profile
- Verification notes are optional but recommended

## Verify for Lease

### `GET /tenant-profiles/{id}/verify-for-lease`

Checks if a tenant qualifies for a specific lease amount.

**Security Requirements:**
- Authentication: Required
- Permissions: `tenant_profile:read`
- Resource Access: Profile must belong to user's tenant

**Query Parameters:**
- `monthly_rent` (integer, required): Monthly rent amount in minor currency units
- `currency` (string, optional): Currency code (default: XOF)

**Response (200 OK):**
```json
{
  "tenant_profile": { ... },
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
```

**Qualification Criteria:**
- **Income Ratio**: Minimum 3x monthly rent
- **Required Documents**: Identity, income proof, employment letter, bank statement
- **Verification Status**: Must be verified
- **Credit Score**: Minimum 600 (if provided)

---

# Data Models

## Lease Model
```json
{
  "id": "uuid",
  "property_id": "uuid",
  "tenant_user_id": "uuid",
  "landlord_id": "uuid",
  "status": "draft|pending|active|expired|terminated|renewed|cancelled",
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
  "activated_date": "2024-01-01T14:00:00Z",
  "termination_date": "2024-06-30T23:59:59Z",
  "termination_reason": "Early termination requested",
  "contract_url": "https://storage.example.com/contracts/lease-123.pdf",
  "signed_contract_url": "https://storage.example.com/contracts/lease-123-signed.pdf",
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
  "tenant_id": "uuid",
  "created_by": "uuid",
  "updated_by": "uuid",
  "created_at": "2024-01-01T10:00:00Z",
  "updated_at": "2024-01-01T10:00:00Z"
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
  "status": "pending|paid|overdue|partial|cancelled|refunded",
  "payment_method": "bank_transfer|mobile_money|cash|check",
  "transaction_id": "TXN123456789",
  "processor_response": "Payment processed successfully",
  "late_fee_applied": true,
  "late_fee_amount": {
    "amount": 25000,
    "currency": "XOF"
  },
  "refund_amount": {
    "amount": 0,
    "currency": "XOF"
  },
  "refund_reason": "",
  "notes": "Monthly rent payment for February 2024",
  "tenant_id": "uuid",
  "created_by": "uuid",
  "updated_by": "uuid",
  "created_at": "2024-01-15T10:00:00Z",
  "updated_at": "2024-02-01T10:30:00Z"
}
```

## Tenant Profile Model
```json
{
  "id": "uuid",
  "tenant_user_id": "uuid",
  "first_name": "Amadou",
  "last_name": "Diallo",
  "email": "amadou.diallo@example.com",
  "phone": "771234567",
  "date_of_birth": "1990-05-15T00:00:00Z",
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

## Business Rules & Validation

### Lease Business Rules

1. **Lease Creation**:
   - Tenant profile must be verified
   - Property must not have active lease
   - Start date must be future date
   - End date must be after start date
   - Monthly rent > 0 and security deposit > 0

2. **Lease Status Transitions**:
   - `draft` → `pending` (when complete)
   - `pending` → `active` (when signed and activated)
   - `active` → `expired` (natural expiration)
   - `active` → `terminated` (early termination)
   - `active` → `renewed` (lease renewal)
   - `pending` → `cancelled` (cancellation before activation)

3. **Lease Lifecycle**:
   - Must be signed before activation
   - Can only activate if start date ≤ today
   - Termination must respect notice periods
   - Renewal creates new lease linking to old one

### Payment Business Rules

1. **Payment Creation**:
   - Lease must exist and be active
   - Amount due must be positive
   - Due date must be future date
   - Currency must match lease currency

2. **Payment Processing**:
   - Can only process pending payments
   - Amount paid must be positive
   - Transaction ID must be unique
   - Payment method must be valid

3. **Late Fees**:
   - Applied only to overdue payments
   - Can only apply once per payment
   - Calculated based on lease terms
   - Updates total amount due

4. **Financial Rules**:
   - All amounts in minor currency units (e.g., CFA francs)
   - Support for multiple currencies
   - Automatic currency validation
   - Exchange rate handling for reporting

### Tenant Profile Business Rules

1. **Profile Creation**:
   - Email must be unique per tenant
   - Phone must be unique per tenant
   - One profile per user allowed
   - Email and phone format validation

2. **Verification Workflow**:
   - Must complete profile before verification
   - Required documents for verification
   - Verification can only be done once
   - Rejected profiles can be re-submitted

3. **Income Qualification**:
   - Minimum 3x rent-to-income ratio
   - Credit score minimum of 600
   - Employment verification required
   - Bank account verification required

4. **Document Management**:
   - Supported formats: PDF, JPG, PNG
   - Maximum file size: 10MB
   - Document encryption at rest
   - Audit trail for document access

## Rate Limiting & Quotas

### Rate Limits (per tenant)

| Endpoint Category | Requests per Minute | Requests per Hour |
|------------------|-------------------|------------------|
| Authentication | 5 | 20 |
| Read Operations | 100 | 1000 |
| Write Operations | 30 | 300 |
| Search Operations | 20 | 200 |
| File Uploads | 10 | 50 |
| Batch Operations | 5 | 20 |

### Resource Quotas (per tenant)

| Resource | Limit | Description |
|----------|-------|-------------|
| Active Leases | 1000 | Maximum active leases |
| Tenant Profiles | 5000 | Maximum tenant profiles |
| Payments per Month | 10000 | Monthly payment records |
| Document Storage | 10GB | Total document storage |
| API Calls per Day | 50000 | Daily API call limit |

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

| Environment | URL | Purpose |
|-------------|-----|---------|
| Development | http://localhost:8080 | Local development |
| Staging | https://staging-api.maagi.sn | Pre-production testing |
| Production | https://api.maagi.sn | Live production API |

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

*Last Updated: January 2025*  
*API Version: v1.0.0*  
*Documentation Version: 1.0*