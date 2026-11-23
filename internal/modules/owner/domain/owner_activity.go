package domain

import (
	"errors"
	"fmt"
	"time"

	"maagi/internal/shared/domain"
)

// OwnerActivity represents significant events and activities in the owner's timeline
type OwnerActivity struct {
	domain.Entity

	// Owner Reference
	OwnerID domain.ID `json:"owner_id"`

	// Activity Information
	ActivityType        ActivityType `json:"activity_type"`
	ActivityTitle       string       `json:"activity_title"`
	ActivityDescription string       `json:"activity_description"`

	// Related Entities (generic references to different domain objects)
	RelatedEntityType string     `json:"related_entity_type"` // 'property', 'tenant', 'statement', 'tax', etc.
	RelatedEntityID   *domain.ID `json:"related_entity_id"`
	RelatedPropertyID *domain.ID `json:"related_property_id"`

	// Activity Metadata (extensible JSONB field)
	Metadata domain.JSONRaw   `json:"metadata"`
	Severity ActivitySeverity `json:"severity"`

	// Audit
	CreatedByUser *domain.ID `json:"created_by_user"` // User who triggered the activity
}

// ActivityType represents the type of activity
type ActivityType string

const (
	ActivityTypePayment       ActivityType = "payment"       // Payment events
	ActivityTypeMaintenance   ActivityType = "maintenance"   // Maintenance updates
	ActivityTypeDocument      ActivityType = "document"      // Document uploads
	ActivityTypeTax           ActivityType = "tax"           // Tax notices
	ActivityTypeCommunication ActivityType = "communication" // Agency communications
	ActivityTypeProperty      ActivityType = "property"      // Property status changes
	ActivityTypeStatement     ActivityType = "statement"     // Financial statements
	ActivityTypeLease         ActivityType = "lease"         // Lease events
)

// ActivitySeverity represents the importance/urgency of an activity
type ActivitySeverity string

const (
	SeverityInfo    ActivitySeverity = "info"
	SeverityWarning ActivitySeverity = "warning"
	SeverityError   ActivitySeverity = "error"
	SeveritySuccess ActivitySeverity = "success"
)

// NewOwnerActivity creates a new owner activity entry
func NewOwnerActivity(
	ownerID, tenantID, createdBy domain.ID,
	activityType ActivityType,
	title, description string,
	severity ActivitySeverity,
) *OwnerActivity {
	return &OwnerActivity{
		Entity:              domain.NewEntity(domain.NewID(), tenantID, createdBy),
		OwnerID:             ownerID,
		ActivityType:        activityType,
		ActivityTitle:       title,
		ActivityDescription: description,
		Severity:            severity,
		Metadata:            domain.JSONRaw("{}"),
		CreatedByUser:       &createdBy,
	}
}

// Validate validates the owner activity entity
func (a *OwnerActivity) Validate() error {
	if a.OwnerID.IsEmpty() {
		return errors.New("owner ID is required")
	}
	if !a.ActivityType.IsValid() {
		return fmt.Errorf("invalid activity type: %s", a.ActivityType)
	}
	if a.ActivityDescription == "" {
		return errors.New("activity description is required")
	}
	if !a.Severity.IsValid() {
		return fmt.Errorf("invalid severity: %s", a.Severity)
	}
	return nil
}

// SetRelatedEntity sets the related entity reference
func (a *OwnerActivity) SetRelatedEntity(entityType string, entityID domain.ID) {
	a.RelatedEntityType = entityType
	a.RelatedEntityID = &entityID
	a.UpdatedAt = time.Now().UTC()
}

// SetRelatedProperty sets the related property reference
func (a *OwnerActivity) SetRelatedProperty(propertyID domain.ID) {
	a.RelatedPropertyID = &propertyID
	a.UpdatedAt = time.Now().UTC()
}

// SetMetadata sets metadata for the activity
func (a *OwnerActivity) SetMetadata(key string, value interface{}) {
	// This would require JSON manipulation in actual implementation
	// Placeholder for domain logic
	a.UpdatedAt = time.Now().UTC()
}

// HasRelatedEntity returns true if the activity references a specific entity
func (a *OwnerActivity) HasRelatedEntity() bool {
	return a.RelatedEntityID != nil && !a.RelatedEntityID.IsEmpty()
}

// HasPropertyContext returns true if the activity is related to a property
func (a *OwnerActivity) HasPropertyContext() bool {
	return a.RelatedPropertyID != nil && !a.RelatedPropertyID.IsEmpty()
}

// IsUrgent returns true if the activity requires immediate attention
func (a *OwnerActivity) IsUrgent() bool {
	return a.Severity == SeverityError || a.Severity == SeverityWarning
}

// IsPositive returns true if the activity represents positive news
func (a *OwnerActivity) IsPositive() bool {
	return a.Severity == SeveritySuccess
}

// IsValid validates the activity type enum
func (t ActivityType) IsValid() bool {
	switch t {
	case ActivityTypePayment, ActivityTypeMaintenance, ActivityTypeDocument,
		ActivityTypeTax, ActivityTypeCommunication, ActivityTypeProperty,
		ActivityTypeStatement, ActivityTypeLease:
		return true
	}
	return false
}

// IsValid validates the severity enum
func (s ActivitySeverity) IsValid() bool {
	switch s {
	case SeverityInfo, SeverityWarning, SeverityError, SeveritySuccess:
		return true
	}
	return false
}

// TableName returns the database table name
func (OwnerActivity) TableName() string {
	return "owner.owner_activities"
}
