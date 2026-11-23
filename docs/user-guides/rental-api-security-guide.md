# Rental API Security & Integration Guide

## Table of Contents
- [Security Overview](#security-overview)
- [Authentication Flow](#authentication-flow)
- [Authorization & Permissions](#authorization--permissions)
- [Multi-Tenant Security](#multi-tenant-security)
- [Data Protection](#data-protection)
- [Security Best Practices](#security-best-practices)
- [Integration Guidelines](#integration-guidelines)
- [Monitoring & Audit](#monitoring--audit)
- [Security Testing](#security-testing)
- [Compliance](#compliance)

---

## Security Overview

The MAAGI Rental API implements enterprise-grade security measures to protect sensitive tenant and financial data in Senegal's real estate market.

### Security Architecture

```
┌─────────────────┐    ┌──────────────────┐    ┌─────────────────┐
│   Client App    │───▶│  API Gateway     │───▶│  Rental API     │
│                 │    │  (Rate Limiting, │    │  (Authorization,│
│                 │    │   CORS, WAF)     │    │   Multi-tenant) │
└─────────────────┘    └──────────────────┘    └─────────────────┘
                                ▼                        ▼
                       ┌──────────────────┐    ┌─────────────────┐
                       │   Auth Service   │    │   PostgreSQL    │
                       │  (JWT, Refresh)  │    │  (Row-Level     │
                       │                  │    │   Security)     │
                       └──────────────────┘    └─────────────────┘
```

### Security Layers

1. **Transport Security**: HTTPS/TLS 1.3 encryption
2. **API Gateway**: Rate limiting, CORS, WAF protection
3. **Authentication**: JWT with secure refresh tokens
4. **Authorization**: Role-based access control (RBAC)
5. **Multi-tenancy**: Row-level security (RLS) isolation
6. **Data Protection**: Encryption at rest and in transit
7. **Audit Logging**: Comprehensive security event logging

---

## Authentication Flow

### JWT Authentication Process

```mermaid
sequenceDiagram
    participant C as Client
    participant A as Auth Service
    participant R as Rental API
    participant D as Database

    C->>A: POST /auth/login (credentials)
    A->>D: Validate user & tenant
    D-->>A: User + tenant context
    A-->>C: JWT access token + refresh token
    
    C->>R: API Request + JWT token
    R->>R: Validate JWT signature
    R->>R: Extract user + tenant context
    R->>D: Query with tenant isolation
    D-->>R: Tenant-scoped data
    R-->>C: API Response
```

### Token Structure

**Access Token (JWT):**
```json
{
  "header": {
    "alg": "RS256",
    "typ": "JWT",
    "kid": "key-id-123"
  },
  "payload": {
    "sub": "user-uuid",
    "iss": "https://auth.maagi.sn",
    "aud": "maagi-api",
    "exp": 1640995200,
    "iat": 1640908800,
    "tenant_id": "tenant-uuid",
    "user_id": "user-uuid",
    "permissions": [
      "lease:create",
      "lease:read",
      "payment:process",
      "tenant_profile:verify"
    ],
    "roles": ["property_manager"]
  }
}
```

### Token Lifecycle Management

| Token Type | Lifetime | Storage | Refresh Strategy |
|------------|----------|---------|------------------|
| Access Token | 1 hour | Memory only | Automatic via refresh token |
| Refresh Token | 30 days | Secure HTTP-only cookie | Manual renewal required |
| Session Token | 24 hours | Database | Revoked on logout |

### Authentication Implementation

```bash
# 1. Login Request
curl -X POST https://api.maagi.sn/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "manager@property.com",
    "password": "SecurePassword123!",
    "tenant_id": "optional-tenant-uuid"
  }'

# 2. Login Response
{
  "access_token": "eyJhbGciOiJSUzI1NiI...",
  "refresh_token": "eyJhbGciOiJSUzI1NiI...",
  "expires_in": 3600,
  "token_type": "Bearer",
  "user": {
    "id": "user-uuid",
    "email": "manager@property.com",
    "tenant_id": "tenant-uuid",
    "roles": ["property_manager"]
  }
}

# 3. Authenticated API Request
curl -H "Authorization: Bearer eyJhbGciOiJSUzI1NiI..." \
     https://api.maagi.sn/api/v1/rental/leases

# 4. Token Refresh
curl -X POST https://api.maagi.sn/api/v1/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{"refresh_token": "eyJhbGciOiJSUzI1NiI..."}'
```

---

## Authorization & Permissions

### Permission Model

The API uses a fine-grained permission system with the following structure:

```
{resource}:{action}:{scope?}
```

**Examples:**
- `lease:create` - Create leases
- `lease:read:own` - Read own leases only  
- `payment:process:all` - Process all payments
- `tenant_profile:verify` - Verify tenant profiles

### Permission Matrix

| Role | Lease Permissions | Payment Permissions | Tenant Permissions |
|------|------------------|--------------------|--------------------|
| **Property Owner** | `lease:read:own`<br>`lease:approve` | `payment:read:own` | `tenant_profile:read:own` |
| **Property Manager** | `lease:*` | `payment:*` | `tenant_profile:*` |
| **Tenant** | `lease:read:own` | `payment:read:own`<br>`payment:create:own` | `tenant_profile:read:own`<br>`tenant_profile:update:own` |
| **Admin** | `lease:*` | `payment:*` | `tenant_profile:*` |
| **Financial Officer** | `lease:read` | `payment:*`<br>`financial:*` | `tenant_profile:read` |
| **Support Agent** | `lease:read`<br>`lease:update:status` | `payment:read`<br>`payment:refund` | `tenant_profile:read`<br>`tenant_profile:verify` |

### Authorization Check Flow

```go
// Middleware authorization check
func AuthorizeRequest(requiredPermission string) gin.HandlerFunc {
    return func(c *gin.Context) {
        // Extract JWT claims
        claims := extractJWTClaims(c)
        
        // Check permission
        if !hasPermission(claims.Permissions, requiredPermission) {
            c.JSON(403, gin.H{"error": "Insufficient permissions"})
            c.Abort()
            return
        }
        
        // Set user context
        c.Set("user_id", claims.UserID)
        c.Set("tenant_id", claims.TenantID)
        c.Set("permissions", claims.Permissions)
        
        c.Next()
    }
}
```

### Resource-Level Security

**Lease Security:**
```http
# Only authorized for lease participants
GET /api/v1/rental/leases/uuid-123
Authorization: Bearer token-with-lease:read-permission

# Security checks:
# 1. Valid JWT token
# 2. lease:read permission
# 3. User belongs to lease tenant
# 4. User has access to specific lease (owner/manager/tenant)
```

---

## Multi-Tenant Security

### Tenant Isolation Architecture

```sql
-- Row-Level Security (RLS) Policy Example
CREATE POLICY tenant_isolation ON rental.leases
FOR ALL TO application_role
USING (tenant_id = current_setting('app.tenant_id')::uuid);

-- Security context setting
SET app.tenant_id = 'tenant-uuid-from-jwt';
```

### Tenant Context Flow

1. **JWT Validation**: Extract `tenant_id` from JWT claims
2. **Context Setting**: Set database session variable
3. **RLS Enforcement**: Database automatically filters by tenant
4. **Query Execution**: Only tenant-scoped data returned

### Tenant Security Validation

```bash
# Attempt to access other tenant's data (should fail)
curl -H "Authorization: Bearer tenant-a-token" \
     https://api.maagi.sn/api/v1/rental/leases/tenant-b-lease-id

# Response: 404 Not Found (resource doesn't exist in tenant A's scope)
{
  "error": "Not Found",
  "message": "Lease not found",
  "code": "LEASE_NOT_FOUND"
}
```

### Cross-Tenant Protection

| Security Measure | Implementation | Description |
|-----------------|----------------|-------------|
| **Database RLS** | PostgreSQL RLS policies | Automatic tenant filtering at DB level |
| **JWT Validation** | Middleware verification | Validate tenant context in JWT |
| **API Filtering** | Service layer checks | Double-check tenant context in services |
| **Audit Logging** | Cross-tenant access logs | Log any cross-tenant access attempts |

---

## Data Protection

### Encryption Standards

**Data at Rest:**
- Database: AES-256 encryption
- File Storage: AES-256-GCM encryption
- Backups: Encrypted with separate keys
- Key Management: AWS KMS / Azure Key Vault

**Data in Transit:**
- HTTPS: TLS 1.3 minimum
- API Communication: Certificate pinning
- Internal Services: mTLS authentication
- Database Connections: SSL/TLS required

### Sensitive Data Handling

| Data Type | Protection Method | Access Control |
|-----------|------------------|----------------|
| **Payment Data** | Field-level encryption | PCI DSS compliance |
| **Personal Info** | Hashing + salting | GDPR/data protection laws |
| **Documents** | Encrypted file storage | Role-based access |
| **Bank Details** | Tokenization | Financial officer only |
| **Phone/Email** | Masked in logs | Profile owner + managers |

### PII Data Protection

```json
{
  "tenant_profile": {
    "id": "uuid",
    "first_name": "encrypted:Amadou",
    "last_name": "encrypted:Diallo", 
    "email": "hash:abc123...",
    "phone": "encrypted:771234567",
    "bank_info": {
      "bank_name": "Banque de l'Habitat du Sénégal",
      "account_number": "tokenized:tok_abc123",
      "account_exists": true
    }
  }
}
```

---

## Security Best Practices

### For API Consumers

#### 1. Token Security
```bash
# ✅ GOOD: Store tokens securely
localStorage.setItem('access_token', token)  # Client-side only
httpOnly cookies for refresh tokens          # Server-side

# ❌ BAD: Insecure token storage  
console.log('Token:', token)                 # Never log tokens
localStorage.setItem('refresh_token', token) # Vulnerable to XSS
```

#### 2. HTTPS Enforcement
```bash
# ✅ GOOD: Always use HTTPS
curl https://api.maagi.sn/api/v1/rental/leases

# ❌ BAD: Never use HTTP in production
curl http://api.maagi.sn/api/v1/rental/leases
```

#### 3. Error Handling
```bash
# ✅ GOOD: Handle auth errors gracefully
if (response.status === 401) {
  refreshToken().then(retry)
}

# ❌ BAD: Expose sensitive error details
console.error('Auth failed:', error.response.data)
```

### For Developers

#### 1. Input Validation
```go
// ✅ GOOD: Validate all inputs
func CreateLease(req CreateLeaseRequest) error {
    if err := validator.Validate(req); err != nil {
        return ValidationError(err)
    }
    // Process request
}

// ❌ BAD: Trust user input
func CreateLease(req map[string]interface{}) {
    // Direct database insertion without validation
}
```

#### 2. SQL Injection Prevention
```go
// ✅ GOOD: Use parameterized queries (GORM handles this)
db.Where("tenant_id = ? AND status = ?", tenantID, status).Find(&leases)

// ❌ BAD: String concatenation
query := fmt.Sprintf("SELECT * FROM leases WHERE tenant_id = '%s'", tenantID)
```

#### 3. Authorization Checks
```go
// ✅ GOOD: Check permissions before operations
if !user.HasPermission("lease:create") {
    return ErrInsufficientPermissions
}

// ❌ BAD: Skip authorization checks
func CreateLease() {
    // Direct creation without permission check
}
```

---

## Integration Guidelines

### Authentication Integration

```javascript
// Example: React/JavaScript Integration
class RentalAPIClient {
  constructor(baseURL, tokenStorage) {
    this.baseURL = baseURL
    this.tokenStorage = tokenStorage
    this.axios = axios.create({
      baseURL: this.baseURL,
      timeout: 30000
    })
    
    this.setupInterceptors()
  }

  setupInterceptors() {
    // Request interceptor: Add auth token
    this.axios.interceptors.request.use((config) => {
      const token = this.tokenStorage.getAccessToken()
      if (token) {
        config.headers.Authorization = `Bearer ${token}`
      }
      return config
    })

    // Response interceptor: Handle token refresh
    this.axios.interceptors.response.use(
      (response) => response,
      async (error) => {
        if (error.response?.status === 401) {
          try {
            await this.refreshToken()
            return this.axios.request(error.config)
          } catch (refreshError) {
            this.handleAuthError()
            throw refreshError
          }
        }
        throw error
      }
    )
  }

  async refreshToken() {
    const refreshToken = this.tokenStorage.getRefreshToken()
    const response = await axios.post(`${this.baseURL}/auth/refresh`, {
      refresh_token: refreshToken
    })
    
    this.tokenStorage.setTokens(response.data)
  }

  // Rental API methods
  async createLease(leaseData) {
    return this.axios.post('/rental/leases', leaseData)
  }

  async getLeases(params = {}) {
    return this.axios.get('/rental/leases', { params })
  }

  async processPayment(paymentId, paymentData) {
    return this.axios.post(`/rental/payments/${paymentId}/process`, paymentData)
  }
}

// Usage
const apiClient = new RentalAPIClient('https://api.maagi.sn/api/v1', tokenStorage)
```

### Error Handling Best Practices

```javascript
// Comprehensive error handling
async function handleAPICall(apiMethod) {
  try {
    const response = await apiMethod()
    return { success: true, data: response.data }
  } catch (error) {
    // Network errors
    if (!error.response) {
      return { 
        success: false, 
        error: 'NETWORK_ERROR',
        message: 'Network connection failed' 
      }
    }

    // HTTP errors
    const { status, data } = error.response
    switch (status) {
      case 400:
        return { 
          success: false, 
          error: 'VALIDATION_ERROR',
          message: data.message,
          details: data.details
        }
      case 401:
        return { 
          success: false, 
          error: 'AUTH_ERROR',
          message: 'Authentication required'
        }
      case 403:
        return { 
          success: false, 
          error: 'PERMISSION_ERROR',
          message: 'Insufficient permissions'
        }
      case 404:
        return { 
          success: false, 
          error: 'NOT_FOUND',
          message: 'Resource not found'
        }
      case 429:
        return { 
          success: false, 
          error: 'RATE_LIMIT',
          message: 'Rate limit exceeded',
          retryAfter: error.response.headers['retry-after']
        }
      default:
        return { 
          success: false, 
          error: 'SERVER_ERROR',
          message: 'Internal server error'
        }
    }
  }
}
```

### Webhook Integration (Future)

```javascript
// Webhook signature verification
function verifyWebhookSignature(payload, signature, secret) {
  const expectedSignature = crypto
    .createHmac('sha256', secret)
    .update(payload)
    .digest('hex')
  
  return crypto.timingSafeEqual(
    Buffer.from(signature),
    Buffer.from(`sha256=${expectedSignature}`)
  )
}

// Webhook handler example
app.post('/webhooks/rental', (req, res) => {
  const signature = req.headers['x-maagi-signature']
  const payload = req.body
  
  if (!verifyWebhookSignature(payload, signature, webhookSecret)) {
    return res.status(401).json({ error: 'Invalid signature' })
  }

  // Process webhook events
  switch (payload.event_type) {
    case 'lease.signed':
      handleLeaseSignedEvent(payload.data)
      break
    case 'payment.processed':
      handlePaymentProcessedEvent(payload.data)
      break
    case 'tenant.verified':
      handleTenantVerifiedEvent(payload.data)
      break
  }

  res.status(200).json({ received: true })
})
```

---

## Monitoring & Audit

### Security Event Logging

```json
{
  "timestamp": "2024-01-15T10:30:00Z",
  "event_type": "AUTHENTICATION_SUCCESS",
  "user_id": "user-uuid",
  "tenant_id": "tenant-uuid",
  "ip_address": "192.168.1.100",
  "user_agent": "Mozilla/5.0...",
  "session_id": "session-uuid",
  "metadata": {
    "login_method": "email_password",
    "mfa_enabled": true,
    "risk_score": "low"
  }
}
```

### Audit Trail Requirements

| Event Category | Retention Period | Log Level | Alerting |
|---------------|------------------|-----------|----------|
| **Authentication** | 1 year | INFO | Failed logins > 5 |
| **Authorization** | 1 year | WARN | Permission denials |
| **Data Access** | 2 years | INFO | Sensitive data access |
| **Data Modification** | 7 years | INFO | All modifications |
| **System Errors** | 90 days | ERROR | All errors |
| **Security Events** | 7 years | CRITICAL | Immediate alerts |

### Monitoring Dashboards

**Security Metrics:**
- Authentication success/failure rates
- Permission denial trends
- Cross-tenant access attempts
- API abuse patterns
- Token refresh patterns

**Performance Metrics:**
- API response times
- Error rates by endpoint
- Rate limiting triggers
- Database query performance

### Security Alerts

```yaml
# Alert Configuration Example
alerts:
  - name: "Multiple Failed Logins"
    condition: "failed_logins > 5 in 5m"
    severity: "HIGH"
    actions: ["email_security_team", "slack_alert"]
    
  - name: "Cross-Tenant Access Attempt"
    condition: "cross_tenant_access_attempt"
    severity: "CRITICAL"
    actions: ["email_security_team", "pager_duty", "auto_block_ip"]
    
  - name: "Unusual API Usage Pattern"
    condition: "api_requests > 1000 in 1m"
    severity: "MEDIUM"
    actions: ["slack_alert", "log_investigation"]
```

---

## Security Testing

### Automated Security Tests

```bash
# 1. Authentication Testing
./test_auth.sh

# 2. Authorization Testing  
./test_permissions.sh

# 3. Multi-tenant Isolation Testing
./test_tenant_isolation.sh

# 4. Input Validation Testing
./test_input_validation.sh

# 5. Rate Limiting Testing
./test_rate_limits.sh
```

### Penetration Testing Checklist

**Authentication & Authorization:**
- [ ] JWT token tampering
- [ ] Token replay attacks
- [ ] Permission escalation
- [ ] Session fixation
- [ ] Brute force protection

**Multi-tenancy:**
- [ ] Cross-tenant data access
- [ ] Tenant context manipulation
- [ ] Database query injection
- [ ] Row-level security bypass

**Input Validation:**
- [ ] SQL injection attempts
- [ ] XSS payload injection
- [ ] File upload vulnerabilities
- [ ] Parameter pollution
- [ ] JSON/XML injection

**API Security:**
- [ ] Rate limiting bypass
- [ ] CORS misconfiguration
- [ ] HTTP method manipulation
- [ ] Version downgrade attacks
- [ ] Cache poisoning

### Security Testing Tools

| Tool | Purpose | Usage |
|------|---------|-------|
| **OWASP ZAP** | Vulnerability scanning | Automated security testing |
| **Burp Suite** | Manual penetration testing | Security analysis |
| **SQLMap** | SQL injection testing | Database security testing |
| **Newman** | API testing | Postman collection security tests |
| **Artillery** | Load testing | Rate limiting validation |

---

## Compliance

### Data Protection Compliance

**GDPR Compliance (EU customers):**
- Data minimization principles
- Right to be forgotten implementation
- Data portability support
- Consent management
- Breach notification procedures

**Senegal Data Protection Laws:**
- Local data residency requirements
- Financial data protection
- Personal data consent
- Cross-border transfer restrictions

### Financial Compliance

**PCI DSS (Payment Card Industry):**
- Secure payment data handling
- Regular security assessments
- Network security requirements
- Access control implementation
- Monitoring and testing

**Local Financial Regulations:**
- BCEAO (Central Bank) requirements
- Anti-money laundering (AML)
- Know Your Customer (KYC)
- Financial reporting standards

### Audit Requirements

**Annual Security Audits:**
- Independent security assessment
- Penetration testing
- Compliance validation
- Risk assessment update
- Security control effectiveness

**Quarterly Reviews:**
- Access control review
- Permission audit
- Security incident analysis
- Policy update review

---

## Security Incident Response

### Incident Classification

| Severity | Examples | Response Time | Actions |
|----------|----------|---------------|---------|
| **CRITICAL** | Data breach, system compromise | < 1 hour | Immediate escalation, system isolation |
| **HIGH** | Authentication bypass, privilege escalation | < 4 hours | Security team notification, investigation |
| **MEDIUM** | Suspicious activity, failed attack attempts | < 24 hours | Log analysis, monitoring enhancement |
| **LOW** | Policy violations, minor vulnerabilities | < 72 hours | Documentation, scheduled remediation |

### Incident Response Process

1. **Detection**: Automated monitoring and manual reporting
2. **Analysis**: Threat assessment and impact evaluation
3. **Containment**: Immediate threat isolation and mitigation
4. **Eradication**: Root cause elimination and system cleanup
5. **Recovery**: Service restoration and validation
6. **Lessons Learned**: Process improvement and prevention

### Emergency Contacts

- **Security Team**: security@maagi.sn
- **On-Call Engineer**: +221-XXX-XXX-XXX
- **Management**: incident-response@maagi.sn
- **Legal/Compliance**: compliance@maagi.sn

---

*This security guide is a living document and should be regularly updated to reflect the latest security practices and threat landscape.*

**Last Updated:** January 2025  
**Next Review:** April 2025  
**Document Owner:** Security Team  
**Classification:** Internal Use