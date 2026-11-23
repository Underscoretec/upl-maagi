package domain

import (
	"time"

	"maagi/internal/shared/domain"
)

// ProspectCreatedEvent is published when a new prospect is created
type ProspectCreatedEvent struct {
	ProspectID    domain.ID      `json:"prospect_id"`
	TenantID      domain.ID      `json:"tenant_id"`
	Email         string         `json:"email"`
	FirstName     string         `json:"first_name"`
	LastName      string         `json:"last_name"`
	PhoneNumber   string         `json:"phone_number,omitempty"`
	Source        string         `json:"source"`
	SourceDetails domain.JSONMap `json:"source_details,omitempty"`
	CreatedBy     domain.ID      `json:"created_by"`
	CreatedAt     time.Time      `json:"created_at"`
}

func (e ProspectCreatedEvent) EventName() string {
	return "rental.prospect.created"
}

func (e ProspectCreatedEvent) AggregateID() string {
	return e.ProspectID.String()
}

func (e ProspectCreatedEvent) EventVersion() int {
	return 1
}

func (e ProspectCreatedEvent) OccurredAt() time.Time {
	return e.CreatedAt
}

// DomainEvent interface implementation
func (e ProspectCreatedEvent) GetEventID() domain.ID {
	return domain.NewID() // Generate new ID each time
}

func (e ProspectCreatedEvent) GetEventType() string {
	return "rental.prospect.created"
}

func (e ProspectCreatedEvent) GetAggregateID() domain.ID {
	return e.ProspectID
}

func (e ProspectCreatedEvent) GetAggregateType() string {
	return "prospect"
}

func (e ProspectCreatedEvent) GetOccurredAt() time.Time {
	return e.CreatedAt
}

func (e ProspectCreatedEvent) GetUserID() domain.ID {
	return e.CreatedBy
}

func (e ProspectCreatedEvent) GetTenantID() domain.ID {
	return e.TenantID
}

func (e ProspectCreatedEvent) GetPayload() interface{} {
	return e
}

// ApplicationSubmittedEvent is published when a prospect submits a formal application
type ApplicationSubmittedEvent struct {
	ProspectID             domain.ID   `json:"prospect_id"`
	TenantID               domain.ID   `json:"tenant_id"`
	Email                  string      `json:"email"`
	FirstName              string      `json:"first_name"`
	LastName               string      `json:"last_name"`
	InterestedProperties   []domain.ID `json:"interested_properties"`
	DesiredMoveDate        *time.Time  `json:"desired_move_date,omitempty"`
	MonthlyIncomeAmount    *int64      `json:"monthly_income_amount,omitempty"`
	ConsentCreditCheck     bool        `json:"consent_credit_check"`
	HasRequiredDocuments   bool        `json:"has_required_documents"`
	ApplicationSubmittedAt time.Time   `json:"application_submitted_at"`
	SubmittedBy            domain.ID   `json:"submitted_by"`
}

func (e ApplicationSubmittedEvent) EventName() string {
	return "rental.application.submitted"
}

func (e ApplicationSubmittedEvent) AggregateID() string {
	return e.ProspectID.String()
}

func (e ApplicationSubmittedEvent) EventVersion() int {
	return 1
}

func (e ApplicationSubmittedEvent) OccurredAt() time.Time {
	return e.ApplicationSubmittedAt
}

// DomainEvent interface implementation
func (e ApplicationSubmittedEvent) GetEventID() domain.ID { return domain.NewID() }

func (e ApplicationSubmittedEvent) GetEventType() string { return "rental.application.submitted" }

func (e ApplicationSubmittedEvent) GetAggregateID() domain.ID { return e.ProspectID }

func (e ApplicationSubmittedEvent) GetAggregateType() string { return "prospect" }

func (e ApplicationSubmittedEvent) GetOccurredAt() time.Time { return e.ApplicationSubmittedAt }

func (e ApplicationSubmittedEvent) GetUserID() domain.ID { return e.SubmittedBy }

func (e ApplicationSubmittedEvent) GetTenantID() domain.ID { return e.TenantID }

func (e ApplicationSubmittedEvent) GetPayload() interface{} { return e }

// ProspectApprovedEvent is published when a prospect is approved after vetting
type ProspectApprovedEvent struct {
	ProspectID     domain.ID `json:"prospect_id"`
	TenantID       domain.ID `json:"tenant_id"`
	Email          string    `json:"email"`
	FirstName      string    `json:"first_name"`
	LastName       string    `json:"last_name"`
	PhoneNumber    string    `json:"phone_number,omitempty"`
	ApprovalReason string    `json:"approval_reason"`
	ApprovedAt     time.Time `json:"approved_at"`
	ApprovedBy     domain.ID `json:"approved_by"`
	VettingScore   *int      `json:"vetting_score,omitempty"`
}

func (e ProspectApprovedEvent) EventName() string {
	return "rental.prospect.approved"
}

func (e ProspectApprovedEvent) AggregateID() string {
	return e.ProspectID.String()
}

func (e ProspectApprovedEvent) EventVersion() int {
	return 1
}

func (e ProspectApprovedEvent) OccurredAt() time.Time {
	return e.ApprovedAt
}

// DomainEvent interface implementation
func (e ProspectApprovedEvent) GetEventID() domain.ID { return domain.NewID() }

func (e ProspectApprovedEvent) GetEventType() string { return "rental.prospect.approved" }

func (e ProspectApprovedEvent) GetAggregateID() domain.ID { return e.ProspectID }

func (e ProspectApprovedEvent) GetAggregateType() string { return "prospect" }

func (e ProspectApprovedEvent) GetOccurredAt() time.Time { return e.ApprovedAt }

func (e ProspectApprovedEvent) GetUserID() domain.ID { return e.ApprovedBy }

func (e ProspectApprovedEvent) GetTenantID() domain.ID { return e.TenantID }

func (e ProspectApprovedEvent) GetPayload() interface{} { return e }

// ProspectRejectedEvent is published when a prospect is rejected during vetting
type ProspectRejectedEvent struct {
	ProspectID      domain.ID  `json:"prospect_id"`
	Email           string     `json:"email"`
	FirstName       string     `json:"first_name"`
	LastName        string     `json:"last_name"`
	RejectionReason string     `json:"rejection_reason"`
	RejectedAt      time.Time  `json:"rejected_at"`
	RejectedBy      domain.ID  `json:"rejected_by"`
	VettingScore    *int       `json:"vetting_score,omitempty"`
	CanReapply      bool       `json:"can_reapply"`
	ReapplyAfter    *time.Time `json:"reapply_after,omitempty"`
}

func (e ProspectRejectedEvent) EventName() string {
	return "rental.prospect.rejected"
}

func (e ProspectRejectedEvent) AggregateID() string {
	return e.ProspectID.String()
}

func (e ProspectRejectedEvent) EventVersion() int {
	return 1
}

func (e ProspectRejectedEvent) OccurredAt() time.Time {
	return e.RejectedAt
}

// DomainEvent interface implementation
func (e ProspectRejectedEvent) GetEventID() domain.ID { return domain.NewID() }

func (e ProspectRejectedEvent) GetEventType() string { return "rental.prospect.rejected" }

func (e ProspectRejectedEvent) GetAggregateID() domain.ID { return e.ProspectID }

func (e ProspectRejectedEvent) GetAggregateType() string { return "prospect" }

func (e ProspectRejectedEvent) GetOccurredAt() time.Time { return e.RejectedAt }

func (e ProspectRejectedEvent) GetUserID() domain.ID { return e.RejectedBy }

func (e ProspectRejectedEvent) GetTenantID() domain.ID { return domain.ID{} }

func (e ProspectRejectedEvent) GetPayload() interface{} { return e }

// VettingWorkflowStartedEvent is published when vetting process begins
type VettingWorkflowStartedEvent struct {
	VettingID      domain.ID  `json:"vetting_id"`
	ProspectID     domain.ID  `json:"prospect_id"`
	PropertyID     *domain.ID `json:"property_id,omitempty"`
	VettingType    string     `json:"vetting_type"` // basic, standard, premium
	ChecksRequired []string   `json:"checks_required"`
	Priority       string     `json:"priority"` // low, normal, high, urgent
	EstimatedDays  int        `json:"estimated_days"`
	StartedAt      time.Time  `json:"started_at"`
	StartedBy      domain.ID  `json:"started_by"`
}

func (e VettingWorkflowStartedEvent) EventName() string {
	return "rental.vetting.workflow_started"
}

func (e VettingWorkflowStartedEvent) AggregateID() string {
	return e.VettingID.String()
}

func (e VettingWorkflowStartedEvent) EventVersion() int {
	return 1
}

func (e VettingWorkflowStartedEvent) OccurredAt() time.Time {
	return e.StartedAt
}

// DomainEvent interface implementation
func (e VettingWorkflowStartedEvent) GetEventID() domain.ID { return domain.NewID() }

func (e VettingWorkflowStartedEvent) GetEventType() string { return "rental.vetting.workflow_started" }

func (e VettingWorkflowStartedEvent) GetAggregateID() domain.ID { return e.VettingID }

func (e VettingWorkflowStartedEvent) GetAggregateType() string { return "vetting" }

func (e VettingWorkflowStartedEvent) GetOccurredAt() time.Time { return e.StartedAt }

func (e VettingWorkflowStartedEvent) GetUserID() domain.ID { return e.StartedBy }

func (e VettingWorkflowStartedEvent) GetTenantID() domain.ID { return domain.ID{} }

func (e VettingWorkflowStartedEvent) GetPayload() interface{} { return e }

// VettingWorkflowCompletedEvent is published when vetting process is completed
type VettingWorkflowCompletedEvent struct {
	VettingID      domain.ID              `json:"vetting_id"`
	ProspectID     domain.ID              `json:"prospect_id"`
	PropertyID     *domain.ID             `json:"property_id,omitempty"`
	OverallResult  string                 `json:"overall_result"` // approved, rejected, pending_review
	OverallScore   int                    `json:"overall_score"`
	CheckResults   map[string]interface{} `json:"check_results"`
	Recommendation string                 `json:"recommendation"`
	Notes          string                 `json:"notes,omitempty"`
	CompletedAt    time.Time              `json:"completed_at"`
	ProcessingDays int                    `json:"processing_days"`
}

func (e VettingWorkflowCompletedEvent) EventName() string {
	return "rental.vetting.workflow_completed"
}

func (e VettingWorkflowCompletedEvent) AggregateID() string {
	return e.VettingID.String()
}

func (e VettingWorkflowCompletedEvent) EventVersion() int {
	return 1
}

func (e VettingWorkflowCompletedEvent) OccurredAt() time.Time {
	return e.CompletedAt
}

// DomainEvent interface implementation
func (e VettingWorkflowCompletedEvent) GetEventID() domain.ID { return domain.NewID() }

func (e VettingWorkflowCompletedEvent) GetEventType() string {
	return "rental.vetting.workflow_completed"
}

func (e VettingWorkflowCompletedEvent) GetAggregateID() domain.ID { return e.VettingID }

func (e VettingWorkflowCompletedEvent) GetAggregateType() string { return "vetting" }

func (e VettingWorkflowCompletedEvent) GetOccurredAt() time.Time { return e.CompletedAt }

func (e VettingWorkflowCompletedEvent) GetUserID() domain.ID { return domain.ID{} }

func (e VettingWorkflowCompletedEvent) GetTenantID() domain.ID { return domain.ID{} }

func (e VettingWorkflowCompletedEvent) GetPayload() interface{} { return e }

// RenterActivatedEvent is published when a prospect becomes an active renter
type RenterActivatedEvent struct {
	ProspectID        domain.ID  `json:"prospect_id"`
	RenterProfileID   domain.ID  `json:"renter_profile_id"`
	UserAccountID     *domain.ID `json:"user_account_id,omitempty"`
	Email             string     `json:"email"`
	FirstName         string     `json:"first_name"`
	LastName          string     `json:"last_name"`
	PhoneNumber       string     `json:"phone_number,omitempty"`
	PreferredLanguage string     `json:"preferred_language"`
	ActivatedAt       time.Time  `json:"activated_at"`
	ActivatedBy       domain.ID  `json:"activated_by"`
	ActivationMethod  string     `json:"activation_method"` // lease_signing, direct_activation, bulk_import
	AutoLoginEnabled  bool       `json:"auto_login_enabled"`
}

func (e RenterActivatedEvent) EventName() string {
	return "rental.renter.activated"
}

func (e RenterActivatedEvent) AggregateID() string {
	return e.RenterProfileID.String()
}

func (e RenterActivatedEvent) EventVersion() int {
	return 1
}

func (e RenterActivatedEvent) OccurredAt() time.Time {
	return e.ActivatedAt
}

// DomainEvent interface implementation
func (e RenterActivatedEvent) GetEventID() domain.ID { return domain.NewID() }

func (e RenterActivatedEvent) GetEventType() string { return "rental.renter.activated" }

func (e RenterActivatedEvent) GetAggregateID() domain.ID { return e.RenterProfileID }

func (e RenterActivatedEvent) GetAggregateType() string { return "renter" }

func (e RenterActivatedEvent) GetOccurredAt() time.Time { return e.ActivatedAt }

func (e RenterActivatedEvent) GetUserID() domain.ID { return e.ActivatedBy }

func (e RenterActivatedEvent) GetTenantID() domain.ID { return domain.ID{} }

func (e RenterActivatedEvent) GetPayload() interface{} { return e }

// RenterCreatedEvent is published when a renter is created directly (without prospect flow)
type RenterCreatedEvent struct {
	RenterID          domain.ID  `json:"renter_id"`
	TenantID          domain.ID  `json:"tenant_id"` // Organization tenant ID
	UserAccountID     *domain.ID `json:"user_account_id,omitempty"`
	Email             string     `json:"email"`
	FirstName         string     `json:"first_name"`
	LastName          string     `json:"last_name"`
	PhoneNumber       string     `json:"phone_number,omitempty"`
	PreferredLanguage string     `json:"preferred_language"`
	CreatedBy         domain.ID  `json:"created_by"`
	CreatedAt         time.Time  `json:"created_at"`
	CreationMethod    string     `json:"creation_method"` // direct, bulk_import, system_migration
}

func (e RenterCreatedEvent) EventName() string {
	return "rental.renter.created"
}

func (e RenterCreatedEvent) AggregateID() string {
	return e.RenterID.String()
}

func (e RenterCreatedEvent) EventVersion() int {
	return 1
}

func (e RenterCreatedEvent) OccurredAt() time.Time {
	return e.CreatedAt
}

// DomainEvent interface implementation
func (e RenterCreatedEvent) GetEventID() domain.ID { return domain.NewID() }

func (e RenterCreatedEvent) GetEventType() string { return "rental.renter.created" }

func (e RenterCreatedEvent) GetAggregateID() domain.ID { return e.RenterID }

func (e RenterCreatedEvent) GetAggregateType() string { return "renter" }

func (e RenterCreatedEvent) GetOccurredAt() time.Time { return e.CreatedAt }

func (e RenterCreatedEvent) GetUserID() domain.ID { return e.CreatedBy }

func (e RenterCreatedEvent) GetTenantID() domain.ID { return e.TenantID }

func (e RenterCreatedEvent) GetPayload() interface{} { return e }

// RenterVerifiedEvent is published when a renter's verification status changes
type RenterVerifiedEvent struct {
	RenterID           domain.ID `json:"renter_id"`
	TenantID           domain.ID `json:"tenant_id"`
	VerificationType   string    `json:"verification_type"`   // identity, income, employment, rental_history
	VerificationStatus string    `json:"verification_status"` // pending, verified, failed, expired
	VerifiedBy         domain.ID `json:"verified_by"`
	VerifiedAt         time.Time `json:"verified_at"`
	Notes              string    `json:"notes,omitempty"`
}

func (e RenterVerifiedEvent) EventName() string {
	return "rental.renter.verified"
}

func (e RenterVerifiedEvent) AggregateID() string {
	return e.RenterID.String()
}

func (e RenterVerifiedEvent) EventVersion() int {
	return 1
}

func (e RenterVerifiedEvent) OccurredAt() time.Time {
	return e.VerifiedAt
}

// DomainEvent interface implementation
func (e RenterVerifiedEvent) GetEventID() domain.ID { return domain.NewID() }

func (e RenterVerifiedEvent) GetEventType() string { return "rental.renter.verified" }

func (e RenterVerifiedEvent) GetAggregateID() domain.ID { return e.RenterID }

func (e RenterVerifiedEvent) GetAggregateType() string { return "renter" }

func (e RenterVerifiedEvent) GetOccurredAt() time.Time { return e.VerifiedAt }

func (e RenterVerifiedEvent) GetUserID() domain.ID { return e.VerifiedBy }

func (e RenterVerifiedEvent) GetTenantID() domain.ID { return e.TenantID }

func (e RenterVerifiedEvent) GetPayload() interface{} { return e }

// RenterStatusChangedEvent is published when a renter's status changes
type RenterStatusChangedEvent struct {
	RenterID  domain.ID  `json:"renter_id"`
	TenantID  domain.ID  `json:"tenant_id"`
	OldStatus string     `json:"old_status"` // active, inactive, suspended, blacklisted, former
	NewStatus string     `json:"new_status"`
	Reason    string     `json:"reason"`
	LeaseID   *domain.ID `json:"lease_id,omitempty"` // Associated lease if status change is lease-related
	ChangedBy domain.ID  `json:"changed_by"`
	ChangedAt time.Time  `json:"changed_at"`
}

func (e RenterStatusChangedEvent) EventName() string {
	return "rental.renter.status_changed"
}

func (e RenterStatusChangedEvent) AggregateID() string {
	return e.RenterID.String()
}

func (e RenterStatusChangedEvent) EventVersion() int {
	return 1
}

func (e RenterStatusChangedEvent) OccurredAt() time.Time {
	return e.ChangedAt
}

// DomainEvent interface implementation
func (e RenterStatusChangedEvent) GetEventID() domain.ID { return domain.NewID() }

func (e RenterStatusChangedEvent) GetEventType() string { return "rental.renter.status_changed" }

func (e RenterStatusChangedEvent) GetAggregateID() domain.ID { return e.RenterID }

func (e RenterStatusChangedEvent) GetAggregateType() string { return "renter" }

func (e RenterStatusChangedEvent) GetOccurredAt() time.Time { return e.ChangedAt }

func (e RenterStatusChangedEvent) GetUserID() domain.ID { return e.ChangedBy }

func (e RenterStatusChangedEvent) GetTenantID() domain.ID { return e.TenantID }

func (e RenterStatusChangedEvent) GetPayload() interface{} { return e }

// LeaseCreatedForProspectEvent is published when a prospect reaches the lease_created stage
type LeaseCreatedForProspectEvent struct {
	ProspectID domain.ID  `json:"prospect_id"`
	TenantID   domain.ID  `json:"tenant_id"`
	LeaseID    *domain.ID `json:"lease_id,omitempty"`
	CreatedBy  domain.ID  `json:"created_by"`
	CreatedAt  time.Time  `json:"occurred_at"`
}

func (e LeaseCreatedForProspectEvent) EventName() string {
	return "rental.prospect.lease_created"
}

func (e LeaseCreatedForProspectEvent) AggregateID() string {
	return e.ProspectID.String()
}

func (e LeaseCreatedForProspectEvent) EventVersion() int {
	return 1
}

func (e LeaseCreatedForProspectEvent) OccurredAt() time.Time {
	return e.CreatedAt
}

// DomainEvent interface implementation
func (e LeaseCreatedForProspectEvent) GetEventID() domain.ID { return domain.NewID() }

func (e LeaseCreatedForProspectEvent) GetEventType() string { return "rental.prospect.lease_created" }

func (e LeaseCreatedForProspectEvent) GetAggregateID() domain.ID { return e.ProspectID }

func (e LeaseCreatedForProspectEvent) GetAggregateType() string { return "prospect" }

func (e LeaseCreatedForProspectEvent) GetOccurredAt() time.Time { return e.CreatedAt }

func (e LeaseCreatedForProspectEvent) GetUserID() domain.ID { return e.CreatedBy }

func (e LeaseCreatedForProspectEvent) GetTenantID() domain.ID { return e.TenantID }

func (e LeaseCreatedForProspectEvent) GetPayload() interface{} { return e }

// PaymentReceivedForProspectEvent is published when initial payment is received for a prospect
type PaymentReceivedForProspectEvent struct {
	ProspectID domain.ID     `json:"prospect_id"`
	TenantID   domain.ID     `json:"tenant_id"`
	Amount     *domain.Money `json:"amount,omitempty"`
	ReceivedBy domain.ID     `json:"received_by"`
	ReceivedAt time.Time     `json:"occurred_at"`
}

func (e PaymentReceivedForProspectEvent) EventName() string {
	return "rental.prospect.payment_received"
}

func (e PaymentReceivedForProspectEvent) AggregateID() string {
	return e.ProspectID.String()
}

func (e PaymentReceivedForProspectEvent) EventVersion() int {
	return 1
}

func (e PaymentReceivedForProspectEvent) OccurredAt() time.Time {
	return e.ReceivedAt
}

// DomainEvent interface implementation
func (e PaymentReceivedForProspectEvent) GetEventID() domain.ID { return domain.NewID() }

func (e PaymentReceivedForProspectEvent) GetEventType() string {
	return "rental.prospect.payment_received"
}

func (e PaymentReceivedForProspectEvent) GetAggregateID() domain.ID { return e.ProspectID }

func (e PaymentReceivedForProspectEvent) GetAggregateType() string { return "prospect" }

func (e PaymentReceivedForProspectEvent) GetOccurredAt() time.Time { return e.ReceivedAt }

func (e PaymentReceivedForProspectEvent) GetUserID() domain.ID { return e.ReceivedBy }

func (e PaymentReceivedForProspectEvent) GetTenantID() domain.ID { return e.TenantID }

func (e PaymentReceivedForProspectEvent) GetPayload() interface{} { return e }
