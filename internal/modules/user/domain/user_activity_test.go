package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	
	"maagi/internal/shared/domain"
)

func TestNewUserActivity(t *testing.T) {
	userID := domain.NewID()
	tenantID := domain.NewID()
	
	activity := NewUserActivity(
		userID, tenantID,
		"login", "user",
		ActivityCategoryAuth,
		ActivitySeverityInfo,
	)
	
	assert.Equal(t, userID, activity.UserID)
	assert.Equal(t, tenantID, activity.TenantID)
	assert.Equal(t, "login", activity.Action)
	assert.Equal(t, "user", activity.Resource)
	assert.Equal(t, ActivityCategoryAuth, activity.Category)
	assert.Equal(t, ActivitySeverityInfo, activity.Severity)
	assert.Equal(t, ActivityStatusStarted, activity.Status)
	assert.NotZero(t, activity.StartedAt)
	assert.Nil(t, activity.CompletedAt)
	assert.Equal(t, 0.0, activity.RiskScore)
	assert.Empty(t, activity.Changes)
	assert.Empty(t, activity.SecurityFlags)
}

func TestUserActivity_SetResourceID(t *testing.T) {
	activity := NewUserActivity(
		domain.NewID(), domain.NewID(),
		"update", "property",
		ActivityCategoryProperty,
		ActivitySeverityInfo,
	)
	
	resourceID := domain.NewID()
	activity.SetResourceID(resourceID)
	
	assert.Equal(t, &resourceID, activity.ResourceID)
}

func TestUserActivity_SetDescription(t *testing.T) {
	activity := NewUserActivity(
		domain.NewID(), domain.NewID(),
		"update", "property",
		ActivityCategoryProperty,
		ActivitySeverityInfo,
	)
	
	description := "Updated property details"
	activity.SetDescription(description)
	
	assert.Equal(t, description, activity.Description)
}

func TestUserActivity_AddFieldChange(t *testing.T) {
	activity := NewUserActivity(
		domain.NewID(), domain.NewID(),
		"update", "property",
		ActivityCategoryProperty,
		ActivitySeverityInfo,
	)
	
	activity.AddFieldChange("price", 100000, 120000, "updated")
	
	assert.Len(t, activity.Changes, 1)
	change := activity.Changes[0]
	assert.Equal(t, "price", change.Field)
	assert.Equal(t, 100000, change.OldValue.GetValue())
	assert.Equal(t, 120000, change.NewValue.GetValue())
	assert.Equal(t, "updated", change.Action)
	
	// Check old/new values maps
	assert.Equal(t, 100000, activity.OldValues["price"])
	assert.Equal(t, 120000, activity.NewValues["price"])
}

func TestUserActivity_SetContextInfo(t *testing.T) {
	activity := NewUserActivity(
		domain.NewID(), domain.NewID(),
		"login", "user",
		ActivityCategoryAuth,
		ActivitySeverityInfo,
	)
	
	activity.SetContextInfo("192.168.1.1", "Mozilla/5.0...", "session-123", "req-456")
	
	assert.Equal(t, "192.168.1.1", activity.IPAddress)
	assert.Equal(t, "Mozilla/5.0...", activity.UserAgent)
	assert.Equal(t, "session-123", activity.SessionID)
	assert.Equal(t, "req-456", activity.RequestID)
}

func TestUserActivity_SetLocationInfo(t *testing.T) {
	activity := NewUserActivity(
		domain.NewID(), domain.NewID(),
		"login", "user",
		ActivityCategoryAuth,
		ActivitySeverityInfo,
	)
	
	location := LocationInfo{
		Country:   "Senegal",
		City:      "Dakar",
		Latitude:  14.7167,
		Longitude: -17.4677,
		Timezone:  "Africa/Dakar",
	}
	
	activity.SetLocationInfo(location)
	
	require.NotNil(t, activity.Location)
	assert.Equal(t, "Senegal", activity.Location.Country)
	assert.Equal(t, "Dakar", activity.Location.City)
	assert.Equal(t, 14.7167, activity.Location.Latitude)
	assert.Equal(t, -17.4677, activity.Location.Longitude)
	assert.Equal(t, "Africa/Dakar", activity.Location.Timezone)
}

func TestUserActivity_SetDeviceInfo(t *testing.T) {
	activity := NewUserActivity(
		domain.NewID(), domain.NewID(),
		"login", "user",
		ActivityCategoryAuth,
		ActivitySeverityInfo,
	)
	
	device := DeviceInfo{
		DeviceType: "desktop",
		OS:         "Windows",
		OSVersion:  "10",
		Browser:    "Chrome",
		IsMobile:   false,
		IsBot:      false,
	}
	
	activity.SetDeviceInfo(device)
	
	require.NotNil(t, activity.DeviceInfo)
	assert.Equal(t, "desktop", activity.DeviceInfo.DeviceType)
	assert.Equal(t, "Windows", activity.DeviceInfo.OS)
	assert.Equal(t, "Chrome", activity.DeviceInfo.Browser)
	assert.False(t, activity.DeviceInfo.IsMobile)
	assert.False(t, activity.DeviceInfo.IsBot)
}

func TestUserActivity_StatusTransitions(t *testing.T) {
	activity := NewUserActivity(
		domain.NewID(), domain.NewID(),
		"update", "property",
		ActivityCategoryProperty,
		ActivitySeverityInfo,
	)
	
	// Initially started
	assert.Equal(t, ActivityStatusStarted, activity.Status)
	assert.False(t, activity.IsCompleted())
	assert.False(t, activity.IsFailed())
	assert.False(t, activity.IsCancelled())
	
	// Mark as completed
	activity.MarkCompleted()
	assert.Equal(t, ActivityStatusCompleted, activity.Status)
	assert.True(t, activity.IsCompleted())
	assert.NotNil(t, activity.CompletedAt)
	assert.NotNil(t, activity.Duration)
	// The activity is completed immediately after creation, so the elapsed time can
	// be exactly zero — assert non-negative, not strictly positive (> 0 flaked when
	// StartedAt == CompletedAt at nanosecond resolution).
	assert.True(t, activity.Duration.Seconds() >= 0)
}

func TestUserActivity_MarkFailed(t *testing.T) {
	activity := NewUserActivity(
		domain.NewID(), domain.NewID(),
		"update", "property",
		ActivityCategoryProperty,
		ActivitySeverityInfo,
	)
	
	activity.MarkFailed("Database connection failed", "DB_CONN_ERR")
	
	assert.Equal(t, ActivityStatusFailed, activity.Status)
	assert.True(t, activity.IsFailed())
	assert.Equal(t, "Database connection failed", activity.ErrorMessage)
	assert.Equal(t, "DB_CONN_ERR", activity.ErrorCode)
	assert.NotNil(t, activity.CompletedAt)
	assert.NotNil(t, activity.Duration)
}

func TestUserActivity_MarkCancelled(t *testing.T) {
	activity := NewUserActivity(
		domain.NewID(), domain.NewID(),
		"update", "property",
		ActivityCategoryProperty,
		ActivitySeverityInfo,
	)
	
	activity.MarkCancelled()
	
	assert.Equal(t, ActivityStatusCancelled, activity.Status)
	assert.True(t, activity.IsCancelled())
	assert.NotNil(t, activity.CompletedAt)
	assert.NotNil(t, activity.Duration)
}

func TestUserActivity_AddSecurityFlag(t *testing.T) {
	activity := NewUserActivity(
		domain.NewID(), domain.NewID(),
		"login", "user",
		ActivityCategoryAuth,
		ActivitySeverityWarning,
	)
	
	activity.AddSecurityFlag("suspicious_login", "medium", "Login from unusual location")
	
	assert.Len(t, activity.SecurityFlags, 1)
	flag := activity.SecurityFlags[0]
	assert.Equal(t, "suspicious_login", flag.Type)
	assert.Equal(t, "medium", flag.Severity)
	assert.Equal(t, "Login from unusual location", flag.Description)
	assert.NotZero(t, flag.Timestamp)
	
	// Risk score should be updated
	assert.Equal(t, 3.0, activity.RiskScore) // Medium = 3 points
	
	// Add another flag
	activity.AddSecurityFlag("brute_force", "high", "Multiple failed login attempts")
	assert.Len(t, activity.SecurityFlags, 2)
	assert.Equal(t, 10.0, activity.RiskScore) // Medium (3) + High (7) = 10 points
}

func TestUserActivity_RiskScoreCalculation(t *testing.T) {
	activity := NewUserActivity(
		domain.NewID(), domain.NewID(),
		"login", "user",
		ActivityCategoryAuth,
		ActivitySeverityWarning,
	)
	
	// Test different severity levels
	activity.AddSecurityFlag("flag1", "low", "Low severity flag")
	assert.Equal(t, 1.0, activity.RiskScore)
	
	activity.AddSecurityFlag("flag2", "medium", "Medium severity flag")
	assert.Equal(t, 4.0, activity.RiskScore) // 1 + 3 = 4
	
	activity.AddSecurityFlag("flag3", "high", "High severity flag")
	assert.Equal(t, 11.0, activity.RiskScore) // 1 + 3 + 7 = 11
	
	activity.AddSecurityFlag("flag4", "critical", "Critical severity flag")
	assert.Equal(t, 26.0, activity.RiskScore) // 1 + 3 + 7 + 15 = 26
}

func TestUserActivity_RiskScoreCapping(t *testing.T) {
	activity := NewUserActivity(
		domain.NewID(), domain.NewID(),
		"login", "user",
		ActivityCategoryAuth,
		ActivitySeverityWarning,
	)
	
	// Add many critical flags to exceed 100
	for i := 0; i < 10; i++ {
		activity.AddSecurityFlag("critical_flag", "critical", "Critical issue")
	}
	
	// Should be capped at 100
	assert.Equal(t, 100.0, activity.RiskScore)
}

func TestUserActivity_AddComplianceFlag(t *testing.T) {
	activity := NewUserActivity(
		domain.NewID(), domain.NewID(),
		"data_access", "user",
		ActivityCategoryCompliance,
		ActivitySeverityInfo,
	)
	
	activity.AddComplianceFlag("gdpr_data_access")
	activity.AddComplianceFlag("audit_required")
	activity.AddComplianceFlag("gdpr_data_access") // Duplicate - should not be added
	
	assert.Len(t, activity.ComplianceFlags, 2)
	assert.Contains(t, activity.ComplianceFlags, "gdpr_data_access")
	assert.Contains(t, activity.ComplianceFlags, "audit_required")
}

func TestUserActivity_AddAuditEntry(t *testing.T) {
	activity := NewUserActivity(
		domain.NewID(), domain.NewID(),
		"update", "property",
		ActivityCategoryProperty,
		ActivitySeverityInfo,
	)
	
	userID := domain.NewID()
	details := map[string]interface{}{
		"field": "price",
		"old_value": 100000,
		"new_value": 120000,
	}
	
	activity.AddAuditEntry("field_updated", details, userID)
	
	assert.Len(t, activity.AuditTrail, 1)
	entry := activity.AuditTrail[0]
	assert.Equal(t, "field_updated", entry.Action)
	assert.Equal(t, details, entry.Details.GetValue())
	assert.Equal(t, userID, entry.UserID)
	assert.NotZero(t, entry.Timestamp)
}

func TestUserActivity_AddTag(t *testing.T) {
	activity := NewUserActivity(
		domain.NewID(), domain.NewID(),
		"login", "user",
		ActivityCategoryAuth,
		ActivitySeverityInfo,
	)
	
	activity.AddTag("automated")
	activity.AddTag("suspicious")
	activity.AddTag("automated") // Duplicate - should not be added
	
	assert.Len(t, activity.Tags, 2)
	assert.Contains(t, activity.Tags, "automated")
	assert.Contains(t, activity.Tags, "suspicious")
}

func TestUserActivity_SetMetadata(t *testing.T) {
	activity := NewUserActivity(
		domain.NewID(), domain.NewID(),
		"login", "user",
		ActivityCategoryAuth,
		ActivitySeverityInfo,
	)
	
	activity.SetMetadata("login_method", "password")
	activity.SetMetadata("client_version", "1.2.3")
	
	assert.Equal(t, "password", activity.Metadata["login_method"])
	assert.Equal(t, "1.2.3", activity.Metadata["client_version"])
}

func TestUserActivity_SetRelatedEntities(t *testing.T) {
	activity := NewUserActivity(
		domain.NewID(), domain.NewID(),
		"update", "property",
		ActivityCategoryProperty,
		ActivitySeverityInfo,
	)
	
	propertyID := domain.NewID()
	leaseID := domain.NewID()
	invoiceID := domain.NewID()
	workOrderID := domain.NewID()
	
	activity.SetRelatedProperty(propertyID)
	activity.SetRelatedLease(leaseID)
	activity.SetRelatedInvoice(invoiceID)
	activity.SetRelatedWorkOrder(workOrderID)
	
	assert.Equal(t, &propertyID, activity.PropertyID)
	assert.Equal(t, &leaseID, activity.LeaseID)
	assert.Equal(t, &invoiceID, activity.InvoiceID)
	assert.Equal(t, &workOrderID, activity.WorkOrderID)
}

func TestUserActivity_IsHighRisk(t *testing.T) {
	activity := NewUserActivity(
		domain.NewID(), domain.NewID(),
		"login", "user",
		ActivityCategoryAuth,
		ActivitySeverityInfo,
	)
	
	assert.False(t, activity.IsHighRisk())
	
	// Add enough security flags to make it high risk
	activity.AddSecurityFlag("flag1", "critical", "Critical issue")
	activity.AddSecurityFlag("flag2", "critical", "Another critical issue")
	activity.AddSecurityFlag("flag3", "critical", "Yet another critical issue")
	activity.AddSecurityFlag("flag4", "high", "High severity issue")
	
	assert.True(t, activity.IsHighRisk()) // Should be > 50
}

func TestUserActivity_HasFlags(t *testing.T) {
	activity := NewUserActivity(
		domain.NewID(), domain.NewID(),
		"login", "user",
		ActivityCategoryAuth,
		ActivitySeverityInfo,
	)
	
	assert.False(t, activity.HasSecurityFlags())
	assert.False(t, activity.HasComplianceFlags())
	
	activity.AddSecurityFlag("flag", "low", "Test flag")
	assert.True(t, activity.HasSecurityFlags())
	
	activity.AddComplianceFlag("gdpr_access")
	assert.True(t, activity.HasComplianceFlags())
}

func TestUserActivity_GetDurationSeconds(t *testing.T) {
	activity := NewUserActivity(
		domain.NewID(), domain.NewID(),
		"update", "property",
		ActivityCategoryProperty,
		ActivitySeverityInfo,
	)
	
	// Initially no duration
	assert.Equal(t, 0.0, activity.GetDurationSeconds())
	
	// Complete the activity
	time.Sleep(10 * time.Millisecond) // Small delay
	activity.MarkCompleted()
	
	assert.True(t, activity.GetDurationSeconds() > 0)
}

func TestUserActivity_GetSecurityFlagsBySeverity(t *testing.T) {
	activity := NewUserActivity(
		domain.NewID(), domain.NewID(),
		"login", "user",
		ActivityCategoryAuth,
		ActivitySeverityInfo,
	)
	
	activity.AddSecurityFlag("flag1", "low", "Low flag")
	activity.AddSecurityFlag("flag2", "high", "High flag")
	activity.AddSecurityFlag("flag3", "low", "Another low flag")
	
	flagsBySeverity := activity.GetSecurityFlagsBySeverity()
	
	assert.Len(t, flagsBySeverity["low"], 2)
	assert.Len(t, flagsBySeverity["high"], 1)
	assert.Empty(t, flagsBySeverity["medium"])
}

func TestUserActivity_GetActivitySummary(t *testing.T) {
	activity := NewUserActivity(
		domain.NewID(), domain.NewID(),
		"login", "user",
		ActivityCategoryAuth,
		ActivitySeverityInfo,
	)
	
	resourceID := domain.NewID()
	activity.SetResourceID(resourceID)
	activity.AddFieldChange("status", "offline", "online", "updated")
	activity.AddSecurityFlag("flag", "medium", "Test flag")
	activity.AddComplianceFlag("audit_required")
	activity.MarkCompleted()
	
	summary := activity.GetActivitySummary()
	
	assert.Equal(t, activity.ID.String(), summary["id"])
	assert.Equal(t, activity.UserID.String(), summary["user_id"])
	assert.Equal(t, "login", summary["action"])
	assert.Equal(t, "user", summary["resource"])
	assert.Equal(t, "auth", summary["category"])
	assert.Equal(t, "info", summary["severity"])
	assert.Equal(t, "completed", summary["status"])
	assert.Equal(t, resourceID.String(), summary["resource_id"])
	assert.NotZero(t, summary["started_at"])
	assert.NotZero(t, summary["completed_at"])
	assert.NotZero(t, summary["duration_seconds"])
	assert.Equal(t, 3.0, summary["risk_score"]) // Medium flag = 3 points
	assert.Equal(t, 1, summary["change_count"])
	assert.Equal(t, 1, summary["security_flags"])
	assert.Equal(t, 1, summary["compliance_flags"])
}