# Existing Endpoints Analysis - Agency Configuration Portal

**Date**: 2025-11-22
**Purpose**: Identify which endpoints exist and which are needed for the Agency Configuration Portal

---

## Summary

### Team Invitations ✅ **REUSE EXISTING**
All team invitation endpoints **already exist** under `/api/v1/users/invitations/*`

### Notification Schedules ❌ **NEED NEW ENDPOINTS**
No generic notification schedule endpoints exist. Financial module has invoice-specific schedules only.

---

## Team Invitation Endpoints

### ✅ Existing Endpoints (User Module)

**Location**: `internal/modules/user/interfaces/http/handlers/team_invitation_handler.go`

| Method | Endpoint | Handler | Status |
|--------|----------|---------|--------|
| **GET** | `/api/v1/users/invitations` | `ListInvitations` | ✅ Complete |
| **POST** | `/api/v1/users/invitations/bulk` | `CreateBulkInvitations` | ✅ Complete |
| **POST** | `/api/v1/users/invitations/:id/resend` | `ResendInvitation` | ✅ Complete |
| **DELETE** | `/api/v1/users/invitations/:id` | `RevokeInvitation` | ✅ Complete |
| **POST** | `/api/v1/users/invitations/accept` | `AcceptInvitation` | ✅ Complete (public) |

### Features Already Implemented

#### 1. List Invitations
```go
// GET /api/v1/users/invitations
// Filters: status, email, role, limit, offset
ListInvitations(c *gin.Context)
```

**Query Parameters**:
- `status` - Filter by invitation status (pending, accepted, expired, revoked)
- `email` - Filter by email
- `role` - Filter by role
- `limit` - Pagination limit (default: 10)
- `offset` - Pagination offset (default: 0)

**Response**:
```json
{
  "success": true,
  "message": "Invitations retrieved successfully",
  "data": {
    "invitations": [
      {
        "id": "uuid",
        "email": "user@example.com",
        "role": "agency_manager",
        "invited_by": "uuid",
        "status": "pending",
        "expires_at": "2025-12-01T00:00:00Z",
        "created_at": "2025-11-22T00:00:00Z"
      }
    ],
    "count": 1
  }
}
```

#### 2. Bulk Create Invitations
```go
// POST /api/v1/users/invitations/bulk
CreateBulkInvitations(c *gin.Context)
```

**Request**:
```json
{
  "invitations": [
    {
      "email": "manager@example.com",
      "role": "agency_manager"
    },
    {
      "email": "agent@example.com",
      "role": "property_agent"
    }
  ]
}
```

**Response**:
```json
{
  "success": true,
  "message": "Invitations processed successfully",
  "data": {
    "successful": [...],
    "failed": [...],
    "summary": {
      "total": 2,
      "successful": 2,
      "failed": 0,
      "email_send_failures": 0
    }
  }
}
```

#### 3. Resend Invitation
```go
// POST /api/v1/users/invitations/:id/resend
ResendInvitation(c *gin.Context)
```

**Response**:
```json
{
  "success": true,
  "message": "Invitation resent successfully",
  "data": {
    "invitation_id": "uuid"
  }
}
```

#### 4. Revoke Invitation
```go
// DELETE /api/v1/users/invitations/:id
RevokeInvitation(c *gin.Context)
```

**Response**:
```json
{
  "success": true,
  "message": "Invitation revoked successfully",
  "data": {
    "invitation_id": "uuid"
  }
}
```

#### 5. Accept Invitation
```go
// POST /api/v1/users/invitations/accept (public)
AcceptInvitation(c *gin.Context)
```

**Request**:
```json
{
  "token": "invitation-token-here"
}
```

---

### ❌ Proposed Endpoints (Not Needed - Use Existing!)

The roadmap proposed creating these under `/api/v1/configuration/team/invitations`:

| Proposed | Existing Alternative | Action |
|----------|---------------------|--------|
| `GET /api/v1/configuration/team/invitations` | `GET /api/v1/users/invitations` | ✅ **Use existing** |
| `POST /api/v1/configuration/team/invitations` | `POST /api/v1/users/invitations/bulk` | ✅ **Use existing** |
| `POST /api/v1/configuration/team/invitations/:id/resend` | `POST /api/v1/users/invitations/:id/resend` | ✅ **Use existing** |
| `POST /api/v1/configuration/team/invitations/:id/revoke` | `DELETE /api/v1/users/invitations/:id` | ✅ **Use existing** |
| `POST /api/v1/configuration/team/invitations/bulk` | `POST /api/v1/users/invitations/bulk` | ✅ **Use existing** |

### Recommendation: **REUSE EXISTING ENDPOINTS**

**Reasons**:
1. ✅ All functionality already exists
2. ✅ Already follows API guidelines (`presentation.SendSuccessResponse()`)
3. ✅ Already has tenant isolation
4. ✅ Already has proper error handling
5. ✅ Frontend service already implemented (`teamInvitationApi.ts`)
6. ✅ Complete with email sending, token generation, expiration

**Frontend Integration**:
```typescript
// frontend/maagi-ui-final/src/services/teamInvitationApi.ts
// Already implemented and working!

export const teamInvitationApi = {
  bulkInvite: (invitations) => apiClient.post('/api/v1/users/invitations/bulk', { invitations }),
  listInvitations: (params) => apiClient.get('/api/v1/users/invitations', { params }),
  resendInvitation: (invitationId) => apiClient.post(`/api/v1/users/invitations/${invitationId}/resend`),
  revokeInvitation: (invitationId) => apiClient.delete(`/api/v1/users/invitations/${invitationId}`),
  acceptInvitation: (token) => apiClient.post('/api/v1/users/invitations/accept', { token })
}
```

---

## Notification Schedule Endpoints

### ❌ No Generic Schedule Endpoints Exist

### Existing: Financial Module Only

**Location**: `internal/modules/financial/presentation/handlers/recurring_schedule_handler.go`

These endpoints are **invoice-specific** and not reusable for generic notification schedules:

| Method | Endpoint | Purpose |
|--------|----------|---------|
| POST | `/api/v1/recurring-schedules` | Create **invoice** schedule |
| GET | `/api/v1/recurring-schedules/:id` | Get **invoice** schedule |
| PUT | `/api/v1/recurring-schedules/:id` | Update **invoice** schedule |
| POST | `/api/v1/recurring-schedules/:id/pause` | Pause **invoice** schedule |
| POST | `/api/v1/recurring-schedules/:id/resume` | Resume **invoice** schedule |
| POST | `/api/v1/recurring-schedules/:id/cancel` | Cancel **invoice** schedule |
| GET | `/api/v1/recurring-schedules` | List **invoice** schedules |
| GET | `/api/v1/recurring-schedules/:id/preview` | Preview next **invoice** |
| GET | `/api/v1/recurring-schedules/stats` | Get **invoice** schedule stats |

**Why Not Reusable**:
- Tied to `RecurringInvoiceSchedule` domain model
- Invoice-specific fields (clientID, invoiceTitle, items, taxRate, etc.)
- Generates PDF invoices, not notifications
- Uses `RecurringInvoiceGenerationService`

---

### ✅ New Endpoints Needed

For the Agency Configuration Portal, we need **new generic schedule endpoints** under `/api/v1/schedules`:

#### Schedule Definitions (System-Level)

| Method | Endpoint | Type | Status Code | Purpose |
|--------|----------|------|-------------|---------|
| GET | `/api/v1/schedules/definitions` | **Sync** | 200 | List available schedule types |
| GET | `/api/v1/schedules/definitions/:type` | **Sync** | 200 | Get schedule definition details |

**Example Response**:
```json
{
  "success": true,
  "message": "Schedule definitions retrieved successfully",
  "data": {
    "definitions": [
      {
        "id": "uuid",
        "schedule_type": "rent_reminder",
        "name": "Rent Payment Reminders",
        "description": "Automated rent payment reminder notifications",
        "category": "notification",
        "event_type": "schedule.rent_reminder.triggered",
        "is_system_schedule": true,
        "available_channels": ["email", "sms", "whatsapp"],
        "configurable_fields": ["days_before", "time", "channels"]
      }
    ],
    "count": 5
  }
}
```

#### Tenant Schedules (Per-Agency Configuration)

| Method | Endpoint | Type | Status Code | Purpose |
|--------|----------|------|-------------|---------|
| GET | `/api/v1/schedules` | **Sync** | 200 | List tenant's active schedules |
| GET | `/api/v1/schedules/:id` | **Sync** | 200 | Get specific schedule details |
| POST | `/api/v1/schedules` | **Sync + Event** | 201 | Create/activate schedule |
| PUT | `/api/v1/schedules/:id` | **Sync + Event** | 200 | Update schedule configuration |
| DELETE | `/api/v1/schedules/:id` | **Sync + Event** | 204 | Deactivate schedule |
| POST | `/api/v1/schedules/:id/pause` | **Sync + Event** | 200 | Temporarily pause schedule |
| POST | `/api/v1/schedules/:id/resume` | **Sync + Event** | 200 | Resume paused schedule |
| POST | `/api/v1/schedules/:id/test` | **Async** | 202 | Send test notification |
| GET | `/api/v1/schedules/:id/history` | **Sync** | 200 | Get execution history |
| GET | `/api/v1/schedules/upcoming` | **Sync** | 200 | Preview upcoming executions |

---

## Endpoint Details with Async/Sync Behavior

### Synchronous Endpoints (Immediate Response)

These return data immediately from database queries or calculations:

#### 1. List Schedule Definitions
```http
GET /api/v1/schedules/definitions
Authorization: Bearer <token>
```

**Response (200 OK)**:
```json
{
  "success": true,
  "message": "Schedule definitions retrieved successfully",
  "data": {
    "definitions": [
      {
        "id": "uuid",
        "schedule_type": "rent_reminder",
        "name": "Rent Payment Reminders",
        "category": "notification",
        "available_channels": ["email", "sms", "whatsapp"]
      }
    ],
    "count": 5
  }
}
```

#### 2. Get Schedule Definition Details
```http
GET /api/v1/schedules/definitions/:type
Authorization: Bearer <token>
```

**Response (200 OK)**:
```json
{
  "success": true,
  "message": "Schedule definition retrieved successfully",
  "data": {
    "id": "uuid",
    "schedule_type": "rent_reminder",
    "name": "Rent Payment Reminders",
    "description": "Automated rent payment reminder notifications",
    "category": "notification",
    "event_type": "schedule.rent_reminder.triggered",
    "event_stream": "notification-events",
    "default_cron_expression": "0 9 * * *",
    "available_channels": ["email", "sms", "whatsapp"],
    "configurable_fields": {
      "days_before": {
        "type": "array",
        "description": "Days before due date to send reminders",
        "default": [7, 3, 1],
        "validation": {
          "min": 1,
          "max": 30
        }
      },
      "time": {
        "type": "string",
        "description": "Time of day to send (HH:MM format)",
        "default": "09:00"
      }
    }
  }
}
```

#### 3. List Tenant Schedules
```http
GET /api/v1/schedules?status=active&limit=20&offset=0
Authorization: Bearer <token>
```

**Query Parameters**:
- `status` - Filter by status (active, paused, all)
- `category` - Filter by category (notification, financial, reporting)
- `limit` - Pagination limit (default: 20)
- `offset` - Pagination offset (default: 0)

**Response (200 OK)**:
```json
{
  "success": true,
  "message": "Schedules retrieved successfully",
  "data": {
    "schedules": [
      {
        "id": "uuid",
        "schedule_type": "rent_reminder",
        "name": "Rent Payment Reminders",
        "timezone": "America/New_York",
        "cron_expression": "0 9 * * *",
        "is_active": true,
        "next_run_at": "2025-11-23T09:00:00-05:00",
        "last_run_at": "2025-11-22T09:00:00-05:00",
        "config": {
          "days_before": [7, 3, 1],
          "time": "09:00",
          "channels": ["email", "sms"]
        },
        "created_at": "2025-11-01T10:00:00Z"
      }
    ],
    "count": 1,
    "total": 3
  }
}
```

#### 4. Get Schedule Details
```http
GET /api/v1/schedules/:id
Authorization: Bearer <token>
```

**Response (200 OK)**:
```json
{
  "success": true,
  "message": "Schedule retrieved successfully",
  "data": {
    "id": "uuid",
    "schedule_type": "rent_reminder",
    "name": "Rent Payment Reminders",
    "description": "Send automated reminders 7, 3, and 1 days before rent due",
    "timezone": "America/New_York",
    "cron_expression": "0 9 * * *",
    "is_active": true,
    "next_run_at": "2025-11-23T09:00:00-05:00",
    "last_run_at": "2025-11-22T09:00:00-05:00",
    "config": {
      "days_before": [7, 3, 1],
      "time": "09:00",
      "channels": ["email", "sms"],
      "template_id": "uuid"
    },
    "stats": {
      "total_executions": 45,
      "successful_executions": 43,
      "failed_executions": 2,
      "last_execution_status": "completed"
    },
    "created_at": "2025-11-01T10:00:00Z",
    "updated_at": "2025-11-20T15:30:00Z"
  }
}
```

#### 5. Get Execution History
```http
GET /api/v1/schedules/:id/history?limit=50&offset=0
Authorization: Bearer <token>
```

**Query Parameters**:
- `status` - Filter by execution status (completed, failed)
- `limit` - Pagination limit (default: 50)
- `offset` - Pagination offset (default: 0)

**Response (200 OK)**:
```json
{
  "success": true,
  "message": "Execution history retrieved successfully",
  "data": {
    "executions": [
      {
        "id": "uuid",
        "executed_at": "2025-11-22T09:00:00-05:00",
        "completed_at": "2025-11-22T09:02:15-05:00",
        "status": "completed",
        "duration_ms": 135000,
        "items_processed": 247,
        "items_successful": 245,
        "items_failed": 2,
        "event_id": "uuid",
        "execution_errors": [
          {
            "renter_id": "uuid",
            "error": "Invalid email address",
            "channel": "email"
          }
        ]
      }
    ],
    "count": 1,
    "total": 45
  }
}
```

#### 6. Preview Upcoming Executions
```http
GET /api/v1/schedules/upcoming?schedule_id=uuid&count=10
Authorization: Bearer <token>
```

**Query Parameters**:
- `schedule_id` - Specific schedule (optional, omit for all schedules)
- `count` - Number of upcoming executions to show (default: 10)

**Response (200 OK)**:
```json
{
  "success": true,
  "message": "Upcoming executions calculated successfully",
  "data": {
    "upcoming": [
      {
        "schedule_id": "uuid",
        "schedule_name": "Rent Payment Reminders",
        "execution_time": "2025-11-23T09:00:00-05:00",
        "trigger_reason": "7 days before rent due (2025-11-30)",
        "estimated_recipients": 247
      },
      {
        "schedule_id": "uuid",
        "schedule_name": "Rent Payment Reminders",
        "execution_time": "2025-11-27T09:00:00-05:00",
        "trigger_reason": "3 days before rent due (2025-11-30)",
        "estimated_recipients": 247
      }
    ],
    "count": 2
  }
}
```

---

### Sync + Event Endpoints (Immediate DB Update + Scheduler Event)

These update the database immediately and return success, then trigger scheduler updates via events:

#### 1. Create Schedule
```http
POST /api/v1/schedules
Content-Type: application/json
Authorization: Bearer <token>

{
  "schedule_definition_id": "uuid",
  "config": {
    "days_before": [7, 3, 1],
    "time": "09:00",
    "channels": ["email", "sms"],
    "template_id": "uuid"
  },
  "is_active": true
}
```

**Response (201 Created)**:
```json
{
  "success": true,
  "message": "Schedule created successfully",
  "data": {
    "id": "uuid",
    "schedule_type": "rent_reminder",
    "name": "Rent Payment Reminders",
    "timezone": "America/New_York",
    "cron_expression": "0 9 * * *",
    "is_active": true,
    "next_run_at": "2025-11-23T09:00:00-05:00",
    "config": {
      "days_before": [7, 3, 1],
      "time": "09:00",
      "channels": ["email", "sms"]
    },
    "created_at": "2025-11-22T10:00:00Z"
  }
}
```

**What happens**:
1. ✅ Schedule record created in `messaging.tenant_schedules` (immediate)
2. ✅ Response returned to client (201 Created)
3. 🔄 `ScheduleCreatedEvent` published to NATS (background)
4. 🔄 Universal Scheduler registers cron job (background)

#### 2. Update Schedule
```http
PUT /api/v1/schedules/:id
Content-Type: application/json
Authorization: Bearer <token>

{
  "config": {
    "days_before": [14, 7, 3, 1],
    "time": "10:00",
    "channels": ["email", "sms", "whatsapp"]
  }
}
```

**Response (200 OK)**:
```json
{
  "success": true,
  "message": "Schedule updated successfully",
  "data": {
    "id": "uuid",
    "schedule_type": "rent_reminder",
    "cron_expression": "0 10 * * *",
    "is_active": true,
    "next_run_at": "2025-11-23T10:00:00-05:00",
    "config": {
      "days_before": [14, 7, 3, 1],
      "time": "10:00",
      "channels": ["email", "sms", "whatsapp"]
    },
    "updated_at": "2025-11-22T14:30:00Z"
  }
}
```

**What happens**:
1. ✅ Schedule record updated in database (immediate)
2. ✅ Response returned to client (200 OK)
3. 🔄 `ScheduleUpdatedEvent` published to NATS (background)
4. 🔄 Universal Scheduler reloads cron job with new config (background)

#### 3. Pause Schedule
```http
POST /api/v1/schedules/:id/pause
Authorization: Bearer <token>
```

**Response (200 OK)**:
```json
{
  "success": true,
  "message": "Schedule paused successfully",
  "data": {
    "id": "uuid",
    "is_active": false,
    "paused_at": "2025-11-22T14:30:00Z"
  }
}
```

**What happens**:
1. ✅ `is_active = false` in database (immediate)
2. ✅ Response returned to client (200 OK)
3. 🔄 `SchedulePausedEvent` published (background)
4. 🔄 Universal Scheduler stops cron job (background)

#### 4. Resume Schedule
```http
POST /api/v1/schedules/:id/resume
Authorization: Bearer <token>
```

**Response (200 OK)**:
```json
{
  "success": true,
  "message": "Schedule resumed successfully",
  "data": {
    "id": "uuid",
    "is_active": true,
    "next_run_at": "2025-11-23T09:00:00-05:00",
    "resumed_at": "2025-11-22T15:00:00Z"
  }
}
```

**What happens**:
1. ✅ `is_active = true`, calculate `next_run_at` (immediate)
2. ✅ Response returned to client (200 OK)
3. 🔄 `ScheduleResumedEvent` published (background)
4. 🔄 Universal Scheduler restarts cron job (background)

#### 5. Delete Schedule
```http
DELETE /api/v1/schedules/:id
Authorization: Bearer <token>
```

**Response (204 No Content)**:
```
(empty body)
```

**What happens**:
1. ✅ Schedule record deleted from database (immediate)
2. ✅ Response returned to client (204 No Content)
3. 🔄 `ScheduleDeletedEvent` published (background)
4. 🔄 Universal Scheduler unregisters cron job (background)

---

### Async Endpoints (Background Processing)

These queue work for background processing and return immediately:

#### 1. Send Test Notification
```http
POST /api/v1/schedules/:id/test
Content-Type: application/json
Authorization: Bearer <token>

{
  "recipient_type": "self",
  "channels": ["email", "sms"]
}
```

**Response (202 Accepted)**:
```json
{
  "success": true,
  "message": "Test notification queued successfully",
  "data": {
    "test_id": "uuid",
    "schedule_id": "uuid",
    "recipient": "manager@agency.com",
    "channels": ["email", "sms"],
    "status": "queued",
    "queued_at": "2025-11-22T15:30:00Z"
  }
}
```

**What happens**:
1. ✅ `TestNotificationEvent` stored in `messaging.event_outbox` (immediate)
2. ✅ Response returned to client (202 Accepted)
3. 🔄 Outbox publisher sends event to NATS (background)
4. 🔄 Notification handler processes event (background)
5. 🔄 Multi-channel sending (email, SMS, WhatsApp) (background)
6. 🔄 Delivery status updated (background)

**Optional: Check Test Status** (if needed):
```http
GET /api/v1/schedules/tests/:test_id
Authorization: Bearer <token>
```

**Response (200 OK)**:
```json
{
  "success": true,
  "data": {
    "test_id": "uuid",
    "status": "completed",
    "channels_sent": {
      "email": {
        "status": "delivered",
        "sent_at": "2025-11-22T15:30:15Z",
        "delivered_at": "2025-11-22T15:30:18Z"
      },
      "sms": {
        "status": "delivered",
        "sent_at": "2025-11-22T15:30:16Z",
        "delivered_at": "2025-11-22T15:30:19Z"
      }
    },
    "completed_at": "2025-11-22T15:30:20Z"
  }
}
```

---

## Implementation Requirements

### 1. Team Invitations - NO WORK NEEDED ✅

**Action**: Update roadmap to reference existing endpoints

**Frontend**:
- ✅ Services already exist (`teamInvitationApi.ts`)
- ✅ Just need UI components (already planned in Phase 2)

**Backend**:
- ✅ All endpoints exist
- ✅ All business logic exists
- ✅ Database table exists (`user_management.team_invitations`)

---

### 2. Notification Schedules - NEW ENDPOINTS NEEDED ❌

**Action**: Implement new schedule configuration endpoints

**Backend Tasks**:

#### Sprint 1: Database & Domain (Week 1)
```bash
# Create migration
internal/infrastructure/database/migrations/20251123000001_create_scheduling_infrastructure.sql

# Domain models
internal/shared/domain/scheduling/
├── schedule_definition.go
├── tenant_schedule.go
└── repositories.go
```

#### Sprint 2: Application Services (Week 2)
```bash
# Services
internal/modules/configuration/application/services/
├── schedule_definition_service.go
└── tenant_schedule_service.go
```

#### Sprint 3: HTTP Handlers (Week 3)
```bash
# Handlers
internal/modules/configuration/interfaces/http/handlers/
├── schedule_definition_handler.go
└── tenant_schedule_handler.go

# Routes
internal/modules/configuration/interfaces/http/routes/
└── schedule_routes.go
```

**Frontend Tasks**:

#### Sprint 4: Services & Stores (Week 4)
```bash
frontend/maagi-ui/src/services/
└── notificationSchedule.service.ts

frontend/maagi-ui/src/stores/
└── scheduleStore.ts
```

#### Sprint 5: UI Components (Weeks 5-6)
```bash
frontend/maagi-ui/src/views/configuration/
├── NotificationSchedulesList.vue
└── ScheduleConfigurationModal.vue

frontend/maagi-ui/src/components/schedules/
├── ScheduleCard.vue
├── TimingConfiguration.vue
├── ChannelSelector.vue
└── SchedulePreview.vue
```

---

## Updated Roadmap

### Phase 2: Team Management (Weeks 4-5)

#### Sprint 2.1: Backend - **SKIP** ✅
**No work needed** - all endpoints exist

#### Sprint 2.2: Frontend (Week 4-5)
- [ ] Create configuration module structure
- [ ] Build team invitation UI components (use existing API)
- [ ] Add i18n translations (EN/FR)
- [ ] Write E2E tests

**API Integration**:
```typescript
import { teamInvitationApi } from '@/services/teamInvitationApi'

// Use existing endpoints
const invitations = await teamInvitationApi.listInvitations({ status: 'pending' })
await teamInvitationApi.bulkInvite([{ email: 'user@example.com', role: 'agent' }])
```

---

### Phase 3: Notification Scheduling (Weeks 6-8)

#### Sprint 3.1: Backend - Schedule Infrastructure (Weeks 6-7)
- [ ] Create database migration for `messaging.schedule_definitions`, `messaging.tenant_schedules`
- [ ] Implement domain models and repositories
- [ ] Create application services
- [ ] Implement HTTP handlers
- [ ] Register routes
- [ ] Write API tests

**New Endpoints** (9 total):
- Schedule Definitions: 2 endpoints
- Tenant Schedules: 7 endpoints

#### Sprint 3.2: Frontend - Schedule Configuration UI (Week 8)
- [ ] Create schedule service adapters
- [ ] Build schedule configuration components
- [ ] Add timezone handling
- [ ] Implement test notification feature
- [ ] Add i18n translations
- [ ] Write E2E tests

---

## Conclusion

### Team Invitations ✅ **FULLY IMPLEMENTED**

**What exists**:
- ✅ Complete backend API (`/api/v1/users/invitations/*`)
- ✅ Database table (`user_management.team_invitations`)
- ✅ Frontend service (`teamInvitationApi.ts`)
- ✅ Email sending, token generation, expiration handling

**What's needed**:
- 🎨 UI components only (planned in Phase 2)

**Effort savings**: **~1 week backend work eliminated**

---

### Notification Schedules ❌ **NEEDS IMPLEMENTATION**

**What exists**:
- ⚠️ Invoice-specific schedules only (not reusable)
- ✅ `messaging.event_outbox` and `messaging.event_inbox` tables

**What's needed**:
- 🔨 Complete backend implementation (3-4 weeks)
- 🎨 Complete frontend implementation (2-3 weeks)

**Total effort**: **5-7 weeks** (as originally estimated)

---

## Recommendations

1. **✅ Update IMPLEMENTATION_ROADMAP.md** to remove duplicate team invitation endpoints
2. **✅ Focus backend effort on notification schedules** (the real gap)
3. **✅ Frontend can start with team invitations UI** while backend works on schedules
4. **✅ Consider parallel development**: Frontend (team UI) + Backend (schedules)

**Revised Timeline**:
- Original: 12-14 weeks
- With reuse: **11-13 weeks** (1 week saved on team invitation backend)
