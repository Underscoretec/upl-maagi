# Communication Center - Implementation Plan

**Created:** December 2, 2025
**Status:** Planning
**Module:** `internal/modules/messaging`
**Proposal:** `docs/proposals/agency-portal/communication-center/PROPOSAL.md`

---

## Executive Summary

This implementation plan extends the existing `messaging` module to provide a comprehensive Communication Center for the agency portal. The system enables agencies to communicate with property owners, renters, and internal staff through conversations, announcements, and templates.

### Key Architectural Decisions

1. **Module Name**: Keep as `messaging` (matches existing schema)
2. **Schema**: Reuse existing `messaging` schema (contains event infrastructure)
3. **Notifications**: Separate module - messaging delegates delivery
4. **Realtime**: Integrate with existing `realtime` module for WebSocket

### Dependencies

| Dependency | Status | Notes |
|------------|--------|-------|
| Notifications module | ✅ Ready | Multi-channel delivery |
| Realtime module | ✅ Ready | WebSocket/SSE |
| NATS JetStream | ✅ Ready | Event bus |
| User module | ✅ Ready | User/participant data |
| File storage | ✅ Ready | Attachments |

---

## Phase Overview

| Phase | Description | Estimated Effort | Status |
|-------|-------------|------------------|--------|
| 1 | Domain Layer & Database | 2-3 days | ⏳ Pending |
| 2 | Repository Layer | 1-2 days | ⏳ Pending |
| 3 | Application Services | 2-3 days | ⏳ Pending |
| 4 | Event Handlers & Integration | 1-2 days | ⏳ Pending |
| 5 | REST API Layer | 1-2 days | ⏳ Pending |
| 6 | Frontend Integration | 3-4 days | ⏳ Pending |

---

## Phase 1: Domain Layer & Database Migration

### Objectives
- [ ] Create database migration for domain tables
- [ ] Implement domain entities following DDD patterns
- [ ] Define domain events
- [ ] Define repository interfaces
- [ ] Achieve 100% test coverage on domain logic

### 1.1 Database Migration

**File:** `internal/infrastructure/database/migrations/YYYYMMDDHHMMSS_messaging_domain_tables.sql`

```sql
-- Tables to create (in messaging schema, alongside existing infrastructure tables):
-- messaging.conversations
-- messaging.conversation_participants
-- messaging.messages
-- messaging.announcements
-- messaging.announcement_acknowledgments
-- messaging.message_templates
```

**Acceptance Criteria:**
- [ ] Migration runs successfully on clean database
- [ ] Migration is idempotent (can run multiple times)
- [ ] Foreign key constraints validated
- [ ] Indexes created for common query patterns
- [ ] Rollback (down migration) works correctly

### 1.2 Domain Entities

| Entity | File | Description | Tests |
|--------|------|-------------|-------|
| Conversation | `domain/conversation.go` | Aggregate root for conversations | `domain/conversation_test.go` |
| Participant | `domain/participant.go` | Conversation participant entity | Included in conversation tests |
| Message | `domain/message.go` | Message entity within conversation | `domain/message_test.go` |
| Announcement | `domain/announcement.go` | Aggregate root for announcements | `domain/announcement_test.go` |
| Acknowledgment | `domain/acknowledgment.go` | Announcement read receipt | Included in announcement tests |
| Template | `domain/template.go` | Message template aggregate | `domain/template_test.go` |

#### Conversation Aggregate

```go
// domain/conversation.go
type Conversation struct {
    domain.AggregateRoot

    Subject      string
    Type         ConversationType    // direct, group, support
    Status       ConversationStatus  // active, archived, closed
    PropertyID   *domain.ID          // Optional property context
    ContextType  *string             // maintenance_request, lease, payment
    ContextID    *domain.ID
    LastMessageAt *time.Time

    // Embedded entities (loaded separately for queries)
    Participants []Participant
    Messages     []Message
}

type ConversationType string
const (
    ConversationTypeDirect  ConversationType = "direct"
    ConversationTypeGroup   ConversationType = "group"
    ConversationTypeSupport ConversationType = "support"
)

type ConversationStatus string
const (
    ConversationStatusActive   ConversationStatus = "active"
    ConversationStatusArchived ConversationStatus = "archived"
    ConversationStatusClosed   ConversationStatus = "closed"
)
```

#### Participant Entity

```go
// domain/participant.go
type Participant struct {
    ID             domain.ID
    ConversationID domain.ID
    UserID         domain.ID
    ParticipantType ParticipantType  // renter, owner, staff, system
    Role           ParticipantRole   // member, admin
    LastReadAt     *time.Time
    IsMuted        bool
    JoinedAt       time.Time
}
```

#### Message Entity

```go
// domain/message.go
type Message struct {
    ID             domain.ID
    ConversationID domain.ID
    SenderID       *domain.ID        // nil for system messages
    SenderType     SenderType        // user, system
    Content        string
    ContentType    ContentType       // text, html, template
    Attachments    []Attachment      // JSONB
    Metadata       map[string]any    // JSONB
    IsDeleted      bool
    CreatedAt      time.Time
}

type Attachment struct {
    ID          string `json:"id"`
    Filename    string `json:"filename"`
    URL         string `json:"url"`
    Size        int64  `json:"size"`
    ContentType string `json:"content_type"`
}
```

#### Announcement Aggregate

```go
// domain/announcement.go
type Announcement struct {
    domain.AggregateRoot

    Title            string
    Content          string
    Priority         AnnouncementPriority  // normal, important, urgent
    Status           AnnouncementStatus    // draft, scheduled, published, expired
    TargetAudience   TargetAudience        // JSONB value object
    DeliveryChannels []DeliveryChannel     // in_app, email, sms
    ScheduledAt      *time.Time
    PublishedAt      *time.Time
    ExpiresAt        *time.Time

    // Metrics (computed)
    ViewCount        int
    AckCount         int
}

type TargetAudience struct {
    Type        string      `json:"type"`        // all_renters, all_owners, property, custom
    PropertyIDs []string    `json:"property_ids,omitempty"`
    UserIDs     []string    `json:"user_ids,omitempty"`
    Filters     map[string]any `json:"filters,omitempty"`
}
```

#### Template Aggregate

```go
// domain/template.go
type Template struct {
    domain.AggregateRoot

    Name       string
    Category   string              // welcome, payment_reminder, maintenance, etc.
    Subject    string
    Content    string
    Variables  []TemplateVariable  // JSONB
    IsActive   bool
    UsageCount int
}

type TemplateVariable struct {
    Name        string `json:"name"`
    Description string `json:"description"`
    Required    bool   `json:"required"`
    Default     string `json:"default,omitempty"`
}
```

### 1.3 Domain Events

**File:** `domain/events.go`

```go
// Conversation Events
type ConversationStartedEvent struct { ... }
type ConversationArchivedEvent struct { ... }

// Message Events
type MessageSentEvent struct { ... }
type MessageReadEvent struct { ... }
type MessageDeletedEvent struct { ... }

// Announcement Events
type AnnouncementCreatedEvent struct { ... }
type AnnouncementPublishedEvent struct { ... }
type AnnouncementAcknowledgedEvent struct { ... }

// Template Events
type TemplateCreatedEvent struct { ... }
type TemplateUpdatedEvent struct { ... }
```

### 1.4 Repository Interfaces

**File:** `domain/repositories.go`

```go
type ConversationRepository interface {
    Create(ctx context.Context, conv *Conversation) error
    GetByID(ctx context.Context, id, tenantID domain.ID) (*Conversation, error)
    GetByUser(ctx context.Context, userID, tenantID domain.ID, filters ConversationFilters) ([]Conversation, error)
    Update(ctx context.Context, conv *Conversation) error
    AddParticipant(ctx context.Context, participant *Participant) error
    RemoveParticipant(ctx context.Context, conversationID, userID domain.ID) error
    GetParticipants(ctx context.Context, conversationID domain.ID) ([]Participant, error)
}

type MessageRepository interface {
    Create(ctx context.Context, msg *Message) error
    GetByConversation(ctx context.Context, conversationID domain.ID, pagination Pagination) ([]Message, error)
    MarkAsRead(ctx context.Context, conversationID, userID domain.ID, upToMessageID domain.ID) error
    Delete(ctx context.Context, messageID domain.ID) error
    GetUnreadCounts(ctx context.Context, userID, tenantID domain.ID) (map[domain.ID]int, error)
}

type AnnouncementRepository interface {
    Create(ctx context.Context, ann *Announcement) error
    GetByID(ctx context.Context, id, tenantID domain.ID) (*Announcement, error)
    List(ctx context.Context, tenantID domain.ID, filters AnnouncementFilters) ([]Announcement, error)
    Update(ctx context.Context, ann *Announcement) error
    Delete(ctx context.Context, id, tenantID domain.ID) error
    AddAcknowledgment(ctx context.Context, ack *Acknowledgment) error
    GetAcknowledgments(ctx context.Context, announcementID domain.ID) ([]Acknowledgment, error)
}

type TemplateRepository interface {
    Create(ctx context.Context, tpl *Template) error
    GetByID(ctx context.Context, id, tenantID domain.ID) (*Template, error)
    List(ctx context.Context, tenantID domain.ID, category *string) ([]Template, error)
    Update(ctx context.Context, tpl *Template) error
    Delete(ctx context.Context, id, tenantID domain.ID) error
    IncrementUsage(ctx context.Context, id domain.ID) error
}
```

### 1.5 Test Requirements

| Test File | Coverage Target | Description |
|-----------|-----------------|-------------|
| `domain/conversation_test.go` | 90%+ | Conversation creation, validation, state transitions |
| `domain/message_test.go` | 90%+ | Message creation, validation, content types |
| `domain/announcement_test.go` | 90%+ | Announcement lifecycle, audience targeting |
| `domain/template_test.go` | 90%+ | Template CRUD, variable validation |

**Test Patterns to Follow:**
- Table-driven tests for validation scenarios
- Test domain invariants and business rules
- Test event emission on state changes
- Use `testify/assert` and `testify/require`

---

## Phase 2: Repository Layer

### Objectives
- [ ] Implement PostgreSQL repositories
- [ ] Implement pagination and filtering
- [ ] Add query optimization with proper indexes
- [ ] Achieve 100% repository test coverage with testcontainers

### 2.1 Repository Implementations

| Repository | File | Tests |
|------------|------|-------|
| ConversationRepository | `infrastructure/repositories/postgres_conversation_repository.go` | `*_test.go` |
| MessageRepository | `infrastructure/repositories/postgres_message_repository.go` | `*_test.go` |
| AnnouncementRepository | `infrastructure/repositories/postgres_announcement_repository.go` | `*_test.go` |
| TemplateRepository | `infrastructure/repositories/postgres_template_repository.go` | `*_test.go` |

### 2.2 Test Requirements

- Use testcontainers for PostgreSQL integration tests
- Test CRUD operations
- Test pagination
- Test filtering and search
- Test concurrent access patterns
- Follow patterns from `internal/modules/owner/infrastructure/repositories/*_test.go`

---

## Phase 3: Application Services

### Objectives
- [ ] Implement command handlers (write operations)
- [ ] Implement query handlers (read operations)
- [ ] Add business logic validation
- [ ] Integrate with notifications module for delivery
- [ ] Unit test all services with mocks

### 3.1 Service Implementations

| Service | File | Responsibility |
|---------|------|----------------|
| ConversationService | `application/services/conversation_service.go` | Manage conversations and messages |
| AnnouncementService | `application/services/announcement_service.go` | Manage announcements and broadcasts |
| TemplateService | `application/services/template_service.go` | Manage message templates |
| BroadcastService | `application/services/broadcast_service.go` | Bulk message sending |

### 3.2 Command/Query Separation

```go
// Commands
type StartConversationCommand struct {
    TenantID      domain.ID
    InitiatorID   domain.ID
    ParticipantIDs []domain.ID
    Subject       string
    FirstMessage  string
    PropertyID    *domain.ID
    ContextType   *string
    ContextID     *domain.ID
}

type SendMessageCommand struct {
    TenantID       domain.ID
    ConversationID domain.ID
    SenderID       domain.ID
    Content        string
    Attachments    []domain.ID  // File IDs
}

// Queries
type GetConversationsQuery struct {
    TenantID domain.ID
    UserID   domain.ID
    Status   *ConversationStatus
    Search   *string
    Page     int
    Limit    int
}
```

### 3.3 Test Requirements

- Mock repository interfaces
- Test business logic in isolation
- Test error handling
- Test event publishing

---

## Phase 4: Event Handlers & Integration

### Objectives
- [ ] Implement event handlers for domain events
- [ ] Integrate with notifications module for delivery
- [ ] Integrate with realtime module for WebSocket
- [ ] Subscribe to cross-module events
- [ ] Add event stream configuration

### 4.1 Event Handlers

| Handler | File | Trigger Event | Action |
|---------|------|---------------|--------|
| MessageNotificationHandler | `application/events/message_notification_handler.go` | `MessageSentEvent` | Send notification via notifications module |
| AnnouncementDeliveryHandler | `application/events/announcement_delivery_handler.go` | `AnnouncementPublishedEvent` | Broadcast via notifications module |
| RealtimeMessageHandler | `application/events/realtime_message_handler.go` | `MessageSentEvent` | Broadcast via WebSocket |
| CrossModuleHandler | `application/events/cross_module_handler.go` | Maintenance/Rental events | Auto-create conversations |

### 4.2 Integration Adapters

| Adapter | File | Purpose |
|---------|------|---------|
| NotificationAdapter | `infrastructure/integration/notification_adapter.go` | Delegate to notifications module |
| RealtimeAdapter | `infrastructure/integration/realtime_adapter.go` | Delegate to realtime module |

### 4.3 Event Stream Configuration

Add to `configs/events/event_streams.json`:

```json
{
  "messaging.conversation.started": { ... },
  "messaging.message.sent": { ... },
  "messaging.message.read": { ... },
  "messaging.announcement.published": { ... },
  "messaging.announcement.acknowledged": { ... }
}
```

---

## Phase 5: REST API Layer

### Objectives
- [ ] Implement HTTP handlers following API guidelines
- [ ] Add request validation
- [ ] Add proper error handling
- [ ] Add Swagger/OpenAPI annotations
- [ ] Integration tests for all endpoints

### 5.1 Handlers

| Handler | File | Endpoints |
|---------|------|-----------|
| ConversationHandler | `presentation/handlers/conversation_handler.go` | `/conversations/*` |
| AnnouncementHandler | `presentation/handlers/announcement_handler.go` | `/announcements/*` |
| TemplateHandler | `presentation/handlers/template_handler.go` | `/message-templates/*` |

### 5.2 Routes

**File:** `presentation/routes/messaging_routes.go`

```go
// Conversations
GET    /api/v1/conversations
POST   /api/v1/conversations
GET    /api/v1/conversations/:id
DELETE /api/v1/conversations/:id
GET    /api/v1/conversations/:id/messages
POST   /api/v1/conversations/:id/messages
PUT    /api/v1/messages/:id/read

// Announcements
GET    /api/v1/announcements
POST   /api/v1/announcements
GET    /api/v1/announcements/:id
PUT    /api/v1/announcements/:id
DELETE /api/v1/announcements/:id
POST   /api/v1/announcements/:id/publish
GET    /api/v1/announcements/:id/analytics

// Templates
GET    /api/v1/message-templates
POST   /api/v1/message-templates
GET    /api/v1/message-templates/:id
PUT    /api/v1/message-templates/:id
DELETE /api/v1/message-templates/:id
POST   /api/v1/message-templates/:id/render
```

### 5.3 Test Requirements

- Integration tests with real database
- Test authentication and authorization
- Test request validation
- Test error responses
- Test pagination

---

## Phase 6: Frontend Integration

### Objectives
- [ ] Create Vue components for Communication Center
- [ ] Integrate with backend API
- [ ] Add WebSocket integration for real-time updates
- [ ] Add i18n translations (English/French)
- [ ] E2E tests with Playwright

### 6.1 Components

| Component | File | Description |
|-----------|------|-------------|
| CommunicationInboxView | `views/CommunicationInboxView.vue` | Main inbox view |
| ConversationList | `components/inbox/ConversationList.vue` | Sidebar list |
| MessageThread | `components/inbox/MessageThread.vue` | Message display |
| ComposeMessage | `components/compose/ComposeMessage.vue` | Message editor |
| AnnouncementManager | `views/AnnouncementManagerView.vue` | Announcement CRUD |
| TemplateManager | `views/TemplateManagerView.vue` | Template CRUD |

### 6.2 API Service

**File:** `services/communicationAgencyApi.ts`

### 6.3 Composable

**File:** `composables/useCommunicationAgency.ts`

### 6.4 Test Requirements

- Unit tests with Vitest
- E2E tests with Playwright
- Test role-based access
- Test real-time updates

---

## Testing Strategy

### Unit Tests
- Domain entities: `go test ./internal/modules/messaging/domain/...`
- Services: `go test ./internal/modules/messaging/application/...`

### Integration Tests
- Repositories: `go test ./internal/modules/messaging/infrastructure/...`
- API: `go test ./internal/modules/messaging/presentation/...`

### E2E Tests
- Frontend: `npm run test:e2e -- --grep "communication"`

### Test Coverage Targets

| Layer | Target |
|-------|--------|
| Domain | 90%+ |
| Application Services | 85%+ |
| Repositories | 80%+ |
| Handlers | 75%+ |
| Overall | 80%+ |

---

## Definition of Done

Each phase is complete when:

1. **Code Complete**
   - [ ] All files created per specification
   - [ ] Follows established coding patterns
   - [ ] No linting errors (`make lint`)

2. **Tests Passing**
   - [ ] All unit tests pass
   - [ ] All integration tests pass
   - [ ] Coverage targets met

3. **Documentation**
   - [ ] Code comments for public functions
   - [ ] API endpoints documented (Swagger)
   - [ ] Progress report updated

4. **Review**
   - [ ] Self-review completed
   - [ ] No TODO comments left
   - [ ] Error handling verified

---

## References

- **Proposal:** `docs/proposals/agency-portal/communication-center/PROPOSAL.md`
- **Owner Module Pattern:** `internal/modules/owner/`
- **User Module Pattern:** `internal/modules/user/`
- **Notifications Module:** `internal/modules/notifications/`
- **Realtime Module:** `internal/modules/realtime/`
- **API Guidelines:** `docs/api/API_GUIDELINES.md`
