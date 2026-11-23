package events

import (
	"context"
	"fmt"
	"time"


	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// RentalEventPublisher publishes rental domain events using the Transactional Outbox Pattern
type RentalEventPublisher struct {
	eventBus    domain.EventBus
	logger      domain.Logger
	outboxStore *outbox.OutboxStore
}

// NewRentalEventPublisher creates a new rental event publisher
func NewRentalEventPublisher(eventBus domain.EventBus, logger domain.Logger, outboxStore *outbox.OutboxStore) *RentalEventPublisher {
	return &RentalEventPublisher{
		eventBus:    eventBus,
		logger:      logger,
		outboxStore: outboxStore,
	}
}

// PublishLeaseCreated publishes a lease created event within a transaction
func (p *RentalEventPublisher) PublishLeaseCreated(ctx context.Context, lease *rentalDomain.Lease) error {
	event := &LeaseCreatedEvent{
		BaseEvent: BaseEvent{
			EventID:       domain.NewID(),
			EventType:     "rental.lease.created",
			AggregateID:   lease.ID,
			AggregateType: "lease",
			TenantID:      lease.TenantID,
			UserID:        lease.CreatedBy,
			OccurredAt:    time.Now(),
		},
		LeaseID:     lease.ID,
		PropertyID:  lease.PropertyID,
		RenterID:    lease.RenterID,
		MonthlyRent: lease.MonthlyRent,
		StartDate:   lease.StartDate,
		EndDate:     lease.EndDate,
		Status:      string(lease.Status),
	}

	return p.publishEvent(ctx, event)
}

// PublishLeaseActivated publishes a lease activated event within a transaction
func (p *RentalEventPublisher) PublishLeaseActivated(ctx context.Context, lease *rentalDomain.Lease) error {
	event := &LeaseActivatedEvent{
		BaseEvent: BaseEvent{
			EventID:       domain.NewID(),
			EventType:     "rental.lease.activated",
			AggregateID:   lease.ID,
			AggregateType: "lease",
			TenantID:      lease.TenantID,
			UserID:        lease.UpdatedBy,
			OccurredAt:    time.Now(),
		},
		LeaseID:    lease.ID,
		PropertyID: lease.PropertyID,
		StartDate:  lease.StartDate,
		EndDate:    lease.EndDate,
	}

	return p.publishEvent(ctx, event)
}

// PublishLeaseTerminated publishes a lease terminated event within a transaction
func (p *RentalEventPublisher) PublishLeaseTerminated(ctx context.Context, lease *rentalDomain.Lease) error {
	event := &LeaseTerminatedEvent{
		BaseEvent: BaseEvent{
			EventID:       domain.NewID(),
			EventType:     "rental.lease.terminated",
			AggregateID:   lease.ID,
			AggregateType: "lease",
			TenantID:      lease.TenantID,
			UserID:        lease.UpdatedBy,
			OccurredAt:    time.Now(),
		},
		LeaseID:           lease.ID,
		PropertyID:        lease.PropertyID,
		TerminationReason: lease.TerminationReason,
		TerminationDate:   lease.TerminationDate,
	}

	return p.publishEvent(ctx, event)
}

// PublishLeaseRenewed publishes a lease renewed event within a transaction
func (p *RentalEventPublisher) PublishLeaseRenewed(ctx context.Context, oldLease, newLease *rentalDomain.Lease) error {
	event := &LeaseRenewedEvent{
		BaseEvent: BaseEvent{
			EventID:       domain.NewID(),
			EventType:     "rental.lease.renewed",
			AggregateID:   newLease.ID,
			AggregateType: "lease",
			TenantID:      newLease.TenantID,
			UserID:        newLease.CreatedBy,
			OccurredAt:    time.Now(),
		},
		OldLeaseID: oldLease.ID,
		NewLeaseID: newLease.ID,
		PropertyID: newLease.PropertyID,
		NewEndDate: newLease.EndDate,
	}

	return p.publishEvent(ctx, event)
}

// PublishRentPaymentCreated publishes a rent payment created event within a transaction
func (p *RentalEventPublisher) PublishRentPaymentCreated(ctx context.Context, payment *rentalDomain.RentPayment) error {
	event := &RentPaymentCreatedEvent{
		BaseEvent: BaseEvent{
			EventID:       domain.NewID(),
			EventType:     "rental.payment.created",
			AggregateID:   payment.ID,
			AggregateType: "payment",
			TenantID:      payment.TenantID,
			UserID:        payment.CreatedBy,
			OccurredAt:    time.Now(),
		},
		PaymentID: payment.ID,
		LeaseID:   payment.LeaseID,
		AmountDue: payment.AmountDue,
		DueDate:   payment.DueDate,
		Status:    string(payment.Status),
	}

	return p.publishEvent(ctx, event)
}

// PublishRentPaymentCompleted publishes a rent payment completed event within a transaction
func (p *RentalEventPublisher) PublishRentPaymentCompleted(ctx context.Context, payment *rentalDomain.RentPayment) error {
	event := &RentPaymentCompletedEvent{
		BaseEvent: BaseEvent{
			EventID:       domain.NewID(),
			EventType:     "rental.payment.completed",
			AggregateID:   payment.ID,
			AggregateType: "payment",
			TenantID:      payment.TenantID,
			UserID:        payment.UpdatedBy,
			OccurredAt:    time.Now(),
		},
		PaymentID:   payment.ID,
		LeaseID:     payment.LeaseID,
		AmountPaid:  payment.AmountPaid,
		CompletedAt: payment.PaidDate,
	}

	return p.publishEvent(ctx, event)
}

// PublishRentPaymentFailed publishes a rent payment failed event within a transaction
func (p *RentalEventPublisher) PublishRentPaymentFailed(ctx context.Context, payment *rentalDomain.RentPayment) error {
	event := &RentPaymentFailedEvent{
		BaseEvent: BaseEvent{
			EventID:       domain.NewID(),
			EventType:     "rental.payment.failed",
			AggregateID:   payment.ID,
			AggregateType: "payment",
			TenantID:      payment.TenantID,
			UserID:        payment.UpdatedBy,
			OccurredAt:    time.Now(),
		},
		PaymentID:     payment.ID,
		LeaseID:       payment.LeaseID,
		AmountDue:     payment.AmountDue,
		FailureReason: payment.FailureReason,
	}

	return p.publishEvent(ctx, event)
}

// PublishRenterProfileCreated publishes a renter profile created event within a transaction
func (p *RentalEventPublisher) PublishRenterProfileCreated(ctx context.Context, profile *rentalDomain.RenterProfile) error {
	event := &RenterProfileCreatedEvent{
		BaseEvent: BaseEvent{
			EventID:       domain.NewID(),
			EventType:     "rental.renter.created",
			AggregateID:   profile.ID,
			AggregateType: "renter",
			TenantID:      profile.TenantID,
			UserID:        profile.CreatedBy,
			OccurredAt:    time.Now(),
		},
		ProfileID:     profile.ID,
		UserID:        profile.UserID,
		HasLinkedUser: profile.HasLinkedUser(),
		Email:         profile.Email,
		FullName:      profile.FullName,
	}

	return p.publishEvent(ctx, event)
}

// PublishRenterInvitationSent publishes a renter invitation sent event within a transaction
func (p *RentalEventPublisher) PublishRenterInvitationSent(ctx context.Context, profile *rentalDomain.RenterProfile, sentBy domain.ID, isResend bool) error {
	event := &RenterInvitationSentEvent{
		BaseEvent: BaseEvent{
			EventID:       domain.NewID(),
			EventType:     "rental.invitation.sent",
			AggregateID:   profile.ID,
			AggregateType: "renter",
			TenantID:      profile.TenantID,
			UserID:        sentBy,
			OccurredAt:    time.Now(),
		},
		RenterID:  profile.ID,
		Email:     profile.Email,
		FullName:  profile.FullName,
		SentBy:    sentBy,
		ExpiresAt: *profile.InvitationExpiresAt,
		IsResend:  isResend,
	}

	return p.publishEvent(ctx, event)
}

// PublishRenterInvitationAccepted publishes a renter invitation accepted event within a transaction
func (p *RentalEventPublisher) PublishRenterInvitationAccepted(ctx context.Context, profile *rentalDomain.RenterProfile, userID domain.ID) error {
	event := &RenterInvitationAcceptedEvent{
		BaseEvent: BaseEvent{
			EventID:       domain.NewID(),
			EventType:     "rental.invitation.accepted",
			AggregateID:   profile.ID,
			AggregateType: "renter",
			TenantID:      profile.TenantID,
			UserID:        userID,
			OccurredAt:    time.Now(),
		},
		RenterID:   profile.ID,
		Email:      profile.Email,
		FullName:   profile.FullName,
		UserID:     userID,
		AcceptedAt: time.Now(),
	}

	return p.publishEvent(ctx, event)
}

// PublishRenterInvitationCancelled publishes a renter invitation cancelled event within a transaction
func (p *RentalEventPublisher) PublishRenterInvitationCancelled(ctx context.Context, profile *rentalDomain.RenterProfile, cancelledBy domain.ID) error {
	event := &RenterInvitationCancelledEvent{
		BaseEvent: BaseEvent{
			EventID:       domain.NewID(),
			EventType:     "rental.invitation.cancelled",
			AggregateID:   profile.ID,
			AggregateType: "renter",
			TenantID:      profile.TenantID,
			UserID:        cancelledBy,
			OccurredAt:    time.Now(),
		},
		RenterID:    profile.ID,
		Email:       profile.Email,
		FullName:    profile.FullName,
		CancelledBy: cancelledBy,
		CancelledAt: time.Now(),
	}

	return p.publishEvent(ctx, event)
}

// PublishRenterProfileVerified publishes a renter profile verified event within a transaction
func (p *RentalEventPublisher) PublishRenterProfileVerified(ctx context.Context, profile *rentalDomain.RenterProfile) error {
	event := &RenterProfileVerifiedEvent{
		BaseEvent: BaseEvent{
			EventID:       domain.NewID(),
			EventType:     "rental.renter.verified",
			AggregateID:   profile.ID,
			AggregateType: "renter",
			TenantID:      profile.TenantID,
			UserID:        profile.UpdatedBy,
			OccurredAt:    time.Now(),
		},
		ProfileID:     profile.ID,
		UserID:        profile.UserID,
		HasLinkedUser: profile.HasLinkedUser(),
		VerifiedAt:    profile.VerifiedAt,
	}

	return p.publishEvent(ctx, event)
}

// publishEvent saves an event to the outbox store within a transaction
func (p *RentalEventPublisher) publishEvent(ctx context.Context, event RentalDomainEvent) error {
	p.logger.Info("Saving rental event to outbox",
		domain.Field{Key: "event_type", Value: event.GetEventType()},
		domain.Field{Key: "event_id", Value: event.GetEventID()},
		domain.Field{Key: "aggregate_id", Value: event.GetAggregateID()},
	)

	// Convert to domain event
	domainEvent := &DomainEventWrapper{
		event: event,
	}

	// Save to outbox store within the transaction
	if err := p.outboxStore.SaveEventCtx(ctx, domainEvent); err != nil {
		p.logger.Error("Failed to save rental event to outbox",
			domain.Field{Key: "event_type", Value: event.GetEventType()},
			domain.Field{Key: "event_id", Value: event.GetEventID()},
			domain.Field{Key: "error", Value: err.Error()},
		)
		return fmt.Errorf("failed to save event to outbox: %w", err)
	}

	return nil
}

// DomainEventWrapper wraps rental events to implement domain.DomainEvent
type DomainEventWrapper struct {
	event RentalDomainEvent
}

func (w *DomainEventWrapper) GetEventID() domain.ID {
	return w.event.GetEventID()
}

func (w *DomainEventWrapper) GetEventType() string {
	return w.event.GetEventType()
}

func (w *DomainEventWrapper) GetAggregateID() domain.ID {
	return w.event.GetAggregateID()
}

func (w *DomainEventWrapper) GetAggregateType() string {
	return w.event.GetAggregateType()
}

func (w *DomainEventWrapper) GetTenantID() domain.ID {
	return w.event.GetTenantID()
}

func (w *DomainEventWrapper) GetUserID() domain.ID {
	return w.event.GetUserID()
}

func (w *DomainEventWrapper) GetOccurredAt() time.Time {
	return w.event.GetOccurredAt()
}

func (w *DomainEventWrapper) GetPayload() interface{} {
	return w.event
}

// RentalDomainEvent interface for rental events
type RentalDomainEvent interface {
	GetEventID() domain.ID
	GetEventType() string
	GetAggregateID() domain.ID
	GetAggregateType() string
	GetTenantID() domain.ID
	GetUserID() domain.ID
	GetOccurredAt() time.Time
}

// BaseEvent provides common event fields
type BaseEvent struct {
	EventID       domain.ID `json:"event_id"`
	EventType     string    `json:"event_type"`
	AggregateID   domain.ID `json:"aggregate_id"`
	AggregateType string    `json:"aggregate_type"`
	TenantID      domain.ID `json:"tenant_id"`
	UserID        domain.ID `json:"user_id"`
	OccurredAt    time.Time `json:"occurred_at"`
}

func (e BaseEvent) GetEventID() domain.ID       { return e.EventID }
func (e BaseEvent) GetEventType() string        { return e.EventType }
func (e BaseEvent) GetAggregateID() domain.ID   { return e.AggregateID }
func (e BaseEvent) GetAggregateType() string    { return e.AggregateType }
func (e BaseEvent) GetTenantID() domain.ID      { return e.TenantID }
func (e BaseEvent) GetUserID() domain.ID        { return e.UserID }
func (e BaseEvent) GetOccurredAt() time.Time    { return e.OccurredAt }

// Specific event types

// LeaseCreatedEvent represents a lease creation event
// Note: Landlord/owner is now derived from the property, not stored on the lease
type LeaseCreatedEvent struct {
	BaseEvent
	LeaseID     domain.ID    `json:"lease_id"`
	PropertyID  domain.ID    `json:"property_id"`
	RenterID    *domain.ID   `json:"renter_id,omitempty"` // Optional for draft leases
	MonthlyRent domain.Money `json:"monthly_rent"`
	StartDate   time.Time    `json:"start_date"`
	EndDate     time.Time    `json:"end_date"`
	Status      string       `json:"status"`
}

// LeaseActivatedEvent represents a lease activation event
type LeaseActivatedEvent struct {
	BaseEvent
	LeaseID    domain.ID `json:"lease_id"`
	PropertyID domain.ID `json:"property_id"`
	StartDate  time.Time `json:"start_date"`
	EndDate    time.Time `json:"end_date"`
}

// LeaseTerminatedEvent represents a lease termination event
type LeaseTerminatedEvent struct {
	BaseEvent
	LeaseID           domain.ID  `json:"lease_id"`
	PropertyID        domain.ID  `json:"property_id"`
	TerminationReason *string    `json:"termination_reason,omitempty"`
	TerminationDate   *time.Time `json:"termination_date,omitempty"`
}

// LeaseRenewedEvent represents a lease renewal event
type LeaseRenewedEvent struct {
	BaseEvent
	OldLeaseID domain.ID `json:"old_lease_id"`
	NewLeaseID domain.ID `json:"new_lease_id"`
	PropertyID domain.ID `json:"property_id"`
	NewEndDate time.Time `json:"new_end_date"`
}

// RentPaymentCreatedEvent represents a rent payment creation event
type RentPaymentCreatedEvent struct {
	BaseEvent
	PaymentID domain.ID    `json:"payment_id"`
	LeaseID   domain.ID    `json:"lease_id"`
	AmountDue domain.Money `json:"amount_due"`
	DueDate   time.Time    `json:"due_date"`
	Status    string       `json:"status"`
}

// RentPaymentCompletedEvent represents a rent payment completion event
type RentPaymentCompletedEvent struct {
	BaseEvent
	PaymentID   domain.ID    `json:"payment_id"`
	LeaseID     domain.ID    `json:"lease_id"`
	AmountPaid  domain.Money `json:"amount_paid"`
	CompletedAt *time.Time   `json:"completed_at,omitempty"`
}

// RentPaymentFailedEvent represents a rent payment failure event
type RentPaymentFailedEvent struct {
	BaseEvent
	PaymentID     domain.ID    `json:"payment_id"`
	LeaseID       domain.ID    `json:"lease_id"`
	AmountDue     domain.Money `json:"amount_due"`
	FailureReason *string      `json:"failure_reason,omitempty"`
}

// RenterProfileCreatedEvent represents a renter profile creation event
type RenterProfileCreatedEvent struct {
	BaseEvent
	ProfileID     domain.ID  `json:"profile_id"`
	UserID        *domain.ID `json:"user_id,omitempty"`          // Optional: nil for renters without portal access
	HasLinkedUser bool       `json:"has_linked_user"`            // True if renter has a linked user account
	Email         string     `json:"email"`
	FullName      string     `json:"full_name"`
}

// RenterProfileVerifiedEvent represents a renter profile verification event
type RenterProfileVerifiedEvent struct {
	BaseEvent
	ProfileID     domain.ID  `json:"profile_id"`
	UserID        *domain.ID `json:"user_id,omitempty"`          // Optional: nil for renters without portal access
	HasLinkedUser bool       `json:"has_linked_user"`            // True if renter has a linked user account
	VerifiedAt    *time.Time `json:"verified_at,omitempty"`
}

// ===== PROSPECT LIFECYCLE EVENTS =====

// ProspectCreatedEvent represents a prospect creation event
type ProspectCreatedEvent struct {
	BaseEvent
	ProspectID    domain.ID      `json:"prospect_id"`
	Email         string         `json:"email"`
	FirstName     string         `json:"first_name"`
	LastName      string         `json:"last_name"`
	PhoneNumber   string         `json:"phone_number,omitempty"`
	Source        string         `json:"source"`
	SourceDetails domain.JSONMap `json:"source_details,omitempty"`
}

// ApplicationSubmittedEvent represents an application submission event
type ApplicationSubmittedEvent struct {
	BaseEvent
	ProspectID             domain.ID   `json:"prospect_id"`
	Email                  string      `json:"email"`
	FirstName              string      `json:"first_name"`
	LastName               string      `json:"last_name"`
	InterestedProperties   []domain.ID `json:"interested_properties"`
	DesiredMoveDate        *time.Time  `json:"desired_move_date,omitempty"`
	MonthlyIncomeAmount    *int64      `json:"monthly_income_amount,omitempty"`
	ConsentCreditCheck     bool        `json:"consent_credit_check"`
	HasRequiredDocuments   bool        `json:"has_required_documents"`
	ApplicationSubmittedAt time.Time   `json:"application_submitted_at"`
}

// ProspectApprovedEvent represents a prospect approval event
type ProspectApprovedEvent struct {
	BaseEvent
	ProspectID     domain.ID `json:"prospect_id"`
	Email          string    `json:"email"`
	FirstName      string    `json:"first_name"`
	LastName       string    `json:"last_name"`
	PhoneNumber    string    `json:"phone_number,omitempty"`
	ApprovalReason string    `json:"approval_reason"`
	ApprovedAt     time.Time `json:"approved_at"`
	VettingScore   *int      `json:"vetting_score,omitempty"`
}

// ProspectRejectedEvent represents a prospect rejection event
type ProspectRejectedEvent struct {
	BaseEvent
	ProspectID      domain.ID  `json:"prospect_id"`
	Email           string     `json:"email"`
	FirstName       string     `json:"first_name"`
	LastName        string     `json:"last_name"`
	RejectionReason string     `json:"rejection_reason"`
	RejectedAt      time.Time  `json:"rejected_at"`
	VettingScore    *int       `json:"vetting_score,omitempty"`
	CanReapply      bool       `json:"can_reapply"`
	ReapplyAfter    *time.Time `json:"reapply_after,omitempty"`
}

// VettingWorkflowStartedEvent represents a vetting workflow start event
type VettingWorkflowStartedEvent struct {
	BaseEvent
	VettingID      domain.ID   `json:"vetting_id"`
	ProspectID     domain.ID   `json:"prospect_id"`
	PropertyID     *domain.ID  `json:"property_id,omitempty"`
	VettingType    string      `json:"vetting_type"`
	ChecksRequired []string    `json:"checks_required"`
	Priority       string      `json:"priority"`
	EstimatedDays  int         `json:"estimated_days"`
	StartedAt      time.Time   `json:"started_at"`
}

// VettingWorkflowCompletedEvent represents a vetting workflow completion event
type VettingWorkflowCompletedEvent struct {
	BaseEvent
	VettingID       domain.ID            `json:"vetting_id"`
	ProspectID      domain.ID            `json:"prospect_id"`
	PropertyID      *domain.ID           `json:"property_id,omitempty"`
	OverallResult   string               `json:"overall_result"`
	OverallScore    int                  `json:"overall_score"`
	CheckResults    map[string]interface{} `json:"check_results"`
	Recommendation  string               `json:"recommendation"`
	Notes           string               `json:"notes,omitempty"`
	CompletedAt     time.Time            `json:"completed_at"`
	ProcessingDays  int                  `json:"processing_days"`
}

// RenterActivatedEvent represents a renter activation event
type RenterActivatedEvent struct {
	BaseEvent
	ProspectID        domain.ID  `json:"prospect_id"`
	RenterProfileID   domain.ID  `json:"renter_profile_id"`
	UserAccountID     *domain.ID `json:"user_account_id,omitempty"`
	Email             string     `json:"email"`
	FirstName         string     `json:"first_name"`
	LastName          string     `json:"last_name"`
	PhoneNumber       string     `json:"phone_number,omitempty"`
	PreferredLanguage string     `json:"preferred_language"`
	ActivatedAt       time.Time  `json:"activated_at"`
	ActivationMethod  string     `json:"activation_method"`
	AutoLoginEnabled  bool       `json:"auto_login_enabled"`
}

// ===== RENTER INVITATION EVENTS =====

// RenterInvitationSentEvent is published when a portal invitation is sent to a renter
type RenterInvitationSentEvent struct {
	BaseEvent
	RenterID   domain.ID `json:"renter_id"`
	Email      string    `json:"email"`
	FullName   string    `json:"full_name"`
	SentBy     domain.ID `json:"sent_by"`
	ExpiresAt  time.Time `json:"expires_at"`
	IsResend   bool      `json:"is_resend"`
}

// RenterInvitationAcceptedEvent is published when a renter accepts a portal invitation
type RenterInvitationAcceptedEvent struct {
	BaseEvent
	RenterID   domain.ID `json:"renter_id"`
	Email      string    `json:"email"`
	FullName   string    `json:"full_name"`
	UserID     domain.ID `json:"user_id"`
	AcceptedAt time.Time `json:"accepted_at"`
}

// RenterInvitationCancelledEvent is published when a renter invitation is cancelled
type RenterInvitationCancelledEvent struct {
	BaseEvent
	RenterID    domain.ID `json:"renter_id"`
	Email       string    `json:"email"`
	FullName    string    `json:"full_name"`
	CancelledBy domain.ID `json:"cancelled_by"`
	CancelledAt time.Time `json:"cancelled_at"`
}
