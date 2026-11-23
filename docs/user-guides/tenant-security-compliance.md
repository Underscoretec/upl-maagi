# MAAGI Tenant Security and Compliance Guide

## Table of Contents
- [Security Architecture](#security-architecture)
- [Data Protection and Privacy](#data-protection-and-privacy)
- [Access Control and Authentication](#access-control-and-authentication)
- [Audit and Monitoring](#audit-and-monitoring)
- [Compliance Framework](#compliance-framework)
- [Security Incident Response](#security-incident-response)
- [Tenant Security Responsibilities](#tenant-security-responsibilities)

## Security Architecture

### Multi-Tenant Security Model

MAAGI implements a defense-in-depth security architecture with multiple layers of protection:

```
┌─────────────────────────────────────────────────────────────┐
│                     Application Layer                       │
│  ┌─────────────────┐  ┌─────────────────┐  ┌──────────────┐ │
│  │   Web Client    │  │   Mobile App    │  │   API Keys   │ │
│  └─────────────────┘  └─────────────────┘  └──────────────┘ │
└─────────────────────────────────────────────────────────────┘
┌─────────────────────────────────────────────────────────────┐
│                      Security Layer                         │
│  ┌─────────────────┐  ┌─────────────────┐  ┌──────────────┐ │
│  │      WAF        │  │   Rate Limit    │  │     SSL/TLS  │ │
│  └─────────────────┘  └─────────────────┘  └──────────────┘ │
└─────────────────────────────────────────────────────────────┘
┌─────────────────────────────────────────────────────────────┐
│                  Authentication Layer                       │
│  ┌─────────────────┐  ┌─────────────────┐  ┌──────────────┐ │
│  │   JWT Tokens    │  │      MFA        │  │   Session    │ │
│  └─────────────────┘  └─────────────────┘  └──────────────┘ │
└─────────────────────────────────────────────────────────────┘
┌─────────────────────────────────────────────────────────────┐
│                   Authorization Layer                       │
│  ┌─────────────────┐  ┌─────────────────┐  ┌──────────────┐ │
│  │      RBAC       │  │      PBAC       │  │   Tenant     │ │
│  │                 │  │                 │  │   Isolation  │ │
│  └─────────────────┘  └─────────────────┘  └──────────────┘ │
└─────────────────────────────────────────────────────────────┘
┌─────────────────────────────────────────────────────────────┐
│                     Data Layer                              │
│  ┌─────────────────┐  ┌─────────────────┐  ┌──────────────┐ │
│  │   Encryption    │  │   Data Masking  │  │   Backup     │ │
│  │   at Rest       │  │                 │  │   Encryption │ │
│  └─────────────────┘  └─────────────────┘  └──────────────┘ │
└─────────────────────────────────────────────────────────────┘
```

### Tenant Isolation Mechanisms

#### 1. Logical Isolation
```go
// Every database query includes tenant filtering
func (r *PropertyRepository) GetProperties(ctx context.Context, tenantID domain.ID, filters PropertyFilters) ([]*Property, error) {
    query := r.db.WithContext(ctx).
        Where("tenant_id = ?", tenantID).  // Mandatory tenant filter
        Where("deleted_at IS NULL")
    
    // Apply additional filters with tenant context
    if filters.Status != "" {
        query = query.Where("status = ? AND tenant_id = ?", filters.Status, tenantID)
    }
    
    var properties []*Property
    return properties, query.Find(&properties).Error
}
```

#### 2. Network Isolation
- VPC segmentation for tenant data
- Private subnets for database access
- Network ACLs for tenant-specific traffic

#### 3. Application-Level Isolation
```go
// Middleware ensures tenant context for all requests
func TenantContextMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        claims := c.MustGet("jwt_claims").(jwt.MapClaims)
        tenantID := claims["tenant_id"].(string)
        
        // Validate tenant is active
        if !tenantService.IsActive(tenantID) {
            c.JSON(403, gin.H{"error": "tenant_suspended"})
            c.Abort()
            return
        }
        
        c.Set("tenant_id", tenantID)
        c.Next()
    }
}
```

## Data Protection and Privacy

### Data Classification

#### Sensitive Data Categories
1. **Highly Sensitive**
   - User authentication credentials
   - Payment information
   - Government identification numbers
   - Legal documents

2. **Sensitive**
   - Personal contact information
   - Property financial data
   - Client communications
   - Transaction records

3. **Internal**
   - System configurations
   - Business logic
   - API keys
   - Audit logs

4. **Public**
   - Property listings (published)
   - Agency branding
   - Public contact information

### Encryption Standards

#### Data at Rest
```yaml
# Database encryption configuration
database:
  encryption:
    method: "AES-256-GCM"
    key_management: "AWS KMS"
    column_level: true
    sensitive_fields:
      - "password_hash"
      - "phone_number"
      - "email"
      - "financial_data"
```

#### Data in Transit
```yaml
# TLS configuration
tls:
  version: "1.3"
  cipher_suites:
    - "TLS_AES_256_GCM_SHA384"
    - "TLS_CHACHA20_POLY1305_SHA256"
  certificate_authority: "Let's Encrypt"
  hsts_enabled: true
  hsts_max_age: 31536000
```

#### Data in Processing
```go
// Sensitive data processing with encryption
func (s *PropertyService) ProcessFinancialData(ctx context.Context, data *FinancialData, tenantID domain.ID) error {
    // Encrypt sensitive fields before processing
    encryptedData, err := s.encryptionService.EncryptStruct(data, []string{
        "PurchasePrice",
        "CommissionAmount", 
        "TaxAmount",
    })
    if err != nil {
        return err
    }
    
    // Process with encrypted data
    return s.processEncryptedFinancialData(ctx, encryptedData, tenantID)
}
```

### Privacy Controls

#### Data Minimization
```go
// Only collect and store necessary data
type UserProfile struct {
    ID        domain.ID `json:"id"`
    Email     string    `json:"email"`     // Required
    FirstName string    `json:"first_name"` // Required
    LastName  string    `json:"last_name"`  // Required
    Phone     string    `json:"phone,omitempty"` // Optional
    // Remove unnecessary fields like SSN, birthday unless legally required
}
```

#### Consent Management
```go
type ConsentRecord struct {
    UserID      domain.ID `json:"user_id"`
    TenantID    domain.ID `json:"tenant_id"`
    ConsentType string    `json:"consent_type"` // email_marketing, data_processing, etc.
    Granted     bool      `json:"granted"`
    GrantedAt   time.Time `json:"granted_at"`
    RevokedAt   *time.Time `json:"revoked_at,omitempty"`
    IPAddress   string    `json:"ip_address"`
    UserAgent   string    `json:"user_agent"`
}

func (s *ConsentService) UpdateConsent(ctx context.Context, userID, tenantID domain.ID, consentType string, granted bool) error {
    consent := &ConsentRecord{
        UserID:      userID,
        TenantID:    tenantID,
        ConsentType: consentType,
        Granted:     granted,
        GrantedAt:   time.Now().UTC(),
        IPAddress:   s.extractIPFromContext(ctx),
        UserAgent:   s.extractUserAgentFromContext(ctx),
    }
    
    return s.consentRepo.UpdateConsent(ctx, consent)
}
```

#### Right to Erasure (GDPR Article 17)
```go
func (s *DataErasureService) ProcessErasureRequest(ctx context.Context, userID, tenantID domain.ID, reason string) error {
    // Step 1: Validate request
    if err := s.validateErasureRequest(userID, tenantID, reason); err != nil {
        return err
    }
    
    // Step 2: Anonymize personal data
    if err := s.anonymizeUserData(ctx, userID, tenantID); err != nil {
        return err
    }
    
    // Step 3: Remove from marketing systems
    if err := s.removeFromMarketing(ctx, userID, tenantID); err != nil {
        return err
    }
    
    // Step 4: Update consent records
    if err := s.revokeAllConsents(ctx, userID, tenantID); err != nil {
        return err
    }
    
    // Step 5: Log erasure for compliance
    return s.logErasureActivity(ctx, userID, tenantID, reason)
}
```

## Access Control and Authentication

### Multi-Factor Authentication (MFA)

#### MFA Configuration per Tenant
```go
type TenantMFASettings struct {
    TenantID              domain.ID `json:"tenant_id"`
    MFARequired           bool      `json:"mfa_required"`
    MFARequiredForRoles   []string  `json:"mfa_required_for_roles"`
    AllowedMFAMethods     []string  `json:"allowed_mfa_methods"`
    BackupCodesEnabled    bool      `json:"backup_codes_enabled"`
    SessionTimeoutMinutes int       `json:"session_timeout_minutes"`
    MaxSessionsPerUser    int       `json:"max_sessions_per_user"`
}

// Example MFA settings for different tenant types
func GetDefaultMFASettings(tenantType string) TenantMFASettings {
    switch tenantType {
    case "enterprise":
        return TenantMFASettings{
            MFARequired:           true,
            MFARequiredForRoles:   []string{"agency_admin", "agency_manager"},
            AllowedMFAMethods:     []string{"totp", "sms", "hardware_key"},
            BackupCodesEnabled:    true,
            SessionTimeoutMinutes: 240, // 4 hours
            MaxSessionsPerUser:    3,
        }
    case "professional":
        return TenantMFASettings{
            MFARequired:           true,
            MFARequiredForRoles:   []string{"agency_admin"},
            AllowedMFAMethods:     []string{"totp", "sms"},
            BackupCodesEnabled:    true,
            SessionTimeoutMinutes: 480, // 8 hours
            MaxSessionsPerUser:    5,
        }
    default: // standard
        return TenantMFASettings{
            MFARequired:           false,
            AllowedMFAMethods:     []string{"sms"},
            BackupCodesEnabled:    false,
            SessionTimeoutMinutes: 720, // 12 hours
            MaxSessionsPerUser:    2,
        }
    }
}
```

### Role-Based Access Control (RBAC)

#### Hierarchical Role System
```go
type Role struct {
    ID          domain.ID    `json:"id"`
    TenantID    domain.ID    `json:"tenant_id"`
    Name        string       `json:"name"`
    Code        string       `json:"code"`
    Description string       `json:"description"`
    Level       int          `json:"level"`        // 1=highest, 10=lowest
    ParentID    *domain.ID   `json:"parent_id"`    // Role hierarchy
    Permissions []Permission `json:"permissions"`
    IsSystem    bool         `json:"is_system"`    // Cannot be deleted
    IsActive    bool         `json:"is_active"`
}

// Role hierarchy validation
func (r *Role) CanAssignRole(targetRole *Role) bool {
    // Users can only assign roles at their level or below
    return r.Level <= targetRole.Level
}

func (r *Role) CanAccessResource(resource string, action string, context map[string]interface{}) bool {
    for _, permission := range r.Permissions {
        if permission.Matches(resource, action) {
            // Check contextual constraints
            if permission.Constraints != nil {
                return permission.Constraints.Validate(context)
            }
            return true
        }
    }
    return false
}
```

#### Permission-Based Access Control (PBAC)
```go
type Permission struct {
    ID          domain.ID              `json:"id"`
    Resource    string                 `json:"resource"`    // properties, users, reports
    Action      string                 `json:"action"`      // create, read, update, delete
    Scope       string                 `json:"scope"`       // own, team, tenant, all
    Constraints map[string]interface{} `json:"constraints"` // Additional conditions
}

type PermissionConstraint struct {
    Field    string      `json:"field"`     // property_status, created_by, etc.
    Operator string      `json:"operator"`  // equals, contains, in, not_in
    Value    interface{} `json:"value"`     // active, [id1, id2], etc.
}

func (p *Permission) Matches(resource, action string) bool {
    resourceMatch := p.Resource == resource || p.Resource == "*"
    actionMatch := p.Action == action || p.Action == "*"
    return resourceMatch && actionMatch
}
```

### Session Management

#### Secure Session Implementation
```go
type Session struct {
    ID              domain.ID              `json:"id"`
    UserID          domain.ID              `json:"user_id"`
    TenantID        domain.ID              `json:"tenant_id"`
    DeviceID        string                 `json:"device_id"`
    IPAddress       string                 `json:"ip_address"`
    UserAgent       string                 `json:"user_agent"`
    CreatedAt       time.Time              `json:"created_at"`
    LastAccessedAt  time.Time              `json:"last_accessed_at"`
    ExpiresAt       time.Time              `json:"expires_at"`
    IsActive        bool                   `json:"is_active"`
    MFAVerified     bool                   `json:"mfa_verified"`
    Permissions     map[string][]string    `json:"permissions"`
    Metadata        map[string]interface{} `json:"metadata"`
}

func (s *SessionService) CreateSession(ctx context.Context, userID, tenantID domain.ID, deviceInfo DeviceInfo) (*Session, error) {
    // Check concurrent session limits
    activeSessions, err := s.sessionRepo.GetActiveSessionCount(ctx, userID, tenantID)
    if err != nil {
        return nil, err
    }
    
    maxSessions := s.getMFASettings(tenantID).MaxSessionsPerUser
    if activeSessions >= maxSessions {
        // Terminate oldest session
        if err := s.terminateOldestSession(ctx, userID, tenantID); err != nil {
            return nil, err
        }
    }
    
    session := &Session{
        ID:             domain.NewID(),
        UserID:         userID,
        TenantID:       tenantID,
        DeviceID:       deviceInfo.DeviceID,
        IPAddress:      deviceInfo.IPAddress,
        UserAgent:      deviceInfo.UserAgent,
        CreatedAt:      time.Now().UTC(),
        LastAccessedAt: time.Now().UTC(),
        ExpiresAt:      time.Now().Add(time.Duration(s.getSessionTimeout(tenantID)) * time.Minute),
        IsActive:       true,
        MFAVerified:    false,
    }
    
    return session, s.sessionRepo.Create(ctx, session)
}
```

## Audit and Monitoring

### Comprehensive Audit Logging

#### Audit Event Structure
```go
type AuditEvent struct {
    ID            domain.ID              `json:"id"`
    EventType     string                 `json:"event_type"`
    Timestamp     time.Time              `json:"timestamp"`
    UserID        *domain.ID             `json:"user_id,omitempty"`
    TenantID      domain.ID              `json:"tenant_id"`
    SessionID     *domain.ID             `json:"session_id,omitempty"`
    IPAddress     string                 `json:"ip_address"`
    UserAgent     string                 `json:"user_agent"`
    Resource      string                 `json:"resource"`
    Action        string                 `json:"action"`
    ResourceID    *domain.ID             `json:"resource_id,omitempty"`
    Details       map[string]interface{} `json:"details"`
    Result        string                 `json:"result"` // success, failure, unauthorized
    ErrorMessage  string                 `json:"error_message,omitempty"`
    RiskLevel     string                 `json:"risk_level"` // low, medium, high, critical
}

// Critical events that must be audited
var CriticalAuditEvents = []string{
    "user.login",
    "user.logout", 
    "user.password_change",
    "user.mfa_setup",
    "user.role_change",
    "tenant.created",
    "tenant.suspended",
    "data.export",
    "data.deletion",
    "permission.grant",
    "permission.revoke",
    "security.breach_attempt",
}
```

#### Real-time Security Monitoring
```go
type SecurityMonitor struct {
    alertService    AlertService
    ruleEngine      SecurityRuleEngine
    anomalyDetector AnomalyDetector
}

func (m *SecurityMonitor) ProcessAuditEvent(ctx context.Context, event *AuditEvent) error {
    // Step 1: Apply security rules
    violations := m.ruleEngine.CheckViolations(event)
    for _, violation := range violations {
        if err := m.handleSecurityViolation(ctx, violation); err != nil {
            return err
        }
    }
    
    // Step 2: Anomaly detection
    if anomaly := m.anomalyDetector.DetectAnomaly(event); anomaly != nil {
        if err := m.handleAnomaly(ctx, anomaly); err != nil {
            return err
        }
    }
    
    // Step 3: Real-time alerting for critical events
    if m.isCriticalEvent(event) {
        return m.sendSecurityAlert(ctx, event)
    }
    
    return nil
}

// Security rules examples
func (m *SecurityMonitor) defineSecurityRules() []SecurityRule {
    return []SecurityRule{
        {
            Name: "Multiple Failed Logins",
            Condition: "event_type = 'user.login' AND result = 'failure' AND count(*) > 5 IN 15m",
            Action: "lock_account",
            Severity: "high",
        },
        {
            Name: "Unusual IP Address",
            Condition: "ip_address NOT IN tenant_known_ips AND event_type IN critical_events",
            Action: "require_mfa",
            Severity: "medium",
        },
        {
            Name: "Privilege Escalation",
            Condition: "action = 'role.assign' AND target_role_level < user_role_level",
            Action: "block_action",
            Severity: "critical",
        },
    }
}
```

### Tenant Activity Monitoring

#### Dashboard Metrics per Tenant
```go
type TenantActivityMetrics struct {
    TenantID              domain.ID `json:"tenant_id"`
    Period                string    `json:"period"`
    ActiveUsers           int       `json:"active_users"`
    LoginCount            int       `json:"login_count"`
    FailedLoginCount      int       `json:"failed_login_count"`
    APIRequestCount       int       `json:"api_request_count"`
    DataVolumeGB          float64   `json:"data_volume_gb"`
    PropertiesCreated     int       `json:"properties_created"`
    PropertiesUpdated     int       `json:"properties_updated"`
    DocumentsUploaded     int       `json:"documents_uploaded"`
    SecurityIncidents     int       `json:"security_incidents"`
    ComplianceViolations  int       `json:"compliance_violations"`
}

func (s *MonitoringService) GenerateTenantReport(ctx context.Context, tenantID domain.ID, period string) (*TenantActivityMetrics, error) {
    timeRange := s.parseTimeRange(period)
    
    metrics := &TenantActivityMetrics{
        TenantID: tenantID,
        Period:   period,
    }
    
    // Aggregate metrics from audit logs
    auditEvents, err := s.auditRepo.GetEventsByTenant(ctx, tenantID, timeRange)
    if err != nil {
        return nil, err
    }
    
    // Calculate metrics
    metrics = s.calculateMetricsFromEvents(auditEvents)
    
    // Add storage and performance metrics
    if storageMetrics, err := s.storageService.GetTenantUsage(ctx, tenantID); err == nil {
        metrics.DataVolumeGB = storageMetrics.TotalUsageGB
    }
    
    return metrics, nil
}
```

## Compliance Framework

### GDPR Compliance

#### Data Processing Legal Basis
```go
type DataProcessingRecord struct {
    TenantID        domain.ID `json:"tenant_id"`
    ProcessingID    domain.ID `json:"processing_id"`
    LegalBasis      string    `json:"legal_basis"` // consent, contract, legal_obligation, etc.
    Purpose         string    `json:"purpose"`
    DataCategories  []string  `json:"data_categories"`
    Recipients      []string  `json:"recipients"`
    RetentionPeriod string    `json:"retention_period"`
    SecurityMeasures []string `json:"security_measures"`
    CreatedAt       time.Time `json:"created_at"`
    UpdatedAt       time.Time `json:"updated_at"`
}

// GDPR Article 30 - Records of Processing Activities
func (s *ComplianceService) GenerateProcessingRecord(tenantID domain.ID) (*DataProcessingRecord, error) {
    return &DataProcessingRecord{
        TenantID:   tenantID,
        LegalBasis: "contract", // Contract performance for property management
        Purpose:    "Property listing and management services",
        DataCategories: []string{
            "contact_information",
            "property_details", 
            "transaction_history",
            "communication_records",
        },
        Recipients: []string{
            "authorized_agents",
            "property_owners",
            "service_providers",
        },
        RetentionPeriod: "7 years after contract termination",
        SecurityMeasures: []string{
            "encryption_at_rest",
            "encryption_in_transit",
            "access_controls",
            "audit_logging",
            "regular_security_assessments",
        },
    }, nil
}
```

#### Data Subject Rights Implementation
```go
type DataSubjectRequest struct {
    ID           domain.ID `json:"id"`
    TenantID     domain.ID `json:"tenant_id"`
    SubjectID    domain.ID `json:"subject_id"`
    RequestType  string    `json:"request_type"` // access, rectification, erasure, portability
    Status       string    `json:"status"`       // received, processing, completed, rejected
    RequestedAt  time.Time `json:"requested_at"`
    CompletedAt  *time.Time `json:"completed_at,omitempty"`
    ResponseData string    `json:"response_data,omitempty"`
}

func (s *ComplianceService) HandleDataSubjectRequest(ctx context.Context, request *DataSubjectRequest) error {
    switch request.RequestType {
    case "access":
        return s.handleAccessRequest(ctx, request)
    case "rectification":
        return s.handleRectificationRequest(ctx, request)
    case "erasure":
        return s.handleErasureRequest(ctx, request)
    case "portability":
        return s.handlePortabilityRequest(ctx, request)
    default:
        return fmt.Errorf("unsupported request type: %s", request.RequestType)
    }
}
```

### Industry-Specific Compliance

#### Real Estate Regulatory Compliance (Senegal)
```go
type PropertyListingCompliance struct {
    TenantID              domain.ID `json:"tenant_id"`
    PropertyID            domain.ID `json:"property_id"`
    LicenseNumber         string    `json:"license_number"`         // Agent license
    AgencyRegistration    string    `json:"agency_registration"`    // Business registration
    PriceTransparency     bool      `json:"price_transparency"`     // All fees disclosed
    DocumentAuthenticity  bool      `json:"document_authenticity"`  // Title deeds verified
    ComplianceCheckedAt   time.Time `json:"compliance_checked_at"`
    ComplianceStatus      string    `json:"compliance_status"`
    Violations            []string  `json:"violations,omitempty"`
}

func (s *RegulatoryService) ValidateListingCompliance(ctx context.Context, propertyID, tenantID domain.ID) (*PropertyListingCompliance, error) {
    compliance := &PropertyListingCompliance{
        TenantID:            tenantID,
        PropertyID:          propertyID,
        ComplianceCheckedAt: time.Now().UTC(),
    }
    
    // Check agent licensing
    agent, err := s.getListingAgent(ctx, propertyID)
    if err != nil {
        return nil, err
    }
    
    if !s.isValidLicense(agent.LicenseNumber) {
        compliance.Violations = append(compliance.Violations, "invalid_agent_license")
    }
    
    // Check price transparency
    pricing, err := s.getPropertyPricing(ctx, propertyID)
    if err != nil {
        return nil, err
    }
    
    if !s.allFeesDisclosed(pricing) {
        compliance.Violations = append(compliance.Violations, "incomplete_fee_disclosure")
    }
    
    compliance.ComplianceStatus = s.determineComplianceStatus(compliance.Violations)
    return compliance, nil
}
```

## Security Incident Response

### Incident Classification
```go
type SecurityIncident struct {
    ID              domain.ID              `json:"id"`
    TenantID        domain.ID              `json:"tenant_id"`
    IncidentType    string                 `json:"incident_type"`
    Severity        string                 `json:"severity"`       // low, medium, high, critical
    Status          string                 `json:"status"`         // open, investigating, resolved, closed
    DetectedAt      time.Time              `json:"detected_at"`
    ReportedBy      string                 `json:"reported_by"`
    AffectedSystems []string               `json:"affected_systems"`
    Description     string                 `json:"description"`
    Impact          string                 `json:"impact"`
    Actions         []IncidentAction       `json:"actions"`
    Resolution      string                 `json:"resolution,omitempty"`
    ResolvedAt      *time.Time             `json:"resolved_at,omitempty"`
    Metadata        map[string]interface{} `json:"metadata"`
}

type IncidentAction struct {
    ID          domain.ID `json:"id"`
    Action      string    `json:"action"`
    TakenAt     time.Time `json:"taken_at"`
    TakenBy     string    `json:"taken_by"`
    Result      string    `json:"result"`
    Description string    `json:"description"`
}
```

### Automated Incident Response
```go
func (s *IncidentResponseService) HandleSecurityIncident(ctx context.Context, incident *SecurityIncident) error {
    // Step 1: Immediate containment
    if incident.Severity == "critical" {
        if err := s.executeImmediateContainment(ctx, incident); err != nil {
            return err
        }
    }
    
    // Step 2: Notification
    if err := s.notifyStakeholders(ctx, incident); err != nil {
        return err
    }
    
    // Step 3: Evidence collection
    if err := s.collectEvidence(ctx, incident); err != nil {
        return err
    }
    
    // Step 4: Begin investigation
    return s.initiateInvestigation(ctx, incident)
}

func (s *IncidentResponseService) executeImmediateContainment(ctx context.Context, incident *SecurityIncident) error {
    switch incident.IncidentType {
    case "data_breach":
        // Suspend affected tenant temporarily
        return s.tenantService.SuspendTenant(ctx, incident.TenantID, "security_incident")
        
    case "unauthorized_access":
        // Terminate all sessions for affected users
        return s.sessionService.TerminateAllSessions(ctx, incident.TenantID)
        
    case "malware_detected":
        // Isolate affected systems
        return s.systemService.IsolateSystem(ctx, incident.AffectedSystems)
        
    default:
        return nil
    }
}
```

### Incident Communication
```go
func (s *IncidentResponseService) notifyStakeholders(ctx context.Context, incident *SecurityIncident) error {
    notifications := []NotificationTarget{}
    
    // Internal security team (always notified)
    notifications = append(notifications, NotificationTarget{
        Type:      "internal",
        Recipient: "security-team@maagi.com",
        Template:  "security_incident_internal",
        Urgency:   incident.Severity,
    })
    
    // Tenant notification based on severity and impact
    if incident.Severity == "high" || incident.Severity == "critical" {
        notifications = append(notifications, NotificationTarget{
            Type:      "tenant",
            Recipient: s.getTenantSecurityContact(incident.TenantID),
            Template:  "security_incident_tenant",
            Urgency:   "high",
        })
    }
    
    // Regulatory notification (if required)
    if s.requiresRegulatoryNotification(incident) {
        notifications = append(notifications, NotificationTarget{
            Type:      "regulatory",
            Recipient: "data-protection-authority@senegal.gov",
            Template:  "regulatory_breach_notification",
            Urgency:   "critical",
        })
    }
    
    return s.sendNotifications(ctx, notifications, incident)
}
```

## Tenant Security Responsibilities

### Security Requirements by Tenant Tier

#### Standard Tier
- **Minimum Requirements:**
  - Strong password policy enforcement
  - Regular security updates
  - Basic audit logging (30 days retention)
  - Standard encryption

#### Professional Tier  
- **Enhanced Requirements:**
  - Multi-factor authentication for admins
  - Extended audit logging (90 days retention)
  - Advanced threat detection
  - Quarterly security reviews

#### Enterprise Tier
- **Advanced Requirements:**
  - Multi-factor authentication for all users
  - Custom security policies
  - Real-time security monitoring
  - Annual security assessments
  - Dedicated security contact
  - 1-year audit log retention

### Tenant Security Configuration

#### Security Policy Template
```yaml
# tenant_security_policy.yaml
tenant_security_policy:
  password_policy:
    min_length: 12
    require_uppercase: true
    require_lowercase: true
    require_numbers: true
    require_special_chars: true
    history_count: 5
    max_age_days: 90
    
  session_policy:
    timeout_minutes: 240
    max_concurrent_sessions: 3
    require_mfa_for_sensitive_actions: true
    
  access_policy:
    failed_login_threshold: 5
    account_lockout_duration_minutes: 30
    ip_whitelist_enabled: false
    allowed_ip_ranges: []
    
  data_retention:
    audit_logs_days: 365
    deleted_data_retention_days: 90
    backup_retention_months: 12
    
  compliance:
    gdpr_enabled: true
    data_processing_basis: "contract"
    cookie_consent_required: true
    privacy_policy_url: "https://agency.com/privacy"
```

### Security Training and Awareness

#### Mandatory Security Training Topics
1. **Data Protection Fundamentals**
   - GDPR compliance basics
   - Data classification and handling
   - Incident reporting procedures

2. **Access Control Best Practices**
   - Strong authentication methods
   - Password security
   - Multi-factor authentication setup

3. **Phishing and Social Engineering**
   - Common attack vectors
   - Recognition techniques
   - Incident response procedures

4. **Mobile and Remote Security**
   - Device security requirements
   - VPN usage guidelines
   - Public WiFi risks

#### Training Completion Tracking
```go
type SecurityTrainingRecord struct {
    UserID       domain.ID `json:"user_id"`
    TenantID     domain.ID `json:"tenant_id"`
    ModuleID     string    `json:"module_id"`
    ModuleName   string    `json:"module_name"`
    CompletedAt  time.Time `json:"completed_at"`
    ExpiresAt    time.Time `json:"expires_at"`
    Score        int       `json:"score"`
    CertificateURL string  `json:"certificate_url,omitempty"`
}

func (s *TrainingService) GetTenantComplianceStatus(ctx context.Context, tenantID domain.ID) (*TrainingComplianceStatus, error) {
    users, err := s.userService.GetTenantUsers(ctx, tenantID)
    if err != nil {
        return nil, err
    }
    
    requiredModules := s.getRequiredModules(tenantID)
    compliance := &TrainingComplianceStatus{
        TenantID: tenantID,
        TotalUsers: len(users),
        RequiredModules: len(requiredModules),
    }
    
    for _, user := range users {
        userCompliance := s.calculateUserCompliance(user.ID, requiredModules)
        if userCompliance.IsCompliant {
            compliance.CompliantUsers++
        }
    }
    
    compliance.CompliancePercentage = float64(compliance.CompliantUsers) / float64(compliance.TotalUsers) * 100
    return compliance, nil
}
```

This comprehensive security and compliance framework ensures that MAAGI maintains the highest standards of data protection, regulatory compliance, and security incident response while providing tenants with the tools and guidance needed to maintain their own security responsibilities.