# Agency Onboarding API Specification

## Overview

This document provides detailed API specifications for the agency onboarding feature. All endpoints follow RESTful conventions and return JSON responses.

**Base URL**: `/api/v1`
**Authentication**: JWT Bearer Token (except public endpoints)
**Content-Type**: `application/json`

---

## Table of Contents

1. [Authentication APIs](#authentication-apis)
2. [Onboarding APIs](#onboarding-apis)
3. [Team Management APIs](#team-management-apis)
4. [Import APIs](#import-apis)
5. [Error Responses](#error-responses)
6. [Event Schemas](#event-schemas)

---

## Authentication APIs

### Magic Link Authentication

#### Request Magic Link
```http
POST /api/v1/auth/magic-link/request
Content-Type: application/json

{
  "email": "john@acme.com",
  "redirect_url": "https://maagi.com/auth/callback"
}
```

**Response** (200 OK):
```json
{
  "success": true,
  "message": "Magic link sent to john@acme.com",
  "expires_in": 900
}
```

**Errors**:
- `400` - Invalid email format
- `429` - Rate limit exceeded (max 3 requests per hour per email)

---

#### Verify Magic Link
```http
POST /api/v1/auth/magic-link/verify
Content-Type: application/json

{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "device_info": {
    "user_agent": "Mozilla/5.0...",
    "ip_address": "192.168.1.1"
  }
}
```

**Response** (200 OK):
```json
{
  "success": true,
  "user": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "email": "john@acme.com",
    "first_name": "John",
    "last_name": "Smith",
    "tenant_id": "550e8400-e29b-41d4-a716-446655440001"
  },
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "expires_in": 3600
}
```

**Errors**:
- `400` - Invalid or expired token
- `401` - Token already used

---

### Passkey (WebAuthn) Authentication

#### Begin Passkey Registration
```http
POST /api/v1/auth/passkey/register/begin
Content-Type: application/json
Authorization: Bearer {token}

{
  "user_id": "550e8400-e29b-41d4-a716-446655440000",
  "device_name": "MacBook Pro"
}
```

**Response** (200 OK):
```json
{
  "success": true,
  "challenge": "base64-encoded-challenge",
  "rp": {
    "id": "maagi.com",
    "name": "MAAGI Property Management"
  },
  "user": {
    "id": "base64-encoded-user-id",
    "name": "john@acme.com",
    "displayName": "John Smith"
  },
  "pubKeyCredParams": [
    {"type": "public-key", "alg": -7},
    {"type": "public-key", "alg": -257}
  ],
  "timeout": 60000,
  "attestation": "none"
}
```

---

#### Complete Passkey Registration
```http
POST /api/v1/auth/passkey/register/finish
Content-Type: application/json
Authorization: Bearer {token}

{
  "credential": {
    "id": "base64-credential-id",
    "rawId": "base64-raw-id",
    "response": {
      "attestationObject": "base64-attestation",
      "clientDataJSON": "base64-client-data"
    },
    "type": "public-key"
  }
}
```

**Response** (200 OK):
```json
{
  "success": true,
  "passkey_id": "550e8400-e29b-41d4-a716-446655440002",
  "device_name": "MacBook Pro",
  "created_at": "2025-10-04T10:00:00Z"
}
```

---

#### Begin Passkey Login
```http
POST /api/v1/auth/passkey/login/begin
Content-Type: application/json

{
  "email": "john@acme.com"
}
```

**Response** (200 OK):
```json
{
  "success": true,
  "challenge": "base64-encoded-challenge",
  "timeout": 60000,
  "rpId": "maagi.com",
  "allowCredentials": [
    {
      "type": "public-key",
      "id": "base64-credential-id"
    }
  ]
}
```

---

#### Complete Passkey Login
```http
POST /api/v1/auth/passkey/login/finish
Content-Type: application/json

{
  "credential": {
    "id": "base64-credential-id",
    "rawId": "base64-raw-id",
    "response": {
      "authenticatorData": "base64-auth-data",
      "clientDataJSON": "base64-client-data",
      "signature": "base64-signature",
      "userHandle": "base64-user-handle"
    },
    "type": "public-key"
  }
}
```

**Response** (200 OK):
```json
{
  "success": true,
  "user": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "email": "john@acme.com",
    "first_name": "John",
    "last_name": "Smith"
  },
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "expires_in": 3600
}
```

---

## Onboarding APIs

### Save Setup Preferences
```http
POST /api/v1/onboarding/preferences
Content-Type: application/json
Authorization: Bearer {token}

{
  "team_size": "2-10",
  "has_migration_data": true,
  "previous_system": "Yardi",
  "data_volume": {
    "owners": 25,
    "properties": 48,
    "estimated": true
  }
}
```

**Response** (200 OK):
```json
{
  "success": true,
  "preferences": {
    "id": "550e8400-e29b-41d4-a716-446655440003",
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "team_size": "2-10",
    "has_migration_data": true,
    "previous_system": "Yardi",
    "data_volume": {
      "owners": 25,
      "properties": 48,
      "estimated": true
    },
    "created_at": "2025-10-04T10:00:00Z"
  },
  "recommended_path": "team_first_with_import",
  "next_steps": [
    {
      "step": "invite_team",
      "priority": 1,
      "title": "Build your team first",
      "description": "Invite property managers and other staff"
    },
    {
      "step": "bulk_import",
      "priority": 2,
      "title": "Import your existing data",
      "description": "Upload owners, properties, and leases from CSV"
    }
  ]
}
```

---

### Get Onboarding State
```http
GET /api/v1/onboarding/state
Authorization: Bearer {token}
```

**Response** (200 OK):
```json
{
  "success": true,
  "state": {
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "current_step": "team_invitation",
    "completed_steps": [
      "welcome",
      "auth",
      "agency_basics",
      "plan_selection",
      "team_size"
    ],
    "progress_percentage": 60,
    "metadata": {
      "agency_name": "Acme Property Management",
      "subscription_plan": "professional"
    },
    "completed_at": null
  }
}
```

---

### Get Recommended Path
```http
GET /api/v1/onboarding/recommended-path
Authorization: Bearer {token}
```

**Response** (200 OK):
```json
{
  "success": true,
  "path": "team_first_with_import",
  "next_steps": [
    {
      "step": "invite_team",
      "priority": 1,
      "title": "Build your team",
      "description": "Invite team members to collaborate",
      "action_url": "/teams/invite",
      "estimated_time_minutes": 5
    },
    {
      "step": "bulk_import",
      "priority": 2,
      "title": "Import data",
      "description": "Upload your existing data from CSV",
      "action_url": "/import",
      "estimated_time_minutes": 10
    }
  ]
}
```

---

### Update Agency Basics
```http
PUT /api/v1/users/me/agency-basics
Content-Type: application/json
Authorization: Bearer {token}

{
  "agency_name": "Acme Property Management",
  "first_name": "John",
  "last_name": "Smith"
}
```

**Response** (200 OK):
```json
{
  "success": true,
  "user": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "email": "john@acme.com",
    "first_name": "John",
    "last_name": "Smith"
  },
  "tenant": {
    "id": "550e8400-e29b-41d4-a716-446655440001",
    "agency_name": "Acme Property Management"
  }
}
```

---

### Select Subscription Plan
```http
PUT /api/v1/users/me/subscription-plan
Content-Type: application/json
Authorization: Bearer {token}

{
  "plan": "professional"
}
```

**Response** (200 OK):
```json
{
  "success": true,
  "tenant": {
    "id": "550e8400-e29b-41d4-a716-446655440001",
    "subscription_plan": "professional",
    "plan_features": {
      "max_properties": 500,
      "max_team_members": -1,
      "advanced_reporting": true
    }
  }
}
```

---

### Complete Onboarding
```http
POST /api/v1/onboarding/complete
Content-Type: application/json
Authorization: Bearer {token}

{}
```

**Response** (200 OK):
```json
{
  "success": true,
  "state": {
    "completed_at": "2025-10-04T10:30:00Z",
    "progress_percentage": 100
  },
  "dashboard_url": "/dashboard"
}
```

---

## Team Management APIs

### Bulk Invite Team Members
```http
POST /api/v1/teams/invitations/bulk
Content-Type: application/json
Authorization: Bearer {token}

{
  "invitations": [
    {
      "email": "jane@acme.com",
      "role_slug": "property_manager",
      "first_name": "Jane",
      "custom_message": "Welcome to our team!"
    },
    {
      "email": "mike@acme.com",
      "role_slug": "finance_manager",
      "first_name": "Mike"
    }
  ],
  "send_email": true
}
```

**Response** (200 OK):
```json
{
  "success": true,
  "invitations_sent": 2,
  "pending_invitations": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440004",
      "email": "jane@acme.com",
      "role": {
        "id": "550e8400-e29b-41d4-a716-446655440010",
        "name": "Property Manager",
        "slug": "property_manager"
      },
      "status": "pending",
      "token": "inv_abc123...",
      "expires_at": "2025-10-11T10:00:00Z",
      "created_at": "2025-10-04T10:00:00Z"
    },
    {
      "id": "550e8400-e29b-41d4-a716-446655440005",
      "email": "mike@acme.com",
      "role": {
        "id": "550e8400-e29b-41d4-a716-446655440011",
        "name": "Finance Manager",
        "slug": "finance_manager"
      },
      "status": "pending",
      "token": "inv_def456...",
      "expires_at": "2025-10-11T10:00:00Z",
      "created_at": "2025-10-04T10:00:00Z"
    }
  ]
}
```

**Errors**:
- `400` - Invalid email or role
- `409` - Email already exists in tenant
- `403` - Insufficient permissions to assign role

---

### List Team Invitations
```http
GET /api/v1/teams/invitations?status=pending
Authorization: Bearer {token}
```

**Response** (200 OK):
```json
{
  "success": true,
  "invitations": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440004",
      "email": "jane@acme.com",
      "role": {
        "name": "Property Manager",
        "slug": "property_manager"
      },
      "inviter": {
        "id": "550e8400-e29b-41d4-a716-446655440000",
        "name": "John Smith"
      },
      "status": "pending",
      "expires_at": "2025-10-11T10:00:00Z",
      "created_at": "2025-10-04T10:00:00Z"
    }
  ],
  "total": 1
}
```

---

### Accept Team Invitation
```http
POST /api/v1/teams/invitations/accept
Content-Type: application/json

{
  "token": "inv_abc123...",
  "password": "SecurePassword123!",
  "first_name": "Jane",
  "last_name": "Doe"
}
```

**Response** (200 OK):
```json
{
  "success": true,
  "user": {
    "id": "550e8400-e29b-41d4-a716-446655440006",
    "email": "jane@acme.com",
    "first_name": "Jane",
    "last_name": "Doe",
    "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
    "roles": [
      {
        "id": "550e8400-e29b-41d4-a716-446655440010",
        "name": "Property Manager",
        "slug": "property_manager"
      }
    ]
  },
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "expires_in": 3600
}
```

**Errors**:
- `400` - Invalid or expired token
- `409` - Email already registered

---

### Revoke Team Invitation
```http
DELETE /api/v1/teams/invitations/{invitation_id}
Authorization: Bearer {token}
```

**Response** (200 OK):
```json
{
  "success": true,
  "message": "Invitation revoked successfully"
}
```

---

### Resend Team Invitation
```http
POST /api/v1/teams/invitations/{invitation_id}/resend
Authorization: Bearer {token}

{}
```

**Response** (200 OK):
```json
{
  "success": true,
  "message": "Invitation resent to jane@acme.com",
  "new_expires_at": "2025-10-11T12:00:00Z"
}
```

---

### Get Team Activity Feed
```http
GET /api/v1/teams/activity?limit=10&offset=0
Authorization: Bearer {token}
```

**Response** (200 OK):
```json
{
  "success": true,
  "activities": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440020",
      "type": "property_created",
      "user": {
        "id": "550e8400-e29b-41d4-a716-446655440006",
        "name": "Jane Doe"
      },
      "description": "Jane added 3 new properties",
      "metadata": {
        "property_count": 3
      },
      "created_at": "2025-10-04T09:55:00Z"
    },
    {
      "id": "550e8400-e29b-41d4-a716-446655440021",
      "type": "invoice_created",
      "user": {
        "id": "550e8400-e29b-41d4-a716-446655440007",
        "name": "Mike Chen"
      },
      "description": "Mike created invoice #1234",
      "metadata": {
        "invoice_number": "1234",
        "amount": 2500.00
      },
      "created_at": "2025-10-04T09:48:00Z"
    }
  ],
  "total": 15,
  "has_more": true
}
```

---

## Import APIs

### Download CSV Templates
```http
GET /api/v1/import/templates
Authorization: Bearer {token}
```

**Response** (200 OK):
- Content-Type: `application/zip`
- Content-Disposition: `attachment; filename="maagi-import-templates.zip"`

**ZIP Contents**:
- `owners_template.csv`
- `properties_template.csv`
- `leases_template.csv`
- `tenants_template.csv`
- `README.txt`

---

### Validate CSV Files
```http
POST /api/v1/import/validate
Content-Type: multipart/form-data
Authorization: Bearer {token}

------WebKitFormBoundary
Content-Disposition: form-data; name="owners"; filename="owners.csv"
Content-Type: text/csv

[CSV content]
------WebKitFormBoundary
Content-Disposition: form-data; name="properties"; filename="properties.csv"
Content-Type: text/csv

[CSV content]
------WebKitFormBoundary--
```

**Response** (200 OK):
```json
{
  "success": true,
  "validation_id": "val_550e8400-e29b-41d4-a716-446655440030",
  "summary": {
    "owners": {
      "total": 25,
      "valid": 25,
      "warnings": 0,
      "errors": 0
    },
    "properties": {
      "total": 48,
      "valid": 46,
      "warnings": 2,
      "errors": 0
    },
    "leases": {
      "total": 42,
      "valid": 42,
      "warnings": 0,
      "errors": 0
    }
  },
  "issues": [
    {
      "file": "properties.csv",
      "row": 15,
      "column": "owner_email",
      "level": "warning",
      "code": "REFERENCE_NOT_FOUND",
      "message": "Owner email 'unknown@example.com' not found in owners.csv",
      "suggestion": "Add this owner to owners.csv or correct the email"
    },
    {
      "file": "properties.csv",
      "row": 23,
      "column": "available_date",
      "level": "warning",
      "code": "OPTIONAL_FIELD_MISSING",
      "message": "Available date is empty (optional field)",
      "suggestion": "Add date or leave empty for properties not yet available"
    }
  ],
  "can_import": true,
  "estimated_time_seconds": 45
}
```

**Errors**:
- `400` - File format invalid or required files missing
- `413` - File size exceeds limit (10MB per file)
- `422` - Validation failed with critical errors

---

### Execute Import
```http
POST /api/v1/import/execute
Content-Type: application/json
Authorization: Bearer {token}

{
  "validation_id": "val_550e8400-e29b-41d4-a716-446655440030",
  "skip_warnings": false,
  "assign_to_user": "current_user"
}
```

**Response** (202 Accepted):
```json
{
  "success": true,
  "import_id": "imp_550e8400-e29b-41d4-a716-446655440031",
  "status": "processing",
  "estimated_time_seconds": 45,
  "websocket_channel": "import_progress:imp_550e8400-e29b-41d4-a716-446655440031"
}
```

---

### Get Import Status
```http
GET /api/v1/import/{import_id}/status
Authorization: Bearer {token}
```

**Response** (200 OK - In Progress):
```json
{
  "success": true,
  "import_id": "imp_550e8400-e29b-41d4-a716-446655440031",
  "status": "processing",
  "progress": 65,
  "current_stage": "importing_leases",
  "imported": {
    "owners": 25,
    "properties": 48,
    "leases": 27,
    "tenants": 0
  },
  "total": {
    "owners": 25,
    "properties": 48,
    "leases": 42,
    "tenants": 38
  },
  "errors": [],
  "started_at": "2025-10-04T10:00:00Z"
}
```

**Response** (200 OK - Completed):
```json
{
  "success": true,
  "import_id": "imp_550e8400-e29b-41d4-a716-446655440031",
  "status": "completed",
  "progress": 100,
  "imported": {
    "owners": 25,
    "properties": 48,
    "leases": 42,
    "tenants": 38
  },
  "errors": [],
  "started_at": "2025-10-04T10:00:00Z",
  "completed_at": "2025-10-04T10:01:32Z",
  "duration_seconds": 92,
  "report_url": "/api/v1/import/imp_550e8400-e29b-41d4-a716-446655440031/report"
}
```

---

### Download Import Report
```http
GET /api/v1/import/{import_id}/report
Authorization: Bearer {token}
```

**Response** (200 OK):
- Content-Type: `application/pdf`
- Content-Disposition: `attachment; filename="import-report-{import_id}.pdf"`

**Report Contents**:
- Import summary (counts, duration)
- Successful imports (by entity type)
- Errors and warnings
- Recommendations for data cleanup

---

### Get Personalized Dashboard Content
```http
GET /api/v1/onboarding/dashboard
Authorization: Bearer {token}
```

**Response** (200 OK):
```json
{
  "success": true,
  "dashboard_type": "team_first",
  "onboarding_card": {
    "type": "team_first",
    "title": "Welcome, John! Here's your setup path:",
    "progress": 60,
    "current_step": {
      "step": "bulk_import",
      "title": "Import your data",
      "description": "Upload your existing data from CSV",
      "action_url": "/import",
      "action_label": "Start Import"
    },
    "completed_steps": [
      "team_invitation"
    ],
    "next_steps": [
      {
        "title": "Review imported data",
        "action": "view_properties"
      },
      {
        "title": "Invite owners to portal",
        "action": "invite_owners"
      }
    ]
  },
  "stats": {
    "team_members": 3,
    "owners": 25,
    "properties": 48,
    "active_leases": 42
  },
  "recent_activity": [
    {
      "user": "Jane Doe",
      "action": "added 3 new properties",
      "time": "5 minutes ago"
    }
  ]
}
```

---

## Error Responses

### Standard Error Format
```json
{
  "success": false,
  "error": {
    "code": "ERROR_CODE",
    "message": "Human-readable error message",
    "details": {
      "field": "field_name",
      "reason": "detailed_reason"
    }
  },
  "request_id": "req_550e8400-e29b-41d4-a716-446655440099"
}
```

### Common Error Codes

| Code | HTTP Status | Description |
|------|-------------|-------------|
| `VALIDATION_ERROR` | 400 | Request validation failed |
| `AUTHENTICATION_REQUIRED` | 401 | Missing or invalid authentication |
| `INSUFFICIENT_PERMISSIONS` | 403 | User lacks required permissions |
| `RESOURCE_NOT_FOUND` | 404 | Requested resource doesn't exist |
| `RESOURCE_CONFLICT` | 409 | Resource already exists or conflict |
| `RATE_LIMIT_EXCEEDED` | 429 | Too many requests |
| `INTERNAL_SERVER_ERROR` | 500 | Unexpected server error |

---

## Event Schemas

### Domain Events (NATS JetStream)

#### MagicLinkGeneratedEvent
```json
{
  "event_id": "evt_550e8400-e29b-41d4-a716-446655440040",
  "event_type": "auth.magic_link.generated",
  "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
  "aggregate_id": "550e8400-e29b-41d4-a716-446655440041",
  "aggregate_type": "magic_link",
  "timestamp": "2025-10-04T10:00:00Z",
  "payload": {
    "email": "john@acme.com",
    "expires_at": "2025-10-04T10:15:00Z"
  }
}
```

#### TeamInvitationSentEvent
```json
{
  "event_id": "evt_550e8400-e29b-41d4-a716-446655440042",
  "event_type": "team.invitation.sent",
  "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
  "aggregate_id": "550e8400-e29b-41d4-a716-446655440004",
  "aggregate_type": "team_invitation",
  "timestamp": "2025-10-04T10:05:00Z",
  "payload": {
    "email": "jane@acme.com",
    "role_id": "550e8400-e29b-41d4-a716-446655440010",
    "role_name": "Property Manager",
    "inviter_id": "550e8400-e29b-41d4-a716-446655440000",
    "inviter_name": "John Smith"
  }
}
```

#### ImportJobCompletedEvent
```json
{
  "event_id": "evt_550e8400-e29b-41d4-a716-446655440043",
  "event_type": "import.job.completed",
  "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
  "aggregate_id": "imp_550e8400-e29b-41d4-a716-446655440031",
  "aggregate_type": "import_job",
  "timestamp": "2025-10-04T10:01:32Z",
  "payload": {
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "imported": {
      "owners": 25,
      "properties": 48,
      "leases": 42,
      "tenants": 38
    },
    "duration_seconds": 92
  }
}
```

---

## WebSocket Events

### Connection
```
wss://api.maagi.com/ws?token={jwt_token}
```

### Import Progress Event
```json
{
  "type": "import_progress",
  "import_id": "imp_550e8400-e29b-41d4-a716-446655440031",
  "progress": 65,
  "current_stage": "importing_leases",
  "imported_count": 100,
  "total_count": 153,
  "timestamp": "2025-10-04T10:01:00Z"
}
```

### Team Activity Event
```json
{
  "type": "team_activity",
  "activity": {
    "id": "act_550e8400-e29b-41d4-a716-446655440050",
    "type": "property_created",
    "user": {
      "id": "550e8400-e29b-41d4-a716-446655440006",
      "name": "Jane Doe"
    },
    "description": "Jane added 3 new properties",
    "timestamp": "2025-10-04T09:55:00Z"
  }
}
```

---

**Document Version**: 1.0
**Last Updated**: 2025-10-04
**Author**: API Team
