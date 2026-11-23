# Agency Portal: Communication Center

**Author:** Claude
**Date:** November 30, 2025
**Status:** Shipped — code-verified 2026-08-08 (see docs/BACKLOG.md §C).
**Priority:** High

---

## Revision History

| Date | Change |
|------|--------|
| 2026-08-08 | Status corrected after code-verification — the header had drifted (was "Draft"). Evidence: `internal/modules/messaging/` + `internal/modules/notifications/` + `features/communication/`. Tracked in docs/BACKLOG.md §C. |

---

## 1. Executive Summary

This proposal outlines the implementation of a comprehensive Communication Center for the agency admin portal. The system will enable agencies to communicate effectively with property owners, renters, and internal staff. While the renter portal has basic messaging functionality, the agency requires a more robust, multi-channel communication hub to manage all stakeholder interactions.

---

## 2. Current State Analysis

### 2.1 Existing Renter Portal Features

| Feature | Status | Location |
|---------|--------|----------|
| View messages | ✅ Implemented | `RenterMessagesView.vue` |
| Send messages | ✅ Implemented | Via composable |
| View notifications | ✅ Implemented | `CommunicationCenter.vue` |
| View announcements | ✅ Implemented | Via API |
| Mark as read | ✅ Implemented | Per-item tracking |
| Attachments | ✅ Implemented | In message schema |

### 2.2 Existing Components

**Communication Center Component** (`CommunicationCenter.vue`):
- Conversation sidebar with search
- Message display area
- Compose interface with attachments
- Channel filtering (Messages, Notifications, Announcements)
- Priority indicators
- Unread count tracking

**API Service** (`communicationApi.ts`):
```typescript
// Available endpoints (frontend expects)
GET    /api/v1/notifications
PUT    /api/v1/notifications/{id}/read
PUT    /api/v1/notifications/bulk-read
GET    /api/v1/renter/messages
PUT    /api/v1/renter/messages/{id}/read
POST   /api/v1/renter/messages
GET    /api/v1/renter/announcements
```

### 2.3 Backend Status

**Current Implementation:**
- ❌ Messaging module is **minimally implemented** (only event handlers exist)
- ❌ No comprehensive messaging backend
- ✅ User communication handler exists in user module
- ❌ No announcement management API

### 2.4 Existing Notifications Module Analysis

The **`notifications` module** (`internal/modules/notifications/`) is a well-designed, production-ready module for **one-way, system-generated notifications**:

| Capability | Status | Notes |
|------------|--------|-------|
| Multi-channel delivery | ✅ | Email, SMS, In-App, Push, Webhook |
| Priority levels | ✅ | Low, Medium, High, Urgent |
| Retry logic | ✅ | Exponential backoff with max attempts |
| Template support | ✅ | Variable substitution |
| Context linking | ✅ | Links to property, user, listing, etc. |
| Batch/bulk support | ✅ | BatchID for bulk notifications |
| Delivery tracking | ✅ | Pending → Delivered → Read states |
| User preferences | ✅ | Per-user notification settings |

**Key Domain Model:**
```go
type Notification struct {
    Type        NotificationType    // info, warning, payment_reminder, etc.
    Channel     NotificationChannel // email, sms, in_app, push
    Status      NotificationStatus  // pending, delivered, read, failed
    RecipientID domain.ID           // Single recipient
    // ... delivery tracking, retry logic
}
```

### 2.5 Why a New Messaging Module Is Required

The existing **Notifications** module and the proposed **Messaging** module serve fundamentally different **domain concerns**:

| Aspect | Notifications Module | Messaging Module (New) |
|--------|---------------------|------------------------|
| **Direction** | One-way (system → user) | Two-way (user ↔ user) |
| **Initiator** | System/automated events | Human actors |
| **Primary Aggregate** | `Notification` (single entity) | `Conversation` (entity with Messages) |
| **Participants** | Single recipient | Multiple participants per conversation |
| **Threading** | None | Full conversation history |
| **Reply capability** | No | Yes |
| **Read receipts** | Simple (read/unread) | Per-participant, per-message |
| **Typing indicators** | N/A | Required for real-time UX |
| **Business events** | Consumes events from other modules | Produces events for other modules |
| **Lifecycle** | Fire and forget (with retries) | Long-lived conversations |

**Architectural Reasons for Separation:**

1. **Bounded Context Integrity**: In DDD, "Notification" and "Conversation" are distinct aggregates with different invariants. Mixing them violates single responsibility.

2. **Event Flow Direction**:
   - Notifications are **event consumers** (triggered by `PaymentReceived`, `MaintenanceCreated`, etc.)
   - Messages are **event producers** (emit `MessageSent`, `ConversationStarted` for audit, analytics)

3. **Real-time Requirements**:
   - Notifications: Delivered once, retried if failed
   - Messages: Require WebSocket integration for typing indicators, instant delivery

4. **Query Patterns**:
   - Notifications: Simple list by user, filter by read/unread
   - Messages: Complex queries (conversation threads, search, pagination within threads)

**Integration Strategy:**
The Messaging module will **delegate delivery** to the Notifications module when messages need to be sent via email/SMS, ensuring we don't duplicate delivery infrastructure.

### 2.6 Gap Analysis

| Capability | Renter Portal | Owner Portal | Agency Portal | Backend |
|------------|---------------|--------------|---------------|---------|
| View messages | ✅ | ❌ | ❌ | ⚠️ Partial |
| Send messages | ✅ | ❌ | ❌ | ⚠️ Partial |
| Broadcast announcements | ❌ | ❌ | ❌ | ❌ |
| Message templates | ❌ | ❌ | ❌ | ❌ |
| Email integration | ❌ | ❌ | ❌ | ✅ (Email service exists) |
| SMS integration | ❌ | ❌ | ❌ | ❌ |
| In-app notifications | ⚠️ | ❌ | ❌ | ⚠️ Partial |
| Bulk messaging | ❌ | ❌ | ❌ | ❌ |

---

## 3. Proposed Solution

### 3.1 Feature Overview

Create an **Agency Communication Hub** with the following capabilities:

```
/agency/communications/
├── inbox                       # Unified inbox for all messages
├── compose                     # New message composer
├── conversations/:id           # Thread view
├── announcements               # Announcement management
├── templates                   # Message templates
├── broadcasts                  # Bulk messaging
└── settings                    # Communication preferences
```

### 3.2 Communication Channels

#### Channel 1: Direct Messages
- **1:1 conversations** with renters, owners, or staff
- **Thread-based** with full history
- **Attachment support** (documents, images)
- **Read receipts** and delivery status
- **Property context** linking

#### Channel 2: Announcements
- **Broadcast to groups**: All renters, all owners, property-specific
- **Scheduling**: Immediate or scheduled delivery
- **Priority levels**: Normal, Important, Urgent
- **Multi-channel delivery**: In-app, email, SMS (optional)
- **Acknowledgment tracking**: Who has read

#### Channel 3: System Notifications
- **Automated notifications** for events (payments, maintenance, leases)
- **Configurable triggers**
- **Template-based content**

#### Channel 4: Internal Notes
- **Staff-only comments** on properties, owners, renters
- **Not visible to external parties**

---

## 4. Domain-Driven Design & Event-Driven Architecture

### 4.1 Domain Model Overview

The Messaging module follows DDD principles with clear aggregate boundaries:

```
┌─────────────────────────────────────────────────────────────────────────┐
│                         MESSAGING BOUNDED CONTEXT                        │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  ┌─────────────────────────────────────────────────────────────────┐    │
│  │                     CONVERSATION AGGREGATE                       │    │
│  │  ┌─────────────────────────────────────────────────────────┐    │    │
│  │  │  Conversation (Aggregate Root)                          │    │    │
│  │  │  - ID, TenantID, Subject, Type, Status                  │    │    │
│  │  │  - ContextType, ContextID (links to property/lease)     │    │    │
│  │  │  - LastMessageAt, CreatedAt                             │    │    │
│  │  └─────────────────────────────────────────────────────────┘    │    │
│  │           │                           │                          │    │
│  │           ▼                           ▼                          │    │
│  │  ┌─────────────────┐         ┌─────────────────┐                │    │
│  │  │  Participant    │         │    Message       │                │    │
│  │  │  (Entity)       │         │    (Entity)      │                │    │
│  │  │  - UserID       │         │  - Content       │                │    │
│  │  │  - Role         │         │  - SenderID      │                │    │
│  │  │  - LastReadAt   │         │  - Attachments   │                │    │
│  │  │  - IsMuted      │         │  - CreatedAt     │                │    │
│  │  └─────────────────┘         └─────────────────┘                │    │
│  └─────────────────────────────────────────────────────────────────┘    │
│                                                                          │
│  ┌─────────────────────────────────────────────────────────────────┐    │
│  │                     ANNOUNCEMENT AGGREGATE                       │    │
│  │  ┌─────────────────────────────────────────────────────────┐    │    │
│  │  │  Announcement (Aggregate Root)                          │    │    │
│  │  │  - ID, TenantID, Title, Content, Priority               │    │    │
│  │  │  - TargetAudience (Value Object)                        │    │    │
│  │  │  - DeliveryChannels, Status, ScheduledAt                │    │    │
│  │  └─────────────────────────────────────────────────────────┘    │    │
│  │           │                                                      │    │
│  │           ▼                                                      │    │
│  │  ┌─────────────────────────────────────────────────────────┐    │    │
│  │  │  Acknowledgment (Entity)                                 │    │    │
│  │  │  - UserID, AcknowledgedAt, Channel                       │    │    │
│  │  └─────────────────────────────────────────────────────────┘    │    │
│  └─────────────────────────────────────────────────────────────────┘    │
│                                                                          │
│  ┌─────────────────────────────────────────────────────────────────┐    │
│  │                  MESSAGE TEMPLATE AGGREGATE                      │    │
│  │  - ID, TenantID, Name, Category                                 │    │
│  │  - Subject, Content, Variables[]                                 │    │
│  │  - IsActive, UsageCount                                          │    │
│  └─────────────────────────────────────────────────────────────────┘    │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

### 4.2 Domain Events

The Messaging module is **event-driven**, both producing and consuming events:

#### Events Produced by Messaging Module

```go
// Conversation Events
type ConversationStartedEvent struct {
    ConversationID domain.ID
    TenantID       domain.ID
    InitiatorID    domain.ID
    ParticipantIDs []domain.ID
    Subject        string
    ContextType    string    // "property", "maintenance_request", "lease"
    ContextID      domain.ID
    OccurredAt     time.Time
}

type MessageSentEvent struct {
    MessageID      domain.ID
    ConversationID domain.ID
    SenderID       domain.ID
    TenantID       domain.ID
    ContentPreview string    // First 100 chars for notifications
    HasAttachments bool
    OccurredAt     time.Time
}

type MessageReadEvent struct {
    MessageID      domain.ID
    ConversationID domain.ID
    ReaderID       domain.ID
    TenantID       domain.ID
    OccurredAt     time.Time
}

// Announcement Events
type AnnouncementPublishedEvent struct {
    AnnouncementID   domain.ID
    TenantID         domain.ID
    Title            string
    Priority         string
    TargetAudience   TargetAudience
    DeliveryChannels []string
    OccurredAt       time.Time
}

type AnnouncementAcknowledgedEvent struct {
    AnnouncementID domain.ID
    UserID         domain.ID
    TenantID       domain.ID
    Channel        string
    OccurredAt     time.Time
}

// Broadcast Events
type BroadcastInitiatedEvent struct {
    BroadcastID    domain.ID
    TenantID       domain.ID
    RecipientCount int
    TemplateID     *domain.ID
    OccurredAt     time.Time
}

type BroadcastCompletedEvent struct {
    BroadcastID   domain.ID
    TenantID      domain.ID
    TotalSent     int
    TotalFailed   int
    OccurredAt    time.Time
}
```

#### Events Consumed by Messaging Module

The Messaging module can react to domain events from other modules to auto-create conversations or trigger notifications:

```go
// From Maintenance Module
type MaintenanceRequestCreatedEvent struct {
    RequestID   domain.ID
    PropertyID  domain.ID
    TenantID    domain.ID
    RenterID    domain.ID
    Title       string
    Description string
    Priority    string
}
// → Handler creates conversation linking renter to property manager

// From Rental Module
type LeaseSignedEvent struct {
    LeaseID    domain.ID
    PropertyID domain.ID
    TenantID   domain.ID
    RenterID   domain.ID
    OwnerID    domain.ID
}
// → Handler can trigger welcome message to new renter

// From Financial Module
type PaymentOverdueEvent struct {
    PaymentID  domain.ID
    RenterID   domain.ID
    TenantID   domain.ID
    Amount     decimal.Decimal
    DaysOverdue int
}
// → Handler can trigger reminder conversation
```

### 4.3 Event Flow Architecture

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              NATS JETSTREAM                                  │
│                         (Event Bus / Message Broker)                         │
└─────────────────────────────────────────────────────────────────────────────┘
        ▲                           │                           ▲
        │ publish                   │ subscribe                 │ publish
        │                           ▼                           │
┌───────┴───────┐          ┌───────────────────┐       ┌───────┴───────────┐
│   MESSAGING   │          │  EVENT HANDLERS   │       │   OTHER MODULES   │
│    MODULE     │          │                   │       │                   │
├───────────────┤          │ ┌───────────────┐ │       │ • maintenance     │
│               │          │ │ Messaging     │ │       │ • rental          │
│ Conversation  │◀─────────│ │ Event Handler │ │       │ • financial       │
│ Aggregate     │          │ └───────────────┘ │       │ • property        │
│               │          │         │         │       │                   │
│ Announcement  │          │         ▼         │       └───────────────────┘
│ Aggregate     │          │ ┌───────────────┐ │
│               │──────────▶│ Notification  │ │
│ Template      │          │ │ Dispatcher    │ │
│ Aggregate     │          │ └───────────────┘ │
│               │          │         │         │
└───────────────┘          │         ▼         │
                           │ ┌───────────────┐ │
                           │ │ NOTIFICATIONS │ │
                           │ │ MODULE        │ │
                           │ │ (Delivery)    │ │
                           │ └───────────────┘ │
                           │         │         │
                           │         ▼         │
                           │ ┌───────────────┐ │
                           │ │  REALTIME     │ │
                           │ │  MODULE       │ │
                           │ │  (WebSocket)  │ │
                           │ └───────────────┘ │
                           └───────────────────┘
```

### 4.4 Integration with Existing Modules

#### Integration with Notifications Module

The Messaging module **delegates delivery** to the Notifications module rather than implementing its own delivery infrastructure:

```go
// MessageSentEventHandler in messaging/infrastructure/events/
type MessageSentEventHandler struct {
    notificationService notifications.NotificationService
    userRepo            user.UserRepository
}

func (h *MessageSentEventHandler) Handle(ctx context.Context, event MessageSentEvent) error {
    // Get recipient's notification preferences
    participants, _ := h.conversationRepo.GetParticipants(ctx, event.ConversationID)

    for _, participant := range participants {
        if participant.UserID == event.SenderID {
            continue // Don't notify sender
        }

        // Delegate to Notifications module for delivery
        req := notifications.SendNotificationRequest{
            Type:        "new_message",
            Channel:     "in_app", // or based on user preference
            Priority:    "medium",
            Title:       "New message from " + senderName,
            Message:     event.ContentPreview,
            RecipientID: participant.UserID,
            TenantID:    event.TenantID,
            SenderID:    event.SenderID,
            ContextType: "conversation",
            ContextID:   event.ConversationID,
            Data: map[string]interface{}{
                "conversation_id": event.ConversationID.String(),
                "action_url":      "/communications/conversations/" + event.ConversationID.String(),
            },
        }

        h.notificationService.SendNotification(ctx, req)
    }

    return nil
}
```

#### Integration with Realtime Module

For real-time message delivery and typing indicators, the Messaging module integrates with the existing Realtime (WebSocket) module:

```go
// Realtime event publishing for instant message delivery
type RealtimeEventPublisher struct {
    hub *realtime.WebSocketHub
}

func (p *RealtimeEventPublisher) PublishNewMessage(ctx context.Context, event MessageSentEvent) error {
    // Broadcast to all participants' WebSocket connections
    for _, participantID := range event.ParticipantIDs {
        p.hub.SendToUser(participantID, realtime.Event{
            Type: "message:new",
            Payload: map[string]interface{}{
                "conversation_id": event.ConversationID,
                "message_id":      event.MessageID,
                "sender_id":       event.SenderID,
                "content_preview": event.ContentPreview,
            },
        })
    }
    return nil
}

func (p *RealtimeEventPublisher) PublishTypingIndicator(ctx context.Context, conversationID, userID domain.ID, isTyping bool) error {
    // Broadcast typing status to conversation participants
    // ...
}
```

### 4.5 Command and Query Separation (CQRS Light)

The module uses a lightweight CQRS approach:

**Commands (Write Operations):**
```go
type ConversationCommandService interface {
    StartConversation(ctx context.Context, cmd StartConversationCommand) (*Conversation, error)
    SendMessage(ctx context.Context, cmd SendMessageCommand) (*Message, error)
    MarkMessageRead(ctx context.Context, cmd MarkMessageReadCommand) error
    ArchiveConversation(ctx context.Context, cmd ArchiveConversationCommand) error
}

type AnnouncementCommandService interface {
    CreateAnnouncement(ctx context.Context, cmd CreateAnnouncementCommand) (*Announcement, error)
    PublishAnnouncement(ctx context.Context, cmd PublishAnnouncementCommand) error
    ScheduleAnnouncement(ctx context.Context, cmd ScheduleAnnouncementCommand) error
}
```

**Queries (Read Operations):**
```go
type ConversationQueryService interface {
    GetUserConversations(ctx context.Context, query GetUserConversationsQuery) (*PaginatedConversations, error)
    GetConversationWithMessages(ctx context.Context, query GetConversationQuery) (*ConversationWithMessages, error)
    SearchConversations(ctx context.Context, query SearchConversationsQuery) (*SearchResults, error)
    GetUnreadCounts(ctx context.Context, query GetUnreadCountsQuery) (*UnreadCounts, error)
}
```

### 4.6 Event Streams Configuration

Add to `configs/events/event_streams.json`:

```json
{
  "messaging.conversation.started": {
    "version": 1,
    "category": "messaging",
    "stream": "messaging-events",
    "description": "Emitted when a new conversation is started"
  },
  "messaging.message.sent": {
    "version": 1,
    "category": "messaging",
    "stream": "messaging-events",
    "description": "Emitted when a message is sent in a conversation"
  },
  "messaging.message.read": {
    "version": 1,
    "category": "messaging",
    "stream": "messaging-events",
    "description": "Emitted when a message is marked as read"
  },
  "messaging.announcement.published": {
    "version": 1,
    "category": "messaging",
    "stream": "messaging-events",
    "description": "Emitted when an announcement is published"
  },
  "messaging.announcement.acknowledged": {
    "version": 1,
    "category": "messaging",
    "stream": "messaging-events",
    "description": "Emitted when a user acknowledges an announcement"
  },
  "messaging.broadcast.completed": {
    "version": 1,
    "category": "messaging",
    "stream": "messaging-events",
    "description": "Emitted when a bulk broadcast completes"
  }
}
```

---

## 5. Core Views

### 5.1 Unified Inbox (`CommunicationInboxView.vue`)

**Purpose:** Central hub for all communications

**Layout:**
```
┌─────────────────────────────────────────────────────────────────┐
│ [Search...] [Filter ▼] [New Message +] [Broadcast +]            │
├──────────────────┬──────────────────────────────────────────────┤
│                  │                                              │
│  CONVERSATIONS   │           MESSAGE THREAD                     │
│                  │                                              │
│  ┌────────────┐  │  From: John Smith (Renter)                  │
│  │ John Smith │  │  Re: Property at 123 Main St                │
│  │ Plumbing   │  │  ─────────────────────────────              │
│  │ issue...   │  │                                              │
│  │ 2h ago  🔵 │  │  Hi, I wanted to follow up on the           │
│  └────────────┘  │  maintenance request I submitted...         │
│                  │                                              │
│  ┌────────────┐  │  [Previous messages collapsed]              │
│  │ Jane Doe   │  │                                              │
│  │ Lease      │  │  ─────────────────────────────              │
│  │ renewal    │  │                                              │
│  │ 1d ago     │  │  [Reply box]                                │
│  └────────────┘  │  [📎 Attach] [Send →]                       │
│                  │                                              │
│  ...             │                                              │
│                  │                                              │
├──────────────────┴──────────────────────────────────────────────┤
│ [Messages: 12 unread] [Announcements: 3] [Notifications: 8]     │
└─────────────────────────────────────────────────────────────────┘
```

**Features:**
- **Conversation List:**
  - Unread indicator (blue dot)
  - Sender name and type (Renter/Owner/Staff)
  - Last message preview
  - Timestamp
  - Associated property (if any)
  - Priority indicator

- **Filters:**
  - By type (Renter, Owner, Staff)
  - By status (Unread, Starred, Archived)
  - By property
  - By date range
  - Search by keyword

- **Message Thread:**
  - Full conversation history
  - Sender info with avatar
  - Timestamps
  - Attachments with preview
  - Related context (property, maintenance request, etc.)

### 5.2 Compose Message (`ComposeMessageView.vue`)

**Purpose:** Create new messages or start conversations

**Features:**
- **Recipient Selection:**
  - Search by name
  - Filter by type (Renter, Owner, Staff)
  - Filter by property
  - Multiple recipients for broadcast

- **Message Composition:**
  - Rich text editor (basic formatting)
  - Template insertion
  - Attachment upload
  - Property/request linking

- **Delivery Options:**
  - Send immediately
  - Schedule for later
  - Multi-channel (in-app + email)

### 5.3 Announcement Management (`AnnouncementManagementView.vue`)

**Purpose:** Create and manage announcements

**Features:**
- **Announcement List:**
  - Active announcements
  - Scheduled announcements
  - Past announcements
  - Draft announcements

- **Create Announcement:**
  - Title and content
  - Target audience:
    - All renters
    - All owners
    - Specific properties
    - Specific individuals
  - Priority (Normal, Important, Urgent)
  - Expiration date
  - Delivery channels (In-app, Email, SMS)

- **Analytics:**
  - View count
  - Read acknowledgments
  - Engagement metrics

### 5.4 Message Templates (`MessageTemplatesView.vue`)

**Purpose:** Manage reusable message templates

**Template Categories:**
- Welcome messages
- Payment reminders
- Lease notifications
- Maintenance updates
- General announcements

**Template Features:**
- Variable placeholders ({{renter_name}}, {{property_address}}, etc.)
- Preview with sample data
- Version history
- Usage statistics

### 5.5 Broadcast Center (`BroadcastCenterView.vue`)

**Purpose:** Send bulk messages to groups

**Features:**
- **Audience Selection:**
  - All renters
  - All owners
  - By property
  - By lease status
  - Custom list upload

- **Message Composition:**
  - Use template or custom
  - Personalization with variables
  - Preview for sample recipient

- **Delivery:**
  - Immediate or scheduled
  - Multi-channel options
  - Progress tracking

- **History:**
  - Past broadcasts
  - Delivery statistics
  - Bounce/failure tracking

---

## 6. Technical Implementation

### 6.1 Frontend Structure

```
frontend/maagi-ui/src/features/communication/
├── views/
│   ├── CommunicationInboxView.vue
│   ├── ComposeMessageView.vue
│   ├── ConversationDetailView.vue
│   ├── AnnouncementManagementView.vue
│   ├── MessageTemplatesView.vue
│   ├── BroadcastCenterView.vue
│   └── CommunicationSettingsView.vue
├── components/
│   ├── inbox/
│   │   ├── ConversationList.vue
│   │   ├── ConversationItem.vue
│   │   ├── MessageThread.vue
│   │   ├── MessageBubble.vue
│   │   └── InboxFilters.vue
│   ├── compose/
│   │   ├── RecipientSelector.vue
│   │   ├── MessageEditor.vue
│   │   ├── AttachmentUploader.vue
│   │   └── DeliveryOptions.vue
│   ├── announcements/
│   │   ├── AnnouncementList.vue
│   │   ├── AnnouncementCard.vue
│   │   ├── AnnouncementForm.vue
│   │   └── AudienceSelector.vue
│   ├── templates/
│   │   ├── TemplateList.vue
│   │   ├── TemplateEditor.vue
│   │   └── VariableInserter.vue
│   └── common/
│       ├── UnreadBadge.vue
│       ├── PriorityIndicator.vue
│       └── AttachmentPreview.vue
├── services/
│   └── communicationAgencyApi.ts
├── composables/
│   └── useCommunicationAgency.ts
└── types/
    └── communication.ts
```

### 6.2 Backend Implementation Required

**Extend Existing Module: `internal/modules/messaging/`**

The `messaging` module already exists with event handler infrastructure. We'll extend it with domain entities for conversations and announcements:

```
internal/modules/messaging/
├── domain/
│   ├── conversation.go           # Conversation aggregate root
│   ├── participant.go            # Participant entity
│   ├── message.go                # Message entity
│   ├── announcement.go           # Announcement aggregate root
│   ├── acknowledgment.go         # Acknowledgment entity
│   ├── template.go               # Message template aggregate
│   ├── events.go                 # Domain events (MessageSent, etc.)
│   └── repositories.go           # Repository interfaces
├── application/
│   ├── services/
│   │   ├── conversation_service.go
│   │   ├── announcement_service.go
│   │   ├── template_service.go
│   │   └── broadcast_service.go
│   ├── commands/                 # Command handlers (CQRS)
│   │   ├── start_conversation.go
│   │   ├── send_message.go
│   │   └── publish_announcement.go
│   ├── queries/                  # Query handlers (CQRS)
│   │   ├── get_conversations.go
│   │   └── get_unread_counts.go
│   └── events/                   # Event handlers (existing + new)
│       ├── schedule_notification_handler.go  # (existing)
│       ├── message_sent_handler.go           # Notify via notifications module
│       ├── announcement_published_handler.go # Broadcast via notifications module
│       └── cross_module_handlers.go          # React to maintenance, rental events
├── infrastructure/
│   ├── repositories/
│   │   ├── postgres_conversation_repository.go
│   │   ├── postgres_announcement_repository.go
│   │   └── postgres_template_repository.go
│   └── integration/
│       ├── notification_adapter.go   # Delegates to notifications module
│       └── realtime_adapter.go       # Delegates to realtime module (WebSocket)
└── presentation/
    ├── handlers/
    │   ├── conversation_handler.go
    │   ├── announcement_handler.go
    │   └── template_handler.go
    ├── dto/
    │   ├── conversation_dto.go
    │   └── announcement_dto.go
    └── routes/
        └── messaging_routes.go
```

**Note:** Delivery (email, SMS, push) is delegated to the `notifications` module. The messaging module focuses on conversation/announcement domain logic and publishes events that trigger notifications.

### 6.3 API Endpoints (Thin Layer)

```
# Conversations
GET    /api/v1/conversations                      # List conversations
POST   /api/v1/conversations                      # Start new conversation
GET    /api/v1/conversations/{id}                 # Get conversation with messages
DELETE /api/v1/conversations/{id}                 # Archive conversation

# Messages
GET    /api/v1/conversations/{id}/messages        # Get messages in conversation
POST   /api/v1/conversations/{id}/messages        # Send message
PUT    /api/v1/messages/{id}/read                 # Mark as read
DELETE /api/v1/messages/{id}                      # Delete message

# Announcements
GET    /api/v1/announcements                      # List announcements
POST   /api/v1/announcements                      # Create announcement
GET    /api/v1/announcements/{id}                 # Get announcement
PUT    /api/v1/announcements/{id}                 # Update announcement
DELETE /api/v1/announcements/{id}                 # Delete/archive announcement
POST   /api/v1/announcements/{id}/publish         # Publish announcement
GET    /api/v1/announcements/{id}/analytics       # Get read/engagement stats

# Templates
GET    /api/v1/message-templates                  # List templates
POST   /api/v1/message-templates                  # Create template
GET    /api/v1/message-templates/{id}             # Get template
PUT    /api/v1/message-templates/{id}             # Update template
DELETE /api/v1/message-templates/{id}             # Delete template

# Broadcasts
POST   /api/v1/broadcasts                         # Send broadcast
GET    /api/v1/broadcasts                         # List past broadcasts
GET    /api/v1/broadcasts/{id}                    # Get broadcast details
GET    /api/v1/broadcasts/{id}/status             # Delivery status

# Notifications
GET    /api/v1/notifications                      # Get notifications
PUT    /api/v1/notifications/{id}/read            # Mark as read
PUT    /api/v1/notifications/bulk-read            # Mark all as read
GET    /api/v1/notifications/unread-count         # Get unread count
```

**Note on REST API Role:**

These REST endpoints serve as a **thin presentation layer** that:
1. Validates incoming requests
2. Transforms HTTP requests into domain commands/queries
3. Invokes the appropriate application service
4. Returns responses to the frontend

The **actual work** happens in the domain layer via events:
- `POST /conversations/{id}/messages` → Creates message entity → Publishes `MessageSentEvent`
- Event handlers then: notify participants (via Notifications module), broadcast via WebSocket (via Realtime module)

This keeps the REST handlers simple and moves business logic into the domain layer where it can be tested independently and triggered by multiple sources (API, events from other modules, scheduled jobs).

### 6.4 Database Schema

**Schema Note:** The `messaging` schema already exists and contains event-driven infrastructure tables. The new domain tables will be added alongside these existing tables:

```
messaging schema (existing infrastructure):
├── event_outbox                    # Transactional outbox for event publishing
├── event_inbox                     # Idempotent event processing
├── schedule_definitions            # Schedule templates
├── tenant_schedules                # Per-tenant schedule instances
└── schedule_execution_history      # Execution tracking

messaging schema (new domain tables):
├── conversations                   # Conversation aggregate root
├── conversation_participants       # Participants in each conversation
├── messages                        # Messages within conversations
├── announcements                   # Announcement aggregate root
├── announcement_acknowledgments    # Who has read announcements
└── message_templates               # Reusable message templates
```

**Migration:** Add the following domain tables to the existing `messaging` schema:

```sql
-- ============================================================================
-- CONVERSATION DOMAIN TABLES
-- These are domain entities for user-to-user communication
-- ============================================================================

-- Conversations
CREATE TABLE messaging.conversations (
    id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenant.tenants(id),
    subject VARCHAR(255),
    type VARCHAR(50) NOT NULL, -- 'direct', 'group', 'support'
    status VARCHAR(50) DEFAULT 'active',
    property_id UUID REFERENCES property_management.properties(id),
    context_type VARCHAR(50), -- 'maintenance_request', 'lease', 'payment'
    context_id UUID,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    last_message_at TIMESTAMP
);

-- Conversation Participants
CREATE TABLE messaging.conversation_participants (
    id UUID PRIMARY KEY,
    conversation_id UUID NOT NULL REFERENCES messaging.conversations(id),
    user_id UUID NOT NULL REFERENCES user_management.users(id),
    participant_type VARCHAR(50) NOT NULL, -- 'renter', 'owner', 'staff', 'system'
    role VARCHAR(50) DEFAULT 'member', -- 'member', 'admin'
    last_read_at TIMESTAMP,
    is_muted BOOLEAN DEFAULT FALSE,
    joined_at TIMESTAMP DEFAULT NOW()
);

-- Messages
CREATE TABLE messaging.messages (
    id UUID PRIMARY KEY,
    conversation_id UUID NOT NULL REFERENCES messaging.conversations(id),
    sender_id UUID REFERENCES user_management.users(id),
    sender_type VARCHAR(50) NOT NULL, -- 'user', 'system'
    content TEXT NOT NULL,
    content_type VARCHAR(50) DEFAULT 'text', -- 'text', 'html', 'template'
    attachments JSONB DEFAULT '[]',
    metadata JSONB DEFAULT '{}',
    is_deleted BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Announcements
CREATE TABLE messaging.announcements (
    id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenant.tenants(id),
    title VARCHAR(255) NOT NULL,
    content TEXT NOT NULL,
    priority VARCHAR(50) DEFAULT 'normal',
    status VARCHAR(50) DEFAULT 'draft', -- 'draft', 'scheduled', 'published', 'expired'
    target_audience JSONB NOT NULL, -- audience configuration
    delivery_channels JSONB DEFAULT '["in_app"]',
    published_at TIMESTAMP,
    expires_at TIMESTAMP,
    created_by UUID REFERENCES user_management.users(id),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Announcement Acknowledgments
CREATE TABLE messaging.announcement_acknowledgments (
    id UUID PRIMARY KEY,
    announcement_id UUID NOT NULL REFERENCES messaging.announcements(id),
    user_id UUID NOT NULL REFERENCES user_management.users(id),
    acknowledged_at TIMESTAMP DEFAULT NOW(),
    channel VARCHAR(50) -- 'in_app', 'email', 'sms'
);

-- Message Templates
CREATE TABLE messaging.message_templates (
    id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenant.tenants(id),
    name VARCHAR(255) NOT NULL,
    category VARCHAR(100),
    subject VARCHAR(255),
    content TEXT NOT NULL,
    variables JSONB DEFAULT '[]', -- list of variable names
    is_active BOOLEAN DEFAULT TRUE,
    created_by UUID REFERENCES user_management.users(id),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- ============================================================================
-- NOTE: Notifications are handled by the separate `notifications` module
-- which has its own schema: notifications.notifications
-- The messaging module delegates delivery to the notifications module
-- ============================================================================

-- Indexes
CREATE INDEX idx_conversations_tenant ON messaging.conversations(tenant_id);
CREATE INDEX idx_conversations_last_message ON messaging.conversations(last_message_at DESC);
CREATE INDEX idx_messages_conversation ON messaging.messages(conversation_id);
CREATE INDEX idx_messages_created ON messaging.messages(conversation_id, created_at DESC);
CREATE INDEX idx_participants_user ON messaging.conversation_participants(user_id);
CREATE INDEX idx_participants_conversation ON messaging.conversation_participants(conversation_id);
CREATE INDEX idx_announcements_tenant ON messaging.announcements(tenant_id);
CREATE INDEX idx_announcements_status ON messaging.announcements(status, published_at);
CREATE INDEX idx_acknowledgments_announcement ON messaging.announcement_acknowledgments(announcement_id);
CREATE INDEX idx_templates_tenant ON messaging.message_templates(tenant_id, is_active);
```

### 6.5 API Service (`communicationAgencyApi.ts`)

```typescript
class CommunicationAgencyApi {
  private baseUrl = '/api/v1';

  // Conversations
  async getConversations(filters?: ConversationFilters): Promise<PaginatedResponse<Conversation>>;
  async getConversation(id: string): Promise<ConversationWithMessages>;
  async startConversation(data: StartConversationData): Promise<Conversation>;
  async archiveConversation(id: string): Promise<void>;

  // Messages
  async getMessages(conversationId: string, pagination?: Pagination): Promise<PaginatedResponse<Message>>;
  async sendMessage(conversationId: string, data: SendMessageData): Promise<Message>;
  async markMessageRead(messageId: string): Promise<void>;
  async deleteMessage(messageId: string): Promise<void>;

  // Announcements
  async getAnnouncements(filters?: AnnouncementFilters): Promise<PaginatedResponse<Announcement>>;
  async getAnnouncement(id: string): Promise<Announcement>;
  async createAnnouncement(data: CreateAnnouncementData): Promise<Announcement>;
  async updateAnnouncement(id: string, data: UpdateAnnouncementData): Promise<Announcement>;
  async publishAnnouncement(id: string): Promise<Announcement>;
  async deleteAnnouncement(id: string): Promise<void>;
  async getAnnouncementAnalytics(id: string): Promise<AnnouncementAnalytics>;

  // Templates
  async getTemplates(category?: string): Promise<MessageTemplate[]>;
  async getTemplate(id: string): Promise<MessageTemplate>;
  async createTemplate(data: CreateTemplateData): Promise<MessageTemplate>;
  async updateTemplate(id: string, data: UpdateTemplateData): Promise<MessageTemplate>;
  async deleteTemplate(id: string): Promise<void>;
  async renderTemplate(id: string, variables: Record<string, string>): Promise<string>;

  // Broadcasts
  async sendBroadcast(data: BroadcastData): Promise<BroadcastResult>;
  async getBroadcasts(): Promise<Broadcast[]>;
  async getBroadcastStatus(id: string): Promise<BroadcastStatus>;

  // Notifications
  async getNotifications(filters?: NotificationFilters): Promise<PaginatedResponse<Notification>>;
  async markNotificationRead(id: string): Promise<void>;
  async markAllNotificationsRead(): Promise<void>;
  async getUnreadCount(): Promise<UnreadCounts>;
}
```

---

## 7. User Stories

### 7.1 Property Manager
- As a property manager, I want to message renters about maintenance updates so they stay informed
- As a property manager, I want to send rent reminders to multiple renters at once
- As a property manager, I want to see all communication history with a renter in one place

### 7.2 Agency Admin
- As an agency admin, I want to broadcast announcements to all renters/owners about policy changes
- As an agency admin, I want to create message templates for common communications
- As an agency admin, I want to track which announcements have been read

### 7.3 Owner (Recipient)
- As an owner, I want to receive messages from my property manager about my properties
- As an owner, I want to be notified of important announcements via my preferred channel

### 7.4 Renter (Recipient)
- As a renter, I want to message my property manager about issues
- As a renter, I want to receive announcements about building policies

---

## 8. Implementation Phases

### Phase 1: Core Messaging (Week 1-2)
**Backend:**
- [ ] Create messaging database schema
- [ ] Implement conversation and message services
- [ ] Create REST API endpoints
- [ ] Add WebSocket support for real-time updates

**Frontend:**
- [ ] Inbox view with conversation list
- [ ] Message thread view
- [ ] Compose message functionality
- [ ] Real-time message updates

### Phase 2: Announcements (Week 3)
**Backend:**
- [ ] Announcement service implementation
- [ ] Audience targeting logic
- [ ] Acknowledgment tracking

**Frontend:**
- [ ] Announcement management view
- [ ] Create/edit announcement form
- [ ] Audience selector component
- [ ] Analytics dashboard

### Phase 3: Templates & Broadcasts (Week 4)
**Backend:**
- [ ] Template service with variable substitution
- [ ] Broadcast service with batch processing
- [ ] Delivery tracking

**Frontend:**
- [ ] Template management view
- [ ] Template editor with variables
- [ ] Broadcast center
- [ ] Delivery status tracking

### Phase 4: Multi-Channel Delivery (Week 5)
**Backend:**
- [ ] Email delivery integration
- [ ] SMS delivery integration (optional)
- [ ] Delivery preference management

**Frontend:**
- [ ] Communication settings
- [ ] Channel preference management
- [ ] Delivery reports

---

## 9. Navigation Integration

Add to agency sidebar navigation:

```typescript
{
  label: 'Communications',
  icon: ChatBubbleLeftRightIcon,
  children: [
    { label: 'Inbox', path: '/communications/inbox', badge: unreadCount },
    { label: 'Announcements', path: '/communications/announcements' },
    { label: 'Templates', path: '/communications/templates' },
    { label: 'Broadcast', path: '/communications/broadcast' },
    { label: 'Settings', path: '/communications/settings' }
  ]
}
```

---

## 10. Permissions & Access Control

| Action | Agency Admin | Property Manager | Staff | Owner | Renter |
|--------|--------------|------------------|-------|-------|--------|
| View inbox | ✅ | ✅ (assigned) | ✅ (assigned) | ✅ (own) | ✅ (own) |
| Send messages | ✅ | ✅ | ✅ | ✅ | ✅ |
| Create announcements | ✅ | ❌ | ❌ | ❌ | ❌ |
| Manage templates | ✅ | ✅ | ❌ | ❌ | ❌ |
| Send broadcasts | ✅ | ✅ | ❌ | ❌ | ❌ |
| View analytics | ✅ | ✅ | ❌ | ❌ | ❌ |

---

## 11. Real-Time Considerations

### WebSocket Events
```typescript
// Message events
'message:new'           // New message received
'message:read'          // Message marked as read
'message:typing'        // User typing indicator

// Conversation events
'conversation:new'      // New conversation started
'conversation:updated'  // Conversation updated

// Notification events
'notification:new'      // New notification
'notification:read'     // Notification read

// Presence events
'user:online'           // User came online
'user:offline'          // User went offline
```

### Polling Fallback
- Default polling interval: 30 seconds
- Reduce to 10 seconds when inbox is open
- Pause polling when tab is not active

---

## 12. Success Metrics

- **Engagement:**
  - 80% of renters using in-app messaging (vs. phone/email)
  - 95% announcement read rate within 48 hours
  - Average response time < 4 hours

- **Operational:**
  - 50% reduction in phone calls for routine inquiries
  - All communications logged and searchable
  - 100% audit trail for compliance

---

## 13. Dependencies

- **Backend:**
  - User module (✅ Ready)
  - **Notifications module (✅ Ready)** - Multi-channel delivery infrastructure
  - **Realtime module (✅ Ready)** - WebSocket/SSE for real-time events
  - Email service (✅ Ready)
  - SMS service (✅ Ready) - Twilio integration available
  - File storage (✅ Ready for attachments)
  - NATS JetStream (✅ Ready) - Event bus for domain events

- **Frontend:**
  - Existing CommunicationCenter component (✅ Can be extended)
  - Rich text editor (⚠️ May need addition)

---

## 14. Risks & Mitigations

| Risk | Impact | Mitigation |
|------|--------|------------|
| Message volume | Performance | Pagination, archiving, search indexing |
| Real-time reliability | UX | WebSocket with polling fallback |
| Email deliverability | Communication | SPF/DKIM setup, bounce handling |
| Privacy compliance | Legal | Message retention policies, audit logs |
| Spam/abuse | Trust | Rate limiting, moderation tools |

---

## 15. Open Questions

1. Message retention policy - how long to keep messages?
2. Should owners/renters be able to initiate conversations or only respond?
3. Integration with WhatsApp Business API?
4. Automated chatbot for common questions?
5. Message translation for multilingual properties?

---

## 16. References

### Frontend
- Renter communication implementation: `frontend/maagi-ui/src/features/renters/views/RenterMessagesView.vue`
- Communication component: `frontend/maagi-ui/src/features/communication/components/CommunicationCenter.vue`
- Communication API: `frontend/maagi-ui/src/features/renters/services/communicationApi.ts`

### Backend - Existing Modules to Integrate With
- **Notifications module:** `internal/modules/notifications/`
  - Domain model: `internal/modules/notifications/domain/notification.go`
  - Service: `internal/modules/notifications/application/services/notification_service.go`
  - Multi-channel adapters: `internal/modules/notifications/infrastructure/` (email, sms, push, in_app)
- **Realtime module:** `internal/modules/realtime/`
  - WebSocket hub: `internal/modules/realtime/hub/websocket_hub.go`
  - SSE handler: `internal/modules/realtime/handlers/sse_handler.go`
- **Messaging module (current):** `internal/modules/messaging/`
  - Schedule notification handler: `internal/modules/messaging/application/events/schedule_notification_handler.go`
- Email service: `internal/shared/infrastructure/email/`
- Event configuration: `configs/events/event_streams.json`
