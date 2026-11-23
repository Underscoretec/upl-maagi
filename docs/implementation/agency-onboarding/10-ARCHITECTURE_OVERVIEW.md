# Agency Onboarding Architecture - Implementation Guide

**Status:** Implemented
**Date:** 2025-10-11
**Version:** 2.0 - Async Provisioning with SSE/Polling

## Table of Contents

1. [System Architecture](#system-architecture)
2. [User Creation & Credentials](#user-creation--credentials)
3. [SSE vs Polling Strategy](#sse-vs-polling-strategy)
4. [Data Flow](#data-flow)
5. [Key Components](#key-components)
6. [Security Considerations](#security-considerations)

---

## System Architecture

### Overview

The agency onboarding system uses an **asynchronous event-driven architecture** with real-time status updates via **Server-Sent Events (SSE)** with automatic **polling fallback**.

```
┌─────────────────────────────────────────────────────────────────┐
│                      Agency Onboarding Flow                      │
└─────────────────────────────────────────────────────────────────┘

 1. EMAIL SIGNUP
    User enters email → Receives magic link
    ↓
 2. MAGIC LINK VERIFICATION
    User clicks link → Redirected to setup wizard
    ↓
 3. WIZARD DATA COLLECTION
    3-step wizard: Basics → Plan → Team Size
    ↓
 4. ASYNC PROVISIONING INITIATION
    POST /api/v1/auth/magic-link/complete-signup
    ↓
 5. TENANT CREATION (Synchronous)
    - Create tenant in database
    - Mark magic link as used
    - Return correlation_id
    ↓
 6. EVENT-DRIVEN PROVISIONING (Asynchronous)
    tenant.created event → NATS JetStream
    ↓
 7. ROLE PROVISIONING
    RoleProvisioningHandler creates 20+ roles with permissions
    ↓
 8. USER PROVISIONING
    UserProvisioningHandler:
    - Creates user with auto-generated password
    - Sets status to Active
    - Assigns Agency Admin role
    - Generates JWT tokens
    - Caches completion status
    ↓
 9. REAL-TIME STATUS UPDATES
    SSE Stream (preferred) OR Polling (fallback)
    - Frontend receives progress updates every 1 second
    - Status: provisioning → completed
    ↓
10. AUTHENTICATION & REDIRECT
    - Frontend receives access/refresh tokens
    - Initializes auth store
    - Redirects to dashboard
```

---

## User Creation & Credentials

### Question: Can a user be created without credentials?

**Answer: NO** - Users ALWAYS have credentials, but the mechanism differs between admin-created and wizard signups.

### User Credential Models

#### 1. **Wizard Signup Users** (Passwordless Auth Pattern)

```go
// Location: internal/modules/user/application/services/user_provisioning_service.go:477-529

func (s *UserProvisioningService) createActiveUser(...) (*userDomain.User, error) {
    // Generate secure random password (user never knows this)
    tempPassword := "wizard_auto_" + domain.NewID().String()

    user, err := userDomain.NewUser(
        email,
        tempPassword,  // ← Password exists but is auto-generated
        event.AdminFirstName,
        event.AdminLastName,
        event.AggregateID,
    )

    // User is ACTIVE immediately (no activation required)
    user.Status = userDomain.UserStatusActive

    // Email is pre-verified (magic link validated it)
    now := time.Now()
    user.EmailVerifiedAt = &now

    return user, nil
}
```

**Key Points:**
- User HAS a password hash in database: `PasswordHash string gorm:"not null"`
- Password is auto-generated: `wizard_auto_{UUID}`
- User **never knows** this password
- Magic link serves as authentication mechanism
- User can later set their own password via profile settings

**Authentication Flow:**
1. User authenticates via magic link (email verified)
2. System generates JWT tokens
3. User accesses system with JWT tokens
4. (Optional) User sets password later via "Set Password" in profile

#### 2. **Admin-Created Users** (Traditional Email Activation)

```go
// Location: internal/modules/user/application/services/user_provisioning_service.go:430-475

func (s *UserProvisioningService) createPendingUser(...) (*userDomain.User, error) {
    // Temporary password until activation
    tempPassword := "temp_" + domain.NewID().String()

    user, err := userDomain.NewUser(
        email,
        tempPassword,  // ← Will be replaced during activation
        event.AdminFirstName,
        event.AdminLastName,
        event.AggregateID,
    )

    // User is PENDING (requires activation)
    user.Status = userDomain.UserStatusPending

    return user, nil
}
```

**Authentication Flow:**
1. System creates user with temporary password
2. Sends activation email with code
3. User activates account and sets real password
4. Password replaces temporary one
5. User logs in with email + password

### Database Constraints

```go
// Location: internal/modules/user/domain/user.go:12

type User struct {
    domain.AggregateRoot
    Email        domain.Email `json:"email" gorm:"uniqueIndex:idx_user_email_tenant"`
    PasswordHash string       `json:"-" gorm:"not null"` // ← REQUIRED by database
    FirstName    string       `json:"first_name" gorm:"not null"`
    LastName     string       `json:"last_name" gorm:"not null"`
    Status       UserStatus   `json:"status" gorm:"default:'active'"`
    // ...
}
```

**Validation:**
```go
// Location: internal/modules/user/domain/user.go:44-66

func NewUser(email domain.Email, password, firstName, lastName string, tenantID domain.ID) (*User, error) {
    if password == "" {
        return nil, domain.NewValidationError("password", "password is required")
    }

    if len(password) < 6 {
        return nil, domain.NewValidationError("password", "password must be at least 6 characters")
    }

    // Hash password using bcrypt (cost: 10)
    hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
    if err != nil {
        return nil, domain.NewDomainError("password_hashing_failed", "failed to hash password").WithError(err)
    }

    user := &User{
        PasswordHash: string(hashedPassword), // ← Always set
        // ...
    }

    return user, nil
}
```

---

## SSE vs Polling Strategy

### Question: Can SSE replace the polling approach?

**Answer: NO** - SSE cannot completely replace polling due to real-world network constraints. The current **hybrid approach** is industry best practice.

### Current Implementation: Hybrid SSE + Polling Fallback

```typescript
// Location: frontend/maagi-ui/src/services/onboarding.service.ts:157-287

async streamCompletion(
  correlationId: string,
  onProgress?: (status: WizardStatusResponse) => void,
  onComplete?: (status: WizardStatusResponse) => void,
  onError?: (error: Error) => void
): Promise<WizardStatusResponse> {
  return new Promise((resolve, reject) => {
    // Step 1: Try SSE first (preferred)
    const streamUrl = `/api/v1/auth/wizard-status/${correlationId}/stream`
    let eventSource: EventSource | null = null

    // Step 2: Automatic fallback to polling
    const fallbackToPolling = async (reason: string) => {
      console.warn(`SSE failed (${reason}), falling back to polling...`)
      const result = await this.pollCompletion(correlationId, onProgress)
      resolve(result)
    }

    // Step 3: Check EventSource support
    if (typeof EventSource === 'undefined') {
      fallbackToPolling('EventSource not supported')
      return
    }

    // Step 4: Establish SSE connection with timeout
    eventSource = new EventSource(streamUrl)
    setTimeout(() => fallbackToPolling('SSE connection timeout'), 10000)

    // Step 5: Handle SSE events
    eventSource.addEventListener('status', (event: MessageEvent) => {
      const status: WizardStatusResponse = JSON.parse(event.data)
      onProgress?.(status)

      if (status.status === 'completed') {
        cleanup()
        resolve(status)
      }
    })

    // Step 6: Handle SSE errors → fallback
    eventSource.onerror = () => {
      fallbackToPolling('SSE connection error')
    }
  })
}
```

### Why SSE Cannot Replace Polling Completely

#### 1. **Browser/Environment Compatibility**

```typescript
// Internet Explorer 11 and older browsers
if (typeof EventSource === 'undefined') {
  // EventSource not supported
  // MUST fall back to polling
}
```

**Unsupported Environments:**
- Internet Explorer (all versions)
- Older Android browsers (< Android 4.4)
- Some embedded WebView contexts
- Certain mobile apps' WebView

#### 2. **Corporate Network Restrictions**

Many corporate firewalls and proxies block or interfere with SSE:

```
┌──────────┐    SSE Request     ┌─────────────┐    SSE Stream    ┌────────┐
│  Client  │ ──────────────────>│  Corporate  │ ─────X──────────>│ Server │
│ Browser  │                    │   Firewall  │                  │        │
└──────────┘                    └─────────────┘                  └────────┘
                                      ↓
                                   BLOCKED
                                   (SSE not allowed)
                                      ↓
                                Fall back to polling
```

**Common Issues:**
- Deep packet inspection (DPI) blocks SSE
- Proxy servers buffer SSE responses
- Load balancers drop long-lived connections
- VPN tunnels terminate SSE streams

#### 3. **Connection Stability**

```
SSE Connection Timeline:
0s    ─── Connected
5s    ─── Receiving updates
15s   ─── Network hiccup
16s   ─X─ Connection dropped
      ↓
      Automatic fallback to polling
      ↓
17s   ─── Polling begins
18s   ─── Status: provisioning (50%)
19s   ─── Status: provisioning (75%)
20s   ─── Status: completed (100%)
```

**Connection Failures:**
- Mobile network handoffs (Wi-Fi → 4G)
- Temporary DNS issues
- Server restarts during deployment
- Load balancer session affinity loss

#### 4. **Buffering Problems**

Some proxies buffer SSE responses until connection close:

```python
# Nginx without proper configuration
proxy_buffering on;  # ← Causes SSE to buffer
```

**Result:** Client receives all updates at once when stream closes instead of real-time.

**Fix:** Server must disable buffering:
```go
// Location: internal/modules/auth/interfaces/http/handlers/magic_link_handler.go:290

c.Header("X-Accel-Buffering", "no") // Disable nginx buffering
c.Header("Cache-Control", "no-cache")
c.Header("Connection", "keep-alive")
```

#### 5. **Timeout Considerations**

**SSE Timeout Strategy:**
```go
// Backend timeout: 90 seconds
timeout := time.After(90 * time.Second)

// Frontend SSE connection timeout: 10 seconds
sseTimeout = setTimeout(() => {
  fallbackToPolling('SSE connection timeout')
}, 10000)
```

**Polling Timeout Strategy:**
```typescript
// Poll every 1 second for up to 90 seconds
const maxAttempts = 90
let attempts = 0

const poll = async () => {
  attempts++
  const status = await this.getWizardStatus(correlationId)

  if (status.status === 'completed') {
    resolve(status)
  } else if (attempts >= maxAttempts) {
    reject(new Error('Wizard signup timeout'))
  } else {
    setTimeout(poll, 1000) // Poll again in 1 second
  }
}
```

### Recommended Strategy: Hybrid Approach (Current Implementation)

```
┌─────────────────────────────────────────────────────────────┐
│                  Optimal Strategy Decision Tree             │
└─────────────────────────────────────────────────────────────┘

                   Start Status Stream
                          │
                          ├── Is EventSource supported?
                          │   ├── YES → Try SSE
                          │   └── NO  → Use Polling
                          │
                          ├── SSE Connection Established?
                          │   ├── YES → Receive updates via SSE
                          │   │         │
                          │   │         ├── Connection stable?
                          │   │         │   ├── YES → Continue SSE
                          │   │         │   └── NO  → Fallback to Polling
                          │   │         │
                          │   │         └── Completed → Return tokens
                          │   │
                          │   └── NO  → Fallback to Polling after 10s
                          │
                          └── Polling Mode
                              │
                              ├── Poll every 1 second
                              ├── Check wizard status
                              ├── Update progress
                              └── Timeout after 90 attempts
```

### Performance Comparison

| Aspect | SSE | Polling | Hybrid (Current) |
|--------|-----|---------|------------------|
| **Real-time Updates** | Instant | 1-second delay | Instant (when SSE works) |
| **Server Load** | Low (1 connection) | Higher (90 requests) | Low-Medium (adaptive) |
| **Network Efficiency** | High | Lower | High (SSE) with reliability (Polling) |
| **Reliability** | Medium (depends on network) | High | **Very High** ✅ |
| **Corporate Firewall** | Often blocked ❌ | Works ✅ | **Works** ✅ |
| **Mobile Networks** | Unstable | Stable | **Stable** ✅ |
| **Browser Support** | Limited | Universal | **Universal** ✅ |
| **Recommended for Production** | ❌ No | ⚠️ Acceptable | ✅ **YES** |

### Best Practices Implemented

1. **Progressive Enhancement**
   - Try SSE first for better UX
   - Fall back to polling automatically
   - User never notices the switch

2. **Timeout Management**
   - SSE: 10s connection timeout, 90s stream timeout
   - Polling: 90 attempts × 1s = 90s total
   - Consistent timeout across both methods

3. **Error Handling**
   ```typescript
   eventSource.onerror = () => {
     // Don't fail - fallback gracefully
     fallbackToPolling('SSE connection error')
   }
   ```

4. **Resource Cleanup**
   ```typescript
   const cleanup = () => {
     if (eventSource) {
       eventSource.close()
       eventSource = null
     }
     if (sseTimeout) {
       clearTimeout(sseTimeout)
       sseTimeout = null
     }
   }
   ```

---

## Data Flow

### Complete Provisioning Flow with Timing

```
┌────────────────────────────────────────────────────────────────────────┐
│  TIME  │  COMPONENT          │  ACTION                                 │
├────────┼─────────────────────┼─────────────────────────────────────────┤
│  T+0s  │  Frontend           │  User clicks "Complete Setup"           │
│  T+0s  │  Frontend           │  POST /auth/magic-link/complete-signup  │
│  T+1s  │  Backend Handler    │  Validate magic link token              │
│  T+2s  │  Tenant Service     │  Create tenant in database              │
│  T+2s  │  Tenant Service     │  Publish tenant.created event → NATS    │
│  T+2s  │  Magic Link Handler │  Return correlation_id (HTTP 202)       │
│  T+2s  │  Frontend           │  Start SSE stream + polling             │
├────────┼─────────────────────┼─────────────────────────────────────────┤
│  T+3s  │  NATS JetStream     │  Deliver tenant.created to subscribers  │
│  T+3s  │  Role Handler       │  Start role provisioning (async)        │
│  T+4s  │  Role Handler       │  Create 20+ roles with permissions      │
│  T+5s  │  Role Handler       │  Commit roles to database               │
│  T+10s │  Role Handler       │  Publish role provisioning complete     │
├────────┼─────────────────────┼─────────────────────────────────────────┤
│  T+11s │  NATS JetStream     │  Deliver to UserProvisioningHandler     │
│  T+11s │  User Handler       │  Check for existing user (not found)    │
│  T+12s │  User Handler       │  Find agency_admin role                 │
│  T+13s │  User Handler       │  Create active user with auto-password  │
│  T+14s │  User Handler       │  Assign agency_admin role               │
│  T+15s │  User Handler       │  Generate JWT access + refresh tokens   │
│  T+16s │  User Handler       │  Cache wizard completion status         │
│  T+16s │  User Handler       │  Provisioning complete ✓                │
├────────┼─────────────────────┼─────────────────────────────────────────┤
│  T+17s │  Frontend (SSE)     │  Receive status: completed              │
│  T+17s │  Frontend           │  Extract tokens from status             │
│  T+17s │  Frontend           │  Initialize auth store                  │
│  T+18s │  Frontend           │  Redirect to /dashboard                 │
└────────────────────────────────────────────────────────────────────────┘

Total Time: ~18 seconds (role provisioning dominates)
```

### Status Updates Timeline

```
┌─────────────────────────────────────────────────────────────┐
│  Frontend Status Display                                    │
├─────────────────────────────────────────────────────────────┤
│  T+0s   │  "Initiating signup..."               (Progress: 0%)  │
│  T+2s   │  "Setting up your account..."         (Progress: 10%) │
│  T+5s   │  "Provisioning roles and permissions" (Progress: 30%) │
│  T+10s  │  "Creating your admin account..."     (Progress: 50%) │
│  T+15s  │  "Finalizing setup..."                (Progress: 75%) │
│  T+17s  │  "Account setup complete!"            (Progress: 100%)│
└─────────────────────────────────────────────────────────────┘
```

---

## Key Components

### Backend Components

#### 1. Magic Link Handler
- **File:** `internal/modules/auth/interfaces/http/handlers/magic_link_handler.go`
- **Responsibilities:**
  - Verify magic link tokens
  - Initiate async signup
  - Stream wizard status via SSE
  - Provide polling endpoint

#### 2. Magic Link Service
- **File:** `internal/modules/auth/application/services/magic_link_service.go`
- **Responsibilities:**
  - Generate and validate magic links
  - Complete signup (create tenant)
  - Track wizard status via cache
  - Generate JWT tokens

#### 3. User Provisioning Service
- **File:** `internal/modules/user/application/services/user_provisioning_service.go`
- **Responsibilities:**
  - Create active users for wizard signups
  - Create pending users for admin-created tenants
  - Auto-generate secure passwords
  - Assign roles and permissions

#### 4. Event Handlers
- **Files:**
  - `internal/modules/user/infrastructure/events/user_event_handlers.go`
  - `internal/modules/user/application/eventhandlers/role_provisioning_handler.go`
- **Responsibilities:**
  - Listen for tenant.created events
  - Provision roles asynchronously
  - Provision users asynchronously
  - Publish completion events

### Frontend Components

#### 1. Onboarding Service
- **File:** `frontend/maagi-ui/src/services/onboarding.service.ts`
- **Responsibilities:**
  - Submit wizard data
  - Stream completion via SSE
  - Fall back to polling
  - Dispatch progress events

#### 2. Magic Link Service
- **File:** `frontend/maagi-ui/src/services/magicLink.service.ts`
- **Responsibilities:**
  - Request magic links
  - Verify magic link tokens
  - Extract error codes
  - Store authentication tokens

#### 3. Onboarding Composable
- **File:** `frontend/maagi-ui/src/composables/useOnboarding.ts`
- **Responsibilities:**
  - Manage wizard state
  - Track completion progress
  - Initialize auth after completion
  - Handle errors gracefully

#### 4. Route Guards
- **Files:**
  - `frontend/maagi-ui/src/router/guards/tenantGuard.ts`
  - `frontend/maagi-ui/src/router/guards/roleGuards.ts`
- **Responsibilities:**
  - Skip auth checks for onboarding routes
  - Redirect authenticated users
  - Validate permissions

---

## Security Considerations

### 1. Password Security

**Auto-Generated Passwords:**
```go
// Wizard signups
tempPassword := "wizard_auto_" + domain.NewID().String()
// Example: wizard_auto_550e8400-e29b-41d4-a716-446655440000

// Admin-created users
tempPassword := "temp_" + domain.NewID().String()
// Example: temp_550e8400-e29b-41d4-a716-446655440000
```

**Hashing:**
```go
hashedPassword, err := bcrypt.GenerateFromPassword([]byte(tempPassword), bcrypt.DefaultCost)
// Cost: 10 (2^10 = 1024 iterations)
```

### 2. Magic Link Security

**Token Generation:**
- Cryptographically random tokens
- URL-safe encoding
- 15-minute expiration
- Single-use enforcement
- Rate limiting (max 3 unused links per hour)

**Validation:**
```go
// Check expiration
if magicLink.IsExpired() {
    return domain.NewBusinessLogicError("magic_link_expired", "...")
}

// Check usage
if magicLink.IsUsed() {
    return domain.NewBusinessLogicError("magic_link_used", "...")
}

// Mark as used after validation
magicLink.Validate()
s.magicLinkRepo.Save(ctx, magicLink)
```

### 3. JWT Token Security

**Token Generation:**
```go
accessToken, refreshToken, err := s.authService.generateTokens(user)

// Access Token: 1 hour expiration
// Refresh Token: 7 days expiration
```

**Claims:**
```json
{
  "user_id": "550e8400-e29b-41d4-a716-446655440000",
  "tenant_id": "660f9500-f3ac-52e5-b827-557766551111",
  "email": "admin@agency.com",
  "roles": ["Agency Administrator"],
  "role": "Agency Administrator",
  "exp": 1697040000,
  "iat": 1697036400
}
```

### 4. Role-Based Access Control

**Wizard Users Get:**
- Agency Administrator role
- Full agency management permissions
- Property CRUD operations
- Financial management access
- Team member management

**Permission Structure:**
```json
{
  "users": ["read", "write", "delete"],
  "properties": ["read", "write", "delete"],
  "financial": ["read", "write"],
  "reports": ["read", "generate"]
}
```

### 5. Rate Limiting

**Magic Link Requests:**
- Max 3 unused links per email per hour
- Prevents brute force attacks
- Protects against email spam

**Wizard Status Polling:**
- Max 90 requests per signup
- 1-second interval enforced
- Correlation ID required

---

## Performance Optimizations

### 1. Event-Driven Architecture

**Benefits:**
- Non-blocking signup flow
- Horizontal scalability
- Resilient to failures
- Automatic retry via NATS

**Trade-offs:**
- Increased complexity
- Eventual consistency
- Requires robust monitoring

### 2. Caching Strategy

**Wizard Status Cache:**
```go
// TTL: 5 minutes (300 seconds)
cacheKey := fmt.Sprintf("wizard:signup:%s", correlationID)
s.cache.Set(ctx, cacheKey, wizardJSON, 300)

// Contains:
{
  "status": "completed",
  "tenant_id": "...",
  "user": {...},
  "access_token": "...",
  "refresh_token": "...",
  "expires_in": 3600
}
```

**Benefits:**
- Fast wizard status lookups
- Reduces database queries
- Supports polling mechanism
- Auto-expires after 5 minutes

### 3. Connection Pooling

**Database:**
- PostgreSQL connection pool
- Min: 5 connections
- Max: 25 connections
- Idle timeout: 5 minutes

**NATS:**
- JetStream connection pool
- Automatic reconnection
- Message deduplication

---

## Monitoring & Observability

### Logs to Monitor

**Provisioning Success:**
```
📧 Successfully provisioned ACTIVE user for wizard signup - NO EMAIL NEEDED
   tenant_id: 660f9500-f3ac-52e5-b827-557766551111
   user_id: 770g0600-g4bd-63f6-c938-668877662222
   correlation_id: 880h1700-h5ce-74g7-d049-779988773333
   status: active
```

**Provisioning Failure:**
```
📧 Failed to provision user from tenant creation
   tenant_id: 660f9500-f3ac-52e5-b827-557766551111
   error: failed to find or provision admin role
```

### Metrics to Track

1. **Provisioning Duration**
   - P50: ~15 seconds
   - P95: ~30 seconds
   - P99: ~60 seconds

2. **Success Rate**
   - Target: >99%
   - Alert if <95%

3. **SSE vs Polling Ratio**
   - Ideal: 80% SSE, 20% polling
   - Indicates network quality

4. **Timeout Rate**
   - Target: <1%
   - Alert if >5%

---

## Conclusion

The current implementation provides:

✅ **Secure passwordless authentication** via magic links
✅ **Auto-generated credentials** for database integrity
✅ **Hybrid SSE/Polling** for maximum reliability
✅ **Async event-driven provisioning** for scalability
✅ **Real-time progress updates** for better UX
✅ **Production-ready error handling** with automatic fallbacks

**User Credentials:** All users have password hashes, but wizard users use magic links for authentication.
**SSE vs Polling:** Both are required; SSE for performance, polling for reliability.
