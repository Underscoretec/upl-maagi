# MAAGI Audit Logging - Quick Reference Guide

## Quick Setup

### 1. Enable Audit Middleware
```go
// In your main router setup
activityService := userServices.NewUserActivityService(activityRepo)
router.Use(middleware.AuditMiddleware(activityService))
```

### 2. Create Audited Service
```go
// Wrap your service with audit logging
auditedPropertyService := propertyServices.NewAuditedPropertyService(
    propertyRepo,
    activityService,
)
```

### 3. Manual Activity Tracking
```go
activity, err := activityService.TrackActivityWithDetails(
    ctx,
    userID,
    tenantID,
    "action_name",
    "resource_type",
    userDomain.ActivityCategoryProperty,
    userDomain.ActivitySeverityInfo,
    "Human readable description",
    &resourceID,
    fieldChanges,
    userServices.ActivityContext{
        Tags: []string{"manual", "important"},
        Metadata: map[string]interface{}{
            "key": "value",
        },
    },
)
```

## Activity Categories

| Category | Use For |
|----------|---------|
| `ActivityCategoryAuth` | Login, logout, password changes |
| `ActivityCategoryProperty` | Property CRUD operations |
| `ActivityCategoryFinancial` | Payments, invoices, transactions |
| `ActivityCategoryMaintenance` | Work orders, maintenance requests |
| `ActivityCategoryUser` | User management, profile updates |
| `ActivityCategorySystem` | System operations, configuration |
| `ActivityCategorySecurity` | Security events, alerts |
| `ActivityCategoryCompliance` | Compliance-related activities |

## Activity Severities

| Severity | When to Use |
|----------|-------------|
| `ActivitySeverityInfo` | Normal operations |
| `ActivitySeverityWarning` | Important changes, deletions |
| `ActivitySeverityError` | Failed operations |
| `ActivitySeverityCritical` | Security events, emergency operations |

## Field Changes Tracking

```go
fieldChanges := []userDomain.FieldChange{
    {
        Field:    "status",
        OldValue: "draft",
        NewValue: "published",
        Action:   "updated",
    },
    {
        Field:    "price",
        OldValue: 1000.00,
        NewValue: 1200.00,
        Action:   "updated",
    },
}
```

## Common Patterns

### Property Operations
```go
// Create
activity.AddComplianceFlag("property_created")
activity.SetRelatedProperty(propertyID)

// Update with field tracking
activity.AddFieldChange("title", oldTitle, newTitle, "updated")

// Delete (high severity)
activity.AddComplianceFlag("property_deletion")
activity.AddSecurityFlag("data_deletion", "high", "Property deleted")
```

### Financial Operations
```go
// Payment processing
activity.AddComplianceFlag("payment_initiated")
activity.SetMetadata("amount", payment.Amount.String())

// High-value transactions
if amount > 10000 {
    activity.AddSecurityFlag("high_value_transaction", "critical", "Large payment")
}
```

### Security Events
```go
// Failed authentication
activity.AddSecurityFlag("failed_authentication", "medium", "Login attempt failed")

// Unusual access
activity.AddSecurityFlag("unusual_location", "medium", "Access from new location")
```

## Security Monitoring Setup

### Basic Setup
```go
// Create security service
securityService := userServices.NewSecurityMonitoringService(activityService)

// Register alert channels
emailChannel := alerts.NewEmailAlertChannel(smtpConfig...)
securityService.RegisterAlertChannel(emailChannel)

slackChannel := alerts.NewSlackAlertChannel(webhookURL, channel, username)
securityService.RegisterAlertChannel(slackChannel)
```

### Custom Security Rule
```go
customRule := userServices.SecurityRule{
    ID:          "high-frequency-updates",
    Name:        "High Frequency Updates",
    Description: "Detects rapid successive updates",
    Conditions: []userServices.RuleCondition{
        {
            Field:      "action",
            Operator:   "contains",
            Value:      "update",
            TimeWindow: &time.Hour,
        },
        {
            Field:     "count",
            Operator:  "greater_than",
            Value:     50,
        },
    },
    Actions: []userServices.RuleAction{
        {
            Type: "create_alert",
            Parameters: map[string]interface{}{
                "severity": "high",
                "channels": []string{"email", "slack"},
            },
        },
    },
    Severity: userServices.AlertSeverityHigh,
    Enabled:  true,
}
```

## API Queries

### Get User Activities
```bash
curl -X GET "http://localhost:8080/api/v1/activities?user_id=123&limit=50" \
  -H "Authorization: Bearer $TOKEN"
```

### Get High-Risk Activities
```bash
curl -X GET "http://localhost:8080/api/v1/activities/high-risk?min_risk_score=70" \
  -H "Authorization: Bearer $TOKEN"
```

### Get Audit Trail for Resource
```bash
curl -X GET "http://localhost:8080/api/v1/activities/audit/property/123" \
  -H "Authorization: Bearer $TOKEN"
```

### Generate Compliance Report
```bash
curl -X GET "http://localhost:8080/api/v1/activities/compliance-report?start_date=2025-01-01&end_date=2025-01-31&format=json" \
  -H "Authorization: Bearer $TOKEN"
```

## Database Queries

### Find Activities by User
```sql
SELECT * FROM user_activities 
WHERE user_id = $1 AND tenant_id = $2 
ORDER BY started_at DESC 
LIMIT 50;
```

### High-Risk Activities
```sql
SELECT * FROM user_activities 
WHERE risk_score > 50 AND tenant_id = $1
ORDER BY risk_score DESC, started_at DESC;
```

### Activities with Security Flags
```sql
SELECT * FROM user_activities 
WHERE security_flags IS NOT NULL 
AND jsonb_array_length(security_flags) > 0
AND tenant_id = $1;
```

### Failed Activities Count
```sql
SELECT COUNT(*) FROM user_activities 
WHERE status = 'failed' 
AND started_at >= NOW() - INTERVAL '24 hours'
AND tenant_id = $1;
```

## Environment Variables

```bash
# Required
DATABASE_URL=postgres://user:pass@localhost/maagi
AUDIT_DB_URL=postgres://user:pass@localhost/maagi_audit

# Security Monitoring
SECURITY_MONITORING_ENABLED=true
ALERT_THROTTLE_MINUTES=15
MAX_FAILED_ATTEMPTS=5
RISK_THRESHOLD=50.0

# Email Alerts
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USERNAME=alerts@company.com
SMTP_PASSWORD=your_password
ALERT_RECIPIENTS=security@company.com,admin@company.com

# Slack Integration
SLACK_WEBHOOK_URL=https://hooks.slack.com/services/...
SLACK_CHANNEL=#security-alerts
SLACK_USERNAME=MAAGI-Security-Bot

# Data Retention
AUDIT_RETENTION_DAYS=2555  # 7 years
CLEANUP_INTERVAL_HOURS=24
```

## Testing

### Unit Test Example
```go
func TestAuditedPropertyService_CreateProperty(t *testing.T) {
    mockRepo := new(MockPropertyRepository)
    mockActivityService := new(MockUserActivityService)
    
    service := NewAuditedPropertyService(mockRepo, mockActivityService)
    
    // Setup expectations
    mockActivityService.On("TrackActivityWithDetails", 
        mock.Anything, userID, tenantID, "create_property", 
        mock.Anything, mock.Anything, mock.Anything, 
        mock.Anything, mock.Anything, mock.Anything,
        mock.Anything).Return(activity, nil)
    
    mockRepo.On("Create", mock.Anything, mock.Anything).Return(nil)
    mockActivityService.On("CompleteActivity", mock.Anything, mock.Anything, mock.Anything).Return(nil)
    
    // Execute test
    response, err := service.CreateProperty(ctx, req, userID, tenantID)
    
    // Assertions
    assert.NoError(t, err)
    mockRepo.AssertExpectations(t)
    mockActivityService.AssertExpectations(t)
}
```

### Integration Test Pattern
```go
func TestAuditLogging_EndToEnd(t *testing.T) {
    // Setup test database
    testDB := setupTestDatabase(t)
    
    // Create services
    activityRepo := repositories.NewUserActivityRepository(testDB)
    activityService := userServices.NewUserActivityService(activityRepo)
    
    // Execute operation
    activity, err := activityService.TrackActivity(ctx, userID, tenantID, 
        "test_action", "test_resource", 
        userDomain.ActivityCategorySystem, 
        userDomain.ActivitySeverityInfo)
    
    require.NoError(t, err)
    
    // Verify in database
    stored, err := activityRepo.GetByID(ctx, activity.ID, tenantID)
    require.NoError(t, err)
    assert.Equal(t, "test_action", stored.Action)
}
```

## Troubleshooting

### Common Issues

**Middleware not tracking activities**
- Check if middleware is properly registered
- Verify user/tenant context is set
- Check for excluded paths

**Missing field changes**
- Ensure old values are captured before updates
- Verify field change creation in service decorators

**Alert spam**
- Tune alert thresholds
- Implement alert suppression
- Review security rules

**Performance issues**
- Add database indexes
- Implement async processing
- Use bulk operations for high volume

### Debug Commands

```bash
# Check audit middleware
curl -v http://localhost:8080/api/v1/properties

# Verify database connectivity
psql $DATABASE_URL -c "SELECT COUNT(*) FROM user_activities;"

# Test alert channels
# (Send test alert through admin API)

# Monitor logs
tail -f /var/log/maagi/audit.log | grep ERROR
```

## Migration Checklist

When integrating audit logging into existing services:

- [ ] Add audit middleware to router
- [ ] Create audited service wrappers
- [ ] Update dependency injection
- [ ] Add proper error handling
- [ ] Configure alert channels
- [ ] Set up security monitoring
- [ ] Create database indexes
- [ ] Update tests
- [ ] Configure data retention
- [ ] Train team on new patterns

---

**For more detailed information, see**: [AUDIT_LOGGING_SYSTEM.md](./AUDIT_LOGGING_SYSTEM.md)