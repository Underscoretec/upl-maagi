package domain

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"maagi/internal/shared/domain"
)

// StringArrayDB is a custom type that properly serializes to PostgreSQL text arrays
type StringArrayDB []string

// Value implements driver.Valuer interface for GORM
func (s StringArrayDB) Value() (driver.Value, error) {
	if len(s) == 0 {
		return "{}", nil
	}

	// Format as PostgreSQL array literal
	var elements []string
	for _, item := range s {
		// Escape quotes and wrap in quotes
		escaped := strings.ReplaceAll(item, `"`, `\"`)
		elements = append(elements, fmt.Sprintf(`"%s"`, escaped))
	}

	return fmt.Sprintf("{%s}", strings.Join(elements, ",")), nil
}

// Scan implements sql.Scanner interface for GORM
func (s *StringArrayDB) Scan(value interface{}) error {
	if value == nil {
		*s = StringArrayDB{}
		return nil
	}

	switch v := value.(type) {
	case []byte:
		return s.scanBytes(v)
	case string:
		return s.scanBytes([]byte(v))
	case []string:
		*s = StringArrayDB(v)
		return nil
	default:
		return fmt.Errorf("cannot scan %T into StringArrayDB", value)
	}
}

func (s *StringArrayDB) scanBytes(value []byte) error {
	str := string(value)
	if str == "{}" {
		*s = StringArrayDB{}
		return nil
	}

	// Remove braces and split by comma
	str = strings.Trim(str, "{}")
	if str == "" {
		*s = StringArrayDB{}
		return nil
	}

	parts := strings.Split(str, ",")
	result := make([]string, len(parts))
	for i, part := range parts {
		// Remove quotes and unescape
		part = strings.Trim(part, `"`)
		part = strings.ReplaceAll(part, `\"`, `"`)
		result[i] = part
	}

	*s = StringArrayDB(result)
	return nil
}

// UserActivity represents user activity tracking and audit logs
type UserActivity struct {
	domain.Entity
	UserID domain.ID `json:"user_id"`

	// Activity Information
	Action     string           `json:"action"`
	Resource   string           `json:"resource"`
	ResourceID *domain.ID       `json:"resource_id,omitempty"`
	Category   ActivityCategory `json:"category"`
	Severity   ActivitySeverity `json:"severity"`

	// Activity Details
	Description string         `json:"description"`
	Changes     []FieldChange  `json:"changes"`
	OldValues   domain.JSONMap `json:"old_values"`
	NewValues   domain.JSONMap `json:"new_values"`

	// Context Information
	IPAddress string `json:"ip_address"`
	UserAgent string `json:"user_agent"`
	SessionID string `json:"session_id"`
	RequestID string `json:"request_id"`

	// Location and Device
	Location   *LocationInfo `json:"location,omitempty"`
	DeviceInfo *DeviceInfo   `json:"device_info,omitempty"`

	// Timing Information
	Duration    *time.Duration `json:"duration,omitempty"`
	StartedAt   time.Time      `json:"started_at"`
	CompletedAt *time.Time     `json:"completed_at,omitempty"`

	// Result Information
	Status       ActivityStatus `json:"status"`
	ErrorMessage string         `json:"error_message"`
	ErrorCode    string         `json:"error_code"`

	// Related Entities
	PropertyID  *domain.ID `json:"property_id,omitempty"`
	LeaseID     *domain.ID `json:"lease_id,omitempty"`
	InvoiceID   *domain.ID `json:"invoice_id,omitempty"`
	WorkOrderID *domain.ID `json:"work_order_id,omitempty"`

	// Security Information
	RiskScore     float64        `json:"risk_score"`
	SecurityFlags []SecurityFlag `json:"security_flags"`

	// Metadata and Tags
	Tags     StringArrayDB  `json:"tags"`
	Metadata domain.JSONMap `json:"metadata"`

	// Compliance and Audit
	ComplianceFlags StringArrayDB `json:"compliance_flags"`
	AuditTrail      []AuditEntry  `json:"audit_trail"`
}

// ActivityCategory represents the category of activity
type ActivityCategory string

const (
	ActivityCategoryAuth        ActivityCategory = "auth"
	ActivityCategoryProperty    ActivityCategory = "property"
	ActivityCategoryRental      ActivityCategory = "rental"
	ActivityCategoryFinancial   ActivityCategory = "financial"
	ActivityCategoryMaintenance ActivityCategory = "maintenance"
	ActivityCategoryUser        ActivityCategory = "user"
	ActivityCategorySystem      ActivityCategory = "system"
	ActivityCategorySecurity    ActivityCategory = "security"
	ActivityCategoryCompliance  ActivityCategory = "compliance"
	ActivityCategoryIntegration ActivityCategory = "integration"
)

// ActivitySeverity represents the severity of the activity
type ActivitySeverity string

const (
	ActivitySeverityInfo     ActivitySeverity = "info"
	ActivitySeverityWarning  ActivitySeverity = "warning"
	ActivitySeverityError    ActivitySeverity = "error"
	ActivitySeverityCritical ActivitySeverity = "critical"
)

// ActivityStatus represents the status of the activity
type ActivityStatus string

const (
	ActivityStatusStarted   ActivityStatus = "started"
	ActivityStatusCompleted ActivityStatus = "completed"
	ActivityStatusFailed    ActivityStatus = "failed"
	ActivityStatusCancelled ActivityStatus = "cancelled"
)

// FieldValue is a custom type that can serialize any value to JSON for database storage
type FieldValue struct {
	value interface{}
}

// NewFieldValue creates a new FieldValue
func NewFieldValue(value interface{}) FieldValue {
	return FieldValue{value: value}
}

// Value implements driver.Valuer interface for GORM
func (f FieldValue) Value() (driver.Value, error) {
	if f.value == nil {
		return nil, nil
	}
	return json.Marshal(f.value)
}

// Scan implements sql.Scanner interface for GORM
func (f *FieldValue) Scan(value interface{}) error {
	if value == nil {
		f.value = nil
		return nil
	}

	switch v := value.(type) {
	case []byte:
		return json.Unmarshal(v, &f.value)
	case string:
		return json.Unmarshal([]byte(v), &f.value)
	default:
		return fmt.Errorf("cannot scan %T into FieldValue", value)
	}
}

// GetValue returns the underlying value
func (f FieldValue) GetValue() interface{} {
	return f.value
}

// MarshalJSON implements json.Marshaler
func (f FieldValue) MarshalJSON() ([]byte, error) {
	return json.Marshal(f.value)
}

// UnmarshalJSON implements json.Unmarshaler
func (f *FieldValue) UnmarshalJSON(data []byte) error {
	return json.Unmarshal(data, &f.value)
}

// FieldChange represents a change to a specific field
type FieldChange struct {
	Field    string     `json:"field"`
	OldValue FieldValue `json:"old_value"`
	NewValue FieldValue `json:"new_value"`
	Action   string     `json:"action"` // created, updated, deleted
}

// LocationInfo represents user location information
type LocationInfo struct {
	Country   string  `json:"country"`
	Region    string  `json:"region"`
	City      string  `json:"city"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Timezone  string  `json:"timezone"`
	ISP       string  `json:"isp"`
}

// DeviceInfo represents user device information
type DeviceInfo struct {
	DeviceType     string `json:"device_type"` // desktop, mobile, tablet
	OS             string `json:"os"`          // Windows, macOS, iOS, Android
	OSVersion      string `json:"os_version"`
	Browser        string `json:"browser"` // Chrome, Firefox, Safari
	BrowserVersion string `json:"browser_version"`
	IsMobile       bool   `json:"is_mobile"`
	IsBot          bool   `json:"is_bot"`
}

// SecurityFlag represents security-related flags
type SecurityFlag struct {
	Type        string    `json:"type"`     // suspicious_login, unusual_location, etc.
	Severity    string    `json:"severity"` // low, medium, high, critical
	Description string    `json:"description"`
	Timestamp   time.Time `json:"timestamp"`
}

// AuditEntry represents an audit trail entry
type AuditEntry struct {
	Timestamp time.Time  `json:"timestamp"`
	Action    string     `json:"action"`
	Details   FieldValue `json:"details"`
	UserID    domain.ID  `json:"user_id"`
}

// NewUserActivity creates a new user activity record
func NewUserActivity(
	userID, tenantID domain.ID,
	action, resource string,
	category ActivityCategory,
	severity ActivitySeverity,
) *UserActivity {
	return &UserActivity{
		Entity:          domain.NewEntity(domain.NewID(), tenantID, userID),
		UserID:          userID,
		Action:          action,
		Resource:        resource,
		Category:        category,
		Severity:        severity,
		Status:          ActivityStatusStarted,
		StartedAt:       time.Now().UTC(),
		Changes:         make([]FieldChange, 0),
		OldValues:       make(domain.JSONMap),
		NewValues:       make(domain.JSONMap),
		SecurityFlags:   make([]SecurityFlag, 0),
		Tags:            make(StringArrayDB, 0),
		Metadata:        make(domain.JSONMap),
		ComplianceFlags: make(StringArrayDB, 0),
		AuditTrail:      make([]AuditEntry, 0),
		RiskScore:       0,
	}
}

// SetResourceID sets the resource ID
func (a *UserActivity) SetResourceID(resourceID domain.ID) {
	a.ResourceID = &resourceID
}

// SetDescription sets the activity description
func (a *UserActivity) SetDescription(description string) {
	a.Description = description
	a.UpdatedAt = time.Now().UTC()
}

// AddFieldChange adds a field change record
func (a *UserActivity) AddFieldChange(field string, oldValue, newValue interface{}, action string) {
	change := FieldChange{
		Field:    field,
		OldValue: NewFieldValue(oldValue),
		NewValue: NewFieldValue(newValue),
		Action:   action,
	}

	a.Changes = append(a.Changes, change)

	// Also store in old/new values maps
	if oldValue != nil {
		a.OldValues[field] = oldValue
	}
	if newValue != nil {
		a.NewValues[field] = newValue
	}

	a.UpdatedAt = time.Now().UTC()
}

// SetContextInfo sets request context information
func (a *UserActivity) SetContextInfo(ipAddress, userAgent, sessionID, requestID string) {
	a.IPAddress = ipAddress
	a.UserAgent = userAgent
	a.SessionID = sessionID
	a.RequestID = requestID
	a.UpdatedAt = time.Now().UTC()
}

// SetLocationInfo sets location information
func (a *UserActivity) SetLocationInfo(location LocationInfo) {
	a.Location = &location
	a.UpdatedAt = time.Now().UTC()
}

// SetDeviceInfo sets device information
func (a *UserActivity) SetDeviceInfo(device DeviceInfo) {
	a.DeviceInfo = &device
	a.UpdatedAt = time.Now().UTC()
}

// MarkCompleted marks the activity as completed
func (a *UserActivity) MarkCompleted() {
	now := time.Now().UTC()
	a.Status = ActivityStatusCompleted
	a.CompletedAt = &now

	// Calculate duration
	duration := now.Sub(a.StartedAt)
	a.Duration = &duration

	a.UpdatedAt = now
}

// MarkFailed marks the activity as failed with error information
func (a *UserActivity) MarkFailed(errorMessage, errorCode string) {
	now := time.Now().UTC()
	a.Status = ActivityStatusFailed
	a.CompletedAt = &now
	a.ErrorMessage = errorMessage
	a.ErrorCode = errorCode

	// Calculate duration
	duration := now.Sub(a.StartedAt)
	a.Duration = &duration

	a.UpdatedAt = now
}

// MarkCancelled marks the activity as cancelled
func (a *UserActivity) MarkCancelled() {
	now := time.Now().UTC()
	a.Status = ActivityStatusCancelled
	a.CompletedAt = &now

	// Calculate duration
	duration := now.Sub(a.StartedAt)
	a.Duration = &duration

	a.UpdatedAt = now
}

// AddSecurityFlag adds a security flag
func (a *UserActivity) AddSecurityFlag(flagType, severity, description string) {
	flag := SecurityFlag{
		Type:        flagType,
		Severity:    severity,
		Description: description,
		Timestamp:   time.Now().UTC(),
	}

	a.SecurityFlags = append(a.SecurityFlags, flag)
	a.UpdatedAt = time.Now().UTC()

	// Update risk score based on security flags
	a.calculateRiskScore()
}

// calculateRiskScore calculates risk score based on security flags
func (a *UserActivity) calculateRiskScore() {
	score := 0.0

	for _, flag := range a.SecurityFlags {
		switch flag.Severity {
		case "low":
			score += 1.0
		case "medium":
			score += 3.0
		case "high":
			score += 7.0
		case "critical":
			score += 15.0
		}
	}

	// Cap at 100
	if score > 100 {
		score = 100
	}

	a.RiskScore = score
}

// AddComplianceFlag adds a compliance flag
func (a *UserActivity) AddComplianceFlag(flag string) {
	// Check if flag already exists
	for _, existingFlag := range a.ComplianceFlags {
		if existingFlag == flag {
			return
		}
	}

	a.ComplianceFlags = append(a.ComplianceFlags, flag)
	a.UpdatedAt = time.Now().UTC()
}

// AddAuditEntry adds an entry to the audit trail
func (a *UserActivity) AddAuditEntry(action string, details interface{}, userID domain.ID) {
	entry := AuditEntry{
		Timestamp: time.Now().UTC(),
		Action:    action,
		Details:   NewFieldValue(details),
		UserID:    userID,
	}

	a.AuditTrail = append(a.AuditTrail, entry)
	a.UpdatedAt = time.Now().UTC()
}

// AddTag adds a tag to the activity
func (a *UserActivity) AddTag(tag string) {
	if tag == "" {
		return
	}

	// Check if tag already exists
	for _, existingTag := range a.Tags {
		if existingTag == tag {
			return
		}
	}

	a.Tags = append(a.Tags, tag)
	a.UpdatedAt = time.Now().UTC()
}

// SetMetadata sets metadata
func (a *UserActivity) SetMetadata(key string, value interface{}) {
	a.Metadata[key] = value
	a.UpdatedAt = time.Now().UTC()
}

// SetRelatedProperty sets the related property ID
func (a *UserActivity) SetRelatedProperty(propertyID domain.ID) {
	a.PropertyID = &propertyID
}

// SetRelatedLease sets the related lease ID
func (a *UserActivity) SetRelatedLease(leaseID domain.ID) {
	a.LeaseID = &leaseID
}

// SetRelatedInvoice sets the related invoice ID
func (a *UserActivity) SetRelatedInvoice(invoiceID domain.ID) {
	a.InvoiceID = &invoiceID
}

// SetRelatedWorkOrder sets the related work order ID
func (a *UserActivity) SetRelatedWorkOrder(workOrderID domain.ID) {
	a.WorkOrderID = &workOrderID
}

// IsCompleted checks if the activity is completed
func (a *UserActivity) IsCompleted() bool {
	return a.Status == ActivityStatusCompleted
}

// IsFailed checks if the activity failed
func (a *UserActivity) IsFailed() bool {
	return a.Status == ActivityStatusFailed
}

// IsCancelled checks if the activity was cancelled
func (a *UserActivity) IsCancelled() bool {
	return a.Status == ActivityStatusCancelled
}

// IsHighRisk checks if the activity is considered high risk
func (a *UserActivity) IsHighRisk() bool {
	return a.RiskScore >= 50
}

// HasSecurityFlags checks if the activity has security flags
func (a *UserActivity) HasSecurityFlags() bool {
	return len(a.SecurityFlags) > 0
}

// HasComplianceFlags checks if the activity has compliance flags
func (a *UserActivity) HasComplianceFlags() bool {
	return len(a.ComplianceFlags) > 0
}

// GetDurationSeconds returns the duration in seconds
func (a *UserActivity) GetDurationSeconds() float64 {
	if a.Duration != nil {
		return a.Duration.Seconds()
	}
	return 0
}

// GetSecurityFlagsBySeverity returns security flags grouped by severity
func (a *UserActivity) GetSecurityFlagsBySeverity() map[string][]SecurityFlag {
	flags := make(map[string][]SecurityFlag)

	for _, flag := range a.SecurityFlags {
		if _, exists := flags[flag.Severity]; !exists {
			flags[flag.Severity] = make([]SecurityFlag, 0)
		}
		flags[flag.Severity] = append(flags[flag.Severity], flag)
	}

	return flags
}

// GetActivitySummary returns a summary of the activity
func (a *UserActivity) GetActivitySummary() map[string]interface{} {
	summary := map[string]interface{}{
		"id":               a.ID.String(),
		"user_id":          a.UserID.String(),
		"action":           a.Action,
		"resource":         a.Resource,
		"category":         string(a.Category),
		"severity":         string(a.Severity),
		"status":           string(a.Status),
		"started_at":       a.StartedAt,
		"risk_score":       a.RiskScore,
		"change_count":     len(a.Changes),
		"security_flags":   len(a.SecurityFlags),
		"compliance_flags": len(a.ComplianceFlags),
	}

	if a.CompletedAt != nil {
		summary["completed_at"] = *a.CompletedAt
	}

	if a.Duration != nil {
		summary["duration_seconds"] = a.Duration.Seconds()
	}

	if a.ResourceID != nil {
		summary["resource_id"] = a.ResourceID.String()
	}

	return summary
}

// TableName returns the table name for GORM
func (UserActivity) TableName() string {
	return "identity.user_activities"
}
