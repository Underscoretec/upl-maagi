# Tax Module API Documentation

The Tax Module provides comprehensive tax management capabilities for property tax obligations across multiple West African countries. This document describes all available API endpoints, request/response formats, and usage examples.

## Table of Contents

- [Overview](#overview)
- [Authentication](#authentication)
- [Common Data Types](#common-data-types)
- [Tax Account Management](#tax-account-management)
- [Tax Payment Processing](#tax-payment-processing)
- [Tax Declaration Management](#tax-declaration-management)
- [Tax Compliance and Reporting](#tax-compliance-and-reporting)
- [Error Handling](#error-handling)
- [Examples](#examples)

## Overview

The Tax Module API is organized into four main resource groups:

1. **Tax Accounts**: Manage property tax accounts and assessments
2. **Tax Payments**: Process payments and manage installments
3. **Tax Declarations**: Handle tax declarations and amendments
4. **Tax Compliance**: Track compliance and generate reports

### Base URL
```
/api/v1/tax
```

### Supported Countries
- **SN** (Senegal): Quarterly payments, XOF currency
- **GH** (Ghana): Annual payments, GHS currency
- **NG** (Nigeria): Annual payments, NGN currency
- **SL** (Sierra Leone): Annual payments, SLE currency
- **LR** (Liberia): Annual payments, LRD currency

## Authentication

All endpoints require valid JWT authentication. Include the token in the Authorization header:

```http
Authorization: Bearer <your-jwt-token>
```

## Common Data Types

### Money
```json
{
  "amount": 25000,
  "currency": "XOF"
}
```

### Error Response
```json
{
  "error": "validation_error",
  "message": "Invalid tax account ID format",
  "details": {
    "field": "tax_account_id",
    "code": "INVALID_UUID"
  }
}
```

### Success Response
```json
{
  "success": true,
  "message": "Operation completed successfully"
}
```

## Tax Account Management

### Create Tax Account

Create a new tax account for a property.

**Endpoint:** `POST /api/v1/tax/accounts`

**Request Body:**
```json
{
  "property_id": "123e4567-e89b-12d3-a456-426614174000",
  "owner_id": "123e4567-e89b-12d3-a456-426614174001", 
  "tax_identifier": "SN-2024-PROP-001",
  "country": "SN",
  "payment_schedule": "quarterly",
  "assessed_value": {
    "amount": 500000000,
    "currency": "XOF"
  },
  "yearly_tax": {
    "amount": 10000000,
    "currency": "XOF"
  },
  "tax_year": 2024
}
```

**Response:** `201 Created`
```json
{
  "id": "123e4567-e89b-12d3-a456-426614174002",
  "property_id": "123e4567-e89b-12d3-a456-426614174000",
  "owner_id": "123e4567-e89b-12d3-a456-426614174001",
  "tax_identifier": "SN-2024-PROP-001",
  "country": "SN",
  "payment_schedule": "quarterly",
  "legal_system": "civil_law",
  "status": "active",
  "assessed_value": {
    "amount": 500000000,
    "currency": "XOF"
  },
  "yearly_tax": {
    "amount": 10000000,
    "currency": "XOF"
  },
  "tax_year": 2024,
  "compliance_score": 0.0,
  "created_at": "2024-08-13T12:00:00Z",
  "updated_at": "2024-08-13T12:00:00Z"
}
```

### Get Tax Account

Retrieve details of a specific tax account.

**Endpoint:** `GET /api/v1/tax/accounts/{id}`

**Response:** `200 OK`
```json
{
  "id": "123e4567-e89b-12d3-a456-426614174002",
  "property_id": "123e4567-e89b-12d3-a456-426614174000",
  "owner_id": "123e4567-e89b-12d3-a456-426614174001",
  "tax_identifier": "SN-2024-PROP-001",
  "country": "SN",
  "payment_schedule": "quarterly",
  "legal_system": "civil_law",
  "status": "active",
  "assessed_value": {
    "amount": 500000000,
    "currency": "XOF"
  },
  "yearly_tax": {
    "amount": 10000000,
    "currency": "XOF"
  },
  "tax_year": 2024,
  "compliance_score": 85.5,
  "last_compliance_check": "2024-08-13T11:30:00Z",
  "created_at": "2024-08-13T12:00:00Z",
  "updated_at": "2024-08-13T12:00:00Z"
}
```

### Update Tax Assessment

Update the assessed value and yearly tax for an account.

**Endpoint:** `PUT /api/v1/tax/accounts/{id}/assessment`

**Request Body:**
```json
{
  "assessed_value": {
    "amount": 600000000,
    "currency": "XOF"
  },
  "yearly_tax": {
    "amount": 12000000,
    "currency": "XOF"
  },
  "assessment_date": "2024-08-13T10:00:00Z",
  "assessment_reason": "Property improvement and market revaluation"
}
```

**Response:** `200 OK`
```json
{
  "id": "123e4567-e89b-12d3-a456-426614174002",
  "assessed_value": {
    "amount": 600000000,
    "currency": "XOF"
  },
  "yearly_tax": {
    "amount": 12000000,
    "currency": "XOF"
  },
  "last_assessment_date": "2024-08-13T10:00:00Z",
  "assessment_reason": "Property improvement and market revaluation",
  "updated_at": "2024-08-13T12:30:00Z"
}
```

### Suspend Tax Account

Suspend a tax account (prevents new payments and declarations).

**Endpoint:** `POST /api/v1/tax/accounts/{id}/suspend`

**Request Body:**
```json
{
  "reason": "Property ownership dispute pending resolution",
  "suspend_until": "2024-12-31T23:59:59Z"
}
```

**Response:** `200 OK`
```json
{
  "success": true,
  "message": "Tax account suspended successfully",
  "status": "suspended",
  "suspended_until": "2024-12-31T23:59:59Z"
}
```

### Reactivate Tax Account

Reactivate a suspended tax account.

**Endpoint:** `POST /api/v1/tax/accounts/{id}/reactivate`

**Response:** `200 OK`
```json
{
  "success": true,
  "message": "Tax account reactivated successfully",
  "status": "active"
}
```

### List Tax Accounts by Owner

Get all tax accounts for a specific owner.

**Endpoint:** `GET /api/v1/tax/owners/{owner_id}/accounts`

**Query Parameters:**
- `country` (optional): Filter by country code
- `status` (optional): Filter by account status
- `tax_year` (optional): Filter by tax year
- `page` (optional): Page number (default: 1)
- `page_size` (optional): Items per page (default: 20)

**Response:** `200 OK`
```json
{
  "accounts": [
    {
      "id": "123e4567-e89b-12d3-a456-426614174002",
      "property_id": "123e4567-e89b-12d3-a456-426614174000",
      "tax_identifier": "SN-2024-PROP-001",
      "country": "SN",
      "status": "active",
      "compliance_score": 85.5
    }
  ],
  "total": 1,
  "page": 1,
  "page_size": 20
}
```

## Tax Payment Processing

### Process Single Payment

Process a single tax payment.

**Endpoint:** `POST /api/v1/tax/payments`

**Request Body:**
```json
{
  "tax_account_id": "123e4567-e89b-12d3-a456-426614174002",
  "installment_id": "123e4567-e89b-12d3-a456-426614174003",
  "amount": 250.0,
  "payment_method": "bank_transfer",
  "tax_year": 2024,
  "quarter": 1,
  "bank_reference": "BT2024001",
  "payment_date": "2024-08-13T14:30:00Z"
}
```

**Response:** `201 Created`
```json
{
  "id": "123e4567-e89b-12d3-a456-426614174004",
  "tax_account_id": "123e4567-e89b-12d3-a456-426614174002",
  "installment_id": "123e4567-e89b-12d3-a456-426614174003",
  "payment_reference": "PAY-20240813-12345678",
  "receipt_number": "RCP-20240813143000",
  "amount": {
    "amount": 25000,
    "currency": "XOF"
  },
  "payment_method": "bank_transfer",
  "payment_date": "2024-08-13T14:30:00Z",
  "status": "completed",
  "tax_year": 2024,
  "quarter": 1,
  "bank_reference": "BT2024001",
  "is_late": false,
  "days_late": 0,
  "penalty_applied": {
    "amount": 0,
    "currency": "XOF"
  },
  "created_at": "2024-08-13T14:30:00Z",
  "updated_at": "2024-08-13T14:30:00Z"
}
```

### Process Bulk Payments

Process multiple payments in a single request.

**Endpoint:** `POST /api/v1/tax/payments/bulk`

**Request Body:**
```json
{
  "payments": [
    {
      "tax_account_id": "123e4567-e89b-12d3-a456-426614174002",
      "installment_id": "123e4567-e89b-12d3-a456-426614174003",
      "amount": 250.0,
      "payment_method": "bank_transfer",
      "tax_year": 2024,
      "quarter": 1,
      "bank_reference": "BULK2024001"
    },
    {
      "tax_account_id": "123e4567-e89b-12d3-a456-426614174002",
      "installment_id": "123e4567-e89b-12d3-a456-426614174005",
      "amount": 250.0,
      "payment_method": "bank_transfer",
      "tax_year": 2024,
      "quarter": 2,
      "bank_reference": "BULK2024002"
    }
  ]
}
```

**Response:** `200 OK`
```json
{
  "successful": [
    {
      "id": "123e4567-e89b-12d3-a456-426614174006",
      "tax_account_id": "123e4567-e89b-12d3-a456-426614174002",
      "amount": {
        "amount": 25000,
        "currency": "XOF"
      },
      "status": "completed",
      "quarter": 1
    },
    {
      "id": "123e4567-e89b-12d3-a456-426614174007",
      "tax_account_id": "123e4567-e89b-12d3-a456-426614174002",
      "amount": {
        "amount": 25000,
        "currency": "XOF"
      },
      "status": "completed",
      "quarter": 2
    }
  ],
  "failed": [],
  "summary": {
    "total_requested": 2,
    "total_succeeded": 2,
    "total_failed": 0,
    "total_amount": {
      "amount": 50000,
      "currency": "XOF"
    }
  }
}
```

### Get Payment Details

Retrieve details of a specific payment.

**Endpoint:** `GET /api/v1/tax/payments/{id}`

**Response:** `200 OK`
```json
{
  "id": "123e4567-e89b-12d3-a456-426614174004",
  "tax_account_id": "123e4567-e89b-12d3-a456-426614174002",
  "installment_id": "123e4567-e89b-12d3-a456-426614174003",
  "payment_reference": "PAY-20240813-12345678",
  "receipt_number": "RCP-20240813143000",
  "amount": {
    "amount": 25000,
    "currency": "XOF"
  },
  "payment_method": "bank_transfer",
  "payment_date": "2024-08-13T14:30:00Z",
  "status": "completed",
  "tax_year": 2024,
  "quarter": 1,
  "bank_reference": "BT2024001",
  "is_late": false,
  "days_late": 0,
  "penalty_applied": {
    "amount": 0,
    "currency": "XOF"
  },
  "is_reconciled": true,
  "created_at": "2024-08-13T14:30:00Z",
  "updated_at": "2024-08-13T14:30:00Z"
}
```

### Reconcile Payment

Mark a payment as reconciled with bank records.

**Endpoint:** `POST /api/v1/tax/payments/{id}/reconcile`

**Request Body:**
```json
{
  "bank_reference": "RECONCILED-BT2024001"
}
```

**Response:** `200 OK`
```json
{
  "id": "123e4567-e89b-12d3-a456-426614174004",
  "bank_reference": "RECONCILED-BT2024001",
  "is_reconciled": true,
  "updated_at": "2024-08-13T15:00:00Z"
}
```

### List Payments by Account

Get all payments for a specific tax account.

**Endpoint:** `GET /api/v1/tax/accounts/{id}/payments`

**Query Parameters:**
- `tax_year` (optional): Filter by tax year
- `quarter` (optional): Filter by quarter
- `status` (optional): Filter by payment status
- `payment_method` (optional): Filter by payment method
- `page` (optional): Page number (default: 1)
- `page_size` (optional): Items per page (default: 20)

**Response:** `200 OK`
```json
{
  "payments": [
    {
      "id": "123e4567-e89b-12d3-a456-426614174004",
      "amount": {
        "amount": 25000,
        "currency": "XOF"
      },
      "payment_method": "bank_transfer",
      "payment_date": "2024-08-13T14:30:00Z",
      "status": "completed",
      "tax_year": 2024,
      "quarter": 1,
      "is_late": false
    }
  ],
  "total": 1,
  "page": 1,
  "page_size": 20
}
```

### Get Payment Summary

Get payment summary for a tax account and year.

**Endpoint:** `GET /api/v1/tax/accounts/{id}/payments/summary`

**Query Parameters:**
- `tax_year` (required): Tax year for summary

**Response:** `200 OK`
```json
{
  "tax_year": 2024,
  "total_payments": 4,
  "total_amount": {
    "amount": 100000,
    "currency": "XOF"
  },
  "penalty_amount": {
    "amount": 5000,
    "currency": "XOF"
  },
  "late_payments": 1,
  "late_payment_rate": 25.0,
  "payments_by_month": {
    "2024-03": {
      "amount": 25000,
      "currency": "XOF"
    },
    "2024-06": {
      "amount": 25000,
      "currency": "XOF"
    },
    "2024-09": {
      "amount": 25000,
      "currency": "XOF"
    },
    "2024-12": {
      "amount": 30000,
      "currency": "XOF"
    }
  }
}
```

## Tax Declaration Management

### Create Tax Declaration

Create a new tax declaration for a tax account.

**Endpoint:** `POST /api/v1/tax/declarations`

**Request Body:**
```json
{
  "tax_account_id": "123e4567-e89b-12d3-a456-426614174002",
  "tax_year": 2024,
  "declaration_type": "annual",
  "property_value": {
    "amount": 500000000,
    "currency": "XOF"
  },
  "assessed_value": {
    "amount": 500000000,
    "currency": "XOF"
  },
  "taxable_value": {
    "amount": 495000000,
    "currency": "XOF"
  },
  "calculated_tax": {
    "amount": 9900000,
    "currency": "XOF"
  },
  "previous_payments": {
    "amount": 2500000,
    "currency": "XOF"
  },
  "balance_due": {
    "amount": 7400000,
    "currency": "XOF"
  }
}
```

**Response:** `201 Created`
```json
{
  "id": "123e4567-e89b-12d3-a456-426614174008",
  "tax_account_id": "123e4567-e89b-12d3-a456-426614174002",
  "declaration_number": "DECL-SN-2024-001",
  "tax_year": 2024,
  "declaration_type": "annual",
  "property_value": {
    "amount": 500000000,
    "currency": "XOF"
  },
  "assessed_value": {
    "amount": 500000000,
    "currency": "XOF"
  },
  "taxable_value": {
    "amount": 495000000,
    "currency": "XOF"
  },
  "calculated_tax": {
    "amount": 9900000,
    "currency": "XOF"
  },
  "previous_payments": {
    "amount": 2500000,
    "currency": "XOF"
  },
  "balance_due": {
    "amount": 7400000,
    "currency": "XOF"
  },
  "status": "draft",
  "created_at": "2024-08-13T16:00:00Z",
  "updated_at": "2024-08-13T16:00:00Z"
}
```

### Submit Tax Declaration

Submit a draft declaration for review.

**Endpoint:** `POST /api/v1/tax/declarations/{id}/submit`

**Response:** `200 OK`
```json
{
  "id": "123e4567-e89b-12d3-a456-426614174008",
  "status": "submitted",
  "submitted_date": "2024-08-13T16:30:00Z",
  "updated_at": "2024-08-13T16:30:00Z"
}
```

### Validate Tax Declaration

Validate a submitted declaration (admin only).

**Endpoint:** `POST /api/v1/tax/declarations/{id}/validate`

**Request Body:**
```json
{
  "validation_notes": "Declaration reviewed and approved. All calculations verified."
}
```

**Response:** `200 OK`
```json
{
  "id": "123e4567-e89b-12d3-a456-426614174008",
  "status": "validated",
  "validated_date": "2024-08-13T17:00:00Z",
  "validation_notes": "Declaration reviewed and approved. All calculations verified.",
  "updated_at": "2024-08-13T17:00:00Z"
}
```

### Reject Tax Declaration

Reject a submitted declaration (admin only).

**Endpoint:** `POST /api/v1/tax/declarations/{id}/reject`

**Request Body:**
```json
{
  "rejection_reason": "Property valuation appears to be underestimated. Please provide additional documentation."
}
```

**Response:** `200 OK`
```json
{
  "id": "123e4567-e89b-12d3-a456-426614174008",
  "status": "rejected",
  "rejected_date": "2024-08-13T17:00:00Z",
  "rejection_reason": "Property valuation appears to be underestimated. Please provide additional documentation.",
  "updated_at": "2024-08-13T17:00:00Z"
}
```

### Create Declaration Amendment

Create an amendment to an existing declaration.

**Endpoint:** `POST /api/v1/tax/declarations/{id}/amendments`

**Request Body:**
```json
{
  "amendment_reason": "Correcting property valuation based on new appraisal",
  "property_value": {
    "amount": 520000000,
    "currency": "XOF"
  },
  "assessed_value": {
    "amount": 520000000,
    "currency": "XOF"
  },
  "taxable_value": {
    "amount": 515000000,
    "currency": "XOF"
  },
  "calculated_tax": {
    "amount": 10300000,
    "currency": "XOF"
  }
}
```

**Response:** `201 Created`
```json
{
  "id": "123e4567-e89b-12d3-a456-426614174009",
  "parent_declaration_id": "123e4567-e89b-12d3-a456-426614174008",
  "declaration_number": "AMEND-SN-2024-001",
  "declaration_type": "amendment",
  "amendment_reason": "Correcting property valuation based on new appraisal",
  "status": "draft",
  "created_at": "2024-08-13T18:00:00Z"
}
```

### List Declarations by Account

Get all declarations for a specific tax account.

**Endpoint:** `GET /api/v1/tax/accounts/{id}/declarations`

**Query Parameters:**
- `tax_year` (optional): Filter by tax year
- `declaration_type` (optional): Filter by declaration type
- `status` (optional): Filter by status
- `page` (optional): Page number (default: 1)
- `page_size` (optional): Items per page (default: 20)

**Response:** `200 OK`
```json
{
  "declarations": [
    {
      "id": "123e4567-e89b-12d3-a456-426614174008",
      "declaration_number": "DECL-SN-2024-001",
      "tax_year": 2024,
      "declaration_type": "annual",
      "status": "validated",
      "balance_due": {
        "amount": 7400000,
        "currency": "XOF"
      },
      "submitted_date": "2024-08-13T16:30:00Z",
      "validated_date": "2024-08-13T17:00:00Z"
    }
  ],
  "total": 1,
  "page": 1,
  "page_size": 20
}
```

## Tax Compliance and Reporting

### Assess Tax Compliance

Assess compliance for a specific tax account and year.

**Endpoint:** `POST /api/v1/tax/compliance/assess`

**Request Body:**
```json
{
  "tax_account_id": "123e4567-e89b-12d3-a456-426614174002",
  "tax_year": 2024
}
```

**Response:** `200 OK`
```json
{
  "tax_account_id": "123e4567-e89b-12d3-a456-426614174002",
  "tax_year": 2024,
  "compliance_score": 85.5,
  "compliance_status": "good",
  "is_compliant": true,
  
  "required_payments": 4,
  "completed_payments": 4,
  "missed_payments": 0,
  "payment_compliance_rate": 100.0,
  
  "required_declarations": 1,
  "submitted_declarations": 1,
  "validated_declarations": 1,
  "pending_declarations": 0,
  "declaration_compliance_rate": 100.0,
  
  "total_tax_due": {
    "amount": 9900000,
    "currency": "XOF"
  },
  "total_tax_paid": {
    "amount": 10000000,
    "currency": "XOF"
  },
  "outstanding_balance": {
    "amount": 0,
    "currency": "XOF"
  },
  "penalty_amount": {
    "amount": 100000,
    "currency": "XOF"
  },
  
  "last_payment_date": "2024-08-13T14:30:00Z",
  "next_payment_due": "2024-12-15T23:59:59Z",
  "assessment_date": "2024-08-13T17:30:00Z"
}
```

### Get Account Compliance

Get current compliance status for a tax account.

**Endpoint:** `GET /api/v1/tax/accounts/{id}/compliance`

**Query Parameters:**
- `tax_year` (optional): Specific tax year (default: current year)

**Response:** `200 OK`
```json
{
  "tax_account_id": "123e4567-e89b-12d3-a456-426614174002",
  "tax_year": 2024,
  "compliance_score": 85.5,
  "compliance_status": "good",
  "is_compliant": true,
  "last_assessment": "2024-08-13T17:30:00Z",
  "payment_compliance_rate": 100.0,
  "declaration_compliance_rate": 100.0
}
```

### List Compliance Assessments

Get compliance assessments for multiple accounts.

**Endpoint:** `GET /api/v1/tax/compliance`

**Query Parameters:**
- `tax_year` (optional): Filter by tax year
- `country` (optional): Filter by country
- `compliance_status` (optional): Filter by compliance status
- `is_compliant` (optional): Filter by compliance flag
- `page` (optional): Page number (default: 1)
- `page_size` (optional): Items per page (default: 20)

**Response:** `200 OK`
```json
{
  "assessments": [
    {
      "tax_account_id": "123e4567-e89b-12d3-a456-426614174002",
      "tax_identifier": "SN-2024-PROP-001",
      "compliance_score": 85.5,
      "compliance_status": "good",
      "is_compliant": true,
      "payment_compliance_rate": 100.0,
      "declaration_compliance_rate": 100.0,
      "last_assessment": "2024-08-13T17:30:00Z"
    }
  ],
  "total": 1,
  "page": 1,
  "page_size": 20
}
```

### Generate Compliance Report

Generate a comprehensive compliance report.

**Endpoint:** `POST /api/v1/tax/compliance/reports`

**Request Body:**
```json
{
  "tax_year": 2024,
  "country": "SN",
  "report_type": "summary"
}
```

**Response:** `201 Created`
```json
{
  "report_id": "RPT-20240813-001",
  "report_type": "summary",
  "tax_year": 2024,
  "country": "SN",
  "generated_by": "admin@example.com",
  "generated_at": "2024-08-13T18:00:00Z",
  
  "total_accounts": 150,
  "compliant_accounts": 127,
  "non_compliant_accounts": 23,
  "overall_compliance_rate": 84.7,
  
  "total_revenue": {
    "amount": 1500000000,
    "currency": "XOF"
  },
  "penalty_revenue": {
    "amount": 50000000,
    "currency": "XOF"
  },
  "outstanding_amount": {
    "amount": 200000000,
    "currency": "XOF"
  },
  
  "compliance_breakdown": {
    "excellent": 45,
    "good": 82, 
    "poor": 18,
    "critical": 5
  }
}
```

### Get Compliance Statistics

Get aggregate compliance statistics for a country and year.

**Endpoint:** `GET /api/v1/tax/compliance/stats`

**Query Parameters:**
- `tax_year` (required): Tax year for statistics
- `country` (optional): Country code filter

**Response:** `200 OK`
```json
{
  "tax_year": 2024,
  "country": "SN",
  "total_accounts": 150,
  "overall_compliance_rate": 84.7,
  "average_compliance_score": 78.3,
  "payment_compliance_rate": 89.2,
  "declaration_compliance_rate": 92.1,
  "last_updated": "2024-08-13T18:00:00Z"
}
```

### Recalculate Compliance

Trigger recalculation of compliance scores for all accounts.

**Endpoint:** `POST /api/v1/tax/compliance/recalculate`

**Query Parameters:**
- `tax_year` (optional): Specific tax year to recalculate
- `country` (optional): Specific country to recalculate

**Response:** `200 OK`
```json
{
  "success": true,
  "message": "Compliance recalculation completed successfully",
  "accounts_processed": 150,
  "execution_time": "45.2 seconds"
}
```

## Error Handling

The API uses standard HTTP status codes and returns structured error responses:

### HTTP Status Codes
- `200 OK`: Successful operation
- `201 Created`: Resource created successfully
- `400 Bad Request`: Invalid request data or validation error
- `401 Unauthorized`: Authentication required or invalid token
- `403 Forbidden`: Insufficient permissions
- `404 Not Found`: Resource not found
- `409 Conflict`: Resource conflict (e.g., duplicate tax identifier)
- `422 Unprocessable Entity`: Business rule violation
- `500 Internal Server Error`: Server error

### Error Response Format
```json
{
  "error": "validation_error",
  "message": "Invalid request data",
  "details": {
    "field": "tax_account_id",
    "code": "INVALID_UUID",
    "value": "invalid-id"
  },
  "timestamp": "2024-08-13T18:00:00Z",
  "request_id": "req-123456789"
}
```

### Common Error Codes
- `VALIDATION_ERROR`: Request validation failed
- `NOT_FOUND`: Resource not found
- `UNAUTHORIZED`: Authentication required
- `FORBIDDEN`: Insufficient permissions
- `DUPLICATE_RESOURCE`: Resource already exists
- `BUSINESS_RULE_VIOLATION`: Business rule validation failed
- `EXTERNAL_SERVICE_ERROR`: Integration service error

## Examples

### Complete Tax Account Lifecycle

1. **Create Tax Account**
```bash
curl -X POST /api/v1/tax/accounts \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "property_id": "prop-123",
    "owner_id": "owner-456",
    "tax_identifier": "SN-2024-PROP-001",
    "country": "SN",
    "payment_schedule": "quarterly",
    "assessed_value": {"amount": 500000000, "currency": "XOF"},
    "yearly_tax": {"amount": 10000000, "currency": "XOF"},
    "tax_year": 2024
  }'
```

2. **Process Quarterly Payment**
```bash
curl -X POST /api/v1/tax/payments \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "tax_account_id": "account-789",
    "amount": 250.0,
    "payment_method": "bank_transfer",
    "tax_year": 2024,
    "quarter": 1,
    "bank_reference": "BT2024Q1001"
  }'
```

3. **Submit Annual Declaration**
```bash
curl -X POST /api/v1/tax/declarations \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "tax_account_id": "account-789",
    "tax_year": 2024,
    "declaration_type": "annual",
    "property_value": {"amount": 500000000, "currency": "XOF"},
    "calculated_tax": {"amount": 9900000, "currency": "XOF"}
  }'
```

4. **Check Compliance Status**
```bash
curl -X GET "/api/v1/tax/accounts/account-789/compliance?tax_year=2024" \
  -H "Authorization: Bearer $TOKEN"
```

### Bulk Payment Processing

```bash
curl -X POST /api/v1/tax/payments/bulk \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "payments": [
      {
        "tax_account_id": "account-789",
        "amount": 250.0,
        "payment_method": "bank_transfer",
        "tax_year": 2024,
        "quarter": 1,
        "bank_reference": "BULK-Q1-001"
      },
      {
        "tax_account_id": "account-789", 
        "amount": 250.0,
        "payment_method": "bank_transfer",
        "tax_year": 2024,
        "quarter": 2,
        "bank_reference": "BULK-Q2-001"
      }
    ]
  }'
```

This comprehensive API documentation covers all the tax module endpoints with detailed request/response examples and usage patterns.