# Maintenance Module API Reference

## Base URL
```
https://api.maagi.com/api/v1/maintenance
```

## Authentication
All endpoints require JWT authentication token in the Authorization header:
```
Authorization: Bearer <token>
```

## Table of Contents

1. [Maintenance Requests](#maintenance-requests)
2. [Work Orders](#work-orders)
3. [Contractors](#contractors)
4. [Preventive Maintenance](#preventive-maintenance)
5. [Integration Endpoints](#integration-endpoints)
6. [Reporting & Analytics](#reporting--analytics)
7. [Dashboard](#dashboard)

---

## Maintenance Requests

### Create Maintenance Request
```http
POST /requests
```

**Request Body:**
```json
{
  "title": "Leaking faucet in kitchen",
  "description": "The kitchen faucet has been dripping for 2 days",
  "category": "plumbing",
  "priority": "medium",
  "property_id": "550e8400-e29b-41d4-a716-446655440000",
  "requested_by": "550e8400-e29b-41d4-a716-446655440001",
  "contact_email": "tenant@example.com",
  "contact_phone": "+221771234567",
  "location": "Kitchen, 2nd floor",
  "access_instructions": "Call before arriving",
  "image_urls": [
    "https://storage.maagi.com/images/faucet1.jpg",
    "https://storage.maagi.com/images/faucet2.jpg"
  ]
}
```

**Response:** `201 Created`
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440002",
  "title": "Leaking faucet in kitchen",
  "status": "pending",
  "category": "plumbing",
  "priority": "medium",
  "property_id": "550e8400-e29b-41d4-a716-446655440000",
  "requested_by": "550e8400-e29b-41d4-a716-446655440001",
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

### Get Maintenance Request
```http
GET /requests/:id
```

**Response:** `200 OK`
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440002",
  "title": "Leaking faucet in kitchen",
  "description": "The kitchen faucet has been dripping for 2 days",
  "status": "in_progress",
  "category": "plumbing",
  "priority": "medium",
  "property_id": "550e8400-e29b-41d4-a716-446655440000",
  "requested_by": "550e8400-e29b-41d4-a716-446655440001",
  "assigned_to": "550e8400-e29b-41d4-a716-446655440003",
  "work_order_id": "550e8400-e29b-41d4-a716-446655440004",
  "approved_by": "550e8400-e29b-41d4-a716-446655440005",
  "approved_at": "2024-01-15T11:00:00Z",
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T11:00:00Z"
}
```

### List Maintenance Requests
```http
GET /requests
```

**Query Parameters:**
- `status` (string): Filter by status (pending, approved, in_progress, completed, cancelled)
- `priority` (string): Filter by priority (low, medium, high, critical)
- `category` (string): Filter by category
- `property_id` (uuid): Filter by property
- `page` (int): Page number (default: 1)
- `limit` (int): Items per page (default: 20)
- `sort` (string): Sort field (created_at, priority, status)
- `order` (string): Sort order (asc, desc)

**Response:** `200 OK`
```json
{
  "items": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440002",
      "title": "Leaking faucet in kitchen",
      "status": "pending",
      "category": "plumbing",
      "priority": "medium",
      "property_id": "550e8400-e29b-41d4-a716-446655440000",
      "created_at": "2024-01-15T10:30:00Z"
    }
  ],
  "total": 150,
  "page": 1,
  "limit": 20,
  "total_pages": 8
}
```

### Update Maintenance Request
```http
PUT /requests/:id
```

**Request Body:**
```json
{
  "title": "URGENT: Leaking faucet in kitchen",
  "priority": "high",
  "description": "Water is now flooding the floor"
}
```

### Approve Maintenance Request
```http
POST /requests/:id/approve
```

**Request Body:**
```json
{
  "notes": "Approved for immediate action",
  "budget_limit": {
    "amount": 50000,
    "currency": "XOF"
  }
}
```

### Reject Maintenance Request
```http
POST /requests/:id/reject
```

**Request Body:**
```json
{
  "reason": "Not covered under warranty"
}
```

### Assign Maintenance Request
```http
POST /requests/:id/assign
```

**Request Body:**
```json
{
  "assigned_to": "550e8400-e29b-41d4-a716-446655440003",
  "notes": "Assigned to facilities manager"
}
```

### Complete Maintenance Request
```http
POST /requests/:id/complete
```

**Request Body:**
```json
{
  "resolution_notes": "Replaced faucet washer",
  "actual_cost": {
    "amount": 25000,
    "currency": "XOF"
  }
}
```

### Cancel Maintenance Request
```http
POST /requests/:id/cancel
```

**Request Body:**
```json
{
  "reason": "Tenant resolved the issue"
}
```

### Set Satisfaction Rating
```http
POST /requests/:id/rating
```

**Request Body:**
```json
{
  "rating": 4,
  "feedback": "Quick response and professional service"
}
```

### Get Overdue Maintenance Requests
```http
GET /requests/overdue
```

### Get Emergency Maintenance Requests
```http
GET /requests/emergency
```

### Search Maintenance Requests
```http
POST /requests/search
```

**Request Body:**
```json
{
  "query": "leak",
  "filters": {
    "status": ["pending", "in_progress"],
    "priority": ["high", "critical"],
    "date_range": {
      "start": "2024-01-01",
      "end": "2024-01-31"
    }
  }
}
```

---

## Work Orders

### Create Work Order
```http
POST /work-orders
```

**Request Body:**
```json
{
  "maintenance_request_id": "550e8400-e29b-41d4-a716-446655440002",
  "title": "Fix kitchen faucet leak",
  "description": "Replace washer and check for pipe damage",
  "type": "repair",
  "category": "plumbing",
  "priority": "high",
  "property_id": "550e8400-e29b-41d4-a716-446655440000",
  "estimated_cost": {
    "amount": 30000,
    "currency": "XOF"
  },
  "estimated_duration": 120,
  "required_skills": ["plumbing", "pipe_fitting"],
  "required_parts": [
    {
      "name": "Faucet washer",
      "quantity": 2,
      "estimated_cost": 5000
    }
  ]
}
```

### Get Work Order
```http
GET /work-orders/:id
```

### List Work Orders
```http
GET /work-orders
```

**Query Parameters:**
- `status` (string): Filter by status
- `contractor_id` (uuid): Filter by assigned contractor
- `property_id` (uuid): Filter by property
- `scheduled_date` (date): Filter by scheduled date
- `page` (int): Page number
- `limit` (int): Items per page

### Update Work Order
```http
PUT /work-orders/:id
```

### Assign Work Order
```http
POST /work-orders/:id/assign
```

**Request Body:**
```json
{
  "contractor_id": "550e8400-e29b-41d4-a716-446655440006",
  "notes": "Contractor has experience with this property"
}
```

### Schedule Work Order
```http
POST /work-orders/:id/schedule
```

**Request Body:**
```json
{
  "scheduled_start": "2024-01-16T09:00:00Z",
  "scheduled_end": "2024-01-16T11:00:00Z",
  "notes": "Tenant will be present"
}
```

### Start Work Order
```http
POST /work-orders/:id/start
```

**Request Body:**
```json
{
  "actual_start_time": "2024-01-16T09:15:00Z",
  "notes": "Started 15 minutes late due to traffic"
}
```

### Complete Work Order
```http
POST /work-orders/:id/complete
```

**Request Body:**
```json
{
  "actual_end_time": "2024-01-16T10:45:00Z",
  "actual_cost": {
    "amount": 28000,
    "currency": "XOF"
  },
  "parts_used": [
    {
      "name": "Faucet washer",
      "quantity": 2,
      "cost": 5000
    }
  ],
  "completion_notes": "Replaced washers and tightened connections",
  "follow_up_required": false
}
```

### Cancel Work Order
```http
POST /work-orders/:id/cancel
```

### Approve Budget
```http
POST /work-orders/:id/approve-budget
```

### Set Quality Rating
```http
POST /work-orders/:id/rating
```

**Request Body:**
```json
{
  "quality_rating": 5,
  "notes": "Excellent work quality"
}
```

### Update Work Order Progress
```http
POST /work-orders/:id/progress
```

**Request Body:**
```json
{
  "progress_percentage": 75,
  "status": "in_progress",
  "notes": "Waiting for parts delivery",
  "photos": ["https://storage.maagi.com/progress1.jpg"]
}
```

### Get Work Order Timeline
```http
GET /work-orders/:id/timeline
```

### Auto-Schedule Work Orders
```http
POST /work-orders/auto-schedule
```

**Request Body:**
```json
{
  "work_order_ids": [
    "550e8400-e29b-41d4-a716-446655440007",
    "550e8400-e29b-41d4-a716-446655440008"
  ],
  "strategy": "optimal_route",
  "constraints": {
    "start_date": "2024-01-16",
    "end_date": "2024-01-20",
    "working_hours": {
      "start": "08:00",
      "end": "17:00"
    }
  }
}
```

### Create Recurring Template
```http
POST /work-orders/recurring-template
```

**Request Body:**
```json
{
  "name": "Monthly HVAC Inspection",
  "category": "hvac",
  "recurrence_pattern": "monthly",
  "day_of_month": 15,
  "estimated_duration": 60,
  "checklist": [
    "Check filters",
    "Test thermostat",
    "Inspect ductwork"
  ]
}
```

---

## Contractors

### Create Contractor
```http
POST /contractors
```

**Request Body:**
```json
{
  "company_name": "Pro Plumbing Services",
  "contact_person": "John Doe",
  "email": "john@proplumbing.com",
  "phone": "+221771234567",
  "address": {
    "street": "123 Main Street",
    "city": "Dakar",
    "region": "Dakar",
    "country": "Senegal",
    "postal_code": "12345"
  },
  "specialties": ["plumbing", "hvac", "electrical"],
  "certifications": [
    {
      "name": "Licensed Plumber",
      "issuer": "Senegal Trade Board",
      "expiry_date": "2025-12-31"
    }
  ],
  "insurance": {
    "provider": "ABC Insurance",
    "policy_number": "POL123456",
    "expiry_date": "2024-12-31",
    "coverage_amount": 10000000
  },
  "service_areas": ["Dakar", "Thies"],
  "emergency_available": true,
  "hourly_rate": {
    "amount": 15000,
    "currency": "XOF"
  }
}
```

### Get Contractor
```http
GET /contractors/:id
```

### List Contractors
```http
GET /contractors
```

### Update Contractor
```http
PUT /contractors/:id
```

### Activate Contractor
```http
POST /contractors/:id/activate
```

### Deactivate Contractor
```http
POST /contractors/:id/deactivate
```

### Suspend Contractor
```http
POST /contractors/:id/suspend
```

**Request Body:**
```json
{
  "reason": "Failed quality checks",
  "suspension_end_date": "2024-02-15"
}
```

### Blacklist Contractor
```http
POST /contractors/:id/blacklist
```

### Update Contractor Rating
```http
POST /contractors/:id/rating
```

**Request Body:**
```json
{
  "work_order_id": "550e8400-e29b-41d4-a716-446655440004",
  "rating": 4,
  "feedback": "Good work but arrived late"
}
```

### Update Availability
```http
PUT /contractors/:id/availability
```

**Request Body:**
```json
{
  "available": true,
  "available_from": "2024-01-16",
  "available_until": "2024-01-31",
  "working_hours": {
    "monday": {"start": "08:00", "end": "17:00"},
    "tuesday": {"start": "08:00", "end": "17:00"},
    "wednesday": {"start": "08:00", "end": "17:00"},
    "thursday": {"start": "08:00", "end": "17:00"},
    "friday": {"start": "08:00", "end": "15:00"}
  }
}
```

### Find Best Contractors
```http
POST /contractors/find-best
```

**Request Body:**
```json
{
  "category": "plumbing",
  "location": {
    "latitude": 14.6937,
    "longitude": -17.4441
  },
  "required_skills": ["pipe_fitting", "leak_detection"],
  "urgency": "high",
  "budget_range": {
    "min": 20000,
    "max": 50000
  },
  "limit": 5
}
```

### Get Contractor Performance
```http
GET /contractors/:id/performance
```

**Query Parameters:**
- `period` (string): Time period (month, quarter, year)
- `metrics` (string): Comma-separated metrics to include

**Response:** `200 OK`
```json
{
  "contractor_id": "550e8400-e29b-41d4-a716-446655440006",
  "period": "month",
  "metrics": {
    "total_work_orders": 25,
    "completed_work_orders": 23,
    "completion_rate": 92.0,
    "average_rating": 4.3,
    "on_time_rate": 88.0,
    "rework_rate": 4.0,
    "total_revenue": {
      "amount": 750000,
      "currency": "XOF"
    },
    "average_response_time": "2h 15m",
    "customer_satisfaction": 86.5
  }
}
```

### Start Contractor Onboarding
```http
POST /contractors/onboarding
```

**Request Body:**
```json
{
  "contractor_id": "550e8400-e29b-41d4-a716-446655440009",
  "onboarding_type": "full",
  "assigned_manager": "550e8400-e29b-41d4-a716-446655440010"
}
```

---

## Preventive Maintenance

### Create Preventive Schedule
```http
POST /preventive/schedules
```

**Request Body:**
```json
{
  "name": "Monthly HVAC Maintenance",
  "description": "Regular HVAC system maintenance",
  "property_id": "550e8400-e29b-41d4-a716-446655440000",
  "category": "hvac",
  "recurrence_pattern": "monthly",
  "day_of_month": 15,
  "estimated_duration": 120,
  "estimated_cost": {
    "amount": 45000,
    "currency": "XOF"
  },
  "checklist": [
    {
      "item": "Check air filters",
      "required": true
    },
    {
      "item": "Test thermostat operation",
      "required": true
    },
    {
      "item": "Inspect ductwork for leaks",
      "required": false
    }
  ],
  "assigned_contractor": "550e8400-e29b-41d4-a716-446655440006",
  "start_date": "2024-02-01",
  "end_date": "2024-12-31"
}
```

### Get Preventive Schedule
```http
GET /preventive/schedules/:id
```

### List Preventive Schedules
```http
GET /preventive/schedules
```

### Update Preventive Schedule
```http
PUT /preventive/schedules/:id
```

### Delete Preventive Schedule
```http
DELETE /preventive/schedules/:id
```

### Execute Preventive Maintenance
```http
POST /preventive/schedules/:schedule_id/execute
```

**Request Body:**
```json
{
  "execution_date": "2024-01-15",
  "checklist_results": [
    {
      "item": "Check air filters",
      "completed": true,
      "notes": "Filters replaced"
    },
    {
      "item": "Test thermostat operation",
      "completed": true,
      "notes": "Working properly"
    }
  ],
  "issues_found": [
    {
      "description": "Minor duct leak detected",
      "severity": "low",
      "action_required": "Schedule repair"
    }
  ],
  "actual_duration": 110,
  "actual_cost": {
    "amount": 48000,
    "currency": "XOF"
  }
}
```

### Get Schedule Execution History
```http
GET /preventive/schedules/:schedule_id/history
```

### Analyze Maintenance Effectiveness
```http
GET /preventive/schedules/:schedule_id/effectiveness
```

### Generate Preventive Work Orders
```http
POST /preventive/generate-work-orders
```

**Request Body:**
```json
{
  "date_range": {
    "start": "2024-02-01",
    "end": "2024-02-29"
  },
  "property_ids": [
    "550e8400-e29b-41d4-a716-446655440000"
  ],
  "auto_assign": true
}
```

### Get Maintenance Calendar
```http
GET /preventive/calendar
```

**Query Parameters:**
- `year` (int): Year (default: current year)
- `month` (int): Month (1-12)
- `property_id` (uuid): Filter by property
- `contractor_id` (uuid): Filter by contractor

---

## Integration Endpoints

### Property Integration

#### Get Property Maintenance Insights
```http
GET /integration/properties/:property_id/insights
```

**Response:** `200 OK`
```json
{
  "property_id": "550e8400-e29b-41d4-a716-446655440000",
  "property_title": "Ocean View Apartment",
  "maintenance_score": 85.5,
  "monthly_maintenance_cost": {
    "amount": 125000,
    "currency": "XOF"
  },
  "yearly_maintenance_cost": {
    "amount": 1500000,
    "currency": "XOF"
  },
  "maintenance_trend": "stable",
  "predicted_issues": [
    {
      "category": "hvac",
      "description": "AC unit may need replacement",
      "probability_percent": 65.0,
      "estimated_cost": {
        "amount": 500000,
        "currency": "XOF"
      },
      "recommended_action": "Schedule inspection",
      "time_frame": "Next 6 months"
    }
  ],
  "recommendations": [
    {
      "type": "preventive",
      "priority": "high",
      "description": "Implement quarterly HVAC maintenance",
      "estimated_cost": {
        "amount": 200000,
        "currency": "XOF"
      },
      "estimated_savings": {
        "amount": 400000,
        "currency": "XOF"
      }
    }
  ],
  "compliance_status": {
    "overall_score": 92.0,
    "safety_compliance": 95.0,
    "legal_compliance": 90.0,
    "insurance_compliance": 91.0
  }
}
```

#### Create Maintenance Request from Property
```http
POST /integration/properties/:property_id/requests
```

#### Get Properties Maintenance Overview
```http
GET /integration/properties/overview?owner_id=<uuid>
```

### Rental/Tenant Integration

#### Create Maintenance Request from Tenant
```http
POST /integration/tenant/requests
```

**Request Body:**
```json
{
  "lease_id": "550e8400-e29b-41d4-a716-446655440011",
  "title": "Broken window lock",
  "description": "The bedroom window lock is not working",
  "category": "security",
  "priority": "high",
  "contact_preferences": {
    "email": true,
    "sms": true,
    "phone": false
  }
}
```

#### Get Tenant Maintenance Report
```http
GET /integration/tenant/report
```

**Response:** `200 OK`
```json
{
  "tenant_user_id": "550e8400-e29b-41d4-a716-446655440001",
  "total_requests": 15,
  "pending_requests": 2,
  "completed_requests": 12,
  "average_resolution_time": "72h",
  "satisfaction_rating": 4.2,
  "maintenance_history": [
    {
      "request_id": "550e8400-e29b-41d4-a716-446655440002",
      "title": "Leaking faucet",
      "status": "completed",
      "created_at": "2024-01-10",
      "completed_at": "2024-01-12",
      "satisfaction_rating": 5
    }
  ]
}
```

---

## Reporting & Analytics

### Generate Maintenance Report
```http
POST /reports/generate
```

**Request Body:**
```json
{
  "report_type": "comprehensive",
  "start_date": "2024-01-01",
  "end_date": "2024-01-31",
  "property_ids": [
    "550e8400-e29b-41d4-a716-446655440000"
  ],
  "include_costs": true,
  "include_photos": false
}
```

**Response:** `200 OK`
```json
{
  "report_id": "550e8400-e29b-41d4-a716-446655440012",
  "report_type": "comprehensive",
  "generated_at": "2024-02-01T10:00:00Z",
  "summary": {
    "total_requests": 45,
    "total_work_orders": 38,
    "total_cost": {
      "amount": 2500000,
      "currency": "XOF"
    },
    "average_resolution_time": "48h",
    "completion_rate": 84.2,
    "satisfaction_rating": 4.1
  }
}
```

### Export Report
```http
POST /reports/:report_id/export?format=pdf
```

**Query Parameters:**
- `format` (string): Export format (pdf, excel, csv, json)

**Response:** `200 OK`
```json
{
  "report_id": "550e8400-e29b-41d4-a716-446655440012",
  "format": "pdf",
  "file_name": "maintenance_report_2024_01.pdf",
  "download_url": "https://storage.maagi.com/reports/maintenance_report_2024_01.pdf",
  "expires_at": "2024-02-08T10:00:00Z"
}
```

### Get Maintenance Analytics
```http
GET /analytics
```

**Query Parameters:**
- `start_date` (date): Start date (required)
- `end_date` (date): End date (required)
- `property_ids` (string): Comma-separated property IDs
- `categories` (string): Comma-separated categories
- `granularity` (string): Data granularity (daily, weekly, monthly)

**Response:** `200 OK`
```json
{
  "date_range": {
    "start": "2024-01-01",
    "end": "2024-01-31"
  },
  "request_metrics": {
    "total_requests": 156,
    "pending_requests": 12,
    "completed_requests": 130,
    "critical_requests": 8
  },
  "cost_metrics": {
    "total_estimated_cost": {
      "amount": 5000000,
      "currency": "XOF"
    },
    "total_actual_cost": {
      "amount": 4750000,
      "currency": "XOF"
    },
    "cost_variance_percentage": -5.0
  },
  "performance_metrics": {
    "average_resolution_time": "36h",
    "completion_rate": 83.3,
    "on_time_completion_rate": 78.5,
    "satisfaction_rating": 4.2
  },
  "trend_analysis": {
    "request_trend": "increasing",
    "cost_trend": "stable",
    "year_over_year_growth": 12.5
  }
}
```

### Get Maintenance Metrics
```http
GET /analytics/metrics
```

**Query Parameters:**
- `metric` (string): Metric type (cost, performance, quality, efficiency)
- `period` (string): Time period (week, month, quarter, year)

### Get KPIs
```http
GET /analytics/kpis
```

---

## Dashboard

### Get Maintenance Dashboard
```http
GET /dashboard
```

**Response:** `200 OK`
```json
{
  "current_month": {
    "start_date": "2024-01-01",
    "end_date": "2024-01-31",
    "metrics": {
      "total_requests": 45,
      "total_work_orders": 38,
      "total_cost": {
        "amount": 2500000,
        "currency": "XOF"
      },
      "completion_rate": 84.2,
      "average_rating": 4.1,
      "emergency_requests": 3,
      "overdue_requests": 5
    }
  },
  "year_to_date": {
    "total_requests": 45,
    "total_cost": {
      "amount": 2500000,
      "currency": "XOF"
    },
    "completion_rate": 84.2
  },
  "recent_activities": [
    {
      "type": "maintenance_request",
      "description": "New request: Leaking faucet",
      "timestamp": "2024-01-31T15:30:00Z",
      "priority": "medium"
    }
  ],
  "upcoming_scheduled": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440013",
      "title": "Monthly HVAC Inspection",
      "scheduled_date": "2024-02-15",
      "property_title": "Ocean View Apartment",
      "estimated_cost": {
        "amount": 45000,
        "currency": "XOF"
      }
    }
  ],
  "alerts_and_warnings": [
    {
      "type": "overdue_requests",
      "severity": "high",
      "message": "5 maintenance requests are overdue",
      "count": 5
    }
  ]
}
```

---

## Error Responses

All endpoints return consistent error responses:

### 400 Bad Request
```json
{
  "error": {
    "code": "INVALID_REQUEST",
    "message": "Invalid request parameters",
    "details": {
      "field": "priority",
      "error": "Invalid priority value"
    }
  }
}
```

### 401 Unauthorized
```json
{
  "error": {
    "code": "UNAUTHORIZED",
    "message": "Authentication required"
  }
}
```

### 403 Forbidden
```json
{
  "error": {
    "code": "FORBIDDEN",
    "message": "Insufficient permissions"
  }
}
```

### 404 Not Found
```json
{
  "error": {
    "code": "NOT_FOUND",
    "message": "Resource not found"
  }
}
```

### 409 Conflict
```json
{
  "error": {
    "code": "CONFLICT",
    "message": "Resource conflict",
    "details": {
      "reason": "Work order already assigned"
    }
  }
}
```

### 500 Internal Server Error
```json
{
  "error": {
    "code": "INTERNAL_ERROR",
    "message": "An unexpected error occurred"
  }
}
```

---

## Rate Limiting

API requests are rate limited:
- **Authenticated requests**: 1000 requests per hour
- **Unauthenticated requests**: 100 requests per hour

Rate limit information is included in response headers:
```
X-RateLimit-Limit: 1000
X-RateLimit-Remaining: 998
X-RateLimit-Reset: 1704110400
```

---

## Pagination

All list endpoints support pagination:

**Request Parameters:**
- `page` (int): Page number (default: 1)
- `limit` (int): Items per page (default: 20, max: 100)

**Response Headers:**
```
X-Total-Count: 150
X-Page-Count: 8
Link: <https://api.maagi.com/api/v1/maintenance/requests?page=2>; rel="next"
```

---

## Webhooks

Configure webhooks to receive real-time notifications:

### Webhook Events
- `maintenance_request.created`
- `maintenance_request.approved`
- `maintenance_request.completed`
- `work_order.created`
- `work_order.assigned`
- `work_order.completed`
- `contractor.performance_alert`

### Webhook Payload
```json
{
  "event": "maintenance_request.created",
  "timestamp": "2024-01-15T10:30:00Z",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440002",
    "title": "Leaking faucet in kitchen",
    "status": "pending",
    "priority": "medium"
  }
}
```

---

## API Versioning

The API version is included in the URL path: `/api/v1/`

Deprecated endpoints will include a deprecation header:
```
X-API-Deprecation: true
X-API-Deprecation-Date: 2024-12-31
```