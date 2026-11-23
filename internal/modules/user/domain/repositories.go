package domain

import (
	"context"
	"time"

	"maagi/internal/shared/domain"
)

// UserRepository defines the interface for user data access
type UserRepository interface {
	FindByID(ctx context.Context, id domain.ID) (*User, error)
	FindByEmail(ctx context.Context, email domain.Email, tenantID domain.ID) (*User, error)
	FindByEmailGlobal(ctx context.Context, email domain.Email) (*User, error)
	FindAllByEmail(ctx context.Context, email domain.Email) ([]*User, error)
	FindByTenantID(ctx context.Context, tenantID domain.ID) ([]*User, error)
	Create(ctx context.Context, user *User) error
	Update(ctx context.Context, user *User) error
	Delete(ctx context.Context, id domain.ID) error
	List(ctx context.Context, limit, offset int) ([]*User, error)
	Count(ctx context.Context) (int64, error)
	// CountAgencyStaff counts the tenant's agency-staff seats (agency-category role,
	// excluding the agency owner) for the subscription-plan "users" quota.
	CountAgencyStaff(ctx context.Context, tenantID domain.ID) (int64, error)
	FindActiveUsersByRole(ctx context.Context, roleSlug string) ([]*User, error)
	FindByIDs(ctx context.Context, ids []domain.ID) ([]*User, error)
	UpdateLastLoginAt(ctx context.Context, userID domain.ID) error
}

// RoleRepository defines the interface for role data access
type RoleRepository interface {
	FindByID(ctx context.Context, id domain.ID) (*Role, error)
	FindBySlug(ctx context.Context, tenantID domain.ID, slug string) (*Role, error)
	FindByTenantID(ctx context.Context, tenantID domain.ID) ([]*Role, error)
	FindByCategory(ctx context.Context, tenantID domain.ID, category string) ([]*Role, error)
	Create(ctx context.Context, role *Role) error
	Update(ctx context.Context, role *Role) error
	Delete(ctx context.Context, id domain.ID) error
	List(ctx context.Context, limit, offset int) ([]*Role, error)
	AssignPermission(ctx context.Context, roleID domain.ID, permission Permission) error
	// AttachPermissionByID inserts a row into role_permissions directly,
	// bypassing GORM's many2many association which would UPSERT the parent
	// permission row and trigger RLS WITH CHECK violations from inside a
	// tenant context. Use this when adopting an existing global permission.
	// Idempotent via ON CONFLICT DO NOTHING.
	AttachPermissionByID(ctx context.Context, roleID, permissionID domain.ID) error
	// ListAttachedPermissionIDs returns the permission IDs currently attached
	// to a role via role_permissions (which has no RLS).
	ListAttachedPermissionIDs(ctx context.Context, roleID domain.ID) ([]domain.ID, error)
	RemovePermission(ctx context.Context, roleID domain.ID, permissionID domain.ID) error
	GetEffectivePermissions(ctx context.Context, roleID domain.ID) ([]string, error)
	// ListRolePermissionsBypassRLS reads via the app.list_role_permissions
	// SECURITY DEFINER function so the lookup ignores tenant RLS on
	// identity.permissions. Walks parent_role_id in SQL via WITH
	// RECURSIVE. Required by GetUserEffectivePermissions — see Bug #461
	// follow-up. Mirror of FindBySlugBypassRLS for the read side.
	ListRolePermissionsBypassRLS(ctx context.Context, roleID domain.ID) ([]Permission, error)
	FindSystemRoles(ctx context.Context) ([]*Role, error)
	// GetUserCountsByRoleIDs returns a map of role ID to active user count for the given tenant
	GetUserCountsByRoleIDs(ctx context.Context, tenantID domain.ID, roleIDs []domain.ID) (map[domain.ID]int, error)
	// GetPermissionCountsByRoleIDs returns a map of role ID to assigned permission count
	GetPermissionCountsByRoleIDs(ctx context.Context, roleIDs []domain.ID) (map[domain.ID]int, error)
}

// PermissionRepository defines the interface for permission data access
type PermissionRepository interface {
	FindByID(ctx context.Context, id domain.ID) (*Permission, error)
	FindBySlug(ctx context.Context, slug string) (*Permission, error)
	// FindBySlugBypassRLS reads via the app.find_permission_by_slug
	// SECURITY DEFINER function so the lookup ignores tenant RLS. Required by
	// RoleProvisioningHandler — see Bug #461.
	FindBySlugBypassRLS(ctx context.Context, slug string) (*Permission, error)
	FindByCategory(ctx context.Context, category string) ([]*Permission, error)
	Create(ctx context.Context, permission *Permission) error
	Update(ctx context.Context, permission *Permission) error
	Delete(ctx context.Context, id domain.ID) error
	List(ctx context.Context, limit, offset int) ([]*Permission, error)
}

// UserPreferencesRepository defines the contract for user preferences data access
type UserPreferencesRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, preferences *UserPreferences) error
	GetByUserID(ctx context.Context, userID, tenantID domain.ID) (*UserPreferences, error)
	Update(ctx context.Context, preferences *UserPreferences) error
	Delete(ctx context.Context, userID, tenantID domain.ID) error
	
	// Query operations
	GetByTenant(ctx context.Context, tenantID domain.ID) ([]*UserPreferences, error)
	GetUsersByTheme(ctx context.Context, theme Theme, tenantID domain.ID) ([]*UserPreferences, error)
	GetUsersByLanguage(ctx context.Context, language Language, tenantID domain.ID) ([]*UserPreferences, error)
	GetUsersWithNotificationsEnabled(ctx context.Context, tenantID domain.ID) ([]*UserPreferences, error)
	
	// Bulk operations
	UpdateNotificationPreferences(ctx context.Context, userIDs []domain.ID, tenantID domain.ID, preferences map[string]bool) error
	ResetToDefaults(ctx context.Context, userID, tenantID domain.ID) error
}

// UserCommunicationRepository defines the contract for user communication data access
type UserCommunicationRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, communication *UserCommunication) error
	GetByID(ctx context.Context, id, tenantID domain.ID) (*UserCommunication, error)
	Update(ctx context.Context, communication *UserCommunication) error
	Delete(ctx context.Context, id, tenantID domain.ID) error
	
	// Query operations
	GetByUserID(ctx context.Context, userID, tenantID domain.ID, limit, offset int) ([]*UserCommunication, error)
	GetByStatus(ctx context.Context, status MessageStatus, tenantID domain.ID, limit, offset int) ([]*UserCommunication, error)
	GetByChannel(ctx context.Context, channel Channel, tenantID domain.ID, limit, offset int) ([]*UserCommunication, error)
	GetByType(ctx context.Context, communicationType CommunicationType, tenantID domain.ID, limit, offset int) ([]*UserCommunication, error)
	GetByDateRange(ctx context.Context, startDate, endDate time.Time, tenantID domain.ID, limit, offset int) ([]*UserCommunication, error)
	
	// Thread operations
	GetByThreadID(ctx context.Context, threadID string, tenantID domain.ID) ([]*UserCommunication, error)
	GetReplies(ctx context.Context, parentID, tenantID domain.ID) ([]*UserCommunication, error)
	
	// Status operations
	GetPendingRetries(ctx context.Context, tenantID domain.ID) ([]*UserCommunication, error)
	GetFailedCommunications(ctx context.Context, tenantID domain.ID, since time.Time) ([]*UserCommunication, error)
	GetUndeliveredCommunications(ctx context.Context, tenantID domain.ID, olderThan time.Time) ([]*UserCommunication, error)
	
	// Analytics operations
	GetDeliveryStats(ctx context.Context, tenantID domain.ID, period time.Time) (map[string]interface{}, error)
	GetEngagementStats(ctx context.Context, userID, tenantID domain.ID, period time.Time) (map[string]interface{}, error)
	GetChannelPerformance(ctx context.Context, tenantID domain.ID, period time.Time) (map[string]interface{}, error)
	
	// Bulk operations
	MarkAsRead(ctx context.Context, communicationIDs []domain.ID, tenantID domain.ID) error
	MarkAsDelivered(ctx context.Context, communicationIDs []domain.ID, tenantID domain.ID) error
	BulkUpdateStatus(ctx context.Context, communicationIDs []domain.ID, status MessageStatus, tenantID domain.ID) error
	
	// Cleanup operations
	DeleteOldCommunications(ctx context.Context, tenantID domain.ID, olderThan time.Time) (int64, error)
	ArchiveCommunications(ctx context.Context, communicationIDs []domain.ID, tenantID domain.ID) error
}

// UserActivityRepository defines the contract for user activity data access
type UserActivityRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, activity *UserActivity) error
	GetByID(ctx context.Context, id, tenantID domain.ID) (*UserActivity, error)
	Update(ctx context.Context, activity *UserActivity) error
	Delete(ctx context.Context, id, tenantID domain.ID) error
	
	// Query operations
	GetByUserID(ctx context.Context, userID, tenantID domain.ID, limit, offset int) ([]*UserActivity, error)
	GetByAction(ctx context.Context, action string, tenantID domain.ID, limit, offset int) ([]*UserActivity, error)
	GetByResource(ctx context.Context, resource string, tenantID domain.ID, limit, offset int) ([]*UserActivity, error)
	GetByCategory(ctx context.Context, category ActivityCategory, tenantID domain.ID, limit, offset int) ([]*UserActivity, error)
	GetBySeverity(ctx context.Context, severity ActivitySeverity, tenantID domain.ID, limit, offset int) ([]*UserActivity, error)
	GetByStatus(ctx context.Context, status ActivityStatus, tenantID domain.ID, limit, offset int) ([]*UserActivity, error)
	GetByDateRange(ctx context.Context, startDate, endDate time.Time, tenantID domain.ID, limit, offset int) ([]*UserActivity, error)
	GetByResourceID(ctx context.Context, resourceID, tenantID domain.ID, limit, offset int) ([]*UserActivity, error)
	// GetByPropertyIDs is the portfolio-scoped read for Home/My Work's
	// "portfolio activity" block (Phase 3): activities whose property_id is in
	// propertyIDs (typically the properties a manager oversees, resolved by
	// the caller from property.properties.manager_id), newest first.
	GetByPropertyIDs(ctx context.Context, propertyIDs []domain.ID, tenantID domain.ID, limit, offset int) ([]*UserActivity, error)
	
	// Security and Risk operations
	GetHighRiskActivities(ctx context.Context, tenantID domain.ID, minRiskScore float64, limit, offset int) ([]*UserActivity, error)
	GetActivitiesWithSecurityFlags(ctx context.Context, tenantID domain.ID, limit, offset int) ([]*UserActivity, error)
	GetSuspiciousActivities(ctx context.Context, tenantID domain.ID, since time.Time) ([]*UserActivity, error)
	GetFailedActivities(ctx context.Context, tenantID domain.ID, since time.Time) ([]*UserActivity, error)
	
	// Session and IP operations
	GetBySessionID(ctx context.Context, sessionID string, tenantID domain.ID) ([]*UserActivity, error)
	GetByIPAddress(ctx context.Context, ipAddress string, tenantID domain.ID, limit, offset int) ([]*UserActivity, error)
	GetUniqueIPsForUser(ctx context.Context, userID, tenantID domain.ID, since time.Time) ([]string, error)
	
	// Analytics operations
	GetActivitySummary(ctx context.Context, userID, tenantID domain.ID, period time.Time) (map[string]interface{}, error)
	GetUserBehaviorAnalytics(ctx context.Context, userID, tenantID domain.ID, period time.Time) (map[string]interface{}, error)
	GetSecurityAnalytics(ctx context.Context, tenantID domain.ID, period time.Time) (map[string]interface{}, error)
	GetPerformanceMetrics(ctx context.Context, tenantID domain.ID, period time.Time) (map[string]interface{}, error)
	
	// Audit Trail operations
	GetAuditTrail(ctx context.Context, resourceType, resourceID string, tenantID domain.ID) ([]*UserActivity, error)
	GetComplianceReport(ctx context.Context, tenantID domain.ID, startDate, endDate time.Time) ([]*UserActivity, error)
	GetUserAccessLog(ctx context.Context, userID, tenantID domain.ID, startDate, endDate time.Time) ([]*UserActivity, error)
	
	// Search operations
	SearchActivities(ctx context.Context, query string, tenantID domain.ID, filters map[string]interface{}, limit, offset int) ([]*UserActivity, error)
	GetActivitiesByFilters(ctx context.Context, filters ActivityFilters, tenantID domain.ID, limit, offset int) ([]*UserActivity, error)
	
	// Bulk operations
	BulkCreate(ctx context.Context, activities []*UserActivity) error
	BulkUpdateStatus(ctx context.Context, activityIDs []domain.ID, status ActivityStatus, tenantID domain.ID) error
	
	// Cleanup operations
	DeleteOldActivities(ctx context.Context, tenantID domain.ID, olderThan time.Time) (int64, error)
	ArchiveActivities(ctx context.Context, activityIDs []domain.ID, tenantID domain.ID) error
	
	// Statistics operations
	GetActivityCounts(ctx context.Context, tenantID domain.ID, groupBy string, period time.Time) (map[string]int64, error)
	GetTopActions(ctx context.Context, tenantID domain.ID, period time.Time, limit int) ([]ActionCount, error)
	GetTopResources(ctx context.Context, tenantID domain.ID, period time.Time, limit int) ([]ResourceCount, error)
	GetUserActivityTrends(ctx context.Context, userID, tenantID domain.ID, period time.Time) (map[string]interface{}, error)
}

// ActivityFilters represents filters for activity queries
type ActivityFilters struct {
	UserIDs        []domain.ID        `json:"user_ids,omitempty"`
	Actions        []string           `json:"actions,omitempty"`
	Resources      []string           `json:"resources,omitempty"`
	Categories     []ActivityCategory `json:"categories,omitempty"`
	Severities     []ActivitySeverity `json:"severities,omitempty"`
	Statuses       []ActivityStatus   `json:"statuses,omitempty"`
	IPAddresses    []string           `json:"ip_addresses,omitempty"`
	MinRiskScore   *float64           `json:"min_risk_score,omitempty"`
	MaxRiskScore   *float64           `json:"max_risk_score,omitempty"`
	HasSecurityFlags bool             `json:"has_security_flags,omitempty"`
	HasComplianceFlags bool           `json:"has_compliance_flags,omitempty"`
	StartDate      *time.Time         `json:"start_date,omitempty"`
	EndDate        *time.Time         `json:"end_date,omitempty"`
	Tags           []string           `json:"tags,omitempty"`
}

// ActionCount represents action count statistics
type ActionCount struct {
	Action string `json:"action"`
	Count  int64  `json:"count"`
}

// ResourceCount represents resource count statistics
type ResourceCount struct {
	Resource string `json:"resource"`
	Count    int64  `json:"count"`
}

// UserAnalytics represents user analytics data
type UserAnalytics struct {
	TotalActivities     int64              `json:"total_activities"`
	UniqueActions       int64              `json:"unique_actions"`
	UniqueResources     int64              `json:"unique_resources"`
	AverageRiskScore    float64            `json:"average_risk_score"`
	HighRiskActivities  int64              `json:"high_risk_activities"`
	FailedActivities    int64              `json:"failed_activities"`
	MostUsedActions     []ActionCount      `json:"most_used_actions"`
	MostAccessedResources []ResourceCount  `json:"most_accessed_resources"`
	ActivityTimeline    map[string]int64   `json:"activity_timeline"`
	CategoryBreakdown   map[string]int64   `json:"category_breakdown"`
	SeverityBreakdown   map[string]int64   `json:"severity_breakdown"`
}

// CommunicationAnalytics represents communication analytics data
type CommunicationAnalytics struct {
	TotalCommunications   int64              `json:"total_communications"`
	DeliveryRate         float64            `json:"delivery_rate"`
	ReadRate             float64            `json:"read_rate"`
	ClickRate            float64            `json:"click_rate"`
	BounceRate           float64            `json:"bounce_rate"`
	AverageDeliveryTime  float64            `json:"average_delivery_time"`
	ChannelBreakdown     map[string]int64   `json:"channel_breakdown"`
	TypeBreakdown        map[string]int64   `json:"type_breakdown"`
	StatusBreakdown      map[string]int64   `json:"status_breakdown"`
	EngagementTrends     map[string]float64 `json:"engagement_trends"`
}

// CommunicationFilters represents filters for communication queries
type CommunicationFilters struct {
	UserIDs     []domain.ID           `json:"user_ids,omitempty"`
	Channel     *Channel              `json:"channel,omitempty"`
	Type        *CommunicationType    `json:"type,omitempty"`
	Status      *MessageStatus        `json:"status,omitempty"`
	Direction   *Direction            `json:"direction,omitempty"`
	Priority    *Priority             `json:"priority,omitempty"`
	DateFrom    *time.Time            `json:"date_from,omitempty"`
	DateTo      *time.Time            `json:"date_to,omitempty"`
	HasAttachments bool               `json:"has_attachments,omitempty"`
	Tags        []string              `json:"tags,omitempty"`
}

// TenantMembershipRepository defines the contract for tenant membership data access.
// Memberships link a single user identity to one or more tenants.
type TenantMembershipRepository interface {
	// Create persists a new membership record.
	Create(ctx context.Context, membership *TenantMembership) error

	// FindByUserID returns all memberships for a given user (across all tenants).
	FindByUserID(ctx context.Context, userID domain.ID) ([]*TenantMembership, error)

	// FindByUserAndTenant returns the membership for a specific user/tenant pair,
	// or domain.ErrNotFound if no record exists.
	FindByUserAndTenant(ctx context.Context, userID, tenantID domain.ID) (*TenantMembership, error)

	// FindActiveByEmail returns all active memberships for the user with the given email.
	// Uses the SECURITY DEFINER function to bypass RLS so it is safe to call before
	// tenant context is established (e.g. during authentication).
	FindActiveByEmail(ctx context.Context, email string) ([]*TenantMembership, error)

	// UpdateStatus changes the status of a membership (active / suspended / removed).
	UpdateStatus(ctx context.Context, id domain.ID, status string) error
}

// OnboardingProgressRepository defines the contract for onboarding progress data access
type OnboardingProgressRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, progress *OnboardingProgress) error
	GetByUserID(ctx context.Context, userID, tenantID domain.ID) (*OnboardingProgress, error)
	Update(ctx context.Context, progress *OnboardingProgress) error
	Delete(ctx context.Context, userID, tenantID domain.ID) error

	// Query operations
	GetByTenant(ctx context.Context, tenantID domain.ID) ([]*OnboardingProgress, error)
	GetIncompleteByTenant(ctx context.Context, tenantID domain.ID) ([]*OnboardingProgress, error)
	GetByCurrentStep(ctx context.Context, step OnboardingStep, tenantID domain.ID) ([]*OnboardingProgress, error)

	// Analytics operations
	GetCompletionStats(ctx context.Context, tenantID domain.ID) (map[string]interface{}, error)
}