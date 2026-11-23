# MAAGI Audit Logging System

## Table of Contents
- [Overview](#overview)
- [Architecture](#architecture)
- [Components](#components)
- [Integration](#integration)
- [Configuration](#configuration)
- [API Reference](#api-reference)
- [Security Monitoring](#security-monitoring)
- [Compliance and Reporting](#compliance-and-reporting)
- [Best Practices](#best-practices)
- [Troubleshooting](#troubleshooting)

## Overview

The MAAGI Audit Logging System provides comprehensive tracking, monitoring, and analysis of all user activities within the system. It ensures compliance with security requirements, enables real-time threat detection, and provides detailed audit trails for regulatory compliance.

### Key Features

- **Comprehensive Activity Tracking**: All user actions, API calls, and system events are logged
- **Real-time Security Monitoring**: Automated detection of suspicious patterns and security threats
- **Multi-level Audit Trails**: Resource-specific audit trails with before/after state tracking
- **Compliance Reporting**: Automated generation of compliance reports for regulatory requirements
- **Alert System**: Real-time notifications via email, Slack, SMS, and webhooks
- **Performance Analytics**: Detailed performance metrics and trend analysis
- **Data Retention Management**: Automated cleanup of old audit records

### Compliance Standards

The audit logging system is designed to meet the requirements of:
- **SOX (Sarbanes-Oxley Act)**: Financial transaction tracking and reporting
- **GDPR (General Data Protection Regulation)**: Data access and modification tracking
- **HIPAA**: Healthcare data access logging (if applicable)
- **ISO 27001**: Information security management standards
- **PCI DSS**: Payment card industry data security standards

## Architecture

### High-Level Architecture

```
┌─────────────────┐    ┌──────────────────┐    ┌─────────────────┐
│   API Gateway   │───▶│  Audit Middleware │───▶│ Activity Service │
└─────────────────┘    └──────────────────┘    └─────────────────┘
                                │                        │
                                ▼                        ▼
                      ┌──────────────────┐    ┌─────────────────┐
                      │ Security Monitor │    │ Activity Repository│
                      └──────────────────┘    └─────────────────┘
                                │                        │
                                ▼                        ▼
                      ┌──────────────────┐    ┌─────────────────┐
                      │  Alert Channels  │    │   Database      │
                      └──────────────────┘    └─────────────────┘
```

### Data Flow

1. **Request Processing**: All API requests pass through the audit middleware
2. **Activity Creation**: Middleware creates activity records with context information
3. **Service Integration**: Audited services track business-level changes
4. **Security Analysis**: Security monitoring service analyzes patterns
5. **Alert Generation**: Suspicious activities trigger alerts
6. **Storage**: Activity data is stored in the database with proper indexing
7. **Reporting**: Analytics and compliance reports are generated on demand

## Components

### 1. User Activity Domain Model

The core of the audit logging system is the `UserActivity` domain model:

```go
type UserActivity struct {
    domain.Entity
    UserID        domain.ID       `json:"user_id"`
    
    // Activity Information
    Action        string          `json:"action"`
    Resource      string          `json:"resource"`
    ResourceID    *domain.ID      `json:"resource_id,omitempty"`
    Category      ActivityCategory `json:"category"`
    Severity      ActivitySeverity `json:"severity"`
    
    // Activity Details
    Description   string          `json:"description"`
    Changes       []FieldChange   `json:"changes"`
    OldValues     map[string]interface{} `json:"old_values"`
    NewValues     map[string]interface{} `json:"new_values"`
    
    // Context Information
    IPAddress     string          `json:"ip_address"`
    UserAgent     string          `json:"user_agent"`
    SessionID     string          `json:"session_id"`
    RequestID     string          `json:"request_id"`
    
    // Location and Device
    Location      *LocationInfo   `json:"location,omitempty"`
    DeviceInfo    *DeviceInfo     `json:"device_info,omitempty"`
    
    // Timing Information
    Duration      *time.Duration  `json:"duration,omitempty"`
    StartedAt     time.Time       `json:"started_at"`
    CompletedAt   *time.Time      `json:"completed_at,omitempty"`
    
    // Result Information
    Status        ActivityStatus  `json:"status"`
    ErrorMessage  string          `json:"error_message"`
    ErrorCode     string          `json:"error_code"`
    
    // Related Entities
    PropertyID    *domain.ID      `json:"property_id,omitempty"`
    LeaseID       *domain.ID      `json:"lease_id,omitempty"`
    InvoiceID     *domain.ID      `json:"invoice_id,omitempty"`
    WorkOrderID   *domain.ID      `json:"work_order_id,omitempty"`
    
    // Security Information
    RiskScore     float64         `json:"risk_score"`
    SecurityFlags []SecurityFlag  `json:"security_flags"`
    
    // Metadata and Tags
    Tags          []string        `json:"tags"`
    Metadata      map[string]interface{} `json:"metadata"`
    
    // Compliance and Audit
    ComplianceFlags []string      `json:"compliance_flags"`
    AuditTrail     []AuditEntry   `json:"audit_trail"`
}
```

#### Activity Categories

- **Auth**: Authentication and authorization activities
- **Property**: Property management operations
- **Rental**: Rental and leasing activities
- **Financial**: Financial transactions and operations
- **Maintenance**: Maintenance requests and work orders
- **User**: User management and profile changes
- **System**: System-level operations
- **Security**: Security-related events
- **Compliance**: Compliance and audit activities
- **Integration**: External system integrations

#### Activity Severities

- **Info**: Normal operational activities
- **Warning**: Activities that may require attention
- **Error**: Failed operations or errors
- **Critical**: High-priority security or business events

### 2. Audit Middleware

The audit middleware automatically tracks all API calls:

```go
func AuditMiddleware(activityService *services.UserActivityService) gin.HandlerFunc
```

#### Features
- Automatic API call tracking
- Request/response correlation
- Performance monitoring
- Security flag detection
- Context enrichment

#### Configuration
```go
// Skip certain endpoints
skipPaths := []string{"/health", "/metrics", "/ping"}

// Activity categorization by URL pattern
categoryMapping := map[string]ActivityCategory{
    "/properties": ActivityCategoryProperty,
    "/financial":  ActivityCategoryFinancial,
    "/maintenance": ActivityCategoryMaintenance,
    // ...
}
```

### 3. Audited Service Decorators

Business services are wrapped with audit logging decorators:

#### Property Service
```go
type AuditedPropertyService struct {
    base            *PropertyService
    activityService *UserActivityService
}
```

#### Financial Services
```go
type AuditedPaymentService struct {
    base            *PaymentService
    activityService *UserActivityService
}

type AuditedInvoiceService struct {
    base            *InvoiceService
    activityService *UserActivityService
}
```

#### Maintenance Services
```go
type AuditedMaintenanceRequestService struct {
    base            *MaintenanceRequestService
    activityService *UserActivityService
}
```

### 4. Security Monitoring Service

Real-time security monitoring and alerting:

```go
type SecurityMonitoringService struct {
    activityService *UserActivityService
    alertChannels   map[string]AlertChannel
    rules           []SecurityRule
    metrics         *SecurityMetrics
}
```

#### Default Security Rules

1. **Failed Authentication Attempts**
   - Detects multiple failed login attempts
   - Threshold: 5 attempts in 5 minutes
   - Action: Alert + temporary user block

2. **Unusual Location Access**
   - Detects access from significantly different locations
   - Threshold: >1000km from normal locations
   - Action: Security alert

3. **High-Value Financial Transactions**
   - Monitors large financial transactions
   - Threshold: >$10,000
   - Action: Critical alert + approval requirement

4. **Data Exfiltration Patterns**
   - Detects unusual data export activities
   - Threshold: >20 exports in 1 hour
   - Action: Critical alert + user suspension

### 5. Alert Channels

Multiple alert delivery channels are supported:

#### Email Alerts
```go
emailChannel := alerts.NewEmailAlertChannel(
    smtpHost, smtpPort, 
    username, password, 
    fromAddress, 
    []string{"security@company.com"}
)
```

#### Slack Integration
```go
slackChannel := alerts.NewSlackAlertChannel(
    webhookURL,
    "#security-alerts",
    "MAAGI Security Bot"
)
```

#### SMS Alerts (Critical only)
```go
smsChannel := alerts.NewSMSAlertChannel(
    twilioURL, apiKey, apiSecret,
    fromPhone,
    []string{"+1234567890"}
)
```

#### Custom Webhooks
```go
webhookChannel := alerts.NewWebhookAlertChannel(
    "https://security.company.com/webhook",
    map[string]string{"Authorization": "Bearer token"},
    30*time.Second
)
```

## Integration

### 1. Service Integration

To integrate audit logging into a service:

```go
// Create audited service wrapper
auditedService := NewAuditedPropertyService(
    propertyRepo,
    activityService,
)

// Use in handlers
func (h *PropertyHandler) CreateProperty(c *gin.Context) {
    // ... extract request data ...
    
    response, err := h.auditedPropertyService.CreateProperty(
        ctx, request, userID, tenantID,
    )
    
    // ... handle response ...
}
```

### 2. Middleware Integration

Add audit middleware to your Gin router:

```go
// Create services
activityService := userServices.NewUserActivityService(activityRepo)
securityService := userServices.NewSecurityMonitoringService(activityService)

// Register alert channels
securityService.RegisterAlertChannel(emailChannel)
securityService.RegisterAlertChannel(slackChannel)

// Add middleware
router.Use(middleware.AuditMiddleware(activityService))
```

### 3. Manual Activity Tracking

For non-HTTP activities:

```go
activity, err := activityService.TrackActivityWithDetails(
    ctx,
    userID,
    tenantID,
    "custom_action",
    "custom_resource",
    userDomain.ActivityCategorySystem,
    userDomain.ActivitySeverityInfo,
    "Description of the activity",
    &resourceID,
    fieldChanges,
    ActivityContext{
        Tags: []string{"manual", "system"},
        Metadata: map[string]interface{}{
            "source": "background_job",
            "job_id": "12345",
        },
    },
)
```

## Configuration

### Environment Variables

```bash
# Database Configuration
AUDIT_DB_HOST=localhost
AUDIT_DB_PORT=5432
AUDIT_DB_NAME=maagi_audit
AUDIT_DB_USER=audit_user
AUDIT_DB_PASSWORD=secure_password

# Alert Configuration
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USERNAME=alerts@company.com
SMTP_PASSWORD=email_password

SLACK_WEBHOOK_URL=https://hooks.slack.com/services/...
SLACK_CHANNEL=#security-alerts

TWILIO_ACCOUNT_SID=ACxxxxx
TWILIO_AUTH_TOKEN=xxxxx
TWILIO_FROM_PHONE=+1234567890

# Security Configuration
SECURITY_MONITORING_ENABLED=true
ALERT_THROTTLE_MINUTES=15
MAX_FAILED_ATTEMPTS=5
RISK_THRESHOLD=50.0

# Data Retention
AUDIT_RETENTION_DAYS=2555  # 7 years for compliance
CLEANUP_INTERVAL_HOURS=24
```

### Security Rules Configuration

Create custom security rules:

```json
{
  "rules": [
    {
      "id": "custom-rule-1",
      "name": "High Frequency Property Updates",
      "description": "Detects rapid property modifications",
      "conditions": [
        {
          "field": "category",
          "operator": "equals",
          "value": "property"
        },
        {
          "field": "action",
          "operator": "equals",
          "value": "update_property"
        },
        {
          "field": "count",
          "operator": "greater_than",
          "value": 10,
          "time_window": "1h"
        }
      ],
      "actions": [
        {
          "type": "create_alert",
          "parameters": {
            "severity": "medium",
            "channels": ["email"]
          }
        }
      ],
      "severity": "medium",
      "enabled": true
    }
  ]
}
```

## API Reference

### Activity Endpoints

#### GET /api/v1/activities
List activities with filtering and pagination.

**Query Parameters:**
- `user_id` - Filter by user ID
- `category` - Filter by activity category
- `severity` - Filter by severity level
- `from_date` - Start date filter (ISO 8601)
- `to_date` - End date filter (ISO 8601)
- `limit` - Number of records to return (default: 50, max: 1000)
- `offset` - Number of records to skip

**Response:**
```json
{
  "activities": [
    {
      "id": "123e4567-e89b-12d3-a456-426614174000",
      "user_id": "456e7890-e89b-12d3-a456-426614174001",
      "tenant_id": "789e0123-e89b-12d3-a456-426614174002",
      "action": "create_property",
      "resource": "property",
      "category": "property",
      "severity": "info",
      "description": "Created property 'Sunset Villa'",
      "status": "completed",
      "started_at": "2025-01-15T10:30:00Z",
      "completed_at": "2025-01-15T10:30:02Z",
      "duration": 2000000000,
      "ip_address": "192.168.1.100",
      "user_agent": "Mozilla/5.0...",
      "tags": ["property", "create"],
      "compliance_flags": ["property_created"],
      "risk_score": 0
    }
  ],
  "total": 1,
  "limit": 50,
  "offset": 0
}
```

#### GET /api/v1/activities/high-risk
Get high-risk activities.

**Query Parameters:**
- `min_risk_score` - Minimum risk score (default: 50)
- `limit` - Number of records to return
- `offset` - Number of records to skip

#### GET /api/v1/activities/suspicious
Get suspicious activities detected in the last 24 hours.

#### GET /api/v1/activities/audit/{resource_type}/{resource_id}
Get audit trail for a specific resource.

**Path Parameters:**
- `resource_type` - Type of resource (property, invoice, etc.)
- `resource_id` - ID of the resource

#### GET /api/v1/activities/compliance-report
Generate compliance report.

**Query Parameters:**
- `start_date` - Report start date (ISO 8601)
- `end_date` - Report end date (ISO 8601)
- `format` - Report format (json, pdf, csv)

### Security Endpoints

#### GET /api/v1/security/metrics
Get security metrics and statistics.

**Response:**
```json
{
  "alerts_generated": 1250,
  "alerts_resolved": 1200,
  "false_positives": 45,
  "by_tenant": {
    "tenant-1": 800,
    "tenant-2": 450
  },
  "by_severity": {
    "low": 600,
    "medium": 400,
    "high": 200,
    "critical": 50
  },
  "last_updated": "2025-01-15T10:30:00Z"
}
```

#### GET /api/v1/security/rules
Get security monitoring rules.

#### PUT /api/v1/security/rules/{rule_id}
Update a security rule.

#### POST /api/v1/security/detect-anomalies
Trigger anomaly detection for a tenant.

## Security Monitoring

### Real-time Monitoring

The security monitoring service continuously analyzes user activities to detect:

1. **Authentication Threats**
   - Brute force attacks
   - Account takeover attempts
   - Credential stuffing

2. **Data Security Threats**
   - Unusual data access patterns
   - Mass data exports
   - Unauthorized resource access

3. **Financial Fraud**
   - Unusual transaction patterns
   - High-value transactions
   - Rapid-fire financial operations

4. **System Abuse**
   - API abuse patterns
   - Rate limit violations
   - Resource exhaustion attempts

### Anomaly Detection

The system uses several techniques for anomaly detection:

#### Statistical Analysis
- Z-score analysis for numerical metrics
- Time series analysis for temporal patterns
- Frequency analysis for categorical data

#### Machine Learning (Future Enhancement)
- User behavior modeling
- Clustering for normal patterns
- Supervised learning for known attack patterns

#### Rule-based Detection
- Configurable security rules
- Threshold-based alerts
- Pattern matching

### Alert Escalation

Alerts are escalated based on severity:

1. **Low Severity**: Email notification only
2. **Medium Severity**: Email + logged for review
3. **High Severity**: Email + Slack + security team notification
4. **Critical Severity**: All channels + immediate response required

## Compliance and Reporting

### Automated Compliance Reports

The system generates various compliance reports:

#### SOX Compliance Report
- All financial transaction activities
- User access to financial data
- Changes to financial records
- Administrative actions affecting finances

#### GDPR Data Access Report
- Personal data access activities
- Data modification events
- Data export activities
- User consent changes

#### Security Incident Report
- Security alerts and resolutions
- Failed access attempts
- Suspicious activity patterns
- System security events

### Report Generation

```go
// Generate SOX compliance report
report, err := activityService.GenerateComplianceReport(
    ctx,
    tenantID,
    startDate,
    endDate,
)

// Export to various formats
pdfReport := reports.ToPDF(report)
csvData := reports.ToCSV(report)
jsonData := reports.ToJSON(report)
```

### Data Retention

Audit data is retained according to compliance requirements:

- **Financial Data**: 7 years (SOX requirement)
- **Security Events**: 1 year minimum
- **General Activities**: 90 days default
- **High-Risk Events**: 2 years

Automated cleanup removes old data:

```go
// Daily cleanup job
func cleanupOldAuditData() {
    deletedCount, err := activityService.CleanupOldActivities(
        ctx,
        tenantID,
        7*365*24*time.Hour, // 7 years
    )
}
```

## Best Practices

### 1. Performance Optimization

#### Database Indexing
```sql
-- Essential indexes for audit queries
CREATE INDEX idx_user_activities_user_tenant_time ON user_activities(user_id, tenant_id, started_at DESC);
CREATE INDEX idx_user_activities_category_severity ON user_activities(category, severity);
CREATE INDEX idx_user_activities_resource ON user_activities(resource, resource_id);
CREATE INDEX idx_user_activities_risk_score ON user_activities(risk_score DESC) WHERE risk_score > 0;
```

#### Batch Processing
- Use bulk operations for high-volume activities
- Implement async processing for non-critical audit events
- Use database connection pooling

#### Partitioning
Consider table partitioning for large datasets:
```sql
-- Monthly partitioning
CREATE TABLE user_activities_2025_01 PARTITION OF user_activities
FOR VALUES FROM ('2025-01-01') TO ('2025-02-01');
```

### 2. Security Best Practices

#### Data Protection
- Encrypt sensitive data in audit logs
- Use proper access controls for audit data
- Implement audit log integrity verification

#### Privacy Considerations
- Avoid logging sensitive personal information
- Implement data masking for PII
- Provide data retention controls

#### Monitoring
- Monitor audit system performance
- Alert on audit system failures
- Implement failover mechanisms

### 3. Integration Best Practices

#### Error Handling
```go
// Never fail primary operations due to audit failures
activity, err := activityService.TrackActivity(ctx, ...)
if err != nil {
    log.Printf("Audit tracking failed: %v", err)
    // Continue with primary operation
}
```

#### Context Enrichment
```go
// Enrich activities with relevant context
activityCtx := ActivityContext{
    Tags: []string{"api", "create"},
    Metadata: map[string]interface{}{
        "request_size": len(requestBody),
        "feature_flag": "new_ui_enabled",
        "client_version": "v2.1.0",
    },
}
```

#### Resource Correlation
```go
// Link related activities
activity.SetRelatedProperty(propertyID)
activity.SetRelatedInvoice(invoiceID)
activity.SetRelatedWorkOrder(workOrderID)
```

### 4. Monitoring and Alerting Best Practices

#### Alert Tuning
- Regularly review and tune alert thresholds
- Implement alert suppression for known issues
- Use alert correlation to reduce noise

#### False Positive Management
- Track false positive rates
- Implement feedback mechanisms
- Continuously improve detection rules

## Troubleshooting

### Common Issues

#### 1. High Database Load
**Symptoms**: Slow API responses, database timeouts
**Solutions**:
- Optimize audit queries with proper indexes
- Implement async audit processing
- Consider read replicas for reporting

#### 2. Missing Audit Records
**Symptoms**: Gaps in audit trail
**Solutions**:
- Check audit middleware configuration
- Verify service decorator usage
- Review error logs for failed audit operations

#### 3. Alert Fatigue
**Symptoms**: Too many false positive alerts
**Solutions**:
- Tune alert thresholds
- Implement alert suppression rules
- Review and update security rules

#### 4. Performance Impact
**Symptoms**: API latency increase
**Solutions**:
- Implement async audit processing
- Optimize audit middleware
- Use batch operations

### Debugging

#### Enable Debug Logging
```go
// Enable detailed audit logging
auditLogger := log.New(os.Stdout, "AUDIT: ", log.LstdFlags)
activityService.SetLogger(auditLogger)
```

#### Monitor Metrics
```go
// Key metrics to monitor
- Audit processing time
- Database connection usage
- Queue depths (for async processing)
- Alert generation rate
- False positive rate
```

#### Health Checks
```go
// Audit system health check
func auditHealthCheck() error {
    // Test database connectivity
    // Verify alert channels
    // Check queue health
    // Validate recent audit records
}
```

### Support and Maintenance

#### Log Analysis
```bash
# Search for audit-related errors
grep "audit" /var/log/maagi/*.log | grep -i error

# Monitor alert volume
grep "alert sent" /var/log/maagi/*.log | wc -l
```

#### Database Maintenance
```sql
-- Check audit table sizes
SELECT 
    schemaname,
    tablename,
    pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename)) as size
FROM pg_tables 
WHERE tablename LIKE '%activit%'
ORDER BY pg_total_relation_size(schemaname||'.'||tablename) DESC;

-- Analyze query performance
EXPLAIN ANALYZE SELECT * FROM user_activities 
WHERE user_id = $1 AND started_at >= $2 
ORDER BY started_at DESC LIMIT 50;
```

---

**Last Updated**: January 2025  
**Version**: 1.0  
**Document ID**: MAAGI-AUDIT-001  

For questions or support, contact the development team or refer to the API documentation.