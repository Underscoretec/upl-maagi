# User Management API Specification v2.0

**Version**: 2.0  
**Date**: 2025-09-10  
**Status**: 🟢 ACTIVE  
**Base URL**: `https://api.maagi.app/v1`

## Table of Contents

1. [Overview](#overview)
2. [Authentication](#authentication)
3. [Common Headers](#common-headers)
4. [Error Handling](#error-handling)
5. [Pagination](#pagination)
6. [API Endpoints](#api-endpoints)
   - [Authentication](#authentication-endpoints)
   - [Users](#users-endpoints)
   - [Roles](#roles-endpoints)
   - [Permissions](#permissions-endpoints)
   - [Property Owners](#property-owners-endpoints)
   - [Renters](#renters-endpoints)
   - [Applications](#applications-endpoints)
   - [Departments](#departments-endpoints)
7. [Webhooks](#webhooks)
8. [Rate Limiting](#rate-limiting)

## Overview

The User Management API provides comprehensive functionality for managing users, roles, permissions, and access control in a multi-tenant property management system.

### Key Features
- Multi-tenant support with complete data isolation
- Hierarchical role-based access control (RBAC)
- Support for multiple user types (agency staff, property owners, renters)
- Multi-property management for renters
- Flexible onboarding workflows

## Authentication

All API requests require authentication using JWT tokens.

### Login
```http
POST /auth/login
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "SecurePassword123!",
  "tenant_slug": "maagi-demo"
}

Response: 200 OK
{
  "access_token": "eyJhbGciOiJSUzI1NiIs...",
  "refresh_token": "eyJhbGciOiJSUzI1NiIs...",
  "token_type": "Bearer",
  "expires_in": 900,
  "user": {
    "id": "550e8400-e29b-41d4-a716-446655440001",
    "email": "user@example.com",
    "full_name": "John Doe",
    "roles": ["property_manager"],
    "tenant_id": "550e8400-e29b-41d4-a716-446655440002"
  }
}
```

### Refresh Token
```http
POST /auth/refresh
Content-Type: application/json

{
  "refresh_token": "eyJhbGciOiJSUzI1NiIs..."
}

Response: 200 OK
{
  "access_token": "eyJhbGciOiJSUzI1NiIs...",
  "token_type": "Bearer",
  "expires_in": 900
}
```

## Common Headers

All authenticated requests must include:

```http
Authorization: Bearer <access_token>
Content-Type: application/json
Accept: application/json
X-Tenant-ID: 550e8400-e29b-41d4-a716-446655440002
X-Request-ID: unique-request-id
```

## Error Handling

### Error Response Format
```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Validation failed",
    "details": [
      {
        "field": "email",
        "message": "Email is required"
      }
    ],
    "trace_id": "550e8400-e29b-41d4-a716-446655440003"
  }
}
```

### Common Error Codes
| Code | HTTP Status | Description |
|------|------------|-------------|
| `UNAUTHORIZED` | 401 | Authentication required |
| `FORBIDDEN` | 403 | Insufficient permissions |
| `NOT_FOUND` | 404 | Resource not found |
| `VALIDATION_ERROR` | 400 | Request validation failed |
| `CONFLICT` | 409 | Resource already exists |
| `RATE_LIMITED` | 429 | Too many requests |
| `INTERNAL_ERROR` | 500 | Server error |

## Pagination

List endpoints support pagination:

```http
GET /users?page=1&limit=20&sort=-created_at

Response Headers:
X-Total-Count: 150
X-Page-Count: 8
Link: </users?page=2&limit=20>; rel="next",
      </users?page=8&limit=20>; rel="last"
```

## API Endpoints

### Authentication Endpoints

#### Login
```http
POST /auth/login

Request:
{
  "email": "user@example.com",
  "password": "SecurePassword123!",
  "tenant_slug": "maagi-demo"
}

Response: 200 OK
{
  "access_token": "string",
  "refresh_token": "string",
  "token_type": "Bearer",
  "expires_in": 900,
  "user": { /* user object */ }
}
```

#### Logout
```http
POST /auth/logout

Headers:
Authorization: Bearer <token>

Response: 204 No Content
```

#### Register (Self-Registration)
```http
POST /auth/register

Request:
{
  "email": "newuser@example.com",
  "password": "SecurePassword123!",
  "full_name": "Jane Doe",
  "phone": "+1234567890",
  "user_type": "property_owner",
  "tenant_slug": "maagi-demo"
}

Response: 201 Created
{
  "user": { /* user object */ },
  "message": "Please check your email to verify your account"
}
```

#### Verify Email
```http
POST /auth/verify-email

Request:
{
  "token": "verification-token-from-email"
}

Response: 200 OK
{
  "message": "Email verified successfully"
}
```

#### Forgot Password
```http
POST /auth/forgot-password

Request:
{
  "email": "user@example.com"
}

Response: 200 OK
{
  "message": "Password reset instructions sent to email"
}
```

#### Reset Password
```http
POST /auth/reset-password

Request:
{
  "token": "reset-token-from-email",
  "new_password": "NewSecurePassword123!"
}

Response: 200 OK
{
  "message": "Password reset successfully"
}
```

#### Get Current User
```http
GET /auth/me

Response: 200 OK
{
  "id": "550e8400-e29b-41d4-a716-446655440001",
  "email": "user@example.com",
  "full_name": "John Doe",
  "phone": "+1234567890",
  "status": "active",
  "roles": [
    {
      "id": "role-id",
      "name": "Property Manager",
      "slug": "property_manager"
    }
  ],
  "permissions": [
    "properties:create",
    "properties:read",
    "properties:update"
  ],
  "tenant": {
    "id": "tenant-id",
    "name": "MAAGI Demo Company",
    "slug": "maagi-demo"
  },
  "created_at": "2025-01-01T00:00:00Z",
  "updated_at": "2025-01-01T00:00:00Z"
}
```

### Users Endpoints

#### List Users
```http
GET /users?page=1&limit=20&status=active&role=property_manager

Response: 200 OK
{
  "data": [
    {
      "id": "user-id",
      "email": "user@example.com",
      "full_name": "John Doe",
      "status": "active",
      "roles": ["property_manager"],
      "department": "property_management",
      "created_at": "2025-01-01T00:00:00Z"
    }
  ],
  "meta": {
    "total": 150,
    "page": 1,
    "limit": 20,
    "pages": 8
  }
}
```

#### Create User
```http
POST /users

Request:
{
  "email": "newuser@example.com",
  "full_name": "Jane Doe",
  "phone": "+1234567890",
  "password": "TempPassword123!",
  "roles": ["leasing_agent"],
  "department_id": "dept-id",
  "send_welcome_email": true
}

Response: 201 Created
{
  "id": "new-user-id",
  "email": "newuser@example.com",
  "full_name": "Jane Doe",
  "status": "pending_verification",
  "roles": ["leasing_agent"],
  "created_at": "2025-01-01T00:00:00Z"
}
```

#### Get User
```http
GET /users/{id}

Response: 200 OK
{
  "id": "user-id",
  "email": "user@example.com",
  "full_name": "John Doe",
  "phone": "+1234567890",
  "status": "active",
  "roles": [
    {
      "id": "role-id",
      "name": "Property Manager",
      "slug": "property_manager",
      "assigned_at": "2025-01-01T00:00:00Z"
    }
  ],
  "department": {
    "id": "dept-id",
    "name": "Property Management",
    "slug": "property_management"
  },
  "metadata": {
    "employee_id": "EMP001",
    "hire_date": "2024-01-15"
  },
  "created_at": "2025-01-01T00:00:00Z",
  "updated_at": "2025-01-01T00:00:00Z",
  "last_login_at": "2025-01-10T00:00:00Z"
}
```

#### Update User
```http
PUT /users/{id}

Request:
{
  "full_name": "John Smith",
  "phone": "+9876543210",
  "department_id": "new-dept-id",
  "metadata": {
    "employee_id": "EMP001",
    "office_location": "Building A"
  }
}

Response: 200 OK
{ /* updated user object */ }
```

#### Delete User (Soft Delete)
```http
DELETE /users/{id}

Response: 204 No Content
```

#### Get User Roles
```http
GET /users/{id}/roles

Response: 200 OK
{
  "data": [
    {
      "id": "role-id",
      "name": "Property Manager",
      "slug": "property_manager",
      "category": "agency",
      "assigned_at": "2025-01-01T00:00:00Z",
      "assigned_by": "admin-user-id",
      "expires_at": null
    }
  ]
}
```

#### Assign Roles to User
```http
PUT /users/{id}/roles

Request:
{
  "roles": ["property_manager", "leasing_agent"],
  "reason": "Promotion to dual role"
}

Response: 200 OK
{
  "message": "Roles assigned successfully",
  "roles": [ /* assigned roles */ ]
}
```

#### Remove Role from User
```http
DELETE /users/{id}/roles/{roleId}

Response: 204 No Content
```

#### Get User Permissions
```http
GET /users/{id}/permissions

Response: 200 OK
{
  "data": [
    {
      "id": "perm-id",
      "slug": "properties:create",
      "resource": "properties",
      "action": "create",
      "inherited": false,
      "source": "property_manager"
    },
    {
      "id": "perm-id-2",
      "slug": "properties:read",
      "resource": "properties",
      "action": "read",
      "inherited": true,
      "source": "agency_staff"
    }
  ]
}
```

#### Activate User
```http
POST /users/{id}/activate

Response: 200 OK
{
  "message": "User activated successfully",
  "user": { /* user object */ }
}
```

#### Deactivate User
```http
POST /users/{id}/deactivate

Request:
{
  "reason": "Employee termination"
}

Response: 200 OK
{
  "message": "User deactivated successfully"
}
```

### Roles Endpoints

#### List Roles
```http
GET /roles?category=agency

Response: 200 OK
{
  "data": [
    {
      "id": "role-id",
      "name": "Property Manager",
      "slug": "property_manager",
      "category": "agency",
      "ui_profile": "agency_dashboard",
      "organization_level": 3,
      "parent_role_id": "operations-director-id",
      "department": "property_management",
      "user_count": 5,
      "is_system_role": false,
      "created_at": "2025-01-01T00:00:00Z"
    }
  ]
}
```

#### Create Role
```http
POST /roles

Request:
{
  "name": "Senior Property Manager",
  "slug": "senior_property_manager",
  "category": "agency",
  "ui_profile": "agency_dashboard",
  "parent_role_id": "operations-director-id",
  "department": "property_management",
  "permissions": [
    "properties:create",
    "properties:read",
    "properties:update",
    "properties:delete"
  ],
  "metadata": {
    "max_properties": 50,
    "can_approve_leases": true
  }
}

Response: 201 Created
{ /* created role object */ }
```

#### Get Role
```http
GET /roles/{id}

Response: 200 OK
{
  "id": "role-id",
  "name": "Property Manager",
  "slug": "property_manager",
  "category": "agency",
  "ui_profile": "agency_dashboard",
  "organization_level": 3,
  "parent_role": {
    "id": "parent-role-id",
    "name": "Operations Director",
    "slug": "operations_director"
  },
  "permissions": [
    {
      "id": "perm-id",
      "slug": "properties:create",
      "resource": "properties",
      "action": "create"
    }
  ],
  "child_roles": [
    {
      "id": "child-role-id",
      "name": "Assistant Property Manager",
      "slug": "assistant_property_manager"
    }
  ],
  "metadata": {
    "max_properties": 50
  },
  "created_at": "2025-01-01T00:00:00Z",
  "updated_at": "2025-01-01T00:00:00Z"
}
```

#### Update Role
```http
PUT /roles/{id}

Request:
{
  "name": "Senior Property Manager",
  "parent_role_id": "new-parent-id",
  "metadata": {
    "max_properties": 75
  }
}

Response: 200 OK
{ /* updated role object */ }
```

#### Delete Role
```http
DELETE /roles/{id}

Response: 204 No Content
```

#### Get Role Permissions
```http
GET /roles/{id}/permissions

Response: 200 OK
{
  "data": [
    {
      "id": "perm-id",
      "slug": "properties:create",
      "resource": "properties",
      "action": "create",
      "denied": false,
      "scope": {
        "type": "all"
      },
      "inherited": false
    }
  ]
}
```

#### Update Role Permissions
```http
PUT /roles/{id}/permissions

Request:
{
  "permissions": [
    {
      "permission_id": "perm-id-1",
      "denied": false,
      "scope": {
        "type": "department",
        "department_id": "dept-id"
      }
    },
    {
      "permission_id": "perm-id-2",
      "denied": true
    }
  ]
}

Response: 200 OK
{
  "message": "Permissions updated successfully"
}
```

#### Get Users with Role
```http
GET /roles/{id}/users

Response: 200 OK
{
  "data": [
    {
      "id": "user-id",
      "email": "user@example.com",
      "full_name": "John Doe",
      "assigned_at": "2025-01-01T00:00:00Z",
      "assigned_by": "admin-id"
    }
  ]
}
```

#### Get Role Templates
```http
GET /roles/templates

Response: 200 OK
{
  "data": [
    {
      "name": "Property Manager",
      "slug": "property_manager",
      "category": "agency",
      "description": "Manages properties and tenant relationships",
      "default_permissions": [
        "properties:*",
        "renters:*",
        "maintenance:create"
      ]
    }
  ]
}
```

#### Clone Role
```http
POST /roles/{id}/clone

Request:
{
  "name": "Junior Property Manager",
  "slug": "junior_property_manager",
  "modify_permissions": {
    "remove": ["properties:delete"],
    "add": ["reports:view"]
  }
}

Response: 201 Created
{ /* cloned role object */ }
```

### Permissions Endpoints

#### List Permissions
```http
GET /permissions?resource=properties

Response: 200 OK
{
  "data": [
    {
      "id": "perm-id",
      "name": "Create Property",
      "slug": "properties:create",
      "resource": "properties",
      "action": "create",
      "description": "Ability to create new properties",
      "created_at": "2025-01-01T00:00:00Z"
    }
  ]
}
```

#### Create Permission
```http
POST /permissions

Request:
{
  "name": "Export Reports",
  "slug": "reports:export",
  "resource": "reports",
  "action": "export",
  "description": "Ability to export reports to various formats",
  "conditions": {
    "format": ["pdf", "excel", "csv"]
  }
}

Response: 201 Created
{ /* created permission object */ }
```

#### Get Permission Resources
```http
GET /permissions/resources

Response: 200 OK
{
  "data": [
    "users",
    "roles",
    "properties",
    "renters",
    "applications",
    "payments",
    "maintenance",
    "reports"
  ]
}
```

#### Get Permission Actions
```http
GET /permissions/actions

Response: 200 OK
{
  "data": [
    "create",
    "read",
    "update",
    "delete",
    "approve",
    "export",
    "import"
  ]
}
```

### Property Owners Endpoints

#### Create Property Owner
```http
POST /property-owners

Request:
{
  "email": "owner@example.com",
  "full_name": "Property Owner Name",
  "phone": "+1234567890",
  "company_name": "Owner Properties LLC",
  "properties": ["property-id-1", "property-id-2"],
  "contract_terms": {
    "management_fee_percentage": 8,
    "contract_start": "2025-01-01",
    "contract_end": "2026-01-01"
  }
}

Response: 201 Created
{
  "id": "owner-id",
  "user_id": "user-id",
  "email": "owner@example.com",
  "full_name": "Property Owner Name",
  "properties": [ /* property objects */ ],
  "contract_status": "pending_signature",
  "created_at": "2025-01-01T00:00:00Z"
}
```

#### List Property Owners
```http
GET /property-owners?status=active

Response: 200 OK
{
  "data": [
    {
      "id": "owner-id",
      "full_name": "Property Owner Name",
      "email": "owner@example.com",
      "property_count": 5,
      "total_value": 2500000,
      "contract_status": "active",
      "managed_since": "2024-01-01"
    }
  ]
}
```

#### Get Property Owner
```http
GET /property-owners/{id}

Response: 200 OK
{
  "id": "owner-id",
  "user_id": "user-id",
  "email": "owner@example.com",
  "full_name": "Property Owner Name",
  "phone": "+1234567890",
  "company_name": "Owner Properties LLC",
  "properties": [
    {
      "id": "property-id",
      "address": "123 Main St",
      "type": "apartment",
      "units": 10,
      "assigned_at": "2025-01-01T00:00:00Z"
    }
  ],
  "contract": {
    "status": "active",
    "management_fee_percentage": 8,
    "start_date": "2025-01-01",
    "end_date": "2026-01-01"
  },
  "financial_summary": {
    "total_rent_collected": 50000,
    "total_expenses": 5000,
    "net_income": 45000,
    "outstanding_balance": 0
  },
  "created_at": "2025-01-01T00:00:00Z"
}
```

#### Update Property Owner
```http
PUT /property-owners/{id}

Request:
{
  "phone": "+9876543210",
  "company_name": "Updated Properties LLC",
  "contract_terms": {
    "management_fee_percentage": 7
  }
}

Response: 200 OK
{ /* updated owner object */ }
```

#### Delete Property Owner
```http
DELETE /property-owners/{id}

Request:
{
  "reason": "Contract terminated",
  "effective_date": "2025-12-31"
}

Response: 204 No Content
```

#### Assign Properties to Owner
```http
POST /property-owners/{id}/properties

Request:
{
  "property_ids": ["property-id-3", "property-id-4"],
  "effective_date": "2025-02-01"
}

Response: 200 OK
{
  "message": "Properties assigned successfully",
  "assigned": ["property-id-3", "property-id-4"]
}
```

#### Remove Property from Owner
```http
DELETE /property-owners/{id}/properties/{propertyId}

Request:
{
  "reason": "Property sold",
  "effective_date": "2025-03-01"
}

Response: 204 No Content
```

#### List Owner's Properties
```http
GET /property-owners/{id}/properties

Response: 200 OK
{
  "data": [
    {
      "id": "property-id",
      "address": "123 Main St",
      "type": "apartment",
      "units": 10,
      "occupancy_rate": 90,
      "monthly_revenue": 15000,
      "assigned_at": "2025-01-01T00:00:00Z"
    }
  ]
}
```

#### Send Owner Invitation
```http
POST /property-owners/{id}/invite

Request:
{
  "message": "Welcome to our property management platform",
  "include_setup_guide": true
}

Response: 200 OK
{
  "message": "Invitation sent successfully",
  "sent_at": "2025-01-01T00:00:00Z"
}
```

### Renters Endpoints

#### Create Renter Directly
```http
POST /renters

Request:
{
  "email": "renter@example.com",
  "full_name": "Renter Name",
  "phone": "+1234567890",
  "current_address": "456 Oak St",
  "employment": {
    "employer": "Tech Company",
    "position": "Software Engineer",
    "monthly_income": 5000
  },
  "emergency_contact": {
    "name": "Emergency Contact",
    "phone": "+9876543210",
    "relationship": "parent"
  }
}

Response: 201 Created
{
  "id": "renter-id",
  "user_id": "user-id",
  "email": "renter@example.com",
  "full_name": "Renter Name",
  "status": "active",
  "created_at": "2025-01-01T00:00:00Z"
}
```

#### List Renters
```http
GET /renters?status=active&property_id=property-id

Response: 200 OK
{
  "data": [
    {
      "id": "renter-id",
      "full_name": "Renter Name",
      "email": "renter@example.com",
      "phone": "+1234567890",
      "status": "active",
      "property_count": 1,
      "total_monthly_rent": 1500,
      "payment_status": "current",
      "lease_end_date": "2025-12-31"
    }
  ]
}
```

#### Get Renter
```http
GET /renters/{id}

Response: 200 OK
{
  "id": "renter-id",
  "user_id": "user-id",
  "email": "renter@example.com",
  "full_name": "Renter Name",
  "phone": "+1234567890",
  "status": "active",
  "properties": [
    {
      "property_id": "property-id",
      "address": "789 Pine St, Apt 4B",
      "lease_id": "lease-id",
      "rent_amount": 1500,
      "lease_start": "2025-01-01",
      "lease_end": "2025-12-31",
      "status": "active"
    }
  ],
  "payment_history": {
    "total_paid": 4500,
    "on_time_payments": 3,
    "late_payments": 0,
    "current_balance": 0
  },
  "maintenance_requests": {
    "total": 2,
    "open": 0,
    "completed": 2
  },
  "created_at": "2025-01-01T00:00:00Z"
}
```

#### Update Renter
```http
PUT /renters/{id}

Request:
{
  "phone": "+9876543210",
  "employment": {
    "employer": "New Company",
    "position": "Senior Engineer",
    "monthly_income": 6000
  }
}

Response: 200 OK
{ /* updated renter object */ }
```

#### Deactivate Renter
```http
DELETE /renters/{id}

Request:
{
  "reason": "Lease terminated",
  "effective_date": "2025-06-30"
}

Response: 204 No Content
```

#### List Renter's Properties
```http
GET /renters/{id}/properties

Response: 200 OK
{
  "data": [
    {
      "property_id": "property-id",
      "address": "789 Pine St, Apt 4B",
      "type": "apartment",
      "lease_id": "lease-id",
      "rent_amount": 1500,
      "payment_schedule": "monthly",
      "lease_start": "2025-01-01",
      "lease_end": "2025-12-31",
      "status": "active",
      "next_payment_due": "2025-02-01"
    }
  ]
}
```

#### Assign Property to Renter
```http
POST /renters/{id}/properties

Request:
{
  "property_id": "property-id",
  "lease_terms": {
    "start_date": "2025-01-01",
    "end_date": "2025-12-31",
    "rent_amount": 1500,
    "payment_schedule": "monthly",
    "security_deposit": 1500,
    "pet_deposit": 500
  }
}

Response: 201 Created
{
  "lease_id": "new-lease-id",
  "property_id": "property-id",
  "status": "pending_signature",
  "message": "Property assigned successfully"
}
```

#### Remove Property from Renter
```http
DELETE /renters/{id}/properties/{propertyId}

Request:
{
  "reason": "lease_termination",
  "termination_date": "2025-06-30",
  "final_inspection_date": "2025-06-29"
}

Response: 204 No Content
```

#### Get Renter Dashboard
```http
GET /renters/{id}/dashboard

Response: 200 OK
{
  "user_id": "renter-id",
  "properties": [
    {
      "property_id": "property-id",
      "address": "789 Pine St, Apt 4B",
      "rent_amount": 1500,
      "next_payment_due": "2025-02-01",
      "lease_end": "2025-12-31"
    }
  ],
  "total_monthly_rent": 1500,
  "upcoming_payments": [
    {
      "property_id": "property-id",
      "amount": 1500,
      "due_date": "2025-02-01",
      "status": "pending"
    }
  ],
  "maintenance_requests": [
    {
      "id": "request-id",
      "property_id": "property-id",
      "issue": "Leaking faucet",
      "status": "in_progress",
      "created_at": "2025-01-15T00:00:00Z"
    }
  ],
  "documents": [
    {
      "id": "doc-id",
      "name": "Lease Agreement",
      "type": "lease",
      "property_id": "property-id",
      "uploaded_at": "2025-01-01T00:00:00Z"
    }
  ],
  "notifications": [
    {
      "id": "notif-id",
      "type": "payment_reminder",
      "message": "Rent payment due in 3 days",
      "created_at": "2025-01-29T00:00:00Z"
    }
  ]
}
```

#### Find or Create Renter
```http
POST /renters/find-or-create

Request:
{
  "email": "renter@example.com",
  "full_name": "Renter Name",
  "phone": "+1234567890"
}

Response: 200 OK
{
  "id": "renter-id",
  "email": "renter@example.com",
  "full_name": "Renter Name",
  "created": false,  // true if newly created
  "message": "Existing renter found"
}
```

### Applications Endpoints

#### Submit Rental Application
```http
POST /applications

Request:
{
  "property_id": "property-id",
  "applicant_info": {
    "full_name": "John Doe",
    "email": "john@example.com",
    "phone": "+1234567890",
    "current_address": "123 Current St",
    "desired_move_in": "2025-02-01"
  },
  "employment_info": {
    "employer": "Tech Corp",
    "position": "Engineer",
    "monthly_income": 5000,
    "employment_duration_months": 24
  },
  "references": [
    {
      "name": "Previous Landlord",
      "phone": "+9876543210",
      "relationship": "landlord"
    }
  ],
  "additional_occupants": [
    {
      "name": "Jane Doe",
      "relationship": "spouse"
    }
  ],
  "pets": [
    {
      "type": "dog",
      "breed": "Labrador",
      "weight": 30
    }
  ]
}

Response: 201 Created
{
  "id": "application-id",
  "property_id": "property-id",
  "status": "submitted",
  "submitted_at": "2025-01-01T00:00:00Z",
  "message": "Application submitted successfully"
}
```

#### List Applications
```http
GET /applications?status=under_review&property_id=property-id

Response: 200 OK
{
  "data": [
    {
      "id": "application-id",
      "property_id": "property-id",
      "property_address": "789 Pine St",
      "applicant_name": "John Doe",
      "applicant_email": "john@example.com",
      "status": "under_review",
      "submitted_at": "2025-01-01T00:00:00Z",
      "screening_status": "in_progress"
    }
  ]
}
```

#### Get Application
```http
GET /applications/{id}

Response: 200 OK
{
  "id": "application-id",
  "tenant_id": "tenant-id",
  "property_id": "property-id",
  "applicant_info": { /* full applicant details */ },
  "employment_info": { /* employment details */ },
  "references": [ /* references */ ],
  "status": "under_review",
  "screening_results": {
    "credit_score": 720,
    "background_check": "clear",
    "income_verification": true,
    "references": "positive"
  },
  "reviewed_by": "manager-id",
  "submitted_at": "2025-01-01T00:00:00Z",
  "reviewed_at": "2025-01-02T00:00:00Z"
}
```

#### Update Application Status
```http
PUT /applications/{id}

Request:
{
  "status": "under_review",
  "notes": "Starting background check"
}

Response: 200 OK
{
  "id": "application-id",
  "status": "under_review",
  "updated_at": "2025-01-02T00:00:00Z"
}
```

#### Approve Application
```http
POST /applications/{id}/approve

Request:
{
  "lease_terms": {
    "start_date": "2025-02-01",
    "end_date": "2026-01-31",
    "rent_amount": 1500,
    "security_deposit": 1500
  },
  "notes": "Excellent application, approved for immediate move-in"
}

Response: 200 OK
{
  "application_id": "application-id",
  "status": "approved",
  "user_created": true,
  "user_id": "new-user-id",
  "lease_id": "new-lease-id",
  "message": "Application approved and renter account created"
}
```

#### Reject Application
```http
POST /applications/{id}/reject

Request:
{
  "reason": "insufficient_income",
  "notes": "Income does not meet 3x rent requirement"
}

Response: 200 OK
{
  "application_id": "application-id",
  "status": "rejected",
  "message": "Application rejected"
}
```

#### Run Screening
```http
POST /applications/{id}/screen

Request:
{
  "checks": ["credit", "background", "references"],
  "consent_received": true
}

Response: 200 OK
{
  "application_id": "application-id",
  "screening_status": "in_progress",
  "estimated_completion": "2025-01-03T00:00:00Z",
  "message": "Screening initiated"
}
```

### Departments Endpoints

#### List Departments
```http
GET /departments

Response: 200 OK
{
  "data": [
    {
      "id": "dept-id",
      "name": "Property Management",
      "slug": "property_management",
      "manager_role_id": "role-id",
      "employee_count": 15,
      "created_at": "2025-01-01T00:00:00Z"
    }
  ]
}
```

#### Create Department
```http
POST /departments

Request:
{
  "name": "Legal Department",
  "slug": "legal",
  "description": "Handles legal matters and compliance",
  "manager_role_id": "legal-manager-role-id",
  "settings": {
    "approval_required": true,
    "max_budget": 50000
  }
}

Response: 201 Created
{ /* created department object */ }
```

#### Get Department
```http
GET /departments/{id}

Response: 200 OK
{
  "id": "dept-id",
  "tenant_id": "tenant-id",
  "name": "Property Management",
  "slug": "property_management",
  "description": "Manages properties and tenant relationships",
  "manager_role": {
    "id": "role-id",
    "name": "Property Management Director"
  },
  "settings": {
    "approval_required": false
  },
  "employee_count": 15,
  "roles": [
    {
      "id": "role-id",
      "name": "Property Manager",
      "user_count": 5
    }
  ],
  "created_at": "2025-01-01T00:00:00Z"
}
```

#### Update Department
```http
PUT /departments/{id}

Request:
{
  "name": "Property & Facility Management",
  "manager_role_id": "new-manager-role-id",
  "settings": {
    "approval_required": true
  }
}

Response: 200 OK
{ /* updated department object */ }
```

#### Delete Department
```http
DELETE /departments/{id}

Response: 204 No Content
```

## Renter Self-Service Endpoints

These endpoints are for authenticated renters to manage their own data.

#### My Dashboard
```http
GET /my/dashboard

Response: 200 OK
{
  "properties": [ /* rented properties */ ],
  "total_monthly_rent": 1500,
  "upcoming_payments": [ /* payment list */ ],
  "maintenance_requests": [ /* request list */ ],
  "documents": [ /* document list */ ],
  "notifications": [ /* notification list */ ]
}
```

#### My Properties
```http
GET /my/properties

Response: 200 OK
{
  "data": [
    {
      "property_id": "property-id",
      "address": "789 Pine St, Apt 4B",
      "lease_id": "lease-id",
      "rent_amount": 1500,
      "lease_end": "2025-12-31",
      "next_payment_due": "2025-02-01"
    }
  ]
}
```

#### My Payments
```http
GET /my/payments

Response: 200 OK
{
  "data": [
    {
      "id": "payment-id",
      "property_id": "property-id",
      "amount": 1500,
      "due_date": "2025-01-01",
      "paid_date": "2025-01-01",
      "status": "paid",
      "payment_method": "bank_transfer"
    }
  ]
}
```

#### Make Payment
```http
POST /my/payments

Request:
{
  "property_id": "property-id",
  "amount": 1500,
  "payment_method": "credit_card",
  "card_token": "stripe-token"
}

Response: 201 Created
{
  "payment_id": "payment-id",
  "amount": 1500,
  "status": "processing",
  "receipt_url": "https://receipts.example.com/..."
}
```

#### My Maintenance Requests
```http
GET /my/maintenance

Response: 200 OK
{
  "data": [
    {
      "id": "request-id",
      "property_id": "property-id",
      "issue": "Leaking faucet",
      "priority": "medium",
      "status": "in_progress",
      "created_at": "2025-01-15T00:00:00Z",
      "scheduled_date": "2025-01-20"
    }
  ]
}
```

#### Submit Maintenance Request
```http
POST /my/maintenance

Request:
{
  "property_id": "property-id",
  "issue": "Broken window",
  "description": "Living room window won't close properly",
  "priority": "high",
  "preferred_date": "2025-01-25",
  "permission_to_enter": true
}

Response: 201 Created
{
  "request_id": "request-id",
  "status": "submitted",
  "message": "Maintenance request submitted successfully"
}
```

#### My Documents
```http
GET /my/documents

Response: 200 OK
{
  "data": [
    {
      "id": "doc-id",
      "name": "Lease Agreement",
      "type": "lease",
      "property_id": "property-id",
      "size": 245000,
      "uploaded_at": "2025-01-01T00:00:00Z",
      "download_url": "https://docs.example.com/..."
    }
  ]
}
```

#### Upload Document
```http
POST /my/documents

Request (multipart/form-data):
{
  "property_id": "property-id",
  "document_type": "income_proof",
  "file": <binary>
}

Response: 201 Created
{
  "document_id": "doc-id",
  "name": "income_proof.pdf",
  "size": 125000,
  "uploaded_at": "2025-01-20T00:00:00Z"
}
```

## Webhooks

The system can send webhooks for various events:

### Webhook Events
- `user.created`
- `user.updated`
- `user.deleted`
- `user.activated`
- `user.deactivated`
- `role.assigned`
- `role.removed`
- `application.submitted`
- `application.approved`
- `application.rejected`
- `renter.property_assigned`
- `renter.property_removed`
- `payment.received`
- `maintenance.requested`

### Webhook Payload Format
```json
{
  "event": "user.created",
  "timestamp": "2025-01-01T00:00:00Z",
  "tenant_id": "tenant-id",
  "data": {
    // Event-specific data
  },
  "metadata": {
    "triggered_by": "user-id",
    "ip_address": "192.168.1.1"
  }
}
```

## Rate Limiting

API endpoints are rate-limited to ensure fair usage:

| Endpoint Category | Limit | Window |
|------------------|-------|--------|
| Authentication | 5 requests | 15 minutes |
| User Management | 100 requests | 1 hour |
| Role Management | 50 requests | 1 hour |
| Applications | 20 requests | 1 hour |
| Payments | 10 requests | 1 hour |
| General API | 1000 requests | 1 hour |

Rate limit information is returned in response headers:
```
X-RateLimit-Limit: 1000
X-RateLimit-Remaining: 999
X-RateLimit-Reset: 1704067200
```

When rate limited, the API returns:
```http
429 Too Many Requests

{
  "error": {
    "code": "RATE_LIMITED",
    "message": "Rate limit exceeded",
    "retry_after": 3600
  }
}
```

---

**API Version**: 2.0  
**Last Updated**: 2025-09-10  
**Contact**: api-support@maagi.app