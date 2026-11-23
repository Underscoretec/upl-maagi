# Owner Module API Documentation

**Version:** 1.0  
**Base URL:** `/api/v1`  
**Authentication:** JWT Bearer Token Required  
**Content-Type:** `application/json`

## Overview

The Owner Module API provides comprehensive property owner management functionality for the MAAGI property management system. It supports both natural persons and legal entities, with complete tenant isolation and role-based access control.

## Table of Contents

1. [Authentication & Authorization](#authentication--authorization)
2. [Owner Management](#owner-management)
3. [Bank Account Management](#bank-account-management)
4. [Property Ownership Management](#property-ownership-management)
5. [Document Management](#document-management)
6. [Insurance Management](#insurance-management)
7. [Owner Portal (Self-Service)](#owner-portal-self-service)
8. [Utility Endpoints](#utility-endpoints)
9. [Data Models](#data-models)
10. [Error Responses](#error-responses)

---

## Authentication & Authorization

### JWT Token Structure
```json
{
  "sub": "user_id",
  "email": "user@example.com", 
  "tenant_id": "tenant_uuid",
  "owner_id": "owner_uuid",
  "roles": ["property_manager", "admin", "owner"],
  "permissions": ["owner:read", "owner:write", "financial:read"],
  "exp": 1234567890,
  "iat": 1234567890
}
```

### Authorization Levels
- **Admin**: Full access to all owners across tenant
- **Property Manager**: Full access to all owners within tenant
- **Owner**: Access only to their own data

### Headers Required
```
Authorization: Bearer <JWT_TOKEN>
Content-Type: application/json
```

---

## Owner Management

### Create Owner
Creates a new property owner (natural person or legal entity).

**Endpoint:** `POST /owners`  
**Authorization:** Admin, Property Manager  

**Request Body:**
```json
{
  "owner_type": "natural_person", // or "legal_entity"
  "first_name": "John", // Required for natural_person
  "last_name": "Doe", // Required for natural_person
  "company_name": "", // Required for legal_entity
  "manager_name": "", // Required for legal_entity
  "email": "john.doe@example.com", // Required, unique per tenant
  "phone": "+221776543210",
  "profession": "Engineer",
  "nationality": "Senegalese",
  "date_of_birth": "1985-06-15T00:00:00Z",
  "place_of_birth": "Dakar",
  "address_street": "123 Almadies Street",
  "address_city": "Dakar",
  "address_postal_code": "12000",
  "address_country": "Senegal",
  "tax_management_preference": "agency_managed", // or "self_managed"
  "default_commission_type": "percentage", // or "fixed"
  "default_commission_value": 10.0,
  "metadata": {
    "notes": "VIP client",
    "source": "referral"
  }
}
```

**Response:** `201 Created`
```json
{
  "success": true,
  "message": "Owner created successfully",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
    "owner_type": "natural_person",
    "first_name": "John",
    "last_name": "Doe",
    "email": "john.doe@example.com",
    "phone": "+221776543210",
    "profession": "Engineer",
    "nationality": "Senegalese",
    "date_of_birth": "1985-06-15T00:00:00Z",
    "place_of_birth": "Dakar",
    "address_street": "123 Almadies Street",
    "address_city": "Dakar",
    "address_postal_code": "12000",
    "address_country": "Senegal",
    "tax_management_preference": "agency_managed",
    "default_commission_type": "percentage",
    "default_commission_value": 10.0,
    "status": "active",
    "verification_status": "pending",
    "metadata": {
      "notes": "VIP client",
      "source": "referral"
    },
    "full_name": "John Doe",
    "display_name": "John Doe",
    "full_address": "123 Almadies Street, Dakar 12000, Senegal",
    "can_receive_payments": false,
    "created_at": "2024-08-24T16:30:00Z",
    "updated_at": "2024-08-24T16:30:00Z",
    "created_by": "550e8400-e29b-41d4-a716-446655440002",
    "updated_by": "550e8400-e29b-41d4-a716-446655440002"
  }
}
```

### Get Owner
Retrieves a specific owner by ID.

**Endpoint:** `GET /owners/{id}`  
**Authorization:** Admin, Property Manager, Owner (own data only)  

**Query Parameters:**
- `include` (optional): Comma-separated list of relations to include
  - Values: `bank_accounts`, `properties`, `documents`, `insurances`
  - Example: `?include=bank_accounts,properties`

**Response:** `200 OK`
```json
{
  "success": true,
  "message": "Owner retrieved successfully",
  "data": {
    // Same structure as Create Owner response
    "bank_accounts": [
      {
        "id": "550e8400-e29b-41d4-a716-446655440003",
        "account_name": "John Doe",
        "bank_name": "Banque Atlantique",
        "account_number": "0123456789",
        "iban": "SN08SN0100152000002345678901",
        "currency": "XOF",
        "is_primary": true,
        "status": "active",
        "verification_status": "verified",
        "created_at": "2024-08-24T16:35:00Z"
      }
    ]
  }
}
```

### Update Owner
Updates an existing owner's information.

**Endpoint:** `PUT /owners/{id}`  
**Authorization:** Admin, Property Manager, Owner (own data only)  

**Request Body:** (All fields optional)
```json
{
  "first_name": "John",
  "last_name": "Smith", // Updated name
  "phone": "+221776543211", // Updated phone
  "profession": "Senior Engineer",
  "address_street": "456 New Street",
  "tax_management_preference": "self_managed",
  "default_commission_value": 12.0,
  "status": "active", // Admin/PM only
  "verification_status": "verified", // Admin/PM only
  "metadata": {
    "notes": "Updated notes"
  }
}
```

**Response:** `200 OK`
```json
{
  "success": true,
  "message": "Owner updated successfully",
  "data": {
    // Updated owner object
  }
}
```

### List Owners
Retrieves a paginated list of owners with filtering and search.

**Endpoint:** `GET /owners`  
**Authorization:** Admin, Property Manager  

**Query Parameters:**
- `page` (default: 1): Page number
- `limit` (default: 20, max: 100): Items per page
- `search`: Search in name, email, company name
- `owner_type`: Filter by `natural_person` or `legal_entity`
- `status`: Filter by status (`active`, `inactive`, `suspended`)
- `verification_status`: Filter by verification status (`pending`, `verified`, `rejected`)
- `city`: Filter by city
- `country`: Filter by country
- `sort_by` (default: `created_at`): Sort field
- `sort_order` (default: `desc`): Sort order (`asc` or `desc`)

**Example:** `GET /owners?search=John&owner_type=natural_person&limit=10&sort_by=last_name&sort_order=asc`

**Response:** `200 OK`
```json
{
  "success": true,
  "message": "Owners retrieved successfully",
  "data": {
    "owners": [
      {
        // Owner objects
      }
    ],
    "total": 25,
    "page": 1,
    "limit": 10,
    "total_pages": 3,
    "has_next": true,
    "has_previous": false
  }
}
```

### Delete Owner
Soft deletes an owner (sets status to inactive).

**Endpoint:** `DELETE /owners/{id}`  
**Authorization:** Admin, Property Manager  

**Business Rules:**
- Cannot delete owner with active properties
- Sets status to 'inactive' instead of hard delete
- Maintains data integrity for historical records

**Response:** `204 No Content`

---

## Bank Account Management

### Create Bank Account
Adds a new bank account for an owner.

**Endpoint:** `POST /owners/{id}/bank-accounts`  
**Authorization:** Admin, Property Manager, Owner (own data only)  

**Request Body:**
```json
{
  "account_name": "John Doe",
  "bank_name": "Banque Atlantique",
  "account_number": "0123456789",
  "iban": "SN08SN0100152000002345678901",
  "swift_code": "ATLASNDX",
  "branch_code": "001",
  "account_type": "checking", // or "savings"
  "currency": "XOF",
  "is_primary": true,
  "metadata": {
    "branch_location": "Dakar Plateau"
  }
}
```

**Response:** `201 Created`
```json
{
  "success": true,
  "message": "Bank account created successfully",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440003",
    "owner_id": "550e8400-e29b-41d4-a716-446655440000",
    "account_name": "John Doe",
    "bank_name": "Banque Atlantique",
    "account_number": "0123456789",
    "iban": "SN08SN0100152000002345678901",
    "swift_code": "ATLASNDX",
    "branch_code": "001",
    "account_type": "checking",
    "currency": "XOF",
    "is_primary": true,
    "status": "active",
    "verification_status": "pending",
    "metadata": {
      "branch_location": "Dakar Plateau"
    },
    "created_at": "2024-08-24T16:35:00Z",
    "updated_at": "2024-08-24T16:35:00Z"
  }
}
```

### Get Bank Accounts
Retrieves all bank accounts for an owner.

**Endpoint:** `GET /owners/{id}/bank-accounts`  
**Authorization:** Admin, Property Manager, Owner (own data only)  

**Response:** `200 OK`
```json
{
  "success": true,
  "message": "Bank accounts retrieved successfully",
  "data": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440003",
      "account_name": "John Doe",
      "bank_name": "Banque Atlantique",
      "account_number": "0123456789",
      "is_primary": true,
      "status": "active",
      "verification_status": "verified",
      "created_at": "2024-08-24T16:35:00Z"
    }
  ]
}
```

### Set Primary Bank Account
Sets a specific bank account as the primary account for payments.

**Endpoint:** `PATCH /owners/{id}/bank-accounts/{accountId}/set-primary`  
**Authorization:** Admin, Property Manager, Owner (own data only)  

**Response:** `200 OK`
```json
{
  "success": true,
  "message": "Primary bank account set successfully"
}
```

### Update Bank Account
Updates an existing bank account.

**Endpoint:** `PUT /owners/{id}/bank-accounts/{accountId}`  
**Authorization:** Admin, Property Manager, Owner (own data only)  
**Status:** `501 Not Implemented` (TODO)

### Delete Bank Account
Soft deletes a bank account.

**Endpoint:** `DELETE /owners/{id}/bank-accounts/{accountId}`  
**Authorization:** Admin, Property Manager, Owner (own data only)  

**Response:** `204 No Content`

---

## Property Ownership Management

### Get Property Ownerships
Retrieves all properties owned by a specific owner.

**Endpoint:** `GET /owners/{id}/properties`  
**Authorization:** Admin, Property Manager, Owner (own data only)  

**Response:** `200 OK`
```json
{
  "success": true,
  "message": "Property ownerships retrieved successfully",
  "data": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440004",
      "property_id": "550e8400-e29b-41d4-a716-446655440005",
      "owner_id": "550e8400-e29b-41d4-a716-446655440000",
      "ownership_percentage": 100.0,
      "commission_type": "percentage",
      "commission_value": 10.0,
      "management_start_date": "2024-01-01T00:00:00Z",
      "management_end_date": null,
      "status": "active",
      "notes": "Main residence property",
      "created_at": "2024-08-24T16:40:00Z",
      "updated_at": "2024-08-24T16:40:00Z"
    }
  ]
}
```

### Create Property Ownership
Creates a new property-owner relationship.

**Endpoint:** `POST /owners/{id}/properties`  
**Authorization:** Admin, Property Manager  
**Status:** `501 Not Implemented` (TODO)

### Update Property Ownership
Updates property ownership details.

**Endpoint:** `PUT /owners/{id}/properties/{propertyId}`  
**Authorization:** Admin, Property Manager  
**Status:** `501 Not Implemented` (TODO)

### Delete Property Ownership
Removes property ownership relationship.

**Endpoint:** `DELETE /owners/{id}/properties/{propertyId}`  
**Authorization:** Admin, Property Manager  
**Status:** `501 Not Implemented` (TODO)

---

## Document Management

### Get Documents
Retrieves documents for an owner.

**Endpoint:** `GET /owners/{id}/documents`  
**Authorization:** Admin, Property Manager, Owner (own data only)  

**Query Parameters:**
- `type`: Filter by document type (`identity`, `contract`, `financial`, `insurance`, etc.)

**Response:** `200 OK`
```json
{
  "success": true,
  "message": "Documents retrieved successfully", 
  "data": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440006",
      "owner_id": "550e8400-e29b-41d4-a716-446655440000",
      "document_type": "identity",
      "document_category": "passport",
      "document_name": "John Doe - Passport.pdf",
      "file_path": "/documents/owners/550e8400-e29b-41d4-a716-446655440000/passport_001.pdf",
      "file_size": 1048576,
      "mime_type": "application/pdf",
      "is_verified": true,
      "verified_by": "550e8400-e29b-41d4-a716-446655440002",
      "verified_at": "2024-08-24T17:00:00Z",
      "expiry_date": "2029-06-15T00:00:00Z",
      "is_mandatory": true,
      "is_expired": false,
      "is_expiring": false,
      "needs_reminder": false,
      "days_until_expiry": 1825,
      "created_at": "2024-08-24T16:45:00Z",
      "updated_at": "2024-08-24T17:00:00Z"
    }
  ]
}
```

### Create Document
Uploads a new document for an owner.

**Endpoint:** `POST /owners/{id}/documents`  
**Authorization:** Admin, Property Manager, Owner (own data only)  
**Status:** `501 Not Implemented` (TODO)
**Content-Type:** `multipart/form-data`

### Update Document
Updates document metadata.

**Endpoint:** `PUT /owners/{id}/documents/{documentId}`  
**Authorization:** Admin, Property Manager, Owner (own data only)  
**Status:** `501 Not Implemented` (TODO)

### Delete Document  
Deletes a document.

**Endpoint:** `DELETE /owners/{id}/documents/{documentId}`  
**Authorization:** Admin, Property Manager, Owner (own data only)  
**Status:** `501 Not Implemented` (TODO)

---

## Insurance Management

### Get Insurances
Retrieves insurance policies for an owner.

**Endpoint:** `GET /owners/{id}/insurances`  
**Authorization:** Admin, Property Manager, Owner (own data only)  
**Status:** `501 Not Implemented` (TODO)

### Create Insurance
Creates a new insurance policy record.

**Endpoint:** `POST /owners/{id}/insurances`  
**Authorization:** Admin, Property Manager  
**Status:** `501 Not Implemented` (TODO)

### Update Insurance
Updates an existing insurance policy.

**Endpoint:** `PUT /owners/{id}/insurances/{insuranceId}`  
**Authorization:** Admin, Property Manager  
**Status:** `501 Not Implemented` (TODO)

### Delete Insurance
Removes an insurance policy record.

**Endpoint:** `DELETE /owners/{id}/insurances/{insuranceId}`  
**Authorization:** Admin, Property Manager  
**Status:** `501 Not Implemented` (TODO)

---

## Owner Portal (Self-Service)

All owner portal endpoints are restricted to the authenticated owner accessing their own data.

### Get Owner Profile
Retrieves the authenticated owner's profile.

**Endpoint:** `GET /owner-portal/profile`  
**Authorization:** Owner  
**Status:** `501 Not Implemented` (TODO)

### Update Owner Profile
Updates the authenticated owner's profile.

**Endpoint:** `PUT /owner-portal/profile`  
**Authorization:** Owner  
**Status:** `501 Not Implemented` (TODO)

### Get Owner Bank Accounts
Retrieves the authenticated owner's bank accounts.

**Endpoint:** `GET /owner-portal/bank-accounts`  
**Authorization:** Owner  
**Status:** `501 Not Implemented` (TODO)

### Create Owner Bank Account
Creates a new bank account for the authenticated owner.

**Endpoint:** `POST /owner-portal/bank-accounts`  
**Authorization:** Owner  
**Status:** `501 Not Implemented` (TODO)

### Get Owner Properties
Retrieves properties owned by the authenticated owner.

**Endpoint:** `GET /owner-portal/properties`  
**Authorization:** Owner  
**Status:** `501 Not Implemented` (TODO)

### Get Owner Documents
Retrieves documents for the authenticated owner.

**Endpoint:** `GET /owner-portal/documents`  
**Authorization:** Owner  
**Status:** `501 Not Implemented` (TODO)

### Get Owner Statements
Retrieves financial statements for the authenticated owner.

**Endpoint:** `GET /owner-portal/statements`  
**Authorization:** Owner  
**Status:** `501 Not Implemented` (TODO)

### Get Owner Dashboard
Retrieves dashboard data for the authenticated owner.

**Endpoint:** `GET /owner-portal/dashboard`  
**Authorization:** Owner  
**Status:** `501 Not Implemented` (TODO)

---

## Utility Endpoints

### Get Expiring Documents
Retrieves documents expiring within a specified number of days.

**Endpoint:** `GET /owners/expiring-documents`  
**Authorization:** Admin, Property Manager  
**Status:** `501 Not Implemented` (TODO)

**Query Parameters:**
- `days` (default: 30): Number of days to look ahead

### Get Expiring Insurances
Retrieves insurance policies expiring within a specified number of days.

**Endpoint:** `GET /owners/expiring-insurances`  
**Authorization:** Admin, Property Manager  
**Status:** `501 Not Implemented` (TODO)

**Query Parameters:**
- `days` (default: 30): Number of days to look ahead

### Validate Owner Setup
Validates if an owner is properly set up to receive payments.

**Endpoint:** `GET /owners/validate-setup/{id}`  
**Authorization:** Admin, Property Manager  
**Status:** `501 Not Implemented` (TODO)

### Get Owners by Property
Retrieves all owners for a specific property.

**Endpoint:** `GET /properties/{propertyId}/owners`  
**Authorization:** Admin, Property Manager  
**Status:** `501 Not Implemented` (TODO)

---

## Data Models

### Owner Type Enum
```
natural_person | legal_entity
```

### Tax Management Preference Enum
```
self_managed | agency_managed
```

### Commission Type Enum
```
percentage | fixed
```

### Status Enum
```
active | inactive | suspended
```

### Verification Status Enum
```
pending | verified | rejected
```

### Account Type Enum
```
checking | savings
```

### Owner Model
```json
{
  "id": "uuid",
  "tenant_id": "uuid",
  "owner_type": "OwnerType",
  "first_name": "string?",
  "last_name": "string?", 
  "company_name": "string?",
  "manager_name": "string?",
  "email": "string",
  "phone": "string?",
  "profession": "string?",
  "nationality": "string?",
  "date_of_birth": "datetime?",
  "place_of_birth": "string?",
  "address_street": "string?",
  "address_city": "string?",
  "address_postal_code": "string?",
  "address_country": "string?",
  "tax_management_preference": "TaxManagementPreference",
  "default_commission_type": "CommissionType",
  "default_commission_value": "number",
  "status": "Status",
  "verification_status": "VerificationStatus",
  "metadata": "object?",
  "full_name": "string",
  "display_name": "string", 
  "full_address": "string",
  "can_receive_payments": "boolean",
  "created_at": "datetime",
  "updated_at": "datetime",
  "created_by": "uuid?",
  "updated_by": "uuid?"
}
```

### Bank Account Model
```json
{
  "id": "uuid",
  "owner_id": "uuid",
  "account_name": "string",
  "bank_name": "string",
  "account_number": "string",
  "iban": "string?",
  "swift_code": "string?",
  "branch_code": "string?",
  "account_type": "AccountType",
  "currency": "string",
  "is_primary": "boolean",
  "status": "Status",
  "verification_status": "VerificationStatus",
  "verified_at": "datetime?",
  "verified_by": "uuid?",
  "metadata": "object?",
  "created_at": "datetime",
  "updated_at": "datetime"
}
```

---

## Error Responses

### Standard Error Format
```json
{
  "error": "HTTP Status Text",
  "message": "Human readable error message",
  "details": "Detailed error information or validation errors",
  "code": "ERROR_CODE"
}
```

### Common Error Codes

**400 Bad Request**
```json
{
  "error": "Bad Request",
  "message": "Invalid request body",
  "details": "JSON decode error: unexpected end of JSON input"
}
```

**401 Unauthorized**
```json
{
  "error": "Unauthorized", 
  "message": "Invalid or missing authentication token"
}
```

**403 Forbidden**
```json
{
  "error": "Forbidden",
  "message": "Access denied"
}
```

**404 Not Found**
```json
{
  "error": "Not Found",
  "message": "Owner not found"
}
```

**409 Conflict**
```json
{
  "error": "Conflict",
  "message": "Owner with this email already exists"
}
```

**422 Validation Error**
```json
{
  "error": "Validation Failed",
  "message": "Request validation failed",
  "details": [
    "Key: 'CreateOwnerRequest.Email' Error:Field validation for 'Email' failed on the 'email' tag",
    "Key: 'CreateOwnerRequest.OwnerType' Error:Field validation for 'OwnerType' failed on the 'oneof' tag"
  ],
  "code": "VALIDATION_ERROR"
}
```

**500 Internal Server Error**
```json
{
  "error": "Internal Server Error",
  "message": "An internal error occurred",
  "details": "Database connection failed"
}
```

**501 Not Implemented**
```json
{
  "error": "Not Implemented",
  "message": "Not implemented yet"
}
```

---

## Rate Limits

- **Standard endpoints**: 100 requests per minute per user
- **List endpoints**: 50 requests per minute per user  
- **File upload endpoints**: 10 requests per minute per user
- **Tenant-wide limits**: 1000 requests per hour per tenant

## Changelog

### Version 1.0 (August 2024)
- Initial Owner Module API implementation
- Core CRUD operations for owners
- Bank account management
- Property ownership relationships
- Document management structure
- JWT authentication and tenant isolation
- Comprehensive test coverage

---

**Generated:** August 24, 2024  
**Last Updated:** August 24, 2024  
**Status:** Production Ready (Core Features), Development (Extended Features)