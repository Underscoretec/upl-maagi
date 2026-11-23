# MAAGI Communication Center

## Overview

The Communication Center is a comprehensive messaging system that enables communication between agency staff, property owners, renters, and vendors within the MAAGI platform. It supports multiple conversation types, message templates, and announcements.

## Table of Contents

- [Architecture](#architecture)
- [Conversation Types](#conversation-types)
- [User Roles & Capabilities](#user-roles--capabilities)
- [API Endpoints](#api-endpoints)
- [Frontend Components](#frontend-components)
- [Data Flow](#data-flow)
- [Message Templates](#message-templates)
- [Announcements](#announcements)

## Architecture

```
┌─────────────────────────────────────────────────────────────────────────┐
│                         Frontend (Vue 3)                                 │
│  ┌─────────────────┐  ┌─────────────────┐  ┌─────────────────────────┐  │
│  │ Communication   │  │ NewMessage      │  │ messagingApi.ts         │  │
│  │ Center.vue      │  │ Modal.vue       │  │ (API Service)           │  │
│  └────────┬────────┘  └────────┬────────┘  └───────────┬─────────────┘  │
│           │                     │                       │                │
│           └─────────────────────┴───────────────────────┘                │
└─────────────────────────────────────────────────────────────────────────┘
                                   │
                                   │ HTTP REST API
                                   ▼
┌─────────────────────────────────────────────────────────────────────────┐
│                         Backend (Go)                                     │
│  ┌─────────────────────────────────────────────────────────────────┐    │
│  │                      HTTP Handlers Layer                         │    │
│  │  conversation_handler.go | announcement_handler.go | template_   │    │
│  └─────────────────────────────────────────────────────────────────┘    │
│                                   │                                      │
│  ┌─────────────────────────────────────────────────────────────────┐    │
│  │                    Application Services                          │    │
│  │  ConversationService | AnnouncementService | TemplateService     │    │
│  └─────────────────────────────────────────────────────────────────┘    │
│                                   │                                      │
│  ┌─────────────────────────────────────────────────────────────────┐    │
│  │                      Domain Layer                                │    │
│  │  Conversation | Message | Participant | Announcement | Template  │    │
│  └─────────────────────────────────────────────────────────────────┘    │
│                                   │                                      │
│  ┌─────────────────────────────────────────────────────────────────┐    │
│  │                   Infrastructure Layer                           │    │
│  │  ConversationRepository | MessageRepository | PostgreSQL         │    │
│  └─────────────────────────────────────────────────────────────────┘    │
└─────────────────────────────────────────────────────────────────────────┘
```

## Conversation Types

| Type | Description | Use Case |
|------|-------------|----------|
| `direct` | One-to-one private conversation | Staff ↔ Renter, Staff ↔ Owner |
| `group` | Multi-participant conversation | Team discussions, Property-wide communications |
| `support` | Support-focused conversation | Maintenance requests, Billing inquiries |
| `system` | System-generated notifications | Automated alerts, Status updates |

## User Roles & Capabilities

### Agency Staff (Property Managers, Agency Managers)
- **Can initiate**: Direct messages to renters, owners, vendors
- **Can broadcast**: Messages to all renters, all owners, or all users
- **Can manage**: Conversation status (resolve, close, escalate)
- **Can use**: Message templates for common communications
- **Can create**: Announcements for targeted audiences

### Property Owners
- **Can initiate**: Messages to property managers about their properties
- **Can receive**: Property performance updates, financial reports
- **Can respond**: To direct messages from agency staff

### Renters (Tenants)
- **Can initiate**: Support requests for maintenance, billing questions
- **Can receive**: Lease reminders, community announcements
- **Can respond**: To direct messages from property managers

### Vendors (Service Providers)
- **Can receive**: Work order assignments, scheduling updates
- **Can respond**: To messages related to maintenance tasks
- **Can update**: Work order status through messages

## API Endpoints

### Conversations

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/conversations` | List conversations for current user |
| POST | `/api/v1/conversations` | Create a new conversation |
| GET | `/api/v1/conversations/:id` | Get conversation details with participants |
| DELETE | `/api/v1/conversations/:id` | Archive a conversation |
| GET | `/api/v1/conversations/:id/messages` | List messages in conversation |
| POST | `/api/v1/conversations/:id/messages` | Send a message |
| PUT | `/api/v1/conversations/:id/read` | Mark messages as read |
| GET | `/api/v1/conversations/unread-counts` | Get unread message counts |
| POST | `/api/v1/conversations/:id/participants` | Add participant |
| DELETE | `/api/v1/conversations/:id/participants/:user_id` | Remove participant |
| PUT | `/api/v1/conversations/:id/mute` | Mute notifications |
| PUT | `/api/v1/conversations/:id/unmute` | Unmute notifications |

### Announcements

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/announcements` | List announcements |
| POST | `/api/v1/announcements` | Create announcement (draft) |
| GET | `/api/v1/announcements/:id` | Get announcement details |
| PUT | `/api/v1/announcements/:id` | Update announcement |
| DELETE | `/api/v1/announcements/:id` | Delete announcement |
| POST | `/api/v1/announcements/:id/publish` | Publish announcement |
| POST | `/api/v1/announcements/:id/schedule` | Schedule announcement |
| POST | `/api/v1/announcements/:id/cancel` | Cancel announcement |
| POST | `/api/v1/announcements/:id/acknowledge` | Acknowledge receipt |
| GET | `/api/v1/announcements/:id/analytics` | Get analytics |

### Message Templates

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/message-templates` | List templates |
| POST | `/api/v1/message-templates` | Create template |
| GET | `/api/v1/message-templates/:id` | Get template |
| PUT | `/api/v1/message-templates/:id` | Update template |
| DELETE | `/api/v1/message-templates/:id` | Delete template |
| POST | `/api/v1/message-templates/:id/render` | Render with variables |
| POST | `/api/v1/message-templates/:id/duplicate` | Duplicate template |
| POST | `/api/v1/message-templates/:id/activate` | Activate template |
| POST | `/api/v1/message-templates/:id/deactivate` | Deactivate template |

## Frontend Components

### CommunicationCenter.vue
Main component that displays the conversation list and message thread.

**Location**: `frontend/maagi-ui/src/features/communication/components/CommunicationCenter.vue`

**Key Features**:
- Conversation list with filtering
- Real-time message display
- Message composition
- Status management (resolve, escalate)

### NewMessageModal.vue
Modal for creating new conversations.

**Location**: `frontend/maagi-ui/src/features/communication/components/NewMessageModal.vue`

**Key Features**:
- Recipient selection (individual users or broadcast)
- Property association
- Conversation type selection
- Broadcast buttons (All Renters, All Owners, Broadcast All)

### messagingApi.ts
API service for communication endpoints.

**Location**: `frontend/maagi-ui/src/services/messagingApi.ts`

## Data Flow

### Creating a New Conversation (Direct Message)

```
1. User clicks "New Message" button
   └─► NewMessageModal.vue opens

2. User fills form:
   - Subject: "Rent payment question"
   - Type: "direct"
   - Recipients: Select renter from dropdown
   └─► Frontend collects recipient user_id and role

3. User clicks "Send"
   └─► NewMessageModal.vue calls messagingApi.createConversation()

4. API Request:
   POST /api/v1/conversations
   {
     "subject": "Rent payment question",
     "type": "direct",
     "property_id": "uuid-optional",
     "participants": [
       {
         "user_id": "recipient-uuid",
         "participant_type": "tenant",
         "role": "member"
       }
     ]
   }

5. Backend processing:
   a. conversation_handler.go receives request
   b. Validates tenant context and user permissions
   c. Creates Conversation entity via ConversationService
   d. Adds creator as admin participant automatically
   e. Adds specified participants
   f. Persists to PostgreSQL
   g. Returns ConversationResponse with participants

6. Frontend receives response:
   └─► Updates conversation list
   └─► Opens new conversation in message view
```

### Sending a Message

```
1. User types message in input field
   └─► CommunicationCenter.vue captures input

2. User clicks "Send" or presses Enter
   └─► sendMessage() is called

3. API Request:
   POST /api/v1/conversations/:id/messages
   {
     "content": "Hello, I have a question...",
     "content_type": "text"
   }

4. Backend processing:
   a. conversation_handler.go receives request
   b. Validates user is participant in conversation
   c. Creates Message entity
   d. Updates conversation last_message_at
   e. Persists message to PostgreSQL
   f. (Future: Triggers notification events via NATS)

5. Frontend receives response:
   └─► Adds message to conversation
   └─► Scrolls to bottom
   └─► Clears input field
```

### Broadcasting to Multiple Recipients

```
1. User clicks "New Message" button
   └─► NewMessageModal.vue opens

2. User clicks broadcast button:
   - "All Renters" → Selects all users with role 'renter'
   - "All Owners" → Selects all users with role 'owner'
   - "Broadcast All" → Selects all renters and owners

3. Backend creates group conversation:
   - Type: "group"
   - All selected users added as participants

Note: For large broadcasts, consider using Announcements instead
for better performance and analytics tracking.
```

### Loading Conversations on Page Load

```
1. CommunicationCenter.vue mounts
   └─► onMounted() calls loadConversationsFromAPI()

2. API Request:
   GET /api/v1/conversations?limit=50

3. Backend returns:
   {
     "status": "success",
     "message": "Conversations retrieved successfully",
     "data": {
       "conversations": [...],
       "pagination": { "page": 1, "page_size": 50, "total": 10 }
     }
   }

   Note: List response excludes participants for performance

4. Frontend processes response:
   └─► Maps API conversations to local Conversation type
   └─► Displays in conversation list

5. When user selects a conversation:
   └─► Fetches full conversation details (with participants)
   └─► Fetches messages for that conversation
   └─► Updates UI with participant count and messages
```

## Message Templates

Templates allow agency staff to create reusable message content with variable substitution.

### Template Categories
- `welcome` - New tenant onboarding
- `payment_reminder` - Rent due notifications
- `maintenance` - Maintenance updates
- `lease` - Lease-related communications
- `general` - General purpose
- `marketing` - Promotional content
- `emergency` - Urgent notifications

### Template Variables
```
{{tenant_name}} - Tenant's full name
{{property_name}} - Property name
{{property_address}} - Property address
{{due_date}} - Payment due date
{{amount}} - Payment amount
{{manager_name}} - Property manager name
{{move_in_date}} - Move-in date
```

### Using Templates
1. Create template with variables
2. When composing message, select template
3. System prompts for variable values
4. Preview rendered message
5. Send to recipients

## Announcements

Announcements are one-way communications for broadcasting important information.

### Announcement Status Flow
```
draft → scheduled → published → expired
         │
         └──────→ cancelled
```

### Target Audience Types
- `all` - All users in tenant
- `specific_users` - List of user IDs
- `specific_properties` - All users associated with properties
- `by_role` - Filter by user role

### Delivery Channels
- `in_app` - In-application notification
- `email` - Email notification
- `sms` - SMS text message
- `push` - Push notification (mobile)

### Analytics
Announcements track:
- View count
- Acknowledgment count
- Delivery stats per channel (sent, delivered, failed)

## Database Schema

### Key Tables (messaging_management schema)

```sql
-- Conversations
messaging_management.conversations
├── id (UUID)
├── tenant_id (UUID)
├── subject (VARCHAR)
├── type (conversation_type)
├── status (conversation_status)
├── property_id (UUID, nullable)
├── context_type (VARCHAR, nullable)
├── context_id (UUID, nullable)
├── message_count (INT)
├── last_message_at (TIMESTAMP)
├── created_by (UUID)
├── created_at (TIMESTAMP)
└── updated_at (TIMESTAMP)

-- Participants
messaging_management.participants
├── id (UUID)
├── conversation_id (UUID)
├── user_id (UUID)
├── participant_type (participant_type)
├── role (participant_role)
├── joined_at (TIMESTAMP)
├── left_at (TIMESTAMP, nullable)
├── is_muted (BOOLEAN)
├── unread_count (INT)
└── last_read_at (TIMESTAMP)

-- Messages
messaging_management.messages
├── id (UUID)
├── conversation_id (UUID)
├── sender_id (UUID, nullable for system)
├── content (TEXT)
├── content_type (content_type)
├── is_deleted (BOOLEAN)
├── created_at (TIMESTAMP)
└── updated_at (TIMESTAMP)
```

## Security Considerations

1. **Tenant Isolation**: All queries filter by tenant_id to prevent cross-tenant data access
2. **Participant Verification**: Users can only access conversations they participate in
3. **Role-Based Actions**: Only admins/owners can archive conversations or remove participants
4. **Content Validation**: Message content is sanitized to prevent XSS attacks
5. **Rate Limiting**: API endpoints implement rate limiting to prevent abuse

## Implemented Features

### Message Templates (UI Available)
The Communication Center includes a **Templates** tab for full template management:

**Features:**
- Create, edit, and delete message templates
- Template categories: welcome, payment_reminder, maintenance, lease, general, marketing, emergency
- Variable substitution with preview (e.g., `{{tenant_name}}`, `{{property_name}}`)
- Template duplication
- Active/inactive status management
- Usage tracking

**Location**: `frontend/maagi-ui/src/features/communication/components/MessageTemplates.vue`

### Announcements (UI Available)
The Communication Center includes an **Announcements** tab for announcement management:

**Features:**
- Create, edit, and delete announcements
- Draft, scheduled, published, expired status workflow
- Priority levels: normal, important, urgent
- Target audience: all users, by role, specific properties
- Delivery channels: in-app, email, SMS, push notifications
- Acknowledgment requirements and tracking
- Analytics dashboard (views, acknowledgments)
- Schedule announcements for future delivery

**Location**: `frontend/maagi-ui/src/features/communication/components/AnnouncementsManager.vue`

### Real-time Messaging (WebSocket)
The Communication Center supports real-time message updates via WebSocket:

**Features:**
- Live connection status indicator
- Automatic new message updates without page refresh
- Typing indicators (infrastructure ready)
- Unread message count badges
- Auto-reconnect with exponential backoff

**Backend**: Uses existing WebSocket hub at `/ws` with NATS JetStream integration
**Frontend**: `frontend/maagi-ui/src/features/communication/composables/useMessagingRealtime.ts`

### Broadcast Buttons
The "All Renters", "All Owners", and "Broadcast All" buttons select users by role patterns:

Expected role patterns:
- **Renters**: `tenant`, `renter`, `locataire`, `tenants`
- **Owners**: `owner`, `property owner`, `propriétaire`, `owners`, `property_owner`

If no users match, an alert is shown with available roles. Use the search field to add recipients manually.

## Future Enhancements
- [ ] Message reactions and threading
- [ ] File attachments with S3 storage
- [ ] Message search functionality
- [ ] Read receipts per participant
- [ ] Typing indicators
- [ ] Message forwarding
- [ ] Scheduled messages
- [ ] Integration with external email/SMS providers
