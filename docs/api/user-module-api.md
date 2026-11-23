# User Module API Documentation

## Overview

The User Module provides comprehensive user management, preferences, communication tracking, and activity monitoring capabilities for the MAAGI real estate management system. All endpoints support multi-tenant architecture with row-level security.

## Base URL
```
/api/v1/users
```

## Authentication
All endpoints require Bearer token authentication:
```http
Authorization: Bearer <jwt-token>
```

## Multi-Tenancy
All requests automatically filter data by tenant ID extracted from the JWT token.

---

# User Preferences APIs

## Get User Preferences
Retrieve user preferences and settings.

**GET** `/api/v1/users/{id}/preferences`

### Parameters
- `id` (string, required): User ID

### Response
```json
{
  "id": "uuid",
  "user_id": "uuid",
  "tenant_id": "uuid",
  "theme": "light",
  "language": "fr",
  "timezone": "Africa/Dakar",
  "date_format": "DD/MM/YYYY",
  "time_format": "24h",
  "currency": "XOF",
  "email_enabled": true,
  "sms_enabled": false,
  "push_enabled": true,
  "property_alerts": true,
  "maintenance_alerts": true,
  "financial_alerts": true,
  "rental_alerts": true,
  "marketing_emails": false,
  "system_notifications": true,
  "profile_visibility": "team",
  "share_analytics": true,
  "share_usage_data": true,
  "default_dashboard": "overview",
  "dashboard_layout": {},
  "favorite_reports": [],
  "saved_searches": [
    {
      "id": "uuid",
      "name": "My Properties",
      "query": "property search",
      "filters": {},
      "created_at": "2025-08-12T20:30:00Z",
      "last_used_at": "2025-08-12T20:30:00Z",
      "usage_count": 5
    }
  ],
  "recent_searches": ["recent search terms"],
  "working_hours": {
    "monday": {
      "start_time": "09:00",
      "end_time": "18:00",
      "is_working": true
    },
    "timezone": "Africa/Dakar"
  },
  "auto_assign_leads": true,
  "max_concurrent_leads": 10,
  "preferred_areas": ["Dakar", "Thiès"],
  "custom_fields": {},
  "metadata": {},
  "created_at": "2025-08-12T20:30:00Z",
  "updated_at": "2025-08-12T20:30:00Z"
}
```

## Update UI Preferences
Update user interface preferences.

**PUT** `/api/v1/users/{id}/preferences/ui`

### Request Body
```json
{
  "theme": "dark",
  "language": "en",
  "timezone": "Europe/Paris",
  "date_format": "MM/DD/YYYY",
  "time_format": "12h",
  "currency": "EUR"
}
```

### Response
```json
{
  "message": "UI preferences updated successfully"
}
```

## Update Notification Preferences
Update notification settings.

**PUT** `/api/v1/users/{id}/preferences/notifications`

### Request Body
```json
{
  "email_enabled": true,
  "sms_enabled": false,
  "push_enabled": true,
  "property_alerts": true,
  "maintenance_alerts": true,
  "financial_alerts": true,
  "rental_alerts": true,
  "marketing_emails": false,
  "system_notifications": true
}
```

### Response
```json
{
  "message": "Notification preferences updated successfully"
}
```

## Update Working Hours
Update user working hours.

**PUT** `/api/v1/users/{id}/preferences/working-hours`

### Request Body
```json
{
  "working_hours": {
    "monday": {
      "start_time": "08:00",
      "end_time": "17:00",
      "is_working": true,
      "break": {
        "start_time": "12:00",
        "end_time": "13:00"
      }
    },
    "tuesday": {
      "start_time": "08:00",
      "end_time": "17:00",
      "is_working": true
    },
    "wednesday": {
      "start_time": "08:00",
      "end_time": "17:00",
      "is_working": true
    },
    "thursday": {
      "start_time": "08:00",
      "end_time": "17:00",
      "is_working": true
    },
    "friday": {
      "start_time": "08:00",
      "end_time": "17:00",
      "is_working": true
    },
    "saturday": {
      "is_working": false
    },
    "sunday": {
      "is_working": false
    },
    "timezone": "Africa/Dakar"
  }
}
```

### Response
```json
{
  "message": "Working hours updated successfully"
}
```

## Saved Searches Management

### Add Saved Search
**POST** `/api/v1/users/{id}/preferences/saved-searches`

#### Request Body
```json
{
  "name": "Luxury Properties",
  "query": "luxury property search",
  "filters": {
    "type": "house",
    "min_price": 500000,
    "location": "Dakar"
  }
}
```

### Remove Saved Search
**DELETE** `/api/v1/users/{id}/preferences/saved-searches/{searchId}`

### Use Saved Search
**POST** `/api/v1/users/{id}/preferences/saved-searches/{searchId}/use`

## Recent Searches

### Add Recent Search
**POST** `/api/v1/users/{id}/preferences/recent-searches`

#### Request Body
```json
{
  "search_term": "3 bedroom apartment Dakar"
}
```

## Dashboard Management

### Update Dashboard Layout
**PUT** `/api/v1/users/{id}/preferences/dashboard-layout`

#### Request Body
```json
{
  "layout": {
    "widgets": [
      {
        "id": "properties",
        "position": { "x": 0, "y": 0, "w": 6, "h": 4 }
      },
      {
        "id": "analytics",
        "position": { "x": 6, "y": 0, "w": 6, "h": 4 }
      }
    ]
  }
}
```

## Favorite Reports

### Add Favorite Report
**POST** `/api/v1/users/{id}/preferences/favorite-reports`

#### Request Body
```json
{
  "report_id": "monthly-revenue-report"
}
```

### Remove Favorite Report
**DELETE** `/api/v1/users/{id}/preferences/favorite-reports/{reportId}`

## Utility Endpoints

### Check Working Status
**GET** `/api/v1/users/{id}/working-status`

#### Response
```json
{
  "is_working": true,
  "user_id": "uuid"
}
```

### Reset to Defaults
**POST** `/api/v1/users/{id}/preferences/reset`

#### Response
```json
{
  "message": "Preferences reset to defaults successfully"
}
```

## Bulk Operations

### Get Users by Theme
**GET** `/api/v1/users/preferences/theme/{theme}`

### Get Users by Language
**GET** `/api/v1/users/preferences/language/{language}`

### Bulk Update Notifications
**PUT** `/api/v1/users/preferences/notifications/bulk`

#### Request Body
```json
{
  "user_ids": ["uuid1", "uuid2"],
  "preferences": {
    "email_enabled": false,
    "sms_enabled": true
  }
}
```

---

# User Communication APIs

## Track Communication
Create a new communication record.

**POST** `/api/v1/users/{id}/communications`

### Request Body
```json
{
  "type": "welcome",
  "channel": "email",
  "direction": "outbound",
  "to_address": "user@example.com",
  "subject": "Welcome to MAAGI",
  "content": "Welcome message content",
  "template": "welcome_template",
  "variables": {
    "name": "John Doe",
    "company": "ABC Properties"
  },
  "priority": "normal",
  "tags": ["onboarding"],
  "metadata": {}
}
```

### Response
```json
{
  "id": "uuid",
  "user_id": "uuid",
  "type": "welcome",
  "channel": "email",
  "direction": "outbound",
  "status": "draft",
  "to_address": "user@example.com",
  "subject": "Welcome to MAAGI",
  "content": "Welcome message content",
  "template": "welcome_template",
  "variables": {},
  "priority": "normal",
  "tags": ["onboarding"],
  "created_at": "2025-08-12T20:30:00Z"
}
```

## Get User Communications
**GET** `/api/v1/users/{id}/communications`

### Query Parameters
- `limit` (int, optional): Number of results (default: 20)
- `offset` (int, optional): Pagination offset (default: 0)
- `channel` (string, optional): Filter by channel
- `status` (string, optional): Filter by status
- `type` (string, optional): Filter by communication type

## Update Communication Status

### Mark as Sent
**PUT** `/api/v1/communications/{id}/sent`

#### Request Body
```json
{
  "external_id": "provider-message-id"
}
```

### Mark as Delivered
**PUT** `/api/v1/communications/{id}/delivered`

### Mark as Read
**PUT** `/api/v1/communications/{id}/read`

### Mark as Clicked
**PUT** `/api/v1/communications/{id}/clicked`

### Mark as Failed
**PUT** `/api/v1/communications/{id}/failed`

#### Request Body
```json
{
  "failure_reason": "Invalid email address"
}
```

### Mark as Bounced
**PUT** `/api/v1/communications/{id}/bounced`

#### Request Body
```json
{
  "failure_reason": "Email bounced - mailbox full"
}
```

## Communication Management

### Schedule Retry
**POST** `/api/v1/communications/{id}/retry`

#### Request Body
```json
{
  "retry_after_minutes": 30
}
```

### Add Attachment
**POST** `/api/v1/communications/{id}/attachments`

#### Request Body
```json
{
  "file_name": "contract.pdf",
  "content_type": "application/pdf",
  "url": "https://storage.example.com/contract.pdf",
  "storage_path": "/storage/contracts/contract.pdf",
  "size": 1024000
}
```

### Remove Attachment
**DELETE** `/api/v1/communications/{id}/attachments/{attachmentId}`

### Add Tag
**POST** `/api/v1/communications/{id}/tags`

#### Request Body
```json
{
  "tag": "urgent"
}
```

### Remove Tag
**DELETE** `/api/v1/communications/{id}/tags/{tag}`

## Communication Analytics

### Get Delivery Metrics
**GET** `/api/v1/communications/{id}/metrics`

#### Response
```json
{
  "sent_at": "2025-08-12T20:30:00Z",
  "delivery_time_seconds": 30,
  "read_time_seconds": 300,
  "click_time_seconds": 600,
  "retry_count": 0,
  "status": "read"
}
```

### Get Communication Statistics
**GET** `/api/v1/users/{id}/communications/stats`

#### Query Parameters
- `period` (string): Time period (7d, 30d, 90d)

#### Response
```json
{
  "total_sent": 150,
  "delivery_rate": 98.5,
  "open_rate": 45.2,
  "click_rate": 12.8,
  "bounce_rate": 1.5,
  "by_channel": {
    "email": 120,
    "sms": 25,
    "push": 5
  }
}
```

---

# User Activity APIs

## Track Activity
Record a user activity with full context.

**POST** `/api/v1/users/{id}/activities`

### Request Body
```json
{
  "action": "property_view",
  "resource": "property",
  "resource_id": "property-uuid",
  "category": "property",
  "severity": "info",
  "description": "User viewed property details",
  "changes": [
    {
      "field": "view_count",
      "old_value": 5,
      "new_value": 6,
      "action": "updated"
    }
  ],
  "tags": ["user_engagement"],
  "metadata": {
    "property_type": "apartment",
    "location": "Dakar"
  }
}
```

### Response
```json
{
  "id": "uuid",
  "user_id": "uuid",
  "tenant_id": "uuid",
  "action": "property_view",
  "resource": "property",
  "resource_id": "property-uuid",
  "category": "property",
  "severity": "info",
  "description": "User viewed property details",
  "status": "started",
  "started_at": "2025-08-12T20:30:00Z",
  "ip_address": "192.168.1.100",
  "user_agent": "Mozilla/5.0...",
  "session_id": "session-uuid",
  "request_id": "req-uuid",
  "location": {
    "country": "Senegal",
    "city": "Dakar",
    "latitude": 14.7167,
    "longitude": -17.4677,
    "timezone": "Africa/Dakar"
  },
  "device_info": {
    "device_type": "desktop",
    "os": "Windows",
    "browser": "Chrome",
    "is_mobile": false
  },
  "risk_score": 0.0,
  "changes": [
    {
      "field": "view_count",
      "old_value": 5,
      "new_value": 6,
      "action": "updated"
    }
  ],
  "tags": ["user_engagement"],
  "metadata": {
    "property_type": "apartment",
    "location": "Dakar"
  }
}
```

## Get User Activities
**GET** `/api/v1/users/{id}/activities`

### Query Parameters
- `limit` (int): Number of results (default: 20)
- `offset` (int): Pagination offset (default: 0)

## Activity Filtering
**GET** `/api/v1/activities`

### Query Parameters
- `user_ids[]` (array): Filter by user IDs
- `actions[]` (array): Filter by actions
- `resources[]` (array): Filter by resources
- `categories[]` (array): Filter by categories
- `severities[]` (array): Filter by severities
- `min_risk_score` (float): Minimum risk score
- `max_risk_score` (float): Maximum risk score
- `has_security_flags` (bool): Has security flags
- `has_compliance_flags` (bool): Has compliance flags
- `start_date` (string): Start date (RFC3339)
- `end_date` (string): End date (RFC3339)
- `tags[]` (array): Filter by tags
- `limit` (int): Number of results
- `offset` (int): Pagination offset

## Activity Management

### Complete Activity
**PUT** `/api/v1/activities/{id}/complete`

### Mark Activity as Failed
**PUT** `/api/v1/activities/{id}/fail`

#### Request Body
```json
{
  "error_message": "Database connection failed",
  "error_code": "DB_CONN_ERR"
}
```

### Add Security Flag
**POST** `/api/v1/activities/{id}/security-flags`

#### Request Body
```json
{
  "type": "suspicious_login",
  "severity": "medium",
  "description": "Login from unusual location"
}
```

## Security & Risk Analysis

### Get High Risk Activities
**GET** `/api/v1/activities/high-risk`

#### Query Parameters
- `min_risk_score` (float): Minimum risk score (default: 50.0)
- `limit` (int): Number of results
- `offset` (int): Pagination offset

### Get Suspicious Activities
**GET** `/api/v1/activities/suspicious`

#### Query Parameters
- `since` (string): Time period (RFC3339, default: last 24 hours)

### Detect Suspicious Activity
**POST** `/api/v1/users/{id}/activities/detect-suspicious`

#### Query Parameters
- `time_window` (string): Time window (e.g., "24h", "7d")

#### Response
```json
{
  "patterns": [
    {
      "type": "multiple_ip_addresses",
      "severity": "medium",
      "description": "User accessed from 6 different IP addresses",
      "count": 6
    },
    {
      "type": "high_frequency_action",
      "severity": "high",
      "description": "High frequency of 'property_view' actions",
      "count": 150,
      "action": "property_view"
    }
  ]
}
```

## Audit & Compliance

### Get Audit Trail
**GET** `/api/v1/activities/audit/{resourceType}/{resourceId}`

#### Response
```json
[
  {
    "id": "uuid",
    "user_id": "uuid",
    "action": "property_updated",
    "resource": "property",
    "resource_id": "property-uuid",
    "changes": [
      {
        "field": "price",
        "old_value": 500000,
        "new_value": 550000,
        "action": "updated"
      }
    ],
    "started_at": "2025-08-12T20:30:00Z",
    "audit_trail": [
      {
        "timestamp": "2025-08-12T20:30:00Z",
        "action": "field_updated",
        "details": {
          "field": "price",
          "old_value": 500000,
          "new_value": 550000
        },
        "user_id": "uuid"
      }
    ]
  }
]
```

### Generate Compliance Report
**GET** `/api/v1/activities/compliance-report`

#### Query Parameters
- `start_date` (string): Start date (RFC3339)
- `end_date` (string): End date (RFC3339)

#### Response
```json
{
  "tenant_id": "uuid",
  "start_date": "2025-07-01T00:00:00Z",
  "end_date": "2025-07-31T23:59:59Z",
  "generated_at": "2025-08-12T20:30:00Z",
  "summary": {
    "total_activities": 1500,
    "activities_with_flags": 25,
    "unique_user_count": 45,
    "category_breakdown": {
      "auth": 200,
      "property": 800,
      "financial": 300,
      "system": 200
    },
    "severity_breakdown": {
      "info": 1200,
      "warning": 250,
      "error": 45,
      "critical": 5
    },
    "compliance_flag_breakdown": {
      "gdpr_data_access": 15,
      "audit_required": 10
    }
  },
  "activities": "... (full activity list)"
}
```

## Analytics & Reporting

### Get User Analytics
**GET** `/api/v1/users/{id}/activities/analytics`

#### Query Parameters
- `period` (string): Analysis period (RFC3339, default: last 30 days)

#### Response
```json
{
  "summary": {
    "total_activities": 150,
    "unique_actions": 25,
    "average_session_duration": 1800,
    "most_active_hour": 14,
    "most_active_day": "tuesday"
  },
  "behavior": {
    "top_actions": [
      { "action": "property_view", "count": 45 },
      { "action": "search", "count": 30 }
    ],
    "session_patterns": {
      "average_duration": 1800,
      "bounce_rate": 15.5
    }
  },
  "trends": {
    "daily_activity": [
      { "date": "2025-08-01", "count": 12 },
      { "date": "2025-08-02", "count": 15 }
    ]
  }
}
```

### Get Security Analytics
**GET** `/api/v1/activities/analytics/security`

#### Query Parameters
- `period` (string): Analysis period (RFC3339)

### Get Performance Metrics
**GET** `/api/v1/activities/analytics/performance`

#### Query Parameters
- `period` (string): Analysis period (RFC3339)

## Search Activities
**GET** `/api/v1/activities/search`

### Query Parameters
- `q` (string): Search query
- `user_id` (string): Filter by user
- `category` (string): Filter by category
- `severity` (string): Filter by severity
- `limit` (int): Number of results
- `offset` (int): Pagination offset

---

# Error Responses

All endpoints return consistent error responses:

```json
{
  "error": "Error message describing what went wrong"
}
```

## HTTP Status Codes

- `200 OK` - Successful GET requests
- `201 Created` - Successful POST requests
- `400 Bad Request` - Invalid request data
- `401 Unauthorized` - Missing or invalid authentication
- `403 Forbidden` - Insufficient permissions
- `404 Not Found` - Resource not found
- `422 Unprocessable Entity` - Validation errors
- `500 Internal Server Error` - Server errors

---

# Data Types

## Communication Types
- `welcome` - Welcome messages
- `verification` - Email/phone verification
- `password_reset` - Password reset emails
- `invoice_generated` - Invoice notifications
- `payment_received` - Payment confirmations
- `payment_overdue` - Payment reminders
- `lease_expiring` - Lease expiration notices
- `maintenance_update` - Maintenance notifications
- `property_update` - Property change notifications
- `system_alert` - System notifications
- `marketing` - Marketing communications
- `custom` - Custom communications

## Activity Categories
- `auth` - Authentication activities
- `property` - Property-related activities
- `rental` - Rental management activities
- `financial` - Financial transactions
- `maintenance` - Maintenance activities
- `user` - User profile activities
- `system` - System activities
- `security` - Security events
- `compliance` - Compliance activities
- `integration` - External integrations

## Activity Severities
- `info` - Informational activities
- `warning` - Warning-level activities
- `error` - Error activities
- `critical` - Critical activities requiring attention

## Themes
- `light` - Light theme
- `dark` - Dark theme
- `auto` - Automatic theme based on system preference

## Languages
- `fr` - French (default for Senegal)
- `en` - English
- `wo` - Wolof

## Channels
- `email` - Email communications
- `sms` - SMS messages
- `push` - Push notifications
- `in_app` - In-application notifications
- `webhook` - Webhook notifications

---

# Rate Limits

- **User Preferences**: 100 requests per minute
- **Communications**: 1000 requests per minute
- **Activity Tracking**: 5000 requests per minute
- **Analytics**: 50 requests per minute

# Security Notes

1. All user data is automatically filtered by tenant ID
2. Activity tracking includes IP address and device fingerprinting
3. Security flags are automatically calculated based on risk patterns
4. All sensitive operations are logged for compliance
5. Personal data access is tracked for GDPR compliance

# SDKs and Examples

For implementation examples and SDK usage, see:
- [JavaScript SDK Examples](/docs/sdk/javascript-examples.md)
- [Go Client Examples](/docs/sdk/go-examples.md)
- [Python Integration Guide](/docs/sdk/python-integration.md)