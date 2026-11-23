package interfaces

import (
	"context"
	"time"

	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/modules/user/application/services"
)

// UserActivityServiceInterface defines the interface for user activity service
type UserActivityServiceInterface interface {
	// Core activity tracking
	TrackActivity(ctx context.Context, userID, tenantID domain.ID, action, resource string, category userDomain.ActivityCategory, severity userDomain.ActivitySeverity) (*userDomain.UserActivity, error)
	TrackActivityWithDetails(ctx context.Context, userID, tenantID domain.ID, action, resource string, category userDomain.ActivityCategory, severity userDomain.ActivitySeverity, description string, resourceID *domain.ID, changes []userDomain.FieldChange, contextInfo services.ActivityContext) (*userDomain.UserActivity, error)
	CompleteActivity(ctx context.Context, activityID, tenantID domain.ID) error
	FailActivity(ctx context.Context, activityID, tenantID domain.ID, errorMessage, errorCode string) error
	AddSecurityFlag(ctx context.Context, activityID, tenantID domain.ID, flagType, severity, description string) error
	
	// Query methods
	GetUserActivities(ctx context.Context, userID, tenantID domain.ID, limit, offset int) ([]*userDomain.UserActivity, error)
	GetActivitiesByFilters(ctx context.Context, filters userDomain.ActivityFilters, tenantID domain.ID, limit, offset int) ([]*userDomain.UserActivity, error)
	GetHighRiskActivities(ctx context.Context, tenantID domain.ID, minRiskScore float64, limit, offset int) ([]*userDomain.UserActivity, error)
	GetSuspiciousActivities(ctx context.Context, tenantID domain.ID, since time.Time) ([]*userDomain.UserActivity, error)
	GetAuditTrail(ctx context.Context, resourceType string, resourceID, tenantID domain.ID) ([]*userDomain.UserActivity, error)
	
	// Analytics methods
	GetUserAnalytics(ctx context.Context, userID, tenantID domain.ID, period time.Time) (map[string]interface{}, error)
	GetSecurityAnalytics(ctx context.Context, tenantID domain.ID, period time.Time) (map[string]interface{}, error)
	GetPerformanceMetrics(ctx context.Context, tenantID domain.ID, period time.Time) (map[string]interface{}, error)
	
	// Utility methods
	BulkTrackActivities(ctx context.Context, activities []*userDomain.UserActivity) error
	SearchActivities(ctx context.Context, query string, tenantID domain.ID, filters map[string]interface{}, limit, offset int) ([]*userDomain.UserActivity, error)
	GetTopActions(ctx context.Context, tenantID domain.ID, period time.Time, limit int) ([]userDomain.ActionCount, error)
	GetTopResources(ctx context.Context, tenantID domain.ID, period time.Time, limit int) ([]userDomain.ResourceCount, error)
	CleanupOldActivities(ctx context.Context, tenantID domain.ID, retentionPeriod time.Duration) (int64, error)
	DetectSuspiciousActivity(ctx context.Context, userID, tenantID domain.ID, timeWindow time.Duration) ([]services.SuspiciousPattern, error)
	GenerateComplianceReport(ctx context.Context, tenantID domain.ID, startDate, endDate time.Time) (*services.ComplianceReport, error)
}