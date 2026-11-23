package services

import (
	"context"
	"fmt"
	"time"

	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// UserActivityService handles user activity tracking business logic
type UserActivityService struct {
	activityRepo userDomain.UserActivityRepository
}

// NewUserActivityService creates a new user activity service
func NewUserActivityService(activityRepo userDomain.UserActivityRepository) *UserActivityService {
	return &UserActivityService{
		activityRepo: activityRepo,
	}
}

// TrackActivity tracks a user activity
func (s *UserActivityService) TrackActivity(
	ctx context.Context,
	userID, tenantID domain.ID,
	action, resource string,
	category userDomain.ActivityCategory,
	severity userDomain.ActivitySeverity,
) (*userDomain.UserActivity, error) {
	activity := userDomain.NewUserActivity(userID, tenantID, action, resource, category, severity)
	
	if err := s.activityRepo.Create(ctx, activity); err != nil {
		return nil, fmt.Errorf("failed to track activity: %w", err)
	}
	
	return activity, nil
}

// TrackActivityWithDetails tracks a user activity with additional details
func (s *UserActivityService) TrackActivityWithDetails(
	ctx context.Context,
	userID, tenantID domain.ID,
	action, resource string,
	category userDomain.ActivityCategory,
	severity userDomain.ActivitySeverity,
	description string,
	resourceID *domain.ID,
	changes []userDomain.FieldChange,
	contextInfo ActivityContext,
) (*userDomain.UserActivity, error) {
	activity := userDomain.NewUserActivity(userID, tenantID, action, resource, category, severity)
	
	activity.SetDescription(description)
	
	if resourceID != nil {
		activity.SetResourceID(*resourceID)
	}
	
	// Add field changes
	for _, change := range changes {
		activity.AddFieldChange(change.Field, change.OldValue, change.NewValue, change.Action)
	}
	
	// Set context information
	activity.SetContextInfo(
		contextInfo.IPAddress,
		contextInfo.UserAgent,
		contextInfo.SessionID,
		contextInfo.RequestID,
	)
	
	// Set location and device info if available
	if contextInfo.Location != nil {
		activity.SetLocationInfo(*contextInfo.Location)
	}
	
	if contextInfo.Device != nil {
		activity.SetDeviceInfo(*contextInfo.Device)
	}
	
	// Add tags
	for _, tag := range contextInfo.Tags {
		activity.AddTag(tag)
	}
	
	// Set metadata
	for key, value := range contextInfo.Metadata {
		activity.SetMetadata(key, value)
	}
	
	if err := s.activityRepo.Create(ctx, activity); err != nil {
		return nil, fmt.Errorf("failed to track detailed activity: %w", err)
	}
	
	return activity, nil
}

// CompleteActivity marks an activity as completed
func (s *UserActivityService) CompleteActivity(
	ctx context.Context,
	activityID, tenantID domain.ID,
) error {
	activity, err := s.activityRepo.GetByID(ctx, activityID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to get activity: %w", err)
	}
	
	activity.MarkCompleted()
	
	if err := s.activityRepo.Update(ctx, activity); err != nil {
		return fmt.Errorf("failed to complete activity: %w", err)
	}
	
	return nil
}

// FailActivity marks an activity as failed
func (s *UserActivityService) FailActivity(
	ctx context.Context,
	activityID, tenantID domain.ID,
	errorMessage, errorCode string,
) error {
	activity, err := s.activityRepo.GetByID(ctx, activityID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to get activity: %w", err)
	}
	
	activity.MarkFailed(errorMessage, errorCode)
	
	if err := s.activityRepo.Update(ctx, activity); err != nil {
		return fmt.Errorf("failed to mark activity as failed: %w", err)
	}
	
	return nil
}

// AddSecurityFlag adds a security flag to an activity
func (s *UserActivityService) AddSecurityFlag(
	ctx context.Context,
	activityID, tenantID domain.ID,
	flagType, severity, description string,
) error {
	activity, err := s.activityRepo.GetByID(ctx, activityID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to get activity: %w", err)
	}
	
	activity.AddSecurityFlag(flagType, severity, description)
	
	if err := s.activityRepo.Update(ctx, activity); err != nil {
		return fmt.Errorf("failed to add security flag: %w", err)
	}
	
	return nil
}

// GetUserActivities retrieves activities for a user
func (s *UserActivityService) GetUserActivities(
	ctx context.Context,
	userID, tenantID domain.ID,
	limit, offset int,
) ([]*userDomain.UserActivity, error) {
	return s.activityRepo.GetByUserID(ctx, userID, tenantID, limit, offset)
}

// GetActivitiesByFilters retrieves activities by filters
func (s *UserActivityService) GetActivitiesByFilters(
	ctx context.Context,
	filters userDomain.ActivityFilters,
	tenantID domain.ID,
	limit, offset int,
) ([]*userDomain.UserActivity, error) {
	return s.activityRepo.GetActivitiesByFilters(ctx, filters, tenantID, limit, offset)
}

// GetActivitiesByPropertyIDs retrieves activities scoped to a set of
// properties (Home/My Work "portfolio activity" block, Phase 3), newest first.
func (s *UserActivityService) GetActivitiesByPropertyIDs(
	ctx context.Context,
	propertyIDs []domain.ID,
	tenantID domain.ID,
	limit, offset int,
) ([]*userDomain.UserActivity, error) {
	return s.activityRepo.GetByPropertyIDs(ctx, propertyIDs, tenantID, limit, offset)
}

// GetHighRiskActivities retrieves high-risk activities
func (s *UserActivityService) GetHighRiskActivities(
	ctx context.Context,
	tenantID domain.ID,
	minRiskScore float64,
	limit, offset int,
) ([]*userDomain.UserActivity, error) {
	return s.activityRepo.GetHighRiskActivities(ctx, tenantID, minRiskScore, limit, offset)
}

// GetSuspiciousActivities retrieves suspicious activities
func (s *UserActivityService) GetSuspiciousActivities(
	ctx context.Context,
	tenantID domain.ID,
	since time.Time,
) ([]*userDomain.UserActivity, error) {
	return s.activityRepo.GetSuspiciousActivities(ctx, tenantID, since)
}

// GetAuditTrail retrieves audit trail for a resource
func (s *UserActivityService) GetAuditTrail(
	ctx context.Context,
	resourceType string,
	resourceID, tenantID domain.ID,
) ([]*userDomain.UserActivity, error) {
	return s.activityRepo.GetAuditTrail(ctx, resourceType, resourceID.String(), tenantID)
}

// GetUserAnalytics retrieves user activity analytics
func (s *UserActivityService) GetUserAnalytics(
	ctx context.Context,
	userID, tenantID domain.ID,
	period time.Time,
) (map[string]interface{}, error) {
	summary, err := s.activityRepo.GetActivitySummary(ctx, userID, tenantID, period)
	if err != nil {
		return nil, fmt.Errorf("failed to get activity summary: %w", err)
	}
	
	behavior, err := s.activityRepo.GetUserBehaviorAnalytics(ctx, userID, tenantID, period)
	if err != nil {
		return nil, fmt.Errorf("failed to get behavior analytics: %w", err)
	}
	
	trends, err := s.activityRepo.GetUserActivityTrends(ctx, userID, tenantID, period)
	if err != nil {
		return nil, fmt.Errorf("failed to get activity trends: %w", err)
	}
	
	result := make(map[string]interface{})
	result["summary"] = summary
	result["behavior"] = behavior
	result["trends"] = trends
	
	return result, nil
}

// GetSecurityAnalytics retrieves security analytics
func (s *UserActivityService) GetSecurityAnalytics(
	ctx context.Context,
	tenantID domain.ID,
	period time.Time,
) (map[string]interface{}, error) {
	return s.activityRepo.GetSecurityAnalytics(ctx, tenantID, period)
}

// GetPerformanceMetrics retrieves performance metrics
func (s *UserActivityService) GetPerformanceMetrics(
	ctx context.Context,
	tenantID domain.ID,
	period time.Time,
) (map[string]interface{}, error) {
	return s.activityRepo.GetPerformanceMetrics(ctx, tenantID, period)
}

// BulkTrackActivities tracks multiple activities at once
func (s *UserActivityService) BulkTrackActivities(
	ctx context.Context,
	activities []*userDomain.UserActivity,
) error {
	return s.activityRepo.BulkCreate(ctx, activities)
}

// SearchActivities searches activities
func (s *UserActivityService) SearchActivities(
	ctx context.Context,
	query string,
	tenantID domain.ID,
	filters map[string]interface{},
	limit, offset int,
) ([]*userDomain.UserActivity, error) {
	return s.activityRepo.SearchActivities(ctx, query, tenantID, filters, limit, offset)
}

// GetTopActions retrieves top actions
func (s *UserActivityService) GetTopActions(
	ctx context.Context,
	tenantID domain.ID,
	period time.Time,
	limit int,
) ([]userDomain.ActionCount, error) {
	return s.activityRepo.GetTopActions(ctx, tenantID, period, limit)
}

// GetTopResources retrieves top resources
func (s *UserActivityService) GetTopResources(
	ctx context.Context,
	tenantID domain.ID,
	period time.Time,
	limit int,
) ([]userDomain.ResourceCount, error) {
	return s.activityRepo.GetTopResources(ctx, tenantID, period, limit)
}

// CleanupOldActivities removes old activity records
func (s *UserActivityService) CleanupOldActivities(
	ctx context.Context,
	tenantID domain.ID,
	retentionPeriod time.Duration,
) (int64, error) {
	cutoffDate := time.Now().UTC().Add(-retentionPeriod)
	return s.activityRepo.DeleteOldActivities(ctx, tenantID, cutoffDate)
}

// DetectSuspiciousActivity analyzes activities for suspicious patterns
func (s *UserActivityService) DetectSuspiciousActivity(
	ctx context.Context,
	userID, tenantID domain.ID,
	timeWindow time.Duration,
) ([]SuspiciousPattern, error) {
	since := time.Now().UTC().Add(-timeWindow)
	activities, err := s.activityRepo.GetByUserID(ctx, userID, tenantID, 1000, 0) // Get recent activities
	if err != nil {
		return nil, fmt.Errorf("failed to get user activities: %w", err)
	}
	
	var patterns []SuspiciousPattern
	
	// Check for unusual IP addresses
	ipCounts := make(map[string]int)
	for _, activity := range activities {
		if activity.StartedAt.After(since) && activity.IPAddress != "" {
			ipCounts[activity.IPAddress]++
		}
	}
	
	if len(ipCounts) > 5 { // More than 5 different IPs in time window
		patterns = append(patterns, SuspiciousPattern{
			Type:        "multiple_ip_addresses",
			Severity:    "medium",
			Description: fmt.Sprintf("User accessed from %d different IP addresses", len(ipCounts)),
			Count:       len(ipCounts),
		})
	}
	
	// Check for high-frequency actions
	actionCounts := make(map[string]int)
	for _, activity := range activities {
		if activity.StartedAt.After(since) {
			actionCounts[activity.Action]++
		}
	}
	
	for action, count := range actionCounts {
		if count > 100 { // More than 100 of same action in time window
			patterns = append(patterns, SuspiciousPattern{
				Type:        "high_frequency_action",
				Severity:    "high",
				Description: fmt.Sprintf("High frequency of '%s' actions", action),
				Count:       count,
				Action:      action,
			})
		}
	}
	
	// Check for failed activities
	failedCount := 0
	for _, activity := range activities {
		if activity.StartedAt.After(since) && activity.IsFailed() {
			failedCount++
		}
	}
	
	if failedCount > 20 { // More than 20 failed activities
		patterns = append(patterns, SuspiciousPattern{
			Type:        "high_failure_rate",
			Severity:    "medium",
			Description: "High number of failed activities",
			Count:       failedCount,
		})
	}
	
	return patterns, nil
}

// GenerateComplianceReport generates a compliance report
func (s *UserActivityService) GenerateComplianceReport(
	ctx context.Context,
	tenantID domain.ID,
	startDate, endDate time.Time,
) (*ComplianceReport, error) {
	activities, err := s.activityRepo.GetComplianceReport(ctx, tenantID, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to get compliance report: %w", err)
	}
	
	report := &ComplianceReport{
		TenantID:    tenantID,
		StartDate:   startDate,
		EndDate:     endDate,
		GeneratedAt: time.Now().UTC(),
		Activities:  activities,
		Summary: ComplianceSummary{
			TotalActivities:           len(activities),
			ActivitiesWithFlags:       0,
			UniqueUsers:              make(map[domain.ID]bool),
			CategoryBreakdown:        make(map[string]int),
			SeverityBreakdown:        make(map[string]int),
			ComplianceFlagBreakdown:  make(map[string]int),
		},
	}
	
	// Calculate summary statistics
	for _, activity := range activities {
		report.Summary.UniqueUsers[activity.UserID] = true
		report.Summary.CategoryBreakdown[string(activity.Category)]++
		report.Summary.SeverityBreakdown[string(activity.Severity)]++
		
		if len(activity.ComplianceFlags) > 0 {
			report.Summary.ActivitiesWithFlags++
			for _, flag := range activity.ComplianceFlags {
				report.Summary.ComplianceFlagBreakdown[flag]++
			}
		}
	}
	
	report.Summary.UniqueUserCount = len(report.Summary.UniqueUsers)
	
	return report, nil
}

// ActivityContext holds context information for activity tracking
type ActivityContext struct {
	IPAddress string                     `json:"ip_address"`
	UserAgent string                     `json:"user_agent"`
	SessionID string                     `json:"session_id"`
	RequestID string                     `json:"request_id"`
	Location  *userDomain.LocationInfo       `json:"location,omitempty"`
	Device    *userDomain.DeviceInfo         `json:"device,omitempty"`
	Tags      []string                   `json:"tags"`
	Metadata  domain.JSONMap             `json:"metadata"`
}

// SuspiciousPattern represents a suspicious activity pattern
type SuspiciousPattern struct {
	Type        string `json:"type"`
	Severity    string `json:"severity"`
	Description string `json:"description"`
	Count       int    `json:"count"`
	Action      string `json:"action,omitempty"`
	Resource    string `json:"resource,omitempty"`
}

// ComplianceReport represents a compliance report
type ComplianceReport struct {
	TenantID    domain.ID                `json:"tenant_id"`
	StartDate   time.Time                `json:"start_date"`
	EndDate     time.Time                `json:"end_date"`
	GeneratedAt time.Time                `json:"generated_at"`
	Activities  []*userDomain.UserActivity   `json:"activities"`
	Summary     ComplianceSummary        `json:"summary"`
}

// ComplianceSummary represents compliance report summary
type ComplianceSummary struct {
	TotalActivities          int                    `json:"total_activities"`
	ActivitiesWithFlags      int                    `json:"activities_with_flags"`
	UniqueUsers              map[domain.ID]bool     `json:"-"`
	UniqueUserCount          int                    `json:"unique_user_count"`
	CategoryBreakdown        map[string]int         `json:"category_breakdown"`
	SeverityBreakdown        map[string]int         `json:"severity_breakdown"`
	ComplianceFlagBreakdown  map[string]int         `json:"compliance_flag_breakdown"`
}