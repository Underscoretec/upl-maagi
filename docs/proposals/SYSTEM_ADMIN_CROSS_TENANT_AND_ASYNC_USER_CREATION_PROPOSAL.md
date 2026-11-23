# System Admin Cross-Tenant Access and Asynchronous User Creation Proposal

**Date:** September 28, 2025
**Author:** Claude AI Assistant
**Version:** 1.1
**Status:** Shipped (express flow) — code-verified 2026-08-08 (see docs/BACKLOG.md §C).

## Revision History

| Date | Change |
|------|--------|
| 2026-08-08 | Status corrected after code-verification — the header had drifted (was "Draft - Updated with corrected data access approach"). Evidence: `publishEnhancedTenantCreatedEvent` + `user_provisioning_service.go:110`; residual TODO only in legacy `CreateTenant`. Tracked in docs/BACKLOG.md §C. |

## Executive Summary

This proposal addresses two critical gaps in the MAAGI system's administrative capabilities:

1. **System Admin Cross-Tenant Access Limitation**: Currently, system administrators cannot access key metrics needed for effective platform management due to restrictive tenant isolation policies.

2. **Missing Asynchronous Agency Admin User Creation**: When tenants are created via the express creation flow, no corresponding agency admin user is automatically provisioned, leaving new organizations without administrative access.

## Problem Statement

### Gap 1: System Admin Cross-Tenant Access Restrictions

**Current State:**
- System administrators are blocked from accessing tenant business data by the `DataAccessMiddleware` in `/internal/shared/presentation/middleware/data_access.go`
- System admins can only access system-level endpoints (`/api/v1/system`, `/api/v1/users`, etc.)
- Admin dashboard cannot display essential cross-tenant metrics like:
  - Individual tenant performance statistics
  - Per-tenant user counts and activity
  - Health scores and operational metrics
  - Financial summaries across tenants

**Business Impact:**
- System administrators cannot effectively monitor platform health
- No visibility into tenant-specific issues or performance degradation
- Inability to provide proactive support to struggling organizations
- Limited capacity for business intelligence and platform optimization

### Gap 2: Missing Agency Admin User Creation

**Current State:**
- `CreateTenantExpress` in `/internal/modules/tenant/application/services/tenant_service.go` creates tenant but has TODO comments for admin user creation (lines 185-193)
- Express tenant creation only collects admin email but doesn't create corresponding user account
- No password generation or secure credential delivery mechanism
- New agency organizations are left without administrative access to their tenant

**Business Impact:**
- Manual intervention required for every new tenant onboarding
- Poor user experience for new customers
- Security risk from manual password sharing
- Operational overhead and delayed tenant activation

## Proposed Solutions

### Solution 1: Role-Based Data Access for System Admins

#### 1.1 CORRECTED APPROACH: Filtered Data Access (Not Masked)

**Critical Update:** The original proposal incorrectly suggested data masking, which would break the current UI that displays actual tenant names ("Demo Organization", "Tech Corp Real Estate").

**Corrected Approach:** System administrators need **operational visibility** (tenant names, status, metrics) but not **business data access** (individual tenant transactions, customer details, financial records).

**Current API Usage:**
- **Operations Center uses:** `tenantApi.getTenants({ limit: 100 })` → `/api/v1/tenants` endpoint
- **Required Data:** Actual tenant names like "Demo Organization", "Tech Corp Real Estate"

**Implementation:**

```go
// Updated data_access.go middleware - Enhanced System Admin Permissions
func enforceRoleAccess(c *gin.Context, userRoles []string) bool {
    path := c.Request.URL.Path

    if isSystemAdmin(userRoles) {
        // System admins can access tenant LIST and METRICS endpoints
        allowedPaths := []string{
            "/api/v1/tenants",                    // ✅ LIST tenants (names visible)
            "/api/v1/tenants/stats",              // ✅ Aggregate statistics
            "/api/v1/system",                     // ✅ System endpoints
            "/api/v1/admin/tenant-metrics",       // ✅ Cross-tenant metrics
        }

        // Block access to individual tenant business data
        restrictedPatterns := []string{
            "/api/v1/tenants/[^/]+/properties",  // ❌ Individual tenant properties
            "/api/v1/tenants/[^/]+/leases",      // ❌ Individual tenant leases
            "/api/v1/tenants/[^/]+/payments",    // ❌ Individual tenant payments
            "/api/v1/tenants/[^/]+/clients",     // ❌ Individual tenant clients
        }

        // Check restricted patterns first
        for _, restricted := range restrictedPatterns {
            if matched, _ := regexp.MatchString(restricted, path); matched {
                presentation.ErrorResponse(c, http.StatusForbidden,
                    "System admins cannot access individual tenant business operations", nil)
                return false
            }
        }

        // Check if path is in allowed list
        for _, allowedPath := range allowedPaths {
            if strings.HasPrefix(path, allowedPath) {
                return true
            }
        }

        presentation.ErrorResponse(c, http.StatusForbidden,
            "Access denied for system administrator", nil)
        return false
    }

    // ... rest of existing logic for other roles
}
```

#### 1.2 Filtered Tenant Response for System Admins

**Alternative Approach:** Create admin-specific endpoint that returns tenant data with sensitive fields filtered out:

```go
// Updated TenantService with filtered response for system admins
func (s *TenantService) GetTenantsForSystemAdmin(ctx context.Context, page, limit int) (*TenantListResponse, error) {
    // Get full tenant list
    tenants, total, err := s.tenantRepo.FindAll(ctx, limit, (page-1)*limit)
    if err != nil {
        return nil, fmt.Errorf("failed to list tenants: %w", err)
    }

    // Return filtered tenant data (admin-safe fields only)
    tenantDTOs := make([]TenantDTO, len(tenants))
    for i, tenant := range tenants {
        tenantDTOs[i] = TenantDTO{
            ID:              tenant.ID.String(),
            Name:            tenant.Name,           // ✅ Keep tenant name (required for UI)
            Domain:          tenant.Domain,         // ✅ Keep domain
            Status:          string(tenant.Status), // ✅ Keep status
            AgencyType:      string(tenant.AgencyType), // ✅ Keep agency type
            CreatedAt:       tenant.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
            UpdatedAt:       tenant.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
            // ❌ Filtered out sensitive fields:
            // - CompanyInfo (addresses, contact details)
            // - BillingInfo (payment details)
            // - AdminUserID (user details)
            // - PaymentMethods (financial data)
            // - Integrations (third-party configs)
        }
    }

    return &TenantListResponse{
        Tenants: tenantDTOs,
        Total:   total,
        Page:    page,
        Limit:   limit,
    }, nil
}

// New handler for system admin tenant access
func (h *TenantHandler) GetTenantsSystemAdmin(c *gin.Context) {
    page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
    limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))

    response, err := h.tenantService.GetTenantsForSystemAdmin(ctx, page, limit)
    if err != nil {
        presentation.ErrorResponse(c, http.StatusInternalServerError,
            "Failed to retrieve tenants", nil)
        return
    }

    presentation.SuccessResponse(c, response)
}
```

#### 1.3 Updated Frontend Integration

```typescript
// tenantApiService.ts - Add system admin specific method
async getTenantsForSystemAdmin(filters?: {
  page?: number
  limit?: number
}): Promise<PaginatedResponse<Tenant>> {
  try {
    const queryParams = new URLSearchParams()
    if (filters?.page) queryParams.append('page', filters.page.toString())
    if (filters?.limit) queryParams.append('limit', filters.limit.toString())

    // Use admin-specific endpoint (or regular endpoint with middleware filtering)
    const response = await this.client.get<ApiResponse<PaginatedResponse<Tenant>>>(
      `/tenants?${queryParams}` // Same endpoint, different response based on role
    )

    return handleApiResponse(response)
  } catch (error) {
    console.error('Failed to fetch tenants for system admin:', error)
    throw error
  }
}
```

#### 1.4 Data Protection and Security

**Privacy Protection (Updated Approach):**
- Tenant names and domains **preserved** (required for operational visibility)
- **Sensitive fields filtered out**: billing info, admin user details, payment methods
- Business operation data blocked (individual tenant properties, leases, payments)
- Audit logging for all system admin data access

**Security Measures:**
- Enhanced middleware with granular path-based access control
- Rate limiting on admin analytics endpoints
- Session-based access with timeout
- IP allowlisting for production environments

### Solution 2: Asynchronous Agency Admin User Creation

#### 2.1 Event-Driven User Provisioning

**Architecture:** Leverage existing NATS JetStream event system for secure, asynchronous user creation.

**Event Flow:**
1. Tenant creation triggers `TenantCreatedEvent`
2. User provisioning service subscribes to tenant creation events
3. Service generates secure credentials and creates admin user
4. Welcome email sent with secure login instructions

#### 2.2 Enhanced Tenant Creation Event

```go
// Enhanced TenantCreatedEvent with admin user data
type TenantCreatedEvent struct {
    domain.BaseDomainEvent
    TenantID       string `json:"tenant_id"`
    TenantName     string `json:"tenant_name"`
    TenantDomain   string `json:"tenant_domain"`
    AdminEmail     string `json:"admin_email"`
    AdminFirstName string `json:"admin_first_name,omitempty"`
    AdminLastName  string `json:"admin_last_name,omitempty"`
    PlanType       string `json:"plan_type"`
    Template       string `json:"template"`
    CreatedBy      string `json:"created_by"` // System admin who created tenant
}
```

#### 2.3 Asynchronous User Provisioning Service

```go
type UserProvisioningService struct {
    userService     *services.UserService
    emailService    interfaces.EmailService
    cryptoService   interfaces.CryptoService
    eventBus        domain.EventBus
    logger          domain.Logger
}

func (s *UserProvisioningService) HandleTenantCreated(ctx context.Context, event *TenantCreatedEvent) error {
    // OPTION A: Generate secure activation code (RECOMMENDED)
    activationCode, err := s.cryptoService.GenerateActivationCode(8) // 8-character alphanumeric code
    if err != nil {
        return fmt.Errorf("failed to generate activation code: %w", err)
    }

    // Create admin user WITHOUT password (requires activation)
    adminUser, err := s.userService.CreateUserWithPendingActivation(ctx, services.CreateUserRequest{
        Email:           event.AdminEmail,
        FirstName:       event.AdminFirstName,
        LastName:        event.AdminLastName,
        InitialRoleSlug: "agency_admin",
        TenantID:        domain.ParseID(event.TenantID),
        ActivationCode:  activationCode, // Store code in user record
        Status:          "pending_activation",
    })
    if err != nil {
        return fmt.Errorf("failed to create admin user: %w", err)
    }

    // Send welcome email with activation code
    welcomeEmail := &WelcomeEmailData{
        TenantName:     event.TenantName,
        AdminName:      fmt.Sprintf("%s %s", event.AdminFirstName, event.AdminLastName),
        LoginURL:       fmt.Sprintf("https://%s.maagi.com/activate", event.TenantDomain),
        Email:          event.AdminEmail,
        ActivationCode: activationCode,  // 8-character code like "K7X9M2P4"
        ExpiresIn:      "48 hours",
    }

    if err := s.emailService.SendActivationEmail(ctx, welcomeEmail); err != nil {
        s.logger.Error("Failed to send activation email",
            domain.Field{Key: "admin_email", Value: event.AdminEmail},
            domain.Field{Key: "tenant_id", Value: event.TenantID})
        // Don't fail the operation - user can request new activation code
    }

    // Publish user created event
    userCreatedEvent := NewAgencyAdminUserCreatedEvent(
        adminUser.ID, event.TenantID, event.AdminEmail)
    return s.eventBus.Publish(ctx, userCreatedEvent)
}
```

#### 2.4 Secure Code-Based Activation (UPDATED APPROACH)

**Why Activation Codes Over Temporary Passwords:**
- **Better Security**: No password transmitted via email
- **User-Friendly**: Short, memorable codes (8 characters vs 16+ character passwords)
- **Simpler UX**: Users create their own password during activation
- **Reduced Risk**: Email interception only exposes activation code, not account access

**Activation Code Generation:**
```go
// CryptoService implementation
func (s *CryptoService) GenerateActivationCode(length int) (string, error) {
    const charset = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789" // No ambiguous chars (0,O,I,1)
    code := make([]byte, length)

    for i := range code {
        randomIndex, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
        if err != nil {
            return "", err
        }
        code[i] = charset[randomIndex.Int64()]
    }

    return string(code), nil
}
```

**Activation Flow:**
1. User receives activation code via email
2. User visits activation page (`/activate`)
3. User enters: email + activation code + new password
4. System validates code and activates account
5. User immediately logged in with their chosen password

**Security Features:**
- **Code Expiry**: 48-hour expiration
- **Single Use**: Code invalidated after successful activation
- **Rate Limiting**: Max 3 activation attempts per hour
- **Brute Force Protection**: Account locked after 10 failed attempts

**Updated Email Template:**
```html
<h2>Welcome to MAAGI - Activate Your Account</h2>

<p>Dear {{.AdminName}},</p>

<p>Your organization "{{.TenantName}}" has been successfully created on MAAGI. To complete your setup and access your agency administrator account, please activate your account using the code below.</p>

<div style="background: #f8f9fa; border: 2px solid #007bff; padding: 20px; margin: 20px 0; text-align: center;">
    <h3 style="margin: 0; color: #007bff;">Your Activation Code</h3>
    <div style="font-size: 24px; font-weight: bold; letter-spacing: 3px; margin: 10px 0; font-family: monospace;">
        {{.ActivationCode}}
    </div>
    <p style="margin: 0; color: #666; font-size: 14px;">This code expires in {{.ExpiresIn}}</p>
</div>

<p><a href="{{.LoginURL}}" style="background: #007bff; color: white; padding: 12px 24px; text-decoration: none; border-radius: 4px; display: inline-block;">Activate Account</a></p>

<p><strong>Activation Steps:</strong></p>
<ol>
    <li>Click the activation link above</li>
    <li>Enter your email: <strong>{{.Email}}</strong></li>
    <li>Enter the activation code above</li>
    <li>Create your secure password</li>
    <li>Start managing your real estate business!</li>
</ol>

<p style="color: #666; font-size: 12px;">If you didn't request this account, please ignore this email. This code will expire automatically.</p>
```

**Frontend Activation Page:**
```typescript
// /activate page component
interface ActivationForm {
  email: string
  activationCode: string
  password: string
  confirmPassword: string
}

async function activateAccount(form: ActivationForm) {
  const response = await authApi.activateAccount({
    email: form.email,
    activationCode: form.activationCode.toUpperCase(),
    password: form.password
  })

  // Automatic login after successful activation
  if (response.success) {
    router.push('/dashboard')
  }
}
```

## Implementation Plan

### Phase 1: System Admin Cross-Tenant Access (Week 1-2)

**Week 1:**
- [ ] Update `DataAccessMiddleware` with role-based path filtering
- [ ] Implement `GetTenantsForSystemAdmin` service method with filtered responses
- [ ] Add admin-specific endpoints (`/admin/tenants`, `/admin/tenant-metrics`)
- [ ] Update frontend `useTenantOperationsService` to use correct endpoint based on role

**Week 2:**
- [ ] Add comprehensive audit logging for system admin data access
- [ ] Implement rate limiting and security measures
- [ ] Create unit and integration tests for filtered responses
- [ ] Update documentation and security policies

### Phase 2: Code-Based User Provisioning (Week 3-4)

**Week 3:**
- [ ] Enhance `TenantCreatedEvent` with admin user data
- [ ] Implement `UserProvisioningService` with activation code flow
- [ ] Create secure activation code generation service
- [ ] Add user account activation endpoints (`/auth/activate`)
- [ ] Set up event handlers for tenant creation

**Week 4:**
- [ ] Design and implement email templates
- [ ] Add setup token generation and validation
- [ ] Create password reset flow for new admins
- [ ] Comprehensive testing and security audit

### Phase 3: Integration and Testing (Week 5)

- [ ] End-to-end testing of complete flows
- [ ] Performance testing for async operations
- [ ] Security testing and penetration testing
- [ ] Documentation and training materials

## Risk Assessment

### Technical Risks

**High Risk:**
- **Data Privacy Violation:** System admin accessing sensitive tenant data
  - *Mitigation:* Strict data anonymization and audit logging
  - *Fallback:* Role-based access revocation capabilities

**Medium Risk:**
- **Email Delivery Failure:** Admin user created but credentials not delivered
  - *Mitigation:* Backup notification channels and manual override
  - *Fallback:* Admin password reset flow via system admin

**Low Risk:**
- **Performance Impact:** Additional middleware and async processing
  - *Mitigation:* Efficient query optimization and caching
  - *Monitoring:* Response time tracking and alerting

### Security Risks

**Authentication & Authorization:**
- Additional verification for system admin sensitive operations
- Multi-factor authentication for admin analytics access
- Session timeout and re-authentication for extended sessions

**Data Protection:**
- Encryption of temporary passwords in transit and at rest
- Secure deletion of temporary credentials after use
- Compliance with data protection regulations (GDPR, etc.)

## Success Metrics

### System Admin Efficiency
- **Metric:** Time to identify and resolve tenant issues
- **Target:** 50% reduction in issue resolution time
- **Measurement:** Before/after analysis of support tickets

### User Onboarding Experience
- **Metric:** Time from tenant creation to admin first login
- **Target:** <2 hours for 95% of new tenants
- **Measurement:** Event tracking from tenant creation to successful login

### Security Compliance
- **Metric:** Zero data privacy violations
- **Target:** 100% compliance with anonymization requirements
- **Measurement:** Regular security audits and penetration testing

### Operational Excellence
- **Metric:** Manual intervention reduction
- **Target:** 90% reduction in manual user creation tasks
- **Measurement:** Operations team workload tracking

## Monitoring and Observability

### System Admin Analytics Dashboard
- Real-time tenant health monitoring
- Performance metrics across all tenants
- User activity trends and patterns
- Security events and anomaly detection

### User Provisioning Monitoring
- Event processing latency tracking
- Email delivery success rates
- Password reset completion rates
- Failed provisioning alerting

### Security Monitoring
- Admin data access audit trails
- Suspicious activity detection
- Compliance violation alerting
- Regular security metric reporting

## Future Considerations

### Enhanced Analytics (Phase 4)
- Predictive analytics for tenant health
- Machine learning for anomaly detection
- Advanced business intelligence dashboards
- Custom reporting capabilities

### Advanced Security (Phase 5)
- Role-based data masking policies
- Dynamic access control based on context
- Zero-trust security model implementation
- Advanced threat detection capabilities

### Scalability Improvements (Phase 6)
- Horizontal scaling for analytics services
- Caching layers for frequently accessed metrics
- Archive and retention policies for historical data
- Performance optimization for large-scale deployments

## Conclusion

This proposal addresses critical gaps in the MAAGI system's administrative capabilities while maintaining strict security and privacy standards. The phased implementation approach ensures minimal disruption to existing operations while delivering immediate value to system administrators and new tenant onboarding.

**Key Updates in Version 1.1:**
1. **Corrected Data Access Approach**: Instead of data masking, system admins receive **filtered tenant responses** that preserve operational visibility (tenant names, status) while blocking sensitive business data
2. **Enhanced Security Model**: **Activation codes** replace temporary passwords for better security and user experience during agency admin provisioning

The solution leverages existing architecture patterns (NATS events, middleware, domain services) to provide a cohesive and maintainable implementation that aligns with the system's Domain-Driven Design principles.

**Current API Compatibility:** The proposal ensures the existing Operations Center UI (`tenantApi.getTenants()` → `/api/v1/tenants`) continues to work while adding appropriate security boundaries for different user roles.

**Recommendation:** Proceed with Phase 1 implementation to address the immediate system admin visibility needs, followed by Phase 2 to eliminate manual user provisioning overhead using the secure activation code flow.

---

**Approval Required:**
- [ ] Technical Architecture Review
- [ ] Security Team Approval
- [ ] Product Owner Sign-off
- [ ] DevOps Team Capacity Planning