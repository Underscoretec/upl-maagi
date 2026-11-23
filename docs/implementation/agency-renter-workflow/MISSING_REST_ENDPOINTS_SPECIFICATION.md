# Missing REST API Endpoints - Detailed Specification

**Document Date**: October 31, 2025
**Analysis Type**: Gap Analysis - REST API Layer
**Total Missing Endpoints**: 28 endpoints across 4 categories

---

## Executive Summary

The Agency Renter Workflow currently has **zero REST API endpoints** exposed despite having complete domain layer implementation and partially implemented gRPC services. This document provides detailed specifications for the 28 missing REST endpoints required for full feature functionality.

All endpoints follow MAAGI's standard API conventions:
- **Base URL**: `http://localhost:8080/api/v1`
- **Authentication**: JWT Bearer token required
- **Response Format**: Standard `APIResponse` wrapper
- **Pagination**: Query parameters `page` and `limit`
- **Multi-tenancy**: Automatic tenant scoping via JWT

---

## Category 1: Prospect Management (10 Endpoints)

### 1.1 Create Prospect

**Endpoint**: `POST /api/v1/prospects`

**Purpose**: Create a new prospect record for potential renter

**Authentication**: Required (Agency Admin, Agency Manager, Property Manager)

**Request Body**:
```json
{
  "email": "john.doe@example.com",
  "first_name": "John",
  "last_name": "Doe",
  "phone_number": "+221771234567",
  "interested_property_ids": [
    "uuid-property-1",
    "uuid-property-2"
  ],
  "desired_move_date": "2025-12-01T00:00:00Z",
  "budget_range": {
    "min": {
      "amount": 150000,
      "currency": "XOF"
    },
    "max": {
      "amount": 300000,
      "currency": "XOF"
    },
    "currency": "XOF"
  },
  "source": "website",
  "source_details": {
    "campaign": "summer_2025",
    "landing_page": "/properties/dakar-apartments"
  },
  "referrer_id": "uuid-referrer" // Optional
}
```

**Response** (201 Created):
```json
{
  "success": true,
  "message": "Prospect created successfully",
  "data": {
    "prospect": {
      "id": "uuid-prospect",
      "email": "john.doe@example.com",
      "first_name": "John",
      "last_name": "Doe",
      "phone_number": "+221771234567",
      "status": "PROSPECT",
      "interested_property_ids": ["uuid-property-1", "uuid-property-2"],
      "desired_move_date": "2025-12-01T00:00:00Z",
      "budget_range": {...},
      "source": "website",
      "source_details": {...},
      "created_at": "2025-10-31T10:00:00Z",
      "created_by": "uuid-user",
      "tenant_id": "uuid-tenant"
    }
  }
}
```

**Error Responses**:
- `400 Bad Request`: Invalid email, missing required fields
- `409 Conflict`: Prospect with email already exists
- `401 Unauthorized`: No JWT token provided
- `403 Forbidden`: Insufficient permissions

**Handler Implementation**: `internal/modules/rental/presentation/handlers/prospect_handler.go`

**Service Method**: `ProspectService.CreateProspect(ctx, CreateProspectCommand)`

---

### 1.2 List Prospects

**Endpoint**: `GET /api/v1/prospects`

**Purpose**: List prospects with filtering and pagination

**Authentication**: Required

**Query Parameters**:
```
?page=1
&limit=20
&status=PROSPECT|APPLICANT|APPROVED|REJECTED|RENTER
&source=website|agent|referral|walk_in
&created_after=2025-10-01T00:00:00Z
&created_before=2025-10-31T23:59:59Z
&search=john.doe@example.com // Email or name search
```

**Response** (200 OK):
```json
{
  "success": true,
  "data": {
    "prospects": [
      {
        "id": "uuid-1",
        "email": "john.doe@example.com",
        "first_name": "John",
        "last_name": "Doe",
        "status": "PROSPECT",
        "phone_number": "+221771234567",
        "created_at": "2025-10-31T10:00:00Z",
        "source": "website"
      },
      // ... more prospects
    ],
    "pagination": {
      "page": 1,
      "limit": 20,
      "total": 150,
      "pages": 8
    }
  }
}
```

---

### 1.3 Get Prospect Details

**Endpoint**: `GET /api/v1/prospects/:id`

**Purpose**: Retrieve complete prospect information including related workflows

**Authentication**: Required

**Response** (200 OK):
```json
{
  "success": true,
  "data": {
    "prospect": {
      "id": "uuid-prospect",
      "email": "john.doe@example.com",
      "first_name": "John",
      "last_name": "Doe",
      "phone_number": "+221771234567",
      "status": "APPLICANT",
      "interested_property_ids": ["uuid-property-1"],
      "desired_move_date": "2025-12-01T00:00:00Z",
      "budget_range": {...},
      "source": "website",
      "source_details": {...},
      "application_data": {
        "submitted_at": "2025-10-31T11:00:00Z",
        "personal_info": {...},
        "employment_info": {...}
      },
      "created_at": "2025-10-31T10:00:00Z",
      "updated_at": "2025-10-31T11:00:00Z"
    },
    "active_workflows": [
      {
        "id": "uuid-workflow",
        "type": "AUTOMATED_BASIC",
        "status": "IN_PROGRESS",
        "progress_percentage": 60.0,
        "started_at": "2025-10-31T11:05:00Z"
      }
    ],
    "journey": {
      "current_status": "APPLICANT",
      "status_history": [
        {
          "status": "PROSPECT",
          "entered_at": "2025-10-31T10:00:00Z",
          "exited_at": "2025-10-31T11:00:00Z"
        },
        {
          "status": "APPLICANT",
          "entered_at": "2025-10-31T11:00:00Z"
        }
      ],
      "total_days_in_journey": 0,
      "milestones_completed": ["prospect_created", "application_submitted"],
      "pending_actions": ["complete_vetting", "approve_application"]
    }
  }
}
```

---

### 1.4 Update Prospect

**Endpoint**: `PUT /api/v1/prospects/:id`

**Purpose**: Update prospect information (non-status changes)

**Authentication**: Required

**Request Body**:
```json
{
  "phone_number": "+221771234999",
  "interested_property_ids": ["uuid-property-3"],
  "desired_move_date": "2026-01-01T00:00:00Z",
  "budget_range": {
    "min": {"amount": 200000, "currency": "XOF"},
    "max": {"amount": 350000, "currency": "XOF"},
    "currency": "XOF"
  }
}
```

**Response** (200 OK):
```json
{
  "success": true,
  "message": "Prospect updated successfully",
  "data": {
    "prospect": {
      "id": "uuid-prospect",
      // ... updated prospect data
    }
  }
}
```

---

### 1.5 Delete Prospect

**Endpoint**: `DELETE /api/v1/prospects/:id`

**Purpose**: Soft delete a prospect (GDPR compliance)

**Authentication**: Required (Agency Admin only)

**Response** (200 OK):
```json
{
  "success": true,
  "message": "Prospect deleted successfully"
}
```

---

### 1.6 Submit Application

**Endpoint**: `POST /api/v1/prospects/:id/submit-application`

**Purpose**: Transition prospect to applicant with application data

**Authentication**: Required

**Request Body**:
```json
{
  "personal_info": {
    "date_of_birth": "1990-05-15",
    "place_of_birth": "Dakar, Senegal",
    "nationality": "SN",
    "national_id": "1234567890123",
    "current_address": "123 Rue de la République, Dakar"
  },
  "employment_info": {
    "employer_name": "TechCorp Senegal",
    "job_title": "Software Engineer",
    "employment_type": "PERMANENT",
    "start_date": "2020-01-15",
    "monthly_income": {
      "amount": 750000,
      "currency": "XOF"
    },
    "employer_contact": "+221771112222"
  },
  "financial_info": {
    "bank_name": "CBAO",
    "account_number": "SN123456789",
    "has_other_debts": false,
    "credit_score": 720
  },
  "references": [
    {
      "type": "PREVIOUS_LANDLORD",
      "name": "Marie Diop",
      "phone_number": "+221771223344",
      "email": "marie.diop@example.com",
      "relationship_duration_months": 24
    },
    {
      "type": "EMPLOYER",
      "name": "Jean Sow",
      "phone_number": "+221771334455",
      "email": "jean.sow@techcorp.sn"
    }
  ],
  "documents": [
    {
      "type": "NATIONAL_ID",
      "file_url": "https://storage.maagi.com/docs/prospect-uuid/national-id.pdf"
    },
    {
      "type": "PROOF_OF_INCOME",
      "file_url": "https://storage.maagi.com/docs/prospect-uuid/payslip.pdf"
    }
  ],
  "consent_credit_check": true,
  "consent_background_check": true
}
```

**Response** (200 OK):
```json
{
  "success": true,
  "message": "Application submitted successfully",
  "data": {
    "prospect": {
      "id": "uuid-prospect",
      "status": "APPLICANT",
      "application_submitted_at": "2025-10-31T11:00:00Z"
    },
    "vetting_workflow_started": true,
    "vetting_workflow_id": "uuid-workflow",
    "estimated_completion": "2025-11-02T11:00:00Z"
  }
}
```

---

### 1.7 Approve Prospect

**Endpoint**: `POST /api/v1/prospects/:id/approve`

**Purpose**: Approve applicant after successful vetting

**Authentication**: Required (Agency Admin, Agency Manager only)

**Request Body**:
```json
{
  "approval_reason": "All verification checks passed. Credit score 720, stable employment, positive references.",
  "approval_notes": "Excellent candidate. Recommend for Property XYZ.",
  "approved_property_id": "uuid-property",
  "lease_start_date": "2025-12-01",
  "monthly_rent": {
    "amount": 250000,
    "currency": "XOF"
  }
}
```

**Response** (200 OK):
```json
{
  "success": true,
  "message": "Prospect approved successfully",
  "data": {
    "prospect": {
      "id": "uuid-prospect",
      "status": "APPROVED",
      "approved_at": "2025-10-31T14:00:00Z",
      "approved_by": "uuid-user"
    },
    "next_steps": [
      "create_renter_profile",
      "generate_activation_code",
      "send_approval_notification"
    ]
  }
}
```

---

### 1.8 Reject Prospect

**Endpoint**: `POST /api/v1/prospects/:id/reject`

**Purpose**: Reject applicant with documented reason

**Authentication**: Required (Agency Admin, Agency Manager only)

**Request Body**:
```json
{
  "rejection_reason": "INSUFFICIENT_INCOME",
  "rejection_details": "Monthly income does not meet 3x rent requirement. Income: 400,000 XOF, Required: 750,000 XOF.",
  "rejection_notes": "Recommend reapplying for lower-priced properties.",
  "send_notification": true
}
```

**Response** (200 OK):
```json
{
  "success": true,
  "message": "Prospect rejected",
  "data": {
    "prospect": {
      "id": "uuid-prospect",
      "status": "REJECTED",
      "rejected_at": "2025-10-31T14:00:00Z",
      "rejected_by": "uuid-user",
      "rejection_reason": "INSUFFICIENT_INCOME"
    }
  }
}
```

---

### 1.9 Get Prospect Journey

**Endpoint**: `GET /api/v1/prospects/:id/journey`

**Purpose**: Retrieve complete prospect lifecycle journey

**Authentication**: Required

**Response** (200 OK):
```json
{
  "success": true,
  "data": {
    "journey": {
      "prospect_id": "uuid-prospect",
      "current_status": "APPROVED",
      "status_history": [
        {
          "status": "PROSPECT",
          "entered_at": "2025-10-31T10:00:00Z",
          "exited_at": "2025-10-31T11:00:00Z",
          "duration_hours": 1
        },
        {
          "status": "APPLICANT",
          "entered_at": "2025-10-31T11:00:00Z",
          "exited_at": "2025-10-31T14:00:00Z",
          "duration_hours": 3
        },
        {
          "status": "APPROVED",
          "entered_at": "2025-10-31T14:00:00Z",
          "duration_hours": 0
        }
      ],
      "journey_started_at": "2025-10-31T10:00:00Z",
      "total_days_in_journey": 0,
      "days_in_each_status": {
        "PROSPECT": 0,
        "APPLICANT": 0,
        "APPROVED": 0
      },
      "milestones_completed": [
        "prospect_created",
        "application_submitted",
        "vetting_started",
        "vetting_completed",
        "approved"
      ],
      "pending_actions": [
        "create_renter_profile",
        "send_activation_code"
      ]
    },
    "events": [
      {
        "event_id": "uuid-event-1",
        "event_type": "ProspectCreated",
        "description": "Prospect registered via website",
        "occurred_at": "2025-10-31T10:00:00Z",
        "triggered_by": "uuid-user"
      },
      {
        "event_id": "uuid-event-2",
        "event_type": "ApplicationSubmitted",
        "description": "Application submitted with all required documents",
        "occurred_at": "2025-10-31T11:00:00Z",
        "triggered_by": "uuid-prospect"
      }
      // ... more events
    ]
  }
}
```

---

### 1.10 Get Prospect Statistics

**Endpoint**: `GET /api/v1/prospects/statistics`

**Purpose**: Get aggregate statistics for prospects

**Authentication**: Required

**Query Parameters**:
```
?start_date=2025-10-01T00:00:00Z
&end_date=2025-10-31T23:59:59Z
&group_by=status,source,month
```

**Response** (200 OK):
```json
{
  "success": true,
  "data": {
    "statistics": {
      "status_counts": {
        "PROSPECT": 45,
        "APPLICANT": 23,
        "APPROVED": 12,
        "REJECTED": 8,
        "RENTER": 7
      },
      "source_counts": {
        "website": 60,
        "agent": 20,
        "referral": 10,
        "walk_in": 5
      },
      "conversion_rate": 12.6, // (RENTER / TOTAL) * 100
      "average_time_to_conversion_days": 14.5,
      "trend_data": [
        {
          "timestamp": "2025-10-01T00:00:00Z",
          "value": 10,
          "label": "Week 1 - New Prospects"
        },
        {
          "timestamp": "2025-10-08T00:00:00Z",
          "value": 15,
          "label": "Week 2 - New Prospects"
        }
        // ... more trend data
      ]
    }
  }
}
```

---

## Category 2: Vetting Workflows (6 Endpoints)

### 2.1 Start Vetting

**Endpoint**: `POST /api/v1/vetting-workflows`

**Purpose**: Manually start vetting workflow for a prospect

**Authentication**: Required (Agency Admin, Agency Manager)

**Request Body**:
```json
{
  "prospect_id": "uuid-prospect",
  "workflow_type": "AUTOMATED_BASIC|AUTOMATED_COMPREHENSIVE|MANUAL_REVIEW",
  "vetting_rules": {
    "require_credit_check": true,
    "require_background_check": true,
    "require_employment_verification": true,
    "require_income_verification": true,
    "require_reference_checks": true,
    "require_previous_landlord_check": true,
    "minimum_credit_score": 650,
    "minimum_income_multiplier": 3.0,
    "minimum_employment_months": 6,
    "allow_co_applicants": false
  },
  "priority": "HIGH|NORMAL|LOW"
}
```

**Response** (201 Created):
```json
{
  "success": true,
  "message": "Vetting workflow started",
  "data": {
    "workflow": {
      "id": "uuid-workflow",
      "prospect_id": "uuid-prospect",
      "type": "AUTOMATED_BASIC",
      "status": "IN_PROGRESS",
      "started_at": "2025-10-31T12:00:00Z",
      "estimated_completion": "2025-11-02T12:00:00Z",
      "total_steps": 6,
      "completed_steps": 0,
      "progress_percentage": 0.0
    }
  }
}
```

---

### 2.2 Get Vetting Status

**Endpoint**: `GET /api/v1/vetting-workflows/:id`

**Purpose**: Retrieve current status of vetting workflow

**Authentication**: Required

**Response** (200 OK):
```json
{
  "success": true,
  "data": {
    "workflow": {
      "id": "uuid-workflow",
      "prospect_id": "uuid-prospect",
      "type": "AUTOMATED_BASIC",
      "status": "IN_PROGRESS",
      "started_at": "2025-10-31T12:00:00Z",
      "current_step": "CREDIT_CHECK",
      "total_steps": 6,
      "completed_steps": 3,
      "progress_percentage": 50.0,
      "overall_score": 75.5,
      "steps": [
        {
          "step_id": "identity_verification",
          "step_name": "Identity Verification",
          "status": "COMPLETED",
          "success": true,
          "score": 100.0,
          "completed_at": "2025-10-31T12:05:00Z",
          "provider": "IdentityVerify API"
        },
        {
          "step_id": "credit_check",
          "step_name": "Credit Check",
          "status": "IN_PROGRESS",
          "provider": "CreditBureau API",
          "started_at": "2025-10-31T12:10:00Z"
        },
        {
          "step_id": "employment_verification",
          "step_name": "Employment Verification",
          "status": "PENDING"
        }
        // ... more steps
      ]
    },
    "warnings": [
      {
        "severity": "LOW",
        "message": "Credit score slightly below ideal threshold",
        "details": "Credit score 680, ideal is 700+"
      }
    ],
    "critical_issues": []
  }
}
```

---

### 2.3 Complete Vetting Step

**Endpoint**: `POST /api/v1/vetting-workflows/:id/complete-step`

**Purpose**: Manually complete a vetting step (for manual workflows)

**Authentication**: Required (Agency Admin, Agency Manager)

**Request Body**:
```json
{
  "step_id": "credit_check",
  "success": true,
  "score": 85.0,
  "result_data": {
    "credit_score": 720,
    "payment_history": "excellent",
    "total_debt": 1500000,
    "debt_to_income_ratio": 0.3
  },
  "external_provider": "CreditBureau API",
  "notes": "Credit check completed successfully via API integration"
}
```

**Response** (200 OK):
```json
{
  "success": true,
  "message": "Vetting step completed",
  "data": {
    "updated_step": {
      "step_id": "credit_check",
      "status": "COMPLETED",
      "success": true,
      "score": 85.0,
      "completed_at": "2025-10-31T12:15:00Z"
    },
    "overall_score": 82.5,
    "workflow_completed": false,
    "manual_review_required": false,
    "next_step": "employment_verification"
  }
}
```

---

### 2.4 Perform Manual Review

**Endpoint**: `POST /api/v1/vetting-workflows/:id/manual-review`

**Purpose**: Complete manual review and make final decision

**Authentication**: Required (Agency Admin only)

**Request Body**:
```json
{
  "decision": "APPROVED|REJECTED|REQUIRES_MORE_INFO",
  "decision_reason": "All automated checks passed. References are excellent. Income verified at 3.5x rent requirement.",
  "reviewer_notes": "Highly qualified candidate. Recommend approval.",
  "override_automated_decision": false,
  "additional_conditions": [
    "Require 2-month security deposit instead of 1-month",
    "Request co-signer for lease agreement"
  ]
}
```

**Response** (200 OK):
```json
{
  "success": true,
  "message": "Manual review completed",
  "data": {
    "workflow": {
      "id": "uuid-workflow",
      "status": "COMPLETED",
      "final_decision": "APPROVED",
      "overall_score": 88.0,
      "completed_at": "2025-10-31T14:00:00Z",
      "reviewed_by": "uuid-user"
    },
    "decision_details": {
      "decision": "APPROVED",
      "decision_reason": "All automated checks passed...",
      "additional_conditions": [...]
    }
  }
}
```

---

### 2.5 Get Vetting Analytics

**Endpoint**: `GET /api/v1/vetting-workflows/analytics`

**Purpose**: Get analytics for vetting workflows

**Authentication**: Required (Agency Admin, Agency Manager)

**Query Parameters**:
```
?start_date=2025-10-01T00:00:00Z
&end_date=2025-10-31T23:59:59Z
&workflow_type=AUTOMATED_BASIC
```

**Response** (200 OK):
```json
{
  "success": true,
  "data": {
    "analytics": {
      "average_completion_time_hours": 36.5,
      "success_rate": 67.5,
      "step_success_rates": {
        "identity_verification": 98.5,
        "credit_check": 85.0,
        "employment_verification": 92.0,
        "income_verification": 88.0,
        "reference_checks": 75.0,
        "background_check": 90.0
      },
      "average_step_times_hours": {
        "identity_verification": 0.2,
        "credit_check": 2.5,
        "employment_verification": 24.0,
        "income_verification": 12.0,
        "reference_checks": 48.0,
        "background_check": 36.0
      },
      "common_failure_reasons": [
        "Insufficient credit score",
        "Income below 3x rent requirement",
        "Negative reference from previous landlord"
      ],
      "manual_review_rate": 15.5
    }
  }
}
```

---

### 2.6 Get Prospect's Vetting

**Endpoint**: `GET /api/v1/prospects/:id/vetting`

**Purpose**: Get all vetting workflows for a specific prospect

**Authentication**: Required

**Response** (200 OK):
```json
{
  "success": true,
  "data": {
    "prospect_id": "uuid-prospect",
    "workflows": [
      {
        "id": "uuid-workflow-1",
        "type": "AUTOMATED_BASIC",
        "status": "COMPLETED",
        "final_decision": "APPROVED",
        "overall_score": 88.0,
        "started_at": "2025-10-31T12:00:00Z",
        "completed_at": "2025-10-31T14:00:00Z"
      }
      // ... more workflows if resubmitted
    ]
  }
}
```

---

## Category 3: Activation Management (5 Endpoints)

### 3.1 Create Activation

**Endpoint**: `POST /api/v1/activations`

**Purpose**: Generate activation code for approved prospect

**Authentication**: Required (Agency Admin, Agency Manager)

**Request Body**:
```json
{
  "prospect_id": "uuid-prospect",
  "renter_profile_id": "uuid-renter-profile",
  "delivery_method": "EMAIL|SMS|BOTH",
  "expiration_days": 7,
  "auto_login_enabled": true,
  "custom_message": "Welcome to your new home! Use the code below to activate your account."
}
```

**Response** (201 Created):
```json
{
  "success": true,
  "message": "Activation code generated and sent",
  "data": {
    "activation": {
      "id": "uuid-activation",
      "prospect_id": "uuid-prospect",
      "renter_profile_id": "uuid-renter-profile",
      "activation_code_display": "ABCD-1234-EFGH-5678", // For display only, not hashed
      "delivery_method": "BOTH",
      "sent_to_email": "john.doe@example.com",
      "sent_to_phone": "+221771234567",
      "expires_at": "2025-11-07T14:00:00Z",
      "created_at": "2025-10-31T14:00:00Z",
      "status": "SENT"
    }
  }
}
```

**Note**: The actual activation code is bcrypt hashed in the database and only shown once during creation.

---

### 3.2 Validate Activation Code

**Endpoint**: `GET /api/v1/activations/:code`

**Purpose**: Validate activation code without consuming it

**Authentication**: Not required (public endpoint)

**Response** (200 OK):
```json
{
  "success": true,
  "data": {
    "valid": true,
    "activation": {
      "prospect_email": "john.doe@example.com",
      "prospect_name": "John Doe",
      "expires_at": "2025-11-07T14:00:00Z",
      "days_until_expiration": 7,
      "already_activated": false
    }
  }
}
```

**Response** (400 Bad Request - Invalid):
```json
{
  "success": false,
  "message": "Invalid or expired activation code",
  "error": {
    "code": "INVALID_ACTIVATION_CODE",
    "details": "Code not found or has expired"
  }
}
```

---

### 3.3 Activate with Code

**Endpoint**: `POST /api/v1/activations/:code/activate`

**Purpose**: Activate renter account using activation code

**Authentication**: Not required (public endpoint with code validation)

**Request Body**:
```json
{
  "password": "SecurePassword123!",
  "password_confirmation": "SecurePassword123!",
  "terms_accepted": true,
  "privacy_policy_accepted": true,
  "preferred_language": "fr"
}
```

**Response** (200 OK):
```json
{
  "success": true,
  "message": "Account activated successfully",
  "data": {
    "user_account": {
      "id": "uuid-user",
      "email": "john.doe@example.com",
      "first_name": "John",
      "last_name": "Doe",
      "role": "Renter",
      "tenant_id": "uuid-tenant"
    },
    "renter_profile": {
      "id": "uuid-renter-profile",
      "status": "ACTIVE"
    },
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "refresh_token_here",
    "token_expires_at": "2025-11-01T14:00:00Z"
  }
}
```

**Error Responses**:
- `400 Bad Request`: Password requirements not met, code already used
- `410 Gone`: Activation code expired
- `429 Too Many Requests`: Too many failed activation attempts

---

### 3.4 Resend Activation

**Endpoint**: `POST /api/v1/activations/:code/resend`

**Purpose**: Resend activation code to prospect

**Authentication**: Required (Agency Admin, Agency Manager)

**Request Body**:
```json
{
  "delivery_method": "EMAIL|SMS|BOTH"
}
```

**Response** (200 OK):
```json
{
  "success": true,
  "message": "Activation code resent",
  "data": {
    "sent_to_email": "john.doe@example.com",
    "sent_to_phone": "+221771234567",
    "sent_at": "2025-10-31T15:00:00Z"
  }
}
```

---

### 3.5 Get Activation Status

**Endpoint**: `GET /api/v1/prospects/:id/activation`

**Purpose**: Get activation status for a prospect

**Authentication**: Required

**Response** (200 OK):
```json
{
  "success": true,
  "data": {
    "prospect_id": "uuid-prospect",
    "activation_status": "PENDING_ACTIVATION",
    "activation": {
      "id": "uuid-activation",
      "created_at": "2025-10-31T14:00:00Z",
      "expires_at": "2025-11-07T14:00:00Z",
      "sent_via": "BOTH",
      "delivery_attempts": 2,
      "last_sent_at": "2025-10-31T15:00:00Z",
      "activated": false,
      "failed_attempts": 0
    }
  }
}
```

---

## Category 4: Bulk Operations (7 Endpoints)

### 4.1 Bulk Import Prospects

**Endpoint**: `POST /api/v1/bulk-import/prospects`

**Purpose**: Import prospects from CSV file

**Authentication**: Required (Agency Admin, Agency Manager)

**Request**: `multipart/form-data`

**Form Fields**:
```
file: CSV file (required)
validate_only: boolean (optional, default: false)
send_welcome_emails: boolean (optional, default: true)
auto_start_vetting: boolean (optional, default: false)
```

**CSV Format**:
```csv
email,first_name,last_name,phone_number,source,budget_min,budget_max
john.doe@example.com,John,Doe,+221771234567,website,150000,300000
jane.smith@example.com,Jane,Smith,+221771234999,agent,200000,400000
```

**Response** (202 Accepted):
```json
{
  "success": true,
  "message": "Bulk import job created",
  "data": {
    "job": {
      "id": "uuid-job",
      "type": "PROSPECT_IMPORT",
      "status": "QUEUED",
      "total_records": 150,
      "created_at": "2025-10-31T16:00:00Z",
      "created_by": "uuid-user"
    },
    "status_url": "/api/v1/bulk-import/jobs/uuid-job",
    "estimated_completion": "2025-10-31T16:15:00Z"
  }
}
```

---

### 4.2 List Bulk Jobs

**Endpoint**: `GET /api/v1/bulk-import/jobs`

**Purpose**: List all bulk import jobs

**Authentication**: Required

**Query Parameters**:
```
?page=1
&limit=20
&status=QUEUED|IN_PROGRESS|COMPLETED|FAILED|CANCELLED
&type=PROSPECT_IMPORT|VETTING_PROCESS|RENTER_ACTIVATION
```

**Response** (200 OK):
```json
{
  "success": true,
  "data": {
    "jobs": [
      {
        "id": "uuid-job-1",
        "type": "PROSPECT_IMPORT",
        "status": "COMPLETED",
        "total_records": 150,
        "processed_records": 150,
        "successful_records": 145,
        "failed_records": 5,
        "progress_percentage": 100.0,
        "created_at": "2025-10-31T16:00:00Z",
        "completed_at": "2025-10-31T16:12:00Z",
        "created_by_name": "Admin User"
      },
      // ... more jobs
    ],
    "pagination": {
      "page": 1,
      "limit": 20,
      "total": 45,
      "pages": 3
    }
  }
}
```

---

### 4.3 Get Job Status

**Endpoint**: `GET /api/v1/bulk-import/jobs/:id`

**Purpose**: Get detailed status of bulk import job

**Authentication**: Required

**Response** (200 OK):
```json
{
  "success": true,
  "data": {
    "job": {
      "id": "uuid-job",
      "type": "PROSPECT_IMPORT",
      "status": "IN_PROGRESS",
      "total_records": 150,
      "processed_records": 75,
      "successful_records": 73,
      "failed_records": 2,
      "progress_percentage": 50.0,
      "current_phase": "processing",
      "records_per_minute": 25,
      "estimated_completion": "2025-10-31T16:15:00Z",
      "created_at": "2025-10-31T16:00:00Z",
      "started_at": "2025-10-31T16:01:00Z",
      "created_by": "uuid-user"
    },
    "current_progress": {
      "phase": "processing",
      "records_processed": 75,
      "records_remaining": 75,
      "current_record": {
        "row_number": 76,
        "email": "processing@example.com"
      }
    },
    "recent_events": [
      {
        "timestamp": "2025-10-31T16:05:00Z",
        "type": "RECORD_FAILED",
        "message": "Row 45: Invalid email format",
        "severity": "WARNING"
      },
      {
        "timestamp": "2025-10-31T16:03:00Z",
        "type": "MILESTONE",
        "message": "50 records processed successfully",
        "severity": "INFO"
      }
    ]
  }
}
```

---

### 4.4 Cancel Bulk Job

**Endpoint**: `POST /api/v1/bulk-import/jobs/:id/cancel`

**Purpose**: Cancel a running bulk import job

**Authentication**: Required (Job creator or Agency Admin)

**Request Body**:
```json
{
  "cancellation_reason": "Duplicate job started by mistake"
}
```

**Response** (200 OK):
```json
{
  "success": true,
  "message": "Bulk job cancellation requested",
  "data": {
    "cancellation_accepted": true,
    "current_status": "CANCELLED",
    "cancelled_at": "2025-10-31T16:10:00Z",
    "records_processed_before_cancellation": 75
  }
}
```

---

### 4.5 Get Job Errors

**Endpoint**: `GET /api/v1/bulk-import/jobs/:id/errors`

**Purpose**: Retrieve all errors from a bulk import job

**Authentication**: Required

**Query Parameters**:
```
?page=1
&limit=50
```

**Response** (200 OK):
```json
{
  "success": true,
  "data": {
    "job_id": "uuid-job",
    "total_errors": 5,
    "errors": [
      {
        "row_number": 12,
        "field": "email",
        "error_code": "INVALID_FORMAT",
        "error_message": "Email format is invalid",
        "input_value": "not-an-email",
        "occurred_at": "2025-10-31T16:02:15Z"
      },
      {
        "row_number": 45,
        "field": "phone_number",
        "error_code": "INVALID_FORMAT",
        "error_message": "Phone number must start with +221",
        "input_value": "771234567",
        "occurred_at": "2025-10-31T16:05:30Z"
      },
      {
        "row_number": 87,
        "field": "email",
        "error_code": "DUPLICATE",
        "error_message": "Prospect with this email already exists",
        "input_value": "duplicate@example.com",
        "occurred_at": "2025-10-31T16:08:45Z"
      }
      // ... more errors
    ],
    "pagination": {
      "page": 1,
      "limit": 50,
      "total": 5,
      "pages": 1
    }
  }
}
```

---

### 4.6 Export Job Results

**Endpoint**: `GET /api/v1/bulk-import/jobs/:id/export`

**Purpose**: Export job results as CSV (successes and failures)

**Authentication**: Required

**Query Parameters**:
```
?format=csv|json
&include=all|successes|failures
```

**Response** (200 OK):
```
Content-Type: text/csv
Content-Disposition: attachment; filename="bulk-import-uuid-job-results.csv"

row_number,email,first_name,last_name,status,error_message
1,john.doe@example.com,John,Doe,SUCCESS,
2,jane.smith@example.com,Jane,Smith,SUCCESS,
12,invalid@,Invalid,Email,FAILED,"Email format is invalid"
...
```

---

### 4.7 Validate CSV

**Endpoint**: `POST /api/v1/bulk-import/validate`

**Purpose**: Validate CSV file without importing

**Authentication**: Required

**Request**: `multipart/form-data`

**Form Fields**:
```
file: CSV file (required)
import_type: PROSPECT_IMPORT|VETTING_PROCESS|RENTER_ACTIVATION
```

**Response** (200 OK):
```json
{
  "success": true,
  "data": {
    "validation_result": {
      "valid": false,
      "total_rows": 150,
      "valid_rows": 145,
      "invalid_rows": 5,
      "errors": [
        {
          "row_number": 12,
          "field": "email",
          "error_code": "INVALID_FORMAT",
          "error_message": "Email format is invalid",
          "input_value": "not-an-email"
        },
        // ... more validation errors
      ],
      "warnings": [
        {
          "row_number": 23,
          "field": "phone_number",
          "warning_code": "OPTIONAL_FIELD_MISSING",
          "warning_message": "Phone number is recommended but not required"
        }
      ],
      "import_ready": false,
      "recommendation": "Fix 5 errors before importing"
    }
  }
}
```

---

## Implementation Checklist

### Backend Implementation

**Handler Files to Create**:
- [ ] `internal/modules/rental/presentation/handlers/prospect_handler.go`
- [ ] `internal/modules/rental/presentation/handlers/vetting_handler.go`
- [ ] `internal/modules/rental/presentation/handlers/activation_handler.go`
- [ ] `internal/modules/rental/presentation/handlers/bulk_import_handler.go`

**Route Registration** (`internal/modules/rental/presentation/routes/rental_routes.go`):
```go
// Add to existing file
func RegisterProspectRoutes(router *gin.RouterGroup, prospectHandler *handlers.ProspectHandler) {
    prospects := router.Group("/prospects")
    {
        prospects.POST("", prospectHandler.CreateProspect)
        prospects.GET("", prospectHandler.ListProspects)
        prospects.GET("/:id", prospectHandler.GetProspect)
        prospects.PUT("/:id", prospectHandler.UpdateProspect)
        prospects.DELETE("/:id", prospectHandler.DeleteProspect)
        prospects.POST("/:id/submit-application", prospectHandler.SubmitApplication)
        prospects.POST("/:id/approve", prospectHandler.ApproveProspect)
        prospects.POST("/:id/reject", prospectHandler.RejectProspect)
        prospects.GET("/:id/journey", prospectHandler.GetProspectJourney)
        prospects.GET("/statistics", prospectHandler.GetStatistics)
        prospects.GET("/:id/vetting", prospectHandler.GetProspectVetting)
        prospects.GET("/:id/activation", prospectHandler.GetActivationStatus)
    }

    vetting := router.Group("/vetting-workflows")
    {
        vetting.POST("", vettingHandler.StartVetting)
        vetting.GET("/:id", vettingHandler.GetVettingStatus)
        vetting.POST("/:id/complete-step", vettingHandler.CompleteStep)
        vetting.POST("/:id/manual-review", vettingHandler.PerformManualReview)
        vetting.GET("/analytics", vettingHandler.GetAnalytics)
    }

    activations := router.Group("/activations")
    {
        activations.POST("", activationHandler.CreateActivation)
        activations.GET("/:code", activationHandler.ValidateCode)
        activations.POST("/:code/activate", activationHandler.ActivateWithCode)
        activations.POST("/:code/resend", activationHandler.ResendActivation)
    }

    bulkImport := router.Group("/bulk-import")
    {
        bulkImport.POST("/prospects", bulkImportHandler.ImportProspects)
        bulkImport.GET("/jobs", bulkImportHandler.ListJobs)
        bulkImport.GET("/jobs/:id", bulkImportHandler.GetJobStatus)
        bulkImport.POST("/jobs/:id/cancel", bulkImportHandler.CancelJob)
        bulkImport.GET("/jobs/:id/errors", bulkImportHandler.GetJobErrors)
        bulkImport.GET("/jobs/:id/export", bulkImportHandler.ExportResults)
        bulkImport.POST("/validate", bulkImportHandler.ValidateCSV)
    }
}
```

**Application Services Required**:
- [ ] `ProspectService` with 10 methods
- [ ] `VettingService` with 5 methods
- [ ] `ActivationService` with 5 methods
- [ ] `BulkImportService` with 6 methods

**Repository Implementations Required**:
- [ ] `ProspectRepository`
- [ ] `VettingWorkflowRepository`
- [ ] `RenterActivationRepository`
- [ ] `BulkImportJobRepository`

**DTOs/Request/Response Types**:
- [ ] Create request/response structs for all 28 endpoints
- [ ] Add validation tags for all request structs
- [ ] Create filter/pagination structs

**OpenAPI Documentation**:
- [ ] Add all 28 endpoints to `docs/api/rental-module-openapi.yaml`
- [ ] Include request/response schemas
- [ ] Add example requests and responses
- [ ] Document error codes

---

## Testing Requirements

**Unit Tests**:
- [ ] Handler validation logic
- [ ] Service business logic
- [ ] Repository database operations

**Integration Tests**:
- [ ] Full prospect lifecycle workflow
- [ ] Vetting workflow with all steps
- [ ] Activation code generation and validation
- [ ] Bulk import with CSV processing

**E2E API Tests**:
- [ ] Test all 28 endpoints with valid requests
- [ ] Test error scenarios for each endpoint
- [ ] Test authentication and authorization
- [ ] Test pagination and filtering

---

## Estimated Implementation Effort

| Component | Estimated Hours |
|-----------|-----------------|
| Handler implementations (4 files) | 16 hours |
| Route registration and middleware | 2 hours |
| DTO/Request/Response types | 6 hours |
| Validation logic | 4 hours |
| Error handling and responses | 3 hours |
| OpenAPI documentation | 4 hours |
| Unit tests | 8 hours |
| Integration tests | 6 hours |
| E2E API tests | 6 hours |
| **Total** | **55 hours** |

---

## Priority Implementation Order

**Phase 1: Core Prospect Management** (20 hours)
1. Create Prospect
2. List Prospects
3. Get Prospect Details
4. Submit Application
5. Approve/Reject Prospect

**Phase 2: Vetting Workflows** (15 hours)
6. Start Vetting
7. Get Vetting Status
8. Complete Vetting Step
9. Perform Manual Review

**Phase 3: Activation** (10 hours)
10. Create Activation
11. Validate Code
12. Activate with Code

**Phase 4: Bulk Operations** (10 hours)
13. Bulk Import Prospects
14. Get Job Status
15. Get Job Errors

---

**Document Version**: 1.0
**Last Updated**: October 31, 2025
**Author**: Claude Code (Automated Analysis)
**Status**: Implementation Ready
