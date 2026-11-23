package domain

import (
	"time"

	"maagi/internal/shared/domain"
)

// RegistrationStatus represents the status of a registration request
type RegistrationStatus string

const (
	RegistrationStatusPending    RegistrationStatus = "pending"
	RegistrationStatusProcessing RegistrationStatus = "processing"
	RegistrationStatusCompleted  RegistrationStatus = "completed"
	RegistrationStatusFailed     RegistrationStatus = "failed"
	RegistrationStatusExpired    RegistrationStatus = "expired"
)

// Registration represents a self-service registration request
type Registration struct {
	ID              domain.ID
	Status          RegistrationStatus
	RequestData     map[string]interface{} // Store raw registration request
	ResultData      map[string]interface{} // Store processing results
	IPAddress       string
	UserAgent       string
	FraudScore      int
	BlockReason     *string
	TenantID        *domain.ID
	AdminUserID     *domain.ID
	ActivationCode  *string
	CreatedAt       time.Time
	UpdatedAt       time.Time
	ExpiresAt       time.Time
	CompletedAt     *time.Time
	FailureReason   *string
}

// NewRegistration creates a new registration record
func NewRegistration(requestData map[string]interface{}, ipAddress, userAgent string) (*Registration, error) {
	now := time.Now().UTC()
	id := domain.NewID()

	return &Registration{
		ID:          id,
		Status:      RegistrationStatusPending,
		RequestData: requestData,
		IPAddress:   ipAddress,
		UserAgent:   userAgent,
		FraudScore:  0,
		CreatedAt:   now,
		UpdatedAt:   now,
		ExpiresAt:   now.Add(24 * time.Hour), // 24-hour expiration
	}, nil
}

// UpdateStatus updates the registration status
func (r *Registration) UpdateStatus(status RegistrationStatus) {
	r.Status = status
	r.UpdatedAt = time.Now().UTC()

	if status == RegistrationStatusCompleted {
		now := time.Now().UTC()
		r.CompletedAt = &now
	}
}

// MarkAsProcessing marks the registration as being processed
func (r *Registration) MarkAsProcessing() {
	r.Status = RegistrationStatusProcessing
	r.UpdatedAt = time.Now().UTC()
}

// MarkAsCompleted marks the registration as completed with result data
func (r *Registration) MarkAsCompleted(tenantID, adminUserID domain.ID, activationCode string) {
	r.Status = RegistrationStatusCompleted
	r.TenantID = &tenantID
	r.AdminUserID = &adminUserID
	r.ActivationCode = &activationCode
	now := time.Now().UTC()
	r.CompletedAt = &now
	r.UpdatedAt = now
}

// MarkAsFailed marks the registration as failed with a reason
func (r *Registration) MarkAsFailed(reason string) {
	r.Status = RegistrationStatusFailed
	r.FailureReason = &reason
	r.UpdatedAt = time.Now().UTC()
}

// SetFraudScore sets the fraud risk score
func (r *Registration) SetFraudScore(score int, blockReason *string) {
	r.FraudScore = score
	r.BlockReason = blockReason
	r.UpdatedAt = time.Now().UTC()
}

// IsExpired checks if the registration has expired
func (r *Registration) IsExpired() bool {
	return time.Now().After(r.ExpiresAt) && r.Status == RegistrationStatusPending
}

// RegistrationRequestEvent represents an event published when a registration is requested
type RegistrationRequestEvent struct {
	RegistrationID     domain.ID
	OrganizationName   string
	OrganizationSlug   string
	AdminEmail         string
	AdminFirstName     string
	AdminLastName      string
	PlanType           string
	TemplateType       string
	BillingPeriod      string
	Country            string
	TimeZone           string
	PreferredLanguage  string
	RequestData        map[string]interface{}
	IPAddress          string
	UserAgent          string
	UTMSource          string
	UTMCampaign        string
	UTMMedium          string
	ReferralSource     string
	PromoCode          string
	Timestamp          time.Time
}

// RegistrationCompletedEvent represents an event published when registration is completed
type RegistrationCompletedEvent struct {
	RegistrationID   domain.ID
	TenantID         domain.ID
	AdminUserID      domain.ID
	OrganizationName string
	AdminEmail       string
	PlanType         string
	TemplateType     string
	Source           string
	Metadata         map[string]interface{}
	CompletedAt      time.Time
}

// RegistrationFailedEvent represents an event published when registration fails
type RegistrationFailedEvent struct {
	RegistrationID domain.ID
	ErrorType      string
	ErrorMessage   string
	RequestData    map[string]interface{}
	FailedAt       time.Time
}