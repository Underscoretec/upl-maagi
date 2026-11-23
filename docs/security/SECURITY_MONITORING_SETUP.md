# Security Monitoring Setup Guide

## Overview

This guide covers the setup and configuration of the MAAGI Security Monitoring System, including real-time threat detection, automated alerts, and compliance monitoring.

## Prerequisites

- MAAGI Audit Logging System deployed and functional
- Email/Slack/SMS services configured
- Database indexes optimized for security queries
- Proper access controls in place

## Initial Setup

### 1. Environment Configuration

Create a security monitoring configuration file:

```bash
# /etc/maagi/security.env

# Core Settings
SECURITY_MONITORING_ENABLED=true
SECURITY_LOG_LEVEL=INFO
SECURITY_ANALYSIS_INTERVAL=60  # seconds

# Alert Configuration
ALERT_THROTTLE_MINUTES=15
ALERT_BATCH_SIZE=10
ALERT_RETENTION_DAYS=90

# Threat Detection Thresholds
MAX_FAILED_ATTEMPTS=5
FAILED_ATTEMPTS_WINDOW=300  # 5 minutes
UNUSUAL_LOCATION_THRESHOLD=1000  # km
HIGH_VALUE_TRANSACTION=10000  # USD
DATA_EXPORT_LIMIT=20  # exports per hour
RAPID_ACTIVITY_THRESHOLD=50  # activities per hour

# Risk Scoring
BASE_RISK_SCORE=0
LOCATION_RISK_MULTIPLIER=2.0
TIME_RISK_MULTIPLIER=1.5
FREQUENCY_RISK_MULTIPLIER=3.0
FAILED_AUTH_RISK_SCORE=25

# Performance Settings
MAX_ANALYSIS_BATCH=1000
ANALYSIS_TIMEOUT_SECONDS=30
CONCURRENT_ANALYZERS=4
```

### 2. Security Service Initialization

```go
// internal/security/security_service_factory.go
package security

import (
    "time"
    userServices "maagi/internal/modules/user/application/services"
    "maagi/internal/modules/user/infrastructure/alerts"
)

type SecurityServiceConfig struct {
    ActivityService *userServices.UserActivityService
    EmailConfig     EmailConfig
    SlackConfig     SlackConfig
    SMSConfig       SMSConfig
    WebhookConfig   WebhookConfig
}

type EmailConfig struct {
    SMTPHost     string
    SMTPPort     int
    Username     string
    Password     string
    FromAddress  string
    Recipients   []string
}

type SlackConfig struct {
    WebhookURL string
    Channel    string
    Username   string
}

type SMSConfig struct {
    APIURL    string
    APIKey    string
    APISecret string
    FromPhone string
    ToPhones  []string
}

type WebhookConfig struct {
    URL     string
    Headers map[string]string
    Timeout time.Duration
}

func NewSecurityService(config SecurityServiceConfig) *userServices.SecurityMonitoringService {
    securityService := userServices.NewSecurityMonitoringService(config.ActivityService)
    
    // Register email channel
    if config.EmailConfig.SMTPHost != "" {
        emailChannel := alerts.NewEmailAlertChannel(
            config.EmailConfig.SMTPHost,
            config.EmailConfig.SMTPPort,
            config.EmailConfig.Username,
            config.EmailConfig.Password,
            config.EmailConfig.FromAddress,
            config.EmailConfig.Recipients,
        )
        securityService.RegisterAlertChannel(emailChannel)
    }
    
    // Register Slack channel
    if config.SlackConfig.WebhookURL != "" {
        slackChannel := alerts.NewSlackAlertChannel(
            config.SlackConfig.WebhookURL,
            config.SlackConfig.Channel,
            config.SlackConfig.Username,
        )
        securityService.RegisterAlertChannel(slackChannel)
    }
    
    // Register SMS channel
    if config.SMSConfig.APIURL != "" {
        smsChannel := alerts.NewSMSAlertChannel(
            config.SMSConfig.APIURL,
            config.SMSConfig.APIKey,
            config.SMSConfig.APISecret,
            config.SMSConfig.FromPhone,
            config.SMSConfig.ToPhones,
        )
        securityService.RegisterAlertChannel(smsChannel)
    }
    
    // Register webhook channel
    if config.WebhookConfig.URL != "" {
        webhookChannel := alerts.NewWebhookAlertChannel(
            config.WebhookConfig.URL,
            config.WebhookConfig.Headers,
            config.WebhookConfig.Timeout,
        )
        securityService.RegisterAlertChannel(webhookChannel)
    }
    
    return securityService
}
```

### 3. Background Monitoring Service

```go
// internal/security/monitoring_daemon.go
package security

import (
    "context"
    "log"
    "time"
    userServices "maagi/internal/modules/user/application/services"
    "maagi/internal/shared/domain"
)

type MonitoringDaemon struct {
    securityService *userServices.SecurityMonitoringService
    interval        time.Duration
    tenants         []domain.ID
    stopChan        chan bool
}

func NewMonitoringDaemon(
    securityService *userServices.SecurityMonitoringService,
    interval time.Duration,
    tenants []domain.ID,
) *MonitoringDaemon {
    return &MonitoringDaemon{
        securityService: securityService,
        interval:        interval,
        tenants:         tenants,
        stopChan:        make(chan bool, 1),
    }
}

func (d *MonitoringDaemon) Start(ctx context.Context) {
    log.Println("Starting security monitoring daemon...")
    
    ticker := time.NewTicker(d.interval)
    defer ticker.Stop()
    
    for {
        select {
        case <-ticker.C:
            d.runAnalysis(ctx)
        case <-d.stopChan:
            log.Println("Security monitoring daemon stopped")
            return
        case <-ctx.Done():
            log.Println("Security monitoring daemon cancelled")
            return
        }
    }
}

func (d *MonitoringDaemon) Stop() {
    d.stopChan <- true
}

func (d *MonitoringDaemon) runAnalysis(ctx context.Context) {
    for _, tenantID := range d.tenants {
        go func(tid domain.ID) {
            alerts, err := d.securityService.DetectAnomalies(ctx, tid)
            if err != nil {
                log.Printf("Failed to detect anomalies for tenant %s: %v", tid.String(), err)
                return
            }
            
            for _, alert := range alerts {
                if err := d.securityService.ProcessRealTimeAlert(ctx, alert); err != nil {
                    log.Printf("Failed to process alert %s: %v", alert.ID.String(), err)
                }
            }
        }(tenantID)
    }
}
```

## Security Rules Configuration

### Default Rules Enhancement

```json
{
  "security_rules": [
    {
      "id": "brute-force-detection",
      "name": "Brute Force Attack Detection",
      "description": "Detects multiple failed login attempts",
      "enabled": true,
      "severity": "high",
      "conditions": [
        {
          "field": "action",
          "operator": "equals",
          "value": "login"
        },
        {
          "field": "status",
          "operator": "equals",
          "value": "failed"
        },
        {
          "field": "count",
          "operator": "greater_than",
          "value": 5,
          "time_window": "5m"
        }
      ],
      "actions": [
        {
          "type": "create_alert",
          "parameters": {
            "severity": "high",
            "channels": ["email", "slack", "sms"]
          }
        },
        {
          "type": "block_ip",
          "parameters": {
            "duration": "1h",
            "scope": "global"
          }
        },
        {
          "type": "notify_admin",
          "parameters": {
            "message": "Potential brute force attack detected"
          }
        }
      ]
    },
    {
      "id": "privilege-escalation",
      "name": "Privilege Escalation Attempt",
      "description": "Detects attempts to escalate privileges",
      "enabled": true,
      "severity": "critical",
      "conditions": [
        {
          "field": "action",
          "operator": "in",
          "value": ["change_role", "grant_permission", "create_admin"]
        },
        {
          "field": "status",
          "operator": "equals",
          "value": "failed"
        },
        {
          "field": "count",
          "operator": "greater_than",
          "value": 3,
          "time_window": "10m"
        }
      ],
      "actions": [
        {
          "type": "create_alert",
          "parameters": {
            "severity": "critical",
            "channels": ["email", "slack", "sms", "security_team"]
          }
        },
        {
          "type": "suspend_user",
          "parameters": {
            "duration": "24h",
            "immediate": true
          }
        }
      ]
    },
    {
      "id": "mass-data-access",
      "name": "Mass Data Access Pattern",
      "description": "Detects unusual bulk data access",
      "enabled": true,
      "severity": "medium",
      "conditions": [
        {
          "field": "action",
          "operator": "contains",
          "value": "list"
        },
        {
          "field": "count",
          "operator": "greater_than",
          "value": 100,
          "time_window": "10m"
        }
      ],
      "actions": [
        {
          "type": "create_alert",
          "parameters": {
            "severity": "medium",
            "channels": ["email"]
          }
        },
        {
          "type": "rate_limit",
          "parameters": {
            "requests_per_minute": 20,
            "duration": "30m"
          }
        }
      ]
    },
    {
      "id": "after-hours-admin",
      "name": "After Hours Administrative Activity",
      "description": "Detects admin actions outside business hours",
      "enabled": true,
      "severity": "medium",
      "conditions": [
        {
          "field": "category",
          "operator": "in",
          "value": ["user", "system"]
        },
        {
          "field": "severity",
          "operator": "in",
          "value": ["warning", "critical"]
        },
        {
          "field": "time",
          "operator": "outside_hours",
          "value": "09:00-17:00"
        }
      ],
      "actions": [
        {
          "type": "create_alert",
          "parameters": {
            "severity": "medium",
            "channels": ["email", "slack"]
          }
        },
        {
          "type": "require_justification",
          "parameters": {
            "timeout": "1h"
          }
        }
      ]
    }
  ]
}
```

### Custom Rules API

```go
// Add custom security rule via API
POST /api/v1/security/rules
Content-Type: application/json
Authorization: Bearer admin_token

{
  "id": "custom-financial-rule",
  "name": "Large Financial Transaction",
  "description": "Monitor large financial transactions",
  "enabled": true,
  "severity": "high",
  "conditions": [
    {
      "field": "category",
      "operator": "equals",
      "value": "financial"
    },
    {
      "field": "metadata.amount",
      "operator": "greater_than",
      "value": 50000
    }
  ],
  "actions": [
    {
      "type": "create_alert",
      "parameters": {
        "severity": "high",
        "channels": ["email", "slack"]
      }
    },
    {
      "type": "require_approval",
      "parameters": {
        "approvers": ["cfo@company.com", "ceo@company.com"],
        "timeout": "2h"
      }
    }
  ]
}
```

## Alert Channel Configuration

### Email Configuration

```bash
# SMTP Configuration
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USERNAME=security-alerts@company.com
SMTP_PASSWORD=your_app_password
ALERT_FROM_ADDRESS=security-alerts@company.com
ALERT_RECIPIENTS=security-team@company.com,admin@company.com

# Email Template Customization
ALERT_EMAIL_TEMPLATE_PATH=/etc/maagi/templates/
EMAIL_LOGO_URL=https://company.com/logo.png
```

#### Custom Email Template

```html
<!-- /etc/maagi/templates/security-alert.html -->
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Security Alert - {{.AlertType}}</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 0; padding: 20px; }
        .header { background: #dc3545; color: white; padding: 20px; text-align: center; }
        .content { padding: 20px; }
        .severity-critical { border-left: 5px solid #dc3545; }
        .severity-high { border-left: 5px solid #fd7e14; }
        .severity-medium { border-left: 5px solid #ffc107; }
        .details { background: #f8f9fa; padding: 15px; margin: 10px 0; }
        .footer { text-align: center; font-size: 12px; color: #666; margin-top: 20px; }
    </style>
</head>
<body>
    <div class="header">
        <h1>🚨 Security Alert</h1>
        <h2>{{.Title}}</h2>
    </div>
    
    <div class="content severity-{{.Severity}}">
        <p><strong>Description:</strong> {{.Description}}</p>
        <p><strong>Severity:</strong> {{.Severity | upper}}</p>
        <p><strong>Time:</strong> {{.CreatedAt | formatTime}}</p>
        
        <div class="details">
            <h3>Activity Details</h3>
            {{if .Activity}}
            <ul>
                <li><strong>User ID:</strong> {{.Activity.UserID}}</li>
                <li><strong>Action:</strong> {{.Activity.Action}}</li>
                <li><strong>Resource:</strong> {{.Activity.Resource}}</li>
                <li><strong>IP Address:</strong> {{.Activity.IPAddress}}</li>
                <li><strong>Risk Score:</strong> {{.Activity.RiskScore}}</li>
            </ul>
            {{end}}
        </div>
        
        <div class="details">
            <h3>Recommended Actions</h3>
            <ul>
                <li>Review the activity details</li>
                <li>Check if the user behavior is legitimate</li>
                <li>Consider implementing additional security measures</li>
                <li>Document any actions taken</li>
            </ul>
        </div>
    </div>
    
    <div class="footer">
        <p>This alert was generated by MAAGI Security Monitoring System</p>
        <p>Alert ID: {{.ID}}</p>
    </div>
</body>
</html>
```

### Slack Configuration

```bash
# Slack Webhook Configuration
SLACK_WEBHOOK_URL=https://hooks.slack.com/services/YOUR/WEBHOOK/URL
SLACK_CHANNEL=#security-alerts
SLACK_USERNAME=MAAGI-Security-Bot
SLACK_ICON_EMOJI=:warning:
```

#### Slack Bot Setup

1. Create a Slack app at https://api.slack.com/apps
2. Enable incoming webhooks
3. Add webhook URL to configuration
4. Test the integration:

```bash
curl -X POST -H 'Content-type: application/json' \
    --data '{"text":"Test alert from MAAGI Security System"}' \
    YOUR_WEBHOOK_URL
```

### SMS Configuration (Twilio)

```bash
# Twilio Configuration
TWILIO_ACCOUNT_SID=ACxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
TWILIO_AUTH_TOKEN=your_auth_token
TWILIO_FROM_PHONE=+1234567890
SMS_ALERT_RECIPIENTS=+1987654321,+1122334455

# SMS Configuration for critical alerts only
SMS_MIN_SEVERITY=high
SMS_RATE_LIMIT=5  # max 5 SMS per hour
```

### Webhook Configuration

```bash
# Custom Webhook Configuration
SECURITY_WEBHOOK_URL=https://your-security-system.com/webhook
WEBHOOK_TIMEOUT_SECONDS=30
WEBHOOK_RETRY_ATTEMPTS=3
WEBHOOK_AUTH_HEADER=Bearer your_webhook_token
```

## Database Optimization

### Security-Specific Indexes

```sql
-- High-performance indexes for security queries
CREATE INDEX CONCURRENTLY idx_security_risk_score 
ON user_activities (tenant_id, risk_score DESC, started_at DESC) 
WHERE risk_score > 0;

CREATE INDEX CONCURRENTLY idx_security_flags 
ON user_activities (tenant_id, started_at DESC) 
WHERE security_flags IS NOT NULL AND jsonb_array_length(security_flags) > 0;

CREATE INDEX CONCURRENTLY idx_failed_activities 
ON user_activities (tenant_id, user_id, started_at DESC, ip_address) 
WHERE status = 'failed';

CREATE INDEX CONCURRENTLY idx_high_frequency_users 
ON user_activities (tenant_id, user_id, started_at) 
WHERE started_at >= NOW() - INTERVAL '1 hour';

-- Partial index for compliance flags
CREATE INDEX CONCURRENTLY idx_compliance_activities 
ON user_activities (tenant_id, started_at DESC) 
WHERE compliance_flags IS NOT NULL AND array_length(compliance_flags, 1) > 0;
```

### Security Materialized Views

```sql
-- Hourly security metrics view
CREATE MATERIALIZED VIEW security_metrics_hourly AS
SELECT 
    tenant_id,
    date_trunc('hour', started_at) as hour,
    COUNT(*) as total_activities,
    COUNT(*) FILTER (WHERE status = 'failed') as failed_activities,
    COUNT(*) FILTER (WHERE risk_score > 50) as high_risk_activities,
    COUNT(DISTINCT user_id) as active_users,
    COUNT(DISTINCT ip_address) as unique_ips,
    AVG(risk_score) as avg_risk_score,
    MAX(risk_score) as max_risk_score
FROM user_activities 
WHERE started_at >= NOW() - INTERVAL '7 days'
GROUP BY tenant_id, date_trunc('hour', started_at);

-- Refresh every hour
SELECT cron.schedule('refresh-security-metrics', '0 * * * *', 
    'REFRESH MATERIALIZED VIEW security_metrics_hourly;');
```

## Monitoring and Maintenance

### Health Checks

```go
// Security system health check endpoint
// GET /api/v1/security/health
func SecurityHealthCheck(c *gin.Context) {
    ctx := c.Request.Context()
    
    health := map[string]interface{}{
        "timestamp": time.Now(),
        "status": "ok",
        "checks": map[string]interface{}{},
    }
    
    // Check database connectivity
    if err := checkDatabaseHealth(ctx); err != nil {
        health["checks"]["database"] = map[string]interface{}{
            "status": "error",
            "error": err.Error(),
        }
        health["status"] = "degraded"
    } else {
        health["checks"]["database"] = map[string]interface{}{
            "status": "ok",
        }
    }
    
    // Check alert channels
    if err := checkAlertChannels(ctx); err != nil {
        health["checks"]["alert_channels"] = map[string]interface{}{
            "status": "error",
            "error": err.Error(),
        }
        health["status"] = "degraded"
    } else {
        health["checks"]["alert_channels"] = map[string]interface{}{
            "status": "ok",
        }
    }
    
    // Check recent activity processing
    if err := checkRecentActivityProcessing(ctx); err != nil {
        health["checks"]["activity_processing"] = map[string]interface{}{
            "status": "error",
            "error": err.Error(),
        }
        health["status"] = "degraded"
    } else {
        health["checks"]["activity_processing"] = map[string]interface{}{
            "status": "ok",
        }
    }
    
    status := 200
    if health["status"] != "ok" {
        status = 503
    }
    
    c.JSON(status, health)
}
```

### Metrics Collection

```go
// Prometheus metrics for security monitoring
var (
    alertsGenerated = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "security_alerts_generated_total",
            Help: "Total number of security alerts generated",
        },
        []string{"tenant_id", "alert_type", "severity"},
    )
    
    activitiesProcessed = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "security_activities_processed_total",
            Help: "Total number of activities processed",
        },
        []string{"tenant_id", "category", "status"},
    )
    
    riskScoreHistogram = prometheus.NewHistogramVec(
        prometheus.HistogramOpts{
            Name: "security_risk_score_distribution",
            Help: "Distribution of risk scores",
            Buckets: []float64{0, 10, 25, 50, 75, 90, 100},
        },
        []string{"tenant_id"},
    )
)
```

### Log Monitoring

```bash
# Security log analysis script
#!/bin/bash

LOG_FILE="/var/log/maagi/security.log"
ALERT_THRESHOLD=10

# Monitor failed authentication attempts
failed_auth=$(grep "failed_authentication" $LOG_FILE | grep "$(date '+%Y-%m-%d %H')" | wc -l)
if [ $failed_auth -gt $ALERT_THRESHOLD ]; then
    echo "ALERT: High number of failed authentications: $failed_auth" | mail -s "Security Alert" admin@company.com
fi

# Monitor alert generation rate
alert_rate=$(grep "alert_generated" $LOG_FILE | grep "$(date '+%Y-%m-%d %H')" | wc -l)
if [ $alert_rate -gt 50 ]; then
    echo "WARNING: High alert generation rate: $alert_rate" | mail -s "Alert Rate Warning" admin@company.com
fi
```

## Deployment

### Docker Configuration

```dockerfile
# Dockerfile.security
FROM golang:1.25-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o security-monitor ./cmd/security-monitor

FROM alpine:latest
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /root/

COPY --from=builder /app/security-monitor .
COPY --from=builder /app/templates ./templates/

EXPOSE 8080
CMD ["./security-monitor"]
```

### Kubernetes Deployment

```yaml
# k8s/security-monitor.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: maagi-security-monitor
  namespace: maagi
spec:
  replicas: 2
  selector:
    matchLabels:
      app: security-monitor
  template:
    metadata:
      labels:
        app: security-monitor
    spec:
      containers:
      - name: security-monitor
        image: maagi/security-monitor:latest
        env:
        - name: DATABASE_URL
          valueFrom:
            secretKeyRef:
              name: database-secret
              key: url
        - name: SMTP_PASSWORD
          valueFrom:
            secretKeyRef:
              name: alert-secrets
              key: smtp-password
        - name: SLACK_WEBHOOK_URL
          valueFrom:
            secretKeyRef:
              name: alert-secrets
              key: slack-webhook
        ports:
        - containerPort: 8080
        livenessProbe:
          httpGet:
            path: /api/v1/security/health
            port: 8080
          initialDelaySeconds: 30
          periodSeconds: 60
        resources:
          requests:
            memory: "256Mi"
            cpu: "100m"
          limits:
            memory: "512Mi"
            cpu: "500m"
---
apiVersion: v1
kind: Service
metadata:
  name: security-monitor-service
  namespace: maagi
spec:
  selector:
    app: security-monitor
  ports:
  - port: 8080
    targetPort: 8080
  type: ClusterIP
```

## Testing

### Security Rule Testing

```go
func TestSecurityRule_BruteForceDetection(t *testing.T) {
    // Create test activities simulating brute force
    activities := make([]*userDomain.UserActivity, 6)
    for i := 0; i < 6; i++ {
        activities[i] = createFailedLoginActivity(userID, "192.168.1.100")
    }
    
    // Test rule evaluation
    rule := getBruteForceRule()
    triggered := evaluateRuleAgainstActivities(rule, activities)
    
    assert.True(t, triggered)
}

func TestAlertChannel_Email(t *testing.T) {
    // Setup mock SMTP server
    mockSMTP := setupMockSMTP()
    defer mockSMTP.Close()
    
    // Create email channel
    channel := alerts.NewEmailAlertChannel(
        mockSMTP.Host, mockSMTP.Port,
        "test", "test", "from@test.com",
        []string{"to@test.com"},
    )
    
    // Send test alert
    alert := createTestAlert()
    err := channel.SendAlert(context.Background(), alert)
    
    assert.NoError(t, err)
    assert.Equal(t, 1, mockSMTP.MessageCount())
}
```

### Load Testing

```bash
# Artillery load test for security endpoints
# security-load-test.yml
config:
  target: 'http://localhost:8080'
  phases:
    - duration: 60
      arrivalRate: 10
scenarios:
  - name: "Security monitoring"
    requests:
      - get:
          url: "/api/v1/security/metrics"
          headers:
            Authorization: "Bearer {{ $randomString() }}"
      - post:
          url: "/api/v1/security/detect-anomalies"
          json:
            tenant_id: "{{ $randomString() }}"

# Run test
artillery run security-load-test.yml
```

---

**Next Steps**:
1. Deploy the security monitoring service
2. Configure alert channels
3. Customize security rules for your environment
4. Set up monitoring dashboards
5. Train your security team on the new system

For ongoing maintenance, see the [AUDIT_LOGGING_SYSTEM.md](./AUDIT_LOGGING_SYSTEM.md) troubleshooting section.
