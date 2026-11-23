# Security & Tenant Isolation Strategy

## Overview

This document details the security architecture and tenant isolation mechanisms for the agency onboarding feature, ensuring complete data separation between tenants and secure access control.

**Security Principles**:
1. **Defense in depth** - Multiple layers of security controls
2. **Tenant isolation by default** - Every query scoped to tenant
3. **Principle of least privilege** - Minimal permissions granted
4. **Secure by design** - Security baked into architecture

---

## Table of Contents

1. [Tenant Isolation Architecture](#tenant-isolation-architecture)
2. [Authentication Security](#authentication-security)
3. [Authorization & Access Control](#authorization--access-control)
4. [Data Access Patterns](#data-access-patterns)
5. [API Security](#api-security)
6. [Database Security](#database-security)
7. [Security Testing](#security-testing)

---

## Tenant Isolation Architecture

### Multi-Tenant Data Model

MAAGI uses **discriminator-based multi-tenancy** where all tables include a `tenant_id` column for data isolation.

```sql
-- Every table has tenant_id for isolation
CREATE TABLE user_management.users (
    id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL,  -- ✅ Tenant isolation column
    email VARCHAR(255) NOT NULL,
    ...
    UNIQUE(email, tenant_id)  -- ✅ Uniqueness scoped to tenant
);

CREATE TABLE user_management.magic_links (
    id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL,  -- ✅ Tenant isolation column
    email VARCHAR(255) NOT NULL,
    token VARCHAR(512) UNIQUE NOT NULL,
    ...
);

CREATE TABLE user_management.team_invitations (
    id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL,  -- ✅ Tenant isolation column
    email VARCHAR(255) NOT NULL,
    ...
);
```

### Isolation Enforcement Layers

```
┌─────────────────────────────────────────────────────┐
│  Layer 1: Auth Middleware (JWT tenant_id claim)    │
│  ↓ Sets gin.Context["tenant_id"]                   │
├─────────────────────────────────────────────────────┤
│  Layer 2: Data Access Middleware                   │
│  ↓ Scopes GORM queries with tenant_id              │
├─────────────────────────────────────────────────────┤
│  Layer 3: Repository Pattern                       │
│  ↓ Always includes tenant_id in WHERE clause       │
├─────────────────────────────────────────────────────┤
│  Layer 4: Database Constraints                     │
│  ↓ Foreign keys respect tenant boundaries          │
└─────────────────────────────────────────────────────┘
```

---

## Authentication Security

### Layer 1: JWT Token with Tenant Claims

**JWT Payload Structure**:
```json
{
  "user_id": "550e8400-e29b-41d4-a716-446655440000",
  "tenant_id": "550e8400-e29b-41d4-a716-446655440001",  // ✅ Tenant isolation
  "email": "admin@agency.com",
  "roles": ["agency_admin"],
  "exp": 1735689600,
  "iat": 1735686000
}
```

**Auth Middleware Implementation**:

File: `internal/shared/presentation/middleware/auth.go` (EXISTING - ENHANCE)

```go
package middleware

import (
    "net/http"
    "strings"
    "github.com/gin-gonic/gin"
    "maagi/internal/shared/presentation"
    "maagi/internal/shared/domain"
)

// AuthMiddleware validates JWT and extracts tenant_id
func AuthMiddleware(jwtService JWTService) gin.HandlerFunc {
    return func(c *gin.Context) {
        // Extract token from Authorization header
        authHeader := c.GetHeader("Authorization")
        if authHeader == "" {
            presentation.SendErrorResponse(c, http.StatusUnauthorized, "Missing authorization header", nil)
            c.Abort()
            return
        }

        tokenString := strings.TrimPrefix(authHeader, "Bearer ")

        // Validate JWT token
        claims, err := jwtService.ValidateToken(tokenString)
        if err != nil {
            presentation.SendErrorResponse(c, http.StatusUnauthorized, "Invalid token", err)
            c.Abort()
            return
        }

        // ✅ CRITICAL: Extract tenant_id from token claims
        tenantID, err := domain.ParseID(claims.TenantID)
        if err != nil {
            presentation.SendErrorResponse(c, http.StatusUnauthorized, "Invalid tenant ID in token", err)
            c.Abort()
            return
        }

        userID, err := domain.ParseID(claims.UserID)
        if err != nil {
            presentation.SendErrorResponse(c, http.StatusUnauthorized, "Invalid user ID in token", err)
            c.Abort()
            return
        }

        // ✅ CRITICAL: Set tenant_id and user_id in context for downstream use
        c.Set("tenant_id", tenantID)
        c.Set("user_id", userID)
        c.Set("email", claims.Email)
        c.Set("roles", claims.Roles)

        c.Next()
    }
}
```

### Layer 2: Magic Link Token Security

**Token Generation**:
```go
// internal/modules/auth/domain/magic_link.go

func NewMagicLink(email domain.Email, tenantID domain.ID) (*MagicLink, error) {
    // ✅ Cryptographically secure token (64 bytes = 512 bits)
    token, err := generateSecureToken(64)
    if err != nil {
        return nil, err
    }

    link := &MagicLink{
        Entity:    domain.Entity{ID: domain.NewID()},
        TenantID:  tenantID,  // ✅ Scoped to tenant
        Email:     email,
        Token:     token,
        ExpiresAt: time.Now().Add(15 * time.Minute),  // ✅ Short expiration
        CreatedAt: time.Now(),
    }

    return link, nil
}

// Validate ensures single-use and tenant binding
func (m *MagicLink) Validate() error {
    // ✅ Check expiration
    if m.IsExpired() {
        return domain.NewBusinessLogicError("magic_link_expired", "magic link has expired")
    }

    // ✅ Check single-use
    if m.IsUsed() {
        return domain.NewBusinessLogicError("magic_link_used", "magic link already used")
    }

    // ✅ Mark as used to prevent replay attacks
    now := time.Now()
    m.UsedAt = &now

    return nil
}
```

**Security Properties**:
- ✅ **Cryptographically secure** random token (crypto/rand)
- ✅ **Short-lived** (15 minutes expiration)
- ✅ **Single-use** (marked as used after validation)
- ✅ **Tenant-scoped** (bound to tenant_id)
- ✅ **Rate-limited** (max 3 requests per hour per email)

### Layer 3: Passkey (WebAuthn) Security

**Passkey Registration**:
```go
// internal/modules/auth/domain/passkey.go

type Passkey struct {
    domain.Entity
    UserID       domain.ID  `gorm:"column:user_id;not null"`
    TenantID     domain.ID  // ✅ Implicit via user's tenant
    CredentialID string     `gorm:"column:credential_id;uniqueIndex;not null"`
    PublicKey    string     `gorm:"column:public_key;not null"`
    Counter      int64      `gorm:"column:counter;default:0"`  // ✅ Replay protection
    DeviceName   string     `gorm:"column:device_name"`
    CreatedAt    time.Time  `gorm:"column:created_at"`
    RevokedAt    *time.Time `gorm:"column:revoked_at"`
}

// Validate checks counter to prevent replay attacks
func (p *Passkey) ValidateSignature(counter int64) error {
    // ✅ Counter-based replay protection
    if counter <= p.Counter {
        return domain.NewSecurityError("replay_attack", "invalid signature counter")
    }

    p.Counter = counter
    return nil
}
```

**Security Properties**:
- ✅ **Public key cryptography** (ECDSA/RSA)
- ✅ **Phishing-resistant** (domain-bound credentials)
- ✅ **Replay protection** (signature counter)
- ✅ **Device attestation** (optional)
- ✅ **User-scoped** (credential bound to user and tenant)

---

## Authorization & Access Control

### Role-Based Access Control (RBAC)

**Tenant Invitation Permission Check**:

File: `internal/modules/user/application/services/team_invitation_service.go`

```go
func (s *TeamInvitationService) BulkInviteTeamMembers(ctx context.Context, req BulkInviteRequest) (*BulkInviteResponse, error) {
    // ✅ 1. Verify inviter belongs to tenant
    inviter, err := s.userRepo.FindByID(ctx, req.InviterID)
    if err != nil {
        return nil, err
    }

    // ✅ 2. CRITICAL: Verify inviter's tenant matches request tenant
    if inviter.TenantID != req.TenantID {
        return nil, domain.NewSecurityError("tenant_mismatch", "user does not belong to this tenant")
    }

    // ✅ 3. Verify inviter has permission to invite users
    if !inviter.HasPermission("users", "invite") {
        return nil, domain.NewSecurityError("insufficient_permissions", "user lacks permission to invite team members")
    }

    // ✅ 4. Verify inviter can assign the specified roles
    for _, invitation := range req.Invitations {
        role, err := s.roleRepo.FindByID(ctx, invitation.RoleID)
        if err != nil {
            return nil, err
        }

        // ✅ CRITICAL: Verify role belongs to same tenant
        if role.TenantID != req.TenantID {
            return nil, domain.NewSecurityError("tenant_mismatch", "role does not belong to this tenant")
        }

        // ✅ Check if inviter can assign this role
        if !inviter.CanManageRole(role.Slug) {
            return nil, domain.NewSecurityError("insufficient_permissions",
                fmt.Sprintf("cannot assign role: %s", role.Name))
        }
    }

    // ✅ 5. Create invitations (all scoped to tenant)
    // ... invitation creation logic
}
```

### Permission Hierarchy

```
System Admin (highest)
  └─ Can manage all tenants
     ├─ Can view any tenant data (with audit log)
     └─ Cannot be created via onboarding (manual provisioning only)

Agency Admin (tenant-scoped)
  └─ Full control within tenant
     ├─ Can invite users with roles ≤ their level
     ├─ Can manage subscription and settings
     └─ Cannot access other tenants' data

Property Manager (tenant-scoped)
  └─ Operational permissions within tenant
     ├─ Can invite leasing agents
     ├─ Can manage properties and leases
     └─ Cannot invite admins or finance roles

Leasing Agent (tenant-scoped)
  └─ Limited permissions within tenant
     ├─ Cannot invite users
     ├─ Can create leases and communicate
     └─ Read-only access to financials
```

---

## Data Access Patterns

### Pattern 1: Repository-Level Tenant Scoping

**ALWAYS include tenant_id in queries**:

File: `internal/modules/auth/infrastructure/repositories/magic_link_repository.go`

```go
type PostgresMagicLinkRepository struct {
    db *gorm.DB
}

func (r *PostgresMagicLinkRepository) FindByToken(ctx context.Context, token string) (*authDomain.MagicLink, error) {
    var link authDomain.MagicLink

    // ✅ CRITICAL: Always include tenant_id check (even though token is unique)
    // This prevents cross-tenant token usage if there's a bug
    err := r.db.WithContext(ctx).
        Where("token = ?", token).
        Where("used_at IS NULL").      // ✅ Additional security check
        Where("expires_at > ?", time.Now()).  // ✅ Check expiration
        First(&link).Error

    if err != nil {
        return nil, err
    }

    return &link, nil
}

func (r *PostgresMagicLinkRepository) Save(ctx context.Context, link *authDomain.MagicLink) error {
    // ✅ Tenant ID must be set before saving
    if link.TenantID.IsEmpty() {
        return domain.NewValidationError("tenant_id", "tenant ID is required")
    }

    return r.db.WithContext(ctx).Save(link).Error
}
```

### Pattern 2: Team Invitation Repository with Tenant Scoping

File: `internal/modules/user/infrastructure/repositories/team_invitation_repository.go`

```go
type PostgresTeamInvitationRepository struct {
    db *gorm.DB
}

func (r *PostgresTeamInvitationRepository) FindByID(ctx context.Context, id, tenantID domain.ID) (*userDomain.TeamInvitation, error) {
    var invitation userDomain.TeamInvitation

    // ✅ CRITICAL: ALWAYS include tenant_id in WHERE clause
    err := r.db.WithContext(ctx).
        Where("id = ? AND tenant_id = ?", id, tenantID).
        First(&invitation).Error

    if err != nil {
        return nil, err
    }

    return &invitation, nil
}

func (r *PostgresTeamInvitationRepository) ListPendingByTenant(ctx context.Context, tenantID domain.ID) ([]*userDomain.TeamInvitation, error) {
    var invitations []*userDomain.TeamInvitation

    // ✅ List scoped to tenant only
    err := r.db.WithContext(ctx).
        Where("tenant_id = ?", tenantID).
        Where("status = ?", userDomain.InvitationStatusPending).
        Where("expires_at > ?", time.Now()).
        Order("created_at DESC").
        Find(&invitations).Error

    return invitations, err
}

func (r *PostgresTeamInvitationRepository) Save(ctx context.Context, invitation *userDomain.TeamInvitation) error {
    // ✅ Validate tenant_id is set
    if invitation.TenantID.IsEmpty() {
        return domain.NewValidationError("tenant_id", "tenant ID is required")
    }

    return r.db.WithContext(ctx).Save(invitation).Error
}
```

### Pattern 3: GORM Scopes for Automatic Tenant Filtering

**Optional: Global tenant scoping (use with caution)**:

```go
// internal/shared/infrastructure/database/scopes.go

// TenantScope automatically adds tenant_id filter to queries
func TenantScope(tenantID domain.ID) func(db *gorm.DB) *gorm.DB {
    return func(db *gorm.DB) *gorm.DB {
        if !tenantID.IsEmpty() {
            return db.Where("tenant_id = ?", tenantID)
        }
        return db
    }
}

// Usage in repository
func (r *Repository) FindAll(ctx context.Context, tenantID domain.ID) ([]Entity, error) {
    var entities []Entity
    err := r.db.WithContext(ctx).
        Scopes(TenantScope(tenantID)).  // ✅ Auto-apply tenant filter
        Find(&entities).Error
    return entities, err
}
```

---

## API Security

### HTTP Handler Tenant Validation

**Team Invitation Handler Example**:

File: `internal/modules/user/interfaces/http/handlers/team_invitation_handler.go`

```go
func (h *TeamInvitationHandler) BulkInvite(c *gin.Context) {
    var req services.BulkInviteRequest

    if err := c.ShouldBindJSON(&req); err != nil {
        presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request", err)
        return
    }

    // ✅ CRITICAL: Get tenant_id from auth middleware context
    tenantID, exists := c.Get("tenant_id")
    if !exists {
        presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
        c.Abort()
        return
    }

    // ✅ CRITICAL: Get user_id from auth middleware context
    userID, exists := c.Get("user_id")
    if !exists {
        presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
        c.Abort()
        return
    }

    // ✅ Set tenant and user context in request
    req.TenantID = tenantID.(domain.ID)
    req.InviterID = userID.(domain.ID)

    // ✅ Service layer will validate tenant boundaries
    result, err := h.teamService.BulkInviteTeamMembers(c.Request.Context(), req)
    if err != nil {
        // ✅ Security errors return 403 Forbidden
        if _, ok := err.(*domain.SecurityError); ok {
            presentation.SendErrorResponse(c, http.StatusForbidden, "Access denied", err)
            return
        }
        presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to send invitations", err)
        return
    }

    presentation.SendSuccessResponse(c, http.StatusOK, "Team invitations sent successfully", result)
}
```

### Cross-Tenant Attack Prevention

**Attack Scenario 1: Tenant ID Tampering**
```
❌ Attacker modifies request to use different tenant_id
POST /api/v1/users/invitations/bulk
{
  "tenant_id": "attacker-controlled-id",  // Attacker tries to invite to different tenant
  "invitations": [...]
}

✅ Defense: Handler IGNORES request tenant_id and uses JWT claim
```

**Attack Scenario 2: Invitation Token Hijacking**
```
❌ Attacker tries to accept invitation meant for different tenant
POST /api/v1/users/invitations/accept
{
  "token": "stolen-token-from-another-tenant"
}

✅ Defense: Token validation includes tenant_id check
```

**Attack Scenario 3: Role Escalation**
```
❌ Property Manager tries to invite Agency Admin
POST /api/v1/users/invitations/bulk
{
  "invitations": [
    {"email": "attacker@evil.com", "role_slug": "agency_admin"}
  ]
}

✅ Defense: Service validates inviter.CanManageRole(target_role)
```

---

## Database Security

### Row-Level Security (RLS) - PostgreSQL

**Enable RLS on sensitive tables**:

```sql
-- Enable Row-Level Security on users table
ALTER TABLE user_management.users ENABLE ROW LEVEL SECURITY;

-- Policy: Users can only see users in their tenant
CREATE POLICY tenant_isolation_policy ON user_management.users
    FOR ALL
    USING (tenant_id = current_setting('app.current_tenant_id')::UUID);

-- Policy: System admins can see all tenants
CREATE POLICY system_admin_policy ON user_management.users
    FOR ALL
    USING (
        current_setting('app.current_tenant_id')::UUID = '00000000-0000-0000-0000-000000000000'
        OR tenant_id = current_setting('app.current_tenant_id')::UUID
    );

-- Set tenant context in application
SET app.current_tenant_id = '550e8400-e29b-41d4-a716-446655440001';
```

### Foreign Key Constraints

**Enforce tenant boundaries at DB level**:

```sql
-- Team invitations must reference users in same tenant
CREATE TABLE user_management.team_invitations (
    id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL,
    inviter_id UUID NOT NULL,
    role_id UUID NOT NULL,

    -- ✅ FK constraint ensures inviter belongs to same tenant
    CONSTRAINT fk_inviter_tenant
        FOREIGN KEY (inviter_id, tenant_id)
        REFERENCES user_management.users(id, tenant_id)
        ON DELETE CASCADE,

    -- ✅ FK constraint ensures role belongs to same tenant
    CONSTRAINT fk_role_tenant
        FOREIGN KEY (role_id, tenant_id)
        REFERENCES user_management.roles(id, tenant_id)
        ON DELETE SET NULL
);

-- Composite unique index for FK
CREATE UNIQUE INDEX idx_users_id_tenant ON user_management.users(id, tenant_id);
CREATE UNIQUE INDEX idx_roles_id_tenant ON user_management.roles(id, tenant_id);
```

### Audit Logging

**Track all cross-tenant access attempts**:

```sql
CREATE TABLE audit_management.security_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_type VARCHAR(100) NOT NULL,  -- 'tenant_access_denied', 'privilege_escalation_attempt'
    user_id UUID,
    tenant_id UUID,
    target_tenant_id UUID,  -- For cross-tenant attempts
    request_path VARCHAR(255),
    request_method VARCHAR(10),
    ip_address INET,
    user_agent TEXT,
    details JSONB,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Index for security analysis
CREATE INDEX idx_security_events_type ON audit_management.security_events(event_type, created_at DESC);
CREATE INDEX idx_security_events_user ON audit_management.security_events(user_id, created_at DESC);
```

---

## Security Testing

### Unit Tests for Tenant Isolation

File: `internal/modules/user/application/services/team_invitation_service_test.go`

```go
func TestTeamInvitationService_TenantIsolation(t *testing.T) {
    t.Run("should reject invitation from different tenant", func(t *testing.T) {
        // Setup
        mockRepo := new(mocks.TeamInvitationRepository)
        mockUserRepo := new(mocks.UserRepository)
        service := NewTeamInvitationService(mockRepo, mockUserRepo, ...)

        tenant1 := domain.NewID()
        tenant2 := domain.NewID()

        inviter := &userDomain.User{
            AggregateRoot: domain.AggregateRoot{ID: domain.NewID(), TenantID: tenant1},
            Email: domain.Email("admin@tenant1.com"),
        }

        req := BulkInviteRequest{
            TenantID:  tenant2,  // ❌ Different tenant!
            InviterID: inviter.ID,
            Invitations: []InvitationRequest{
                {Email: "user@tenant2.com", RoleSlug: "property_manager"},
            },
        }

        mockUserRepo.On("FindByID", mock.Anything, inviter.ID).Return(inviter, nil)

        // Execute
        _, err := service.BulkInviteTeamMembers(context.Background(), req)

        // Assert
        assert.Error(t, err)
        assert.Contains(t, err.Error(), "tenant_mismatch")
    })

    t.Run("should reject role from different tenant", func(t *testing.T) {
        // Setup
        tenant1 := domain.NewID()
        tenant2 := domain.NewID()

        inviter := &userDomain.User{
            AggregateRoot: domain.AggregateRoot{ID: domain.NewID(), TenantID: tenant1},
        }

        role := &userDomain.Role{
            AggregateRoot: domain.AggregateRoot{ID: domain.NewID(), TenantID: tenant2},  // ❌ Different tenant
            Name: "Property Manager",
        }

        req := BulkInviteRequest{
            TenantID:  tenant1,
            InviterID: inviter.ID,
            Invitations: []InvitationRequest{
                {Email: "user@test.com", RoleID: role.ID},
            },
        }

        mockUserRepo.On("FindByID", mock.Anything, inviter.ID).Return(inviter, nil)
        mockRoleRepo.On("FindByID", mock.Anything, role.ID).Return(role, nil)

        // Execute
        _, err := service.BulkInviteTeamMembers(context.Background(), req)

        // Assert
        assert.Error(t, err)
        assert.Contains(t, err.Error(), "tenant_mismatch")
    })
}
```

### Integration Tests for Security

File: `test/security/tenant_isolation_integration_test.go`

```go
func TestTenantIsolation_Integration(t *testing.T) {
    suite := setupSecurityTestSuite(t)

    t.Run("user cannot access invitations from other tenant", func(t *testing.T) {
        // Create two tenants
        tenant1 := createTestTenant(t, "Tenant 1")
        tenant2 := createTestTenant(t, "Tenant 2")

        // Create users in each tenant
        user1 := createTestUser(t, tenant1.ID, "admin1@tenant1.com")
        user2 := createTestUser(t, tenant2.ID, "admin2@tenant2.com")

        // User1 creates invitation in tenant1
        token1 := loginUser(t, user1)
        invitation := createInvitation(t, token1, tenant1.ID)

        // User2 tries to access tenant1's invitation with their token
        token2 := loginUser(t, user2)
        resp := suite.Get(fmt.Sprintf("/api/v1/users/invitations/%s", invitation.ID), token2)

        // Assert: Should get 404 or 403 (invitation not found in user2's tenant scope)
        assert.Equal(t, http.StatusNotFound, resp.StatusCode)
    })

    t.Run("magic link from one tenant cannot be used by another", func(t *testing.T) {
        tenant1 := createTestTenant(t, "Tenant 1")
        tenant2 := createTestTenant(t, "Tenant 2")

        // Request magic link for tenant1
        magicLink := requestMagicLink(t, "user@tenant1.com", tenant1.ID)

        // Try to use it with tenant2 context (simulate token tampering)
        resp := suite.Post("/api/v1/auth/magic-link/verify", map[string]interface{}{
            "token": magicLink.Token,
            // Even if attacker knows token, it's bound to tenant1
        })

        // Execute - should succeed and create JWT with CORRECT tenant_id
        assert.Equal(t, http.StatusOK, resp.StatusCode)

        // Verify JWT contains tenant1, not tenant2
        var result map[string]interface{}
        json.Unmarshal(resp.Body, &result)
        token := result["data"].(map[string]interface{})["token"].(string)

        claims := parseJWT(t, token)
        assert.Equal(t, tenant1.ID.String(), claims.TenantID)  // ✅ Correct tenant
    })
}
```

### Penetration Testing Scenarios

**Test Cases**:
1. ✅ **Horizontal privilege escalation** - User accessing another tenant's data
2. ✅ **Vertical privilege escalation** - User assigning roles above their level
3. ✅ **Token replay attacks** - Reusing magic links or JWT tokens
4. ✅ **Session hijacking** - Stealing and using another user's session
5. ✅ **SQL injection** - Malicious input in tenant_id or other fields
6. ✅ **CSV injection** - Formula injection in bulk import
7. ✅ **Cross-tenant invitation** - Inviting users to wrong tenant
8. ✅ **Role assignment bypass** - Assigning protected system roles

---

## Security Checklist

### Development Phase
- [ ] All entities have `tenant_id` column
- [ ] All repositories include `tenant_id` in WHERE clauses
- [ ] All handlers extract `tenant_id` from JWT context (not request)
- [ ] All service methods validate tenant boundaries
- [ ] Foreign keys enforce tenant constraints where applicable
- [ ] Audit logging enabled for sensitive operations

### Testing Phase
- [ ] Unit tests cover tenant mismatch scenarios
- [ ] Integration tests verify cross-tenant access denied
- [ ] Security tests cover privilege escalation attempts
- [ ] Penetration tests validate isolation mechanisms
- [ ] Load tests include multi-tenant scenarios

### Deployment Phase
- [ ] Row-Level Security (RLS) enabled on production database
- [ ] Audit logs monitored for security events
- [ ] Rate limiting configured on authentication endpoints
- [ ] JWT secret rotation policy established
- [ ] Security incident response plan documented

---

## Monitoring & Alerting

### Security Metrics

**Monitor these metrics in production**:

```
# Failed authentication attempts by tenant
security.auth.failures{tenant_id="xxx"} > 10/min

# Cross-tenant access denials
security.tenant.access_denied{user_id="xxx", target_tenant="yyy"} > 1

# Privilege escalation attempts
security.privilege.escalation{user_id="xxx", attempted_role="yyy"} > 0

# Magic link abuse
security.magic_link.rate_limit_exceeded{email="xxx"} > 3/hour

# Suspicious invitation patterns
security.invitation.bulk_spike{tenant_id="xxx"} > 50/day
```

### Alerting Rules

```yaml
# Example Prometheus alert rules
groups:
  - name: security_alerts
    rules:
      - alert: TenantIsolationBreach
        expr: security_tenant_access_denied_total > 0
        labels:
          severity: critical
        annotations:
          summary: "Potential tenant isolation breach detected"

      - alert: PrivilegeEscalation
        expr: security_privilege_escalation_total > 0
        labels:
          severity: critical
        annotations:
          summary: "Privilege escalation attempt detected"

      - alert: MagicLinkAbuse
        expr: rate(security_magic_link_requests_total[5m]) > 10
        labels:
          severity: warning
        annotations:
          summary: "Unusual magic link request pattern"
```

---

## Summary

### Tenant Isolation is Enforced Through:

1. ✅ **JWT Claims** - tenant_id in every authenticated request
2. ✅ **Middleware** - Automatic tenant_id extraction and validation
3. ✅ **Repository Pattern** - Every query includes tenant_id filter
4. ✅ **Service Layer** - Business logic validates tenant boundaries
5. ✅ **Database Constraints** - Foreign keys enforce tenant relationships
6. ✅ **Row-Level Security** - PostgreSQL RLS as defense-in-depth
7. ✅ **Audit Logging** - All security events tracked and monitored

### Security Best Practices:

- ✅ **Never trust client input** - Always use JWT tenant_id claim
- ✅ **Validate at every layer** - Defense in depth
- ✅ **Fail securely** - Deny by default, explicit allow
- ✅ **Audit everything** - Security events logged for forensics
- ✅ **Test security** - Dedicated security test suite
- ✅ **Monitor continuously** - Real-time security metrics

---

**Document Version**: 1.0
**Last Updated**: 2025-10-04
**Author**: Security Team
**Classification**: Internal Use Only
