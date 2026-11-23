package domain

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"

	"maagi/internal/shared/domain"
)

// AnnouncementPriority represents the priority level of an announcement
type AnnouncementPriority string

const (
	AnnouncementPriorityNormal    AnnouncementPriority = "normal"
	AnnouncementPriorityImportant AnnouncementPriority = "important"
	AnnouncementPriorityUrgent    AnnouncementPriority = "urgent"
)

// IsValid checks if the announcement priority is valid
func (ap AnnouncementPriority) IsValid() bool {
	switch ap {
	case AnnouncementPriorityNormal, AnnouncementPriorityImportant, AnnouncementPriorityUrgent:
		return true
	}
	return false
}

// AnnouncementStatus represents the status of an announcement
type AnnouncementStatus string

const (
	AnnouncementStatusDraft     AnnouncementStatus = "draft"
	AnnouncementStatusScheduled AnnouncementStatus = "scheduled"
	AnnouncementStatusPublished AnnouncementStatus = "published"
	AnnouncementStatusExpired   AnnouncementStatus = "expired"
	AnnouncementStatusCancelled AnnouncementStatus = "cancelled"
)

// IsValid checks if the announcement status is valid
func (as AnnouncementStatus) IsValid() bool {
	switch as {
	case AnnouncementStatusDraft, AnnouncementStatusScheduled, AnnouncementStatusPublished, AnnouncementStatusExpired, AnnouncementStatusCancelled:
		return true
	}
	return false
}

// DeliveryChannel represents a delivery channel for announcements
type DeliveryChannel string

const (
	DeliveryChannelInApp DeliveryChannel = "in_app"
	DeliveryChannelEmail DeliveryChannel = "email"
	DeliveryChannelSMS   DeliveryChannel = "sms"
)

// IsValid checks if the delivery channel is valid
func (dc DeliveryChannel) IsValid() bool {
	switch dc {
	case DeliveryChannelInApp, DeliveryChannelEmail, DeliveryChannelSMS:
		return true
	}
	return false
}

// TargetAudienceType represents the type of target audience
type TargetAudienceType string

const (
	TargetAudienceAll        TargetAudienceType = "all"
	TargetAudienceAllRenters TargetAudienceType = "all_renters"
	TargetAudienceAllOwners  TargetAudienceType = "all_owners"
	TargetAudienceProperty   TargetAudienceType = "property"
	TargetAudienceCustom     TargetAudienceType = "custom"
)

// TargetAudience represents the target audience for an announcement
type TargetAudience struct {
	Type        TargetAudienceType     `json:"type"`
	PropertyIDs []string               `json:"property_ids,omitempty"`
	UserIDs     []string               `json:"user_ids,omitempty"`
	Filters     map[string]interface{} `json:"filters,omitempty"`
}

// Scan implements sql.Scanner for GORM
func (ta *TargetAudience) Scan(value interface{}) error {
	if value == nil {
		*ta = TargetAudience{Type: TargetAudienceAll}
		return nil
	}

	switch v := value.(type) {
	case []byte:
		return json.Unmarshal(v, ta)
	case string:
		return json.Unmarshal([]byte(v), ta)
	default:
		return errors.New("unsupported type for TargetAudience")
	}
}

// Value implements driver.Valuer for GORM
func (ta TargetAudience) Value() (driver.Value, error) {
	return json.Marshal(ta)
}

// DeliveryChannels is a slice of DeliveryChannel that supports GORM serialization
type DeliveryChannels []DeliveryChannel

// Scan implements sql.Scanner for GORM
func (dc *DeliveryChannels) Scan(value interface{}) error {
	if value == nil {
		*dc = []DeliveryChannel{DeliveryChannelInApp}
		return nil
	}

	switch v := value.(type) {
	case []byte:
		return json.Unmarshal(v, dc)
	case string:
		return json.Unmarshal([]byte(v), dc)
	default:
		return errors.New("unsupported type for DeliveryChannels")
	}
}

// Value implements driver.Valuer for GORM
func (dc DeliveryChannels) Value() (driver.Value, error) {
	if dc == nil {
		return []byte(`["in_app"]`), nil
	}
	return json.Marshal(dc)
}

// Announcement represents a broadcast announcement (aggregate root)
type Announcement struct {
	// Core fields
	ID        domain.ID  `json:"id"`
	TenantID  domain.ID  `json:"tenant_id"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
	CreatedBy domain.ID  `json:"created_by"`
	UpdatedBy domain.ID  `json:"updated_by"`
	Version   int        `json:"version"`

	// Announcement content
	Title    string               `json:"title"`
	Content  string               `json:"content"`
	Priority AnnouncementPriority `json:"priority"`
	Status   AnnouncementStatus   `json:"status"`

	// Targeting
	TargetAudience   TargetAudience   `json:"target_audience"`
	DeliveryChannels DeliveryChannels `json:"delivery_channels"`

	// Scheduling
	ScheduledAt *time.Time `json:"scheduled_at,omitempty"`
	PublishedAt *time.Time `json:"published_at,omitempty"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`

	// Metrics
	ViewCount              int  `json:"view_count"`
	AcknowledgmentCount    int  `json:"acknowledgment_count"`
	RequiresAcknowledgment bool `json:"requires_acknowledgment"`

	// Metadata
	Metadata domain.JSONMap `json:"metadata,omitempty"`

	// Related entities (loaded separately)
	Acknowledgments []Acknowledgment `json:"acknowledgments,omitempty"`

	// Domain events (in-memory only)
	events []domain.DomainEvent
}

// TableName returns the database table name
func (Announcement) TableName() string {
	return "messaging.announcements"
}

// NewAnnouncement creates a new announcement
func NewAnnouncement(tenantID, createdBy domain.ID, title, content string, priority AnnouncementPriority) (*Announcement, error) {
	if tenantID.IsEmpty() {
		return nil, errors.New("tenant ID is required")
	}
	if createdBy.IsEmpty() {
		return nil, errors.New("created by user ID is required")
	}
	if title == "" {
		return nil, errors.New("title is required")
	}
	if content == "" {
		return nil, errors.New("content is required")
	}
	if !priority.IsValid() {
		return nil, errors.New("invalid priority")
	}

	now := time.Now().UTC()
	ann := &Announcement{
		ID:                     domain.NewID(),
		TenantID:               tenantID,
		CreatedAt:              now,
		UpdatedAt:              now,
		CreatedBy:              createdBy,
		UpdatedBy:              createdBy,
		Version:                1,
		Title:                  title,
		Content:                content,
		Priority:               priority,
		Status:                 AnnouncementStatusDraft,
		TargetAudience:         TargetAudience{Type: TargetAudienceAll},
		DeliveryChannels:       []DeliveryChannel{DeliveryChannelInApp},
		ViewCount:              0,
		AcknowledgmentCount:    0,
		RequiresAcknowledgment: false,
		Metadata:               make(domain.JSONMap),
		Acknowledgments:        make([]Acknowledgment, 0),
		events:                 make([]domain.DomainEvent, 0),
	}

	ann.AddEvent(NewAnnouncementCreatedEvent(ann.ID, tenantID, createdBy, title, priority))
	return ann, nil
}

// Validate validates the announcement entity
func (a *Announcement) Validate() error {
	if a.TenantID.IsEmpty() {
		return errors.New("tenant ID is required")
	}
	if a.CreatedBy.IsEmpty() {
		return errors.New("created by user ID is required")
	}
	if a.Title == "" {
		return errors.New("title is required")
	}
	if a.Content == "" {
		return errors.New("content is required")
	}
	if !a.Priority.IsValid() {
		return errors.New("invalid priority")
	}
	if !a.Status.IsValid() {
		return errors.New("invalid status")
	}
	return nil
}

// SetTargetAudience sets the target audience for the announcement
func (a *Announcement) SetTargetAudience(audience TargetAudience) {
	a.TargetAudience = audience
	a.UpdatedAt = time.Now().UTC()
}

// SetDeliveryChannels sets the delivery channels for the announcement
func (a *Announcement) SetDeliveryChannels(channels []DeliveryChannel) error {
	for _, ch := range channels {
		if !ch.IsValid() {
			return errors.New("invalid delivery channel: " + string(ch))
		}
	}
	a.DeliveryChannels = channels
	a.UpdatedAt = time.Now().UTC()
	return nil
}

// Schedule schedules the announcement for future publication
func (a *Announcement) Schedule(scheduledAt time.Time, userID domain.ID) error {
	if a.Status != AnnouncementStatusDraft {
		return errors.New("only draft announcements can be scheduled")
	}
	if scheduledAt.Before(time.Now().UTC()) {
		return errors.New("scheduled time must be in the future")
	}

	a.Status = AnnouncementStatusScheduled
	a.ScheduledAt = &scheduledAt
	a.UpdatedBy = userID
	a.UpdatedAt = time.Now().UTC()
	a.IncrementVersion()
	return nil
}

// Publish publishes the announcement immediately
func (a *Announcement) Publish(userID domain.ID) error {
	if a.Status != AnnouncementStatusDraft && a.Status != AnnouncementStatusScheduled {
		return errors.New("only draft or scheduled announcements can be published")
	}

	now := time.Now().UTC()
	a.Status = AnnouncementStatusPublished
	a.PublishedAt = &now
	a.UpdatedBy = userID
	a.UpdatedAt = now
	a.IncrementVersion()

	a.AddEvent(NewAnnouncementPublishedEvent(a.ID, a.TenantID, userID, a.TargetAudience, a.DeliveryChannels))
	return nil
}

// Cancel cancels the announcement
func (a *Announcement) Cancel(userID domain.ID) error {
	if a.Status == AnnouncementStatusExpired || a.Status == AnnouncementStatusCancelled {
		return errors.New("cannot cancel an expired or already cancelled announcement")
	}

	a.Status = AnnouncementStatusCancelled
	a.UpdatedBy = userID
	a.UpdatedAt = time.Now().UTC()
	a.IncrementVersion()
	return nil
}

// Expire marks the announcement as expired
func (a *Announcement) Expire() {
	if a.Status == AnnouncementStatusPublished {
		a.Status = AnnouncementStatusExpired
		a.UpdatedAt = time.Now().UTC()
		a.IncrementVersion()
	}
}

// SetExpiresAt sets the expiration time for the announcement
func (a *Announcement) SetExpiresAt(expiresAt time.Time) error {
	if a.PublishedAt != nil && expiresAt.Before(*a.PublishedAt) {
		return errors.New("expiration time must be after publication time")
	}
	a.ExpiresAt = &expiresAt
	a.UpdatedAt = time.Now().UTC()
	return nil
}

// IncrementViewCount increments the view count
func (a *Announcement) IncrementViewCount() {
	a.ViewCount++
	a.UpdatedAt = time.Now().UTC()
}

// IncrementAcknowledgmentCount increments the acknowledgment count
func (a *Announcement) IncrementAcknowledgmentCount() {
	a.AcknowledgmentCount++
	a.UpdatedAt = time.Now().UTC()
}

// SetRequiresAcknowledgment sets whether the announcement requires acknowledgment
func (a *Announcement) SetRequiresAcknowledgment(requires bool) {
	a.RequiresAcknowledgment = requires
	a.UpdatedAt = time.Now().UTC()
}

// IsPublished returns true if the announcement is published
func (a *Announcement) IsPublished() bool {
	return a.Status == AnnouncementStatusPublished
}

// IsDraft returns true if the announcement is a draft
func (a *Announcement) IsDraft() bool {
	return a.Status == AnnouncementStatusDraft
}

// IsScheduled returns true if the announcement is scheduled
func (a *Announcement) IsScheduled() bool {
	return a.Status == AnnouncementStatusScheduled
}

// IsExpired returns true if the announcement is expired
func (a *Announcement) IsExpired() bool {
	if a.Status == AnnouncementStatusExpired {
		return true
	}
	if a.ExpiresAt != nil && time.Now().UTC().After(*a.ExpiresAt) {
		return true
	}
	return false
}

// UpdateContent updates the announcement content
func (a *Announcement) UpdateContent(title, content string, userID domain.ID) error {
	if a.Status != AnnouncementStatusDraft {
		return errors.New("can only update content of draft announcements")
	}
	if title == "" {
		return errors.New("title is required")
	}
	if content == "" {
		return errors.New("content is required")
	}

	a.Title = title
	a.Content = content
	a.UpdatedBy = userID
	a.UpdatedAt = time.Now().UTC()
	a.IncrementVersion()
	return nil
}

// IncrementVersion increments the version for optimistic locking
func (a *Announcement) IncrementVersion() {
	a.Version++
}

// AddEvent adds a domain event
func (a *Announcement) AddEvent(event domain.DomainEvent) {
	a.events = append(a.events, event)
}

// GetEvents returns all domain events
func (a *Announcement) GetEvents() []domain.DomainEvent {
	return a.events
}

// ClearEvents clears all domain events
func (a *Announcement) ClearEvents() {
	a.events = make([]domain.DomainEvent, 0)
}

// AnnouncementFilters represents filters for querying announcements
type AnnouncementFilters struct {
	Status   *AnnouncementStatus
	Priority *AnnouncementPriority
	Search   *string
	Page     int
	Limit    int
	// User-specific filters for target audience filtering
	UserID   *domain.ID // The user requesting announcements
	UserRole *string    // The user's role (e.g., "renter", "owner")
}

// NewAnnouncementFilters creates a new AnnouncementFilters with defaults
func NewAnnouncementFilters() AnnouncementFilters {
	return AnnouncementFilters{
		Page:  1,
		Limit: 20,
	}
}
