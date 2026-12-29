package domain

import (
	"time"

	"maagi/internal/shared/domain"
)

// LeaseCreatedEvent is published when a new lease is created
type LeaseCreatedEvent struct {
	LeaseID     domain.ID    `json:"lease_id"`
	PropertyID  domain.ID    `json:"property_id"`
	TenantID    domain.ID    `json:"tenant_id"` // Organization tenant ID
	RenterID    domain.ID    `json:"renter_id"` // Renter profile ID (primary renter for backward compatibility)
	LandlordID  domain.ID    `json:"landlord_id"`
	StartDate   time.Time    `json:"start_date"`
	EndDate     time.Time    `json:"end_date"`
	MonthlyRent domain.Money `json:"monthly_rent"`
	CreatedBy   domain.ID    `json:"created_by"`
	CreatedAt   time.Time    `json:"created_at"`
	// Multi-unit support (added for cross-aggregate coordination)
	UnitID *domain.ID `json:"unit_id,omitempty"` // Unit ID for multi-unit properties
	// Multi-party support
	RenterIDs []domain.ID `json:"renter_ids,omitempty"` // All renter IDs for multi-party leases
	// EngagementID is the rental engagement the lease is under.
	EngagementID *domain.ID `json:"engagement_id,omitempty"`
	Status       string     `json:"status"`
}

func (e LeaseCreatedEvent) EventName() string {
	return "rental.lease.created"
}

func (e LeaseCreatedEvent) AggregateID() string {
	return e.LeaseID.String()
}

func (e LeaseCreatedEvent) EventVersion() int {
	return 1
}

func (e LeaseCreatedEvent) OccurredAt() time.Time {
	return e.CreatedAt
}

// DomainEvent interface implementation
func (e LeaseCreatedEvent) GetEventID() domain.ID { return domain.NewID() }

func (e LeaseCreatedEvent) GetEventType() string { return "rental.lease.created" }

func (e LeaseCreatedEvent) GetAggregateID() domain.ID { return e.LeaseID }

func (e LeaseCreatedEvent) GetAggregateType() string { return "lease" }

func (e LeaseCreatedEvent) GetOccurredAt() time.Time { return e.CreatedAt }

func (e LeaseCreatedEvent) GetUserID() domain.ID { return e.CreatedBy }

func (e LeaseCreatedEvent) GetTenantID() domain.ID { return e.TenantID }

func (e LeaseCreatedEvent) GetPayload() interface{} { return e }

// LeaseActivatedEvent is published when a lease becomes active
type LeaseActivatedEvent struct {
	LeaseID     domain.ID `json:"lease_id"`
	PropertyID  domain.ID `json:"property_id"`
	TenantID    domain.ID `json:"tenant_id"`
	ActivatedBy domain.ID `json:"activated_by"`
	ActivatedAt time.Time `json:"activated_at"`
	// Multi-unit support (added for cross-aggregate coordination)
	UnitID *domain.ID `json:"unit_id,omitempty"` // Unit ID for multi-unit properties
	// Multi-party support
	RenterIDs []domain.ID `json:"renter_ids,omitempty"` // All renter IDs associated with this lease
	// Portal invite support
	SendPortalInvite bool `json:"send_portal_invite"` // Whether to send portal invite to renters
}

func (e LeaseActivatedEvent) EventName() string {
	return "rental.lease.activated"
}

func (e LeaseActivatedEvent) AggregateID() string {
	return e.LeaseID.String()
}

func (e LeaseActivatedEvent) EventVersion() int {
	return 1
}

func (e LeaseActivatedEvent) OccurredAt() time.Time {
	return e.ActivatedAt
}

// DomainEvent interface implementation
func (e LeaseActivatedEvent) GetEventID() domain.ID { return domain.NewID() }

func (e LeaseActivatedEvent) GetEventType() string { return "rental.lease.activated" }

func (e LeaseActivatedEvent) GetAggregateID() domain.ID { return e.LeaseID }

func (e LeaseActivatedEvent) GetAggregateType() string { return "lease" }

func (e LeaseActivatedEvent) GetOccurredAt() time.Time { return e.ActivatedAt }

func (e LeaseActivatedEvent) GetUserID() domain.ID { return e.ActivatedBy }

func (e LeaseActivatedEvent) GetTenantID() domain.ID { return e.TenantID }

func (e LeaseActivatedEvent) GetPayload() interface{} { return e }

// LeaseSignedEvent is published when a lease is signed
type LeaseSignedEvent struct {
	LeaseID     domain.ID `json:"lease_id"`
	PropertyID  domain.ID `json:"property_id"`
	TenantID    domain.ID `json:"tenant_id"`
	SignedBy    domain.ID `json:"signed_by"`
	SignedAt    time.Time `json:"signed_at"`
	ContractURL string    `json:"contract_url"`
}

func (e LeaseSignedEvent) EventName() string {
	return "rental.lease.signed"
}

func (e LeaseSignedEvent) AggregateID() string {
	return e.LeaseID.String()
}

func (e LeaseSignedEvent) EventVersion() int {
	return 1
}

func (e LeaseSignedEvent) OccurredAt() time.Time {
	return e.SignedAt
}

// DomainEvent interface implementation
func (e LeaseSignedEvent) GetEventID() domain.ID { return domain.NewID() }

func (e LeaseSignedEvent) GetEventType() string { return "rental.lease.signed" }

func (e LeaseSignedEvent) GetAggregateID() domain.ID { return e.LeaseID }

func (e LeaseSignedEvent) GetAggregateType() string { return "lease" }

func (e LeaseSignedEvent) GetOccurredAt() time.Time { return e.SignedAt }

func (e LeaseSignedEvent) GetUserID() domain.ID { return e.SignedBy }

func (e LeaseSignedEvent) GetTenantID() domain.ID { return e.TenantID }

func (e LeaseSignedEvent) GetPayload() interface{} { return e }

// LeaseTerminatedEvent is published when a lease is terminated
type LeaseTerminatedEvent struct {
	LeaseID           domain.ID `json:"lease_id"`
	PropertyID        domain.ID `json:"property_id"`
	TenantID          domain.ID `json:"tenant_id"`
	TerminationReason string    `json:"termination_reason"`
	TerminationDate   time.Time `json:"termination_date"`
	TerminatedBy      domain.ID `json:"terminated_by"`
	TerminatedAt      time.Time `json:"terminated_at"`
	// Multi-unit support (added for cross-aggregate coordination)
	UnitID *domain.ID `json:"unit_id,omitempty"` // Unit ID for multi-unit properties
	// Multi-party support
	RenterIDs []domain.ID `json:"renter_ids,omitempty"` // All renter IDs to update status for
}

func (e LeaseTerminatedEvent) EventName() string {
	return "rental.lease.terminated"
}

func (e LeaseTerminatedEvent) AggregateID() string {
	return e.LeaseID.String()
}

func (e LeaseTerminatedEvent) EventVersion() int {
	return 1
}

func (e LeaseTerminatedEvent) OccurredAt() time.Time {
	return e.TerminatedAt
}

// DomainEvent interface implementation
func (e LeaseTerminatedEvent) GetEventID() domain.ID { return domain.NewID() }

func (e LeaseTerminatedEvent) GetEventType() string { return "rental.lease.terminated" }

func (e LeaseTerminatedEvent) GetAggregateID() domain.ID { return e.LeaseID }

func (e LeaseTerminatedEvent) GetAggregateType() string { return "lease" }

func (e LeaseTerminatedEvent) GetOccurredAt() time.Time { return e.TerminatedAt }

func (e LeaseTerminatedEvent) GetUserID() domain.ID { return e.TerminatedBy }

func (e LeaseTerminatedEvent) GetTenantID() domain.ID { return e.TenantID }

func (e LeaseTerminatedEvent) GetPayload() interface{} { return e }

// LeaseRenewedEvent is published when a lease is renewed
type LeaseRenewedEvent struct {
	OriginalLeaseID domain.ID `json:"original_lease_id"`
	NewLeaseID      domain.ID `json:"new_lease_id"`
	PropertyID      domain.ID `json:"property_id"`
	TenantID        domain.ID `json:"tenant_id"`
	NewEndDate      time.Time `json:"new_end_date"`
	RenewedBy       domain.ID `json:"renewed_by"`
	RenewedAt       time.Time `json:"renewed_at"`
}

func (e LeaseRenewedEvent) EventName() string {
	return "rental.lease.renewed"
}

func (e LeaseRenewedEvent) AggregateID() string {
	return e.OriginalLeaseID.String()
}

func (e LeaseRenewedEvent) EventVersion() int {
	return 1
}

func (e LeaseRenewedEvent) OccurredAt() time.Time {
	return e.RenewedAt
}

// DomainEvent interface implementation
func (e LeaseRenewedEvent) GetEventID() domain.ID { return domain.NewID() }

func (e LeaseRenewedEvent) GetEventType() string { return "rental.lease.renewed" }

func (e LeaseRenewedEvent) GetAggregateID() domain.ID { return e.OriginalLeaseID }

func (e LeaseRenewedEvent) GetAggregateType() string { return "lease" }

func (e LeaseRenewedEvent) GetOccurredAt() time.Time { return e.RenewedAt }

func (e LeaseRenewedEvent) GetUserID() domain.ID { return e.RenewedBy }

func (e LeaseRenewedEvent) GetTenantID() domain.ID { return e.TenantID }

func (e LeaseRenewedEvent) GetPayload() interface{} { return e }

// TenantMoveInEvent is published when a tenant moves in
type TenantMoveInEvent struct {
	LeaseID          domain.ID `json:"lease_id"`
	PropertyID       domain.ID `json:"property_id"`
	TenantID         domain.ID `json:"tenant_id"`
	MoveInDate       time.Time `json:"move_in_date"`
	InspectionReport string    `json:"inspection_report,omitempty"`
	KeysHandedOver   bool      `json:"keys_handed_over"`
	ProcessedBy      domain.ID `json:"processed_by"`
	ProcessedAt      time.Time `json:"processed_at"`
}

func (e TenantMoveInEvent) EventName() string {
	return "rental.tenant.move_in"
}

func (e TenantMoveInEvent) AggregateID() string {
	return e.LeaseID.String()
}

func (e TenantMoveInEvent) EventVersion() int {
	return 1
}

func (e TenantMoveInEvent) OccurredAt() time.Time {
	return e.ProcessedAt
}

// DomainEvent interface implementation
func (e TenantMoveInEvent) GetEventID() domain.ID { return domain.NewID() }

func (e TenantMoveInEvent) GetEventType() string { return "rental.tenant.move_in" }

func (e TenantMoveInEvent) GetAggregateID() domain.ID { return e.LeaseID }

func (e TenantMoveInEvent) GetAggregateType() string { return "lease" }

func (e TenantMoveInEvent) GetOccurredAt() time.Time { return e.ProcessedAt }

func (e TenantMoveInEvent) GetUserID() domain.ID { return e.ProcessedBy }

func (e TenantMoveInEvent) GetTenantID() domain.ID { return e.TenantID }

func (e TenantMoveInEvent) GetPayload() interface{} { return e }

// TenantMoveOutEvent is published when a tenant moves out
type TenantMoveOutEvent struct {
	LeaseID               domain.ID    `json:"lease_id"`
	PropertyID            domain.ID    `json:"property_id"`
	TenantID              domain.ID    `json:"tenant_id"`
	MoveOutDate           time.Time    `json:"move_out_date"`
	FinalInspectionReport string       `json:"final_inspection_report,omitempty"`
	SecurityDepositRefund domain.Money `json:"security_deposit_refund"`
	KeysReturned          bool         `json:"keys_returned"`
	ProcessedBy           domain.ID    `json:"processed_by"`
	ProcessedAt           time.Time    `json:"processed_at"`
}

func (e TenantMoveOutEvent) EventName() string {
	return "rental.tenant.move_out"
}

func (e TenantMoveOutEvent) AggregateID() string {
	return e.LeaseID.String()
}

func (e TenantMoveOutEvent) EventVersion() int {
	return 1
}

func (e TenantMoveOutEvent) OccurredAt() time.Time {
	return e.ProcessedAt
}

// DomainEvent interface implementation
func (e TenantMoveOutEvent) GetEventID() domain.ID { return domain.NewID() }

func (e TenantMoveOutEvent) GetEventType() string { return "rental.tenant.move_out" }

func (e TenantMoveOutEvent) GetAggregateID() domain.ID { return e.LeaseID }

func (e TenantMoveOutEvent) GetAggregateType() string { return "lease" }

func (e TenantMoveOutEvent) GetOccurredAt() time.Time { return e.ProcessedAt }

func (e TenantMoveOutEvent) GetUserID() domain.ID { return e.ProcessedBy }

func (e TenantMoveOutEvent) GetTenantID() domain.ID { return e.TenantID }

func (e TenantMoveOutEvent) GetPayload() interface{} { return e }

// LeaseExpirationWarningEvent is published before lease expiration
type LeaseExpirationWarningEvent struct {
	LeaseID        domain.ID `json:"lease_id"`
	PropertyID     domain.ID `json:"property_id"`
	TenantID       domain.ID `json:"tenant_id"`
	LandlordID     domain.ID `json:"landlord_id"`
	ExpirationDate time.Time `json:"expiration_date"`
	DaysToExpiry   int       `json:"days_to_expiry"`
	IsRenewable    bool      `json:"is_renewable"`
	WarningType    string    `json:"warning_type"` // "30_days", "7_days", "1_day"
	CreatedAt      time.Time `json:"created_at"`
}

func (e LeaseExpirationWarningEvent) EventName() string {
	return "rental.lease.expiration_warning"
}

func (e LeaseExpirationWarningEvent) AggregateID() string {
	return e.LeaseID.String()
}

func (e LeaseExpirationWarningEvent) EventVersion() int {
	return 1
}

func (e LeaseExpirationWarningEvent) OccurredAt() time.Time {
	return e.CreatedAt
}

// DomainEvent interface implementation
func (e LeaseExpirationWarningEvent) GetEventID() domain.ID { return domain.NewID() }

func (e LeaseExpirationWarningEvent) GetEventType() string { return "rental.lease.expiration_warning" }

func (e LeaseExpirationWarningEvent) GetAggregateID() domain.ID { return e.LeaseID }

func (e LeaseExpirationWarningEvent) GetAggregateType() string { return "lease" }

func (e LeaseExpirationWarningEvent) GetOccurredAt() time.Time { return e.CreatedAt }

func (e LeaseExpirationWarningEvent) GetUserID() domain.ID { return domain.ID{} }

func (e LeaseExpirationWarningEvent) GetTenantID() domain.ID { return e.TenantID }

func (e LeaseExpirationWarningEvent) GetPayload() interface{} { return e }

// LeasePartyAddedEvent is published when a party is added to a lease
type LeasePartyAddedEvent struct {
	LeasePartyID domain.ID `json:"lease_party_id"`
	LeaseID      domain.ID `json:"lease_id"`
	RenterID     domain.ID `json:"renter_id"`
	TenantID     domain.ID `json:"tenant_id"`
	Role         string    `json:"role"` // primary_renter, co_renter, occupant, guarantor, cosigner
	AddedBy      domain.ID `json:"added_by"`
	AddedAt      time.Time `json:"added_at"`
}

func (e LeasePartyAddedEvent) EventName() string {
	return "rental.lease.party_added"
}

func (e LeasePartyAddedEvent) AggregateID() string {
	return e.LeaseID.String()
}

func (e LeasePartyAddedEvent) EventVersion() int {
	return 1
}

func (e LeasePartyAddedEvent) OccurredAt() time.Time {
	return e.AddedAt
}

// DomainEvent interface implementation
func (e LeasePartyAddedEvent) GetEventID() domain.ID { return domain.NewID() }

func (e LeasePartyAddedEvent) GetEventType() string { return "rental.lease.party_added" }

func (e LeasePartyAddedEvent) GetAggregateID() domain.ID { return e.LeaseID }

func (e LeasePartyAddedEvent) GetAggregateType() string { return "lease" }

func (e LeasePartyAddedEvent) GetOccurredAt() time.Time { return e.AddedAt }

func (e LeasePartyAddedEvent) GetUserID() domain.ID { return e.AddedBy }

func (e LeasePartyAddedEvent) GetTenantID() domain.ID { return e.TenantID }

func (e LeasePartyAddedEvent) GetPayload() interface{} { return e }

// LeasePartyRemovedEvent is published when a party is removed from a lease
type LeasePartyRemovedEvent struct {
	LeasePartyID domain.ID `json:"lease_party_id"`
	LeaseID      domain.ID `json:"lease_id"`
	RenterID     domain.ID `json:"renter_id"`
	TenantID     domain.ID `json:"tenant_id"`
	Role         string    `json:"role"`
	Reason       string    `json:"reason"`
	RemovedBy    domain.ID `json:"removed_by"`
	RemovedAt    time.Time `json:"removed_at"`
}

func (e LeasePartyRemovedEvent) EventName() string {
	return "rental.lease.party_removed"
}

func (e LeasePartyRemovedEvent) AggregateID() string {
	return e.LeaseID.String()
}

func (e LeasePartyRemovedEvent) EventVersion() int {
	return 1
}

func (e LeasePartyRemovedEvent) OccurredAt() time.Time {
	return e.RemovedAt
}

// DomainEvent interface implementation
func (e LeasePartyRemovedEvent) GetEventID() domain.ID { return domain.NewID() }

func (e LeasePartyRemovedEvent) GetEventType() string { return "rental.lease.party_removed" }

func (e LeasePartyRemovedEvent) GetAggregateID() domain.ID { return e.LeaseID }

func (e LeasePartyRemovedEvent) GetAggregateType() string { return "lease" }

func (e LeasePartyRemovedEvent) GetOccurredAt() time.Time { return e.RemovedAt }

func (e LeasePartyRemovedEvent) GetUserID() domain.ID { return e.RemovedBy }

func (e LeasePartyRemovedEvent) GetTenantID() domain.ID { return e.TenantID }

func (e LeasePartyRemovedEvent) GetPayload() interface{} { return e }

// LeaseSettlementCalculatedEvent is published when a settlement calculation is finalized
// for a terminated lease. The financial module consumes this event to post entries on the
// renter account (deductions + security deposit credit) and transition the account status.
type LeaseSettlementCalculatedEvent struct {
	LeaseID             domain.ID             `json:"lease_id"`
	RenterID            domain.ID             `json:"renter_id"`
	OwnerID             domain.ID             `json:"owner_id"`
	PropertyID          domain.ID             `json:"property_id"`
	UnitID              *domain.ID            `json:"unit_id,omitempty"`
	TenantID            domain.ID             `json:"tenant_id"`
	TerminationDate     time.Time             `json:"termination_date"`
	SecurityDepositHeld domain.Money          `json:"security_deposit_held"`
	Deductions          []SettlementDeduction `json:"deductions"`
	DeductionsTotal     domain.Money          `json:"deductions_total"`
	NetBalance          domain.Money          `json:"net_balance"`
	CalculatedBy        domain.ID             `json:"calculated_by"`
	CalculatedAt        time.Time             `json:"calculated_at"`
	Notes               string                `json:"notes,omitempty"`
}

func (e LeaseSettlementCalculatedEvent) EventName() string {
	return "rental.lease.settlement_calculated"
}

func (e LeaseSettlementCalculatedEvent) AggregateID() string {
	return e.LeaseID.String()
}

func (e LeaseSettlementCalculatedEvent) EventVersion() int {
	return 1
}

func (e LeaseSettlementCalculatedEvent) OccurredAt() time.Time {
	return e.CalculatedAt
}

// DomainEvent interface implementation
func (e LeaseSettlementCalculatedEvent) GetEventID() domain.ID { return domain.NewID() }

func (e LeaseSettlementCalculatedEvent) GetEventType() string {
	return "rental.lease.settlement_calculated"
}

func (e LeaseSettlementCalculatedEvent) GetAggregateID() domain.ID { return e.LeaseID }

func (e LeaseSettlementCalculatedEvent) GetAggregateType() string { return "lease" }

func (e LeaseSettlementCalculatedEvent) GetOccurredAt() time.Time { return e.CalculatedAt }

func (e LeaseSettlementCalculatedEvent) GetUserID() domain.ID { return e.CalculatedBy }

func (e LeaseSettlementCalculatedEvent) GetTenantID() domain.ID { return e.TenantID }

func (e LeaseSettlementCalculatedEvent) GetPayload() interface{} { return e }

// LeaseAmendedEvent is published when a lease amendment is approved and applied
type LeaseAmendedEvent struct {
	AmendmentID     domain.ID     `json:"amendment_id"`
	LeaseID         domain.ID     `json:"lease_id"`
	PropertyID      domain.ID     `json:"property_id"`
	TenantID        domain.ID     `json:"tenant_id"`
	AmendmentType   string        `json:"amendment_type"`
	EffectiveDate   time.Time     `json:"effective_date"`
	Description     string        `json:"description"`
	PreviousRent    *domain.Money `json:"previous_rent,omitempty"`
	NewRent         *domain.Money `json:"new_rent,omitempty"`
	PreviousEndDate *time.Time    `json:"previous_end_date,omitempty"`
	NewEndDate      *time.Time    `json:"new_end_date,omitempty"`
	ApprovedBy      domain.ID     `json:"approved_by"`
	ApprovedAt      time.Time     `json:"approved_at"`
}

func (e LeaseAmendedEvent) EventName() string { return "rental.lease.amended" }

func (e LeaseAmendedEvent) AggregateID() string { return e.LeaseID.String() }

func (e LeaseAmendedEvent) EventVersion() int { return 1 }

func (e LeaseAmendedEvent) OccurredAt() time.Time { return e.ApprovedAt }

// DomainEvent interface implementation
func (e LeaseAmendedEvent) GetEventID() domain.ID { return domain.NewID() }

func (e LeaseAmendedEvent) GetEventType() string { return "rental.lease.amended" }

func (e LeaseAmendedEvent) GetAggregateID() domain.ID { return e.LeaseID }

func (e LeaseAmendedEvent) GetAggregateType() string { return "lease" }

func (e LeaseAmendedEvent) GetOccurredAt() time.Time { return e.ApprovedAt }

func (e LeaseAmendedEvent) GetUserID() domain.ID { return e.ApprovedBy }

func (e LeaseAmendedEvent) GetTenantID() domain.ID { return e.TenantID }

func (e LeaseAmendedEvent) GetPayload() interface{} { return e }

// LeaseAutoRenewalDueEvent is published when a lease with auto-renewal is approaching expiry
type LeaseAutoRenewalDueEvent struct {
	LeaseID             domain.ID    `json:"lease_id"`
	PropertyID          domain.ID    `json:"property_id"`
	TenantID            domain.ID    `json:"tenant_id"` // Organization tenant ID
	RenterID            domain.ID    `json:"renter_id"`
	CurrentEndDate      time.Time    `json:"current_end_date"`
	RentIncreasePercent *int         `json:"rent_increase_percent"` // basis points
	CurrentMonthlyRent  domain.Money `json:"current_monthly_rent"`
	DaysUntilExpiry     int          `json:"days_until_expiry"`
	AutoRenewalMode     string       `json:"auto_renewal_mode"` // "new_lease" or "extend_in_place"
	CreatedAt           time.Time    `json:"created_at"`
}

func (e LeaseAutoRenewalDueEvent) EventName() string { return "rental.lease.auto_renewal_due" }

func (e LeaseAutoRenewalDueEvent) AggregateID() string { return e.LeaseID.String() }

func (e LeaseAutoRenewalDueEvent) EventVersion() int { return 1 }

func (e LeaseAutoRenewalDueEvent) OccurredAt() time.Time { return e.CreatedAt }

func (e LeaseAutoRenewalDueEvent) GetEventID() domain.ID { return domain.NewID() }

func (e LeaseAutoRenewalDueEvent) GetEventType() string { return "rental.lease.auto_renewal_due" }

func (e LeaseAutoRenewalDueEvent) GetAggregateID() domain.ID { return e.LeaseID }

func (e LeaseAutoRenewalDueEvent) GetAggregateType() string { return "lease" }

func (e LeaseAutoRenewalDueEvent) GetOccurredAt() time.Time { return e.CreatedAt }

func (e LeaseAutoRenewalDueEvent) GetUserID() domain.ID { return domain.ID{} }

func (e LeaseAutoRenewalDueEvent) GetTenantID() domain.ID { return e.TenantID }

func (e LeaseAutoRenewalDueEvent) GetPayload() interface{} { return e }

// LeaseAutoRenewedEvent is published when a lease is auto-renewed (new lease created)
type LeaseAutoRenewedEvent struct {
	OldLeaseID       domain.ID    `json:"old_lease_id"`
	NewLeaseID       domain.ID    `json:"new_lease_id"`
	PropertyID       domain.ID    `json:"property_id"`
	TenantID         domain.ID    `json:"tenant_id"`
	RenterID         domain.ID    `json:"renter_id"`
	PreviousRent     domain.Money `json:"previous_rent"`
	NewRent          domain.Money `json:"new_rent"`
	RentChanged      bool         `json:"rent_changed"`
	NewStartDate     time.Time    `json:"new_start_date"`
	NewEndDate       time.Time    `json:"new_end_date"`
	WasAutoActivated bool         `json:"was_auto_activated"`
	CreatedAt        time.Time    `json:"created_at"`
}

func (e LeaseAutoRenewedEvent) EventName() string { return "rental.lease.auto_renewed" }

func (e LeaseAutoRenewedEvent) AggregateID() string { return e.OldLeaseID.String() }

func (e LeaseAutoRenewedEvent) EventVersion() int { return 1 }

func (e LeaseAutoRenewedEvent) OccurredAt() time.Time { return e.CreatedAt }

func (e LeaseAutoRenewedEvent) GetEventID() domain.ID { return domain.NewID() }

func (e LeaseAutoRenewedEvent) GetEventType() string { return "rental.lease.auto_renewed" }

func (e LeaseAutoRenewedEvent) GetAggregateID() domain.ID { return e.OldLeaseID }

func (e LeaseAutoRenewedEvent) GetAggregateType() string { return "lease" }

func (e LeaseAutoRenewedEvent) GetOccurredAt() time.Time { return e.CreatedAt }

func (e LeaseAutoRenewedEvent) GetUserID() domain.ID { return domain.ID{} }

func (e LeaseAutoRenewedEvent) GetTenantID() domain.ID { return e.TenantID }

func (e LeaseAutoRenewedEvent) GetPayload() interface{} { return e }

// LeaseAutoRenewalOptedOutEvent is published when a renter or agency opts out of auto-renewal
type LeaseAutoRenewalOptedOutEvent struct {
	LeaseID    domain.ID `json:"lease_id"`
	TenantID   domain.ID `json:"tenant_id"`
	RenterID   domain.ID `json:"renter_id"`
	OptedOutBy domain.ID `json:"opted_out_by"`
	OptedOutAt time.Time `json:"opted_out_at"`
	Reason     string    `json:"reason"`
}

func (e LeaseAutoRenewalOptedOutEvent) EventName() string {
	return "rental.lease.auto_renewal_opted_out"
}

func (e LeaseAutoRenewalOptedOutEvent) AggregateID() string { return e.LeaseID.String() }

func (e LeaseAutoRenewalOptedOutEvent) EventVersion() int { return 1 }

func (e LeaseAutoRenewalOptedOutEvent) OccurredAt() time.Time { return e.OptedOutAt }

func (e LeaseAutoRenewalOptedOutEvent) GetEventID() domain.ID { return domain.NewID() }

func (e LeaseAutoRenewalOptedOutEvent) GetEventType() string {
	return "rental.lease.auto_renewal_opted_out"
}

func (e LeaseAutoRenewalOptedOutEvent) GetAggregateID() domain.ID { return e.LeaseID }

func (e LeaseAutoRenewalOptedOutEvent) GetAggregateType() string { return "lease" }

func (e LeaseAutoRenewalOptedOutEvent) GetOccurredAt() time.Time { return e.OptedOutAt }

func (e LeaseAutoRenewalOptedOutEvent) GetUserID() domain.ID { return e.OptedOutBy }

func (e LeaseAutoRenewalOptedOutEvent) GetTenantID() domain.ID { return e.TenantID }

func (e LeaseAutoRenewalOptedOutEvent) GetPayload() interface{} { return e }

// LeaseTransferCompletedEvent is published when a lease transfer is completed
type LeaseTransferCompletedEvent struct {
	TransferID    domain.ID     `json:"transfer_id"`
	LeaseID       domain.ID     `json:"lease_id"`
	PropertyID    domain.ID     `json:"property_id"`
	TenantID      domain.ID     `json:"tenant_id"`
	FromRenterID  domain.ID     `json:"from_renter_id"`
	ToRenterID    domain.ID     `json:"to_renter_id"`
	TransferType  string        `json:"transfer_type"`
	EffectiveDate time.Time     `json:"effective_date"`
	DepositAction string        `json:"deposit_action"`
	NewRent       *domain.Money `json:"new_rent,omitempty"`
	CompletedAt   time.Time     `json:"completed_at"`
}

func (e LeaseTransferCompletedEvent) EventName() string { return "rental.lease.transfer_completed" }

func (e LeaseTransferCompletedEvent) AggregateID() string { return e.LeaseID.String() }

func (e LeaseTransferCompletedEvent) EventVersion() int { return 1 }

func (e LeaseTransferCompletedEvent) OccurredAt() time.Time { return e.CompletedAt }

func (e LeaseTransferCompletedEvent) GetEventID() domain.ID { return domain.NewID() }

func (e LeaseTransferCompletedEvent) GetEventType() string { return "rental.lease.transfer_completed" }

func (e LeaseTransferCompletedEvent) GetAggregateID() domain.ID { return e.LeaseID }

func (e LeaseTransferCompletedEvent) GetAggregateType() string { return "lease" }

func (e LeaseTransferCompletedEvent) GetOccurredAt() time.Time { return e.CompletedAt }

func (e LeaseTransferCompletedEvent) GetUserID() domain.ID { return domain.ID{} }

func (e LeaseTransferCompletedEvent) GetTenantID() domain.ID { return e.TenantID }

func (e LeaseTransferCompletedEvent) GetPayload() interface{} { return e }

// LeaseAmendmentRejectedEvent is published when a lease amendment is rejected
type LeaseAmendmentRejectedEvent struct {
	AmendmentID domain.ID `json:"amendment_id"`
	LeaseID     domain.ID `json:"lease_id"`
	TenantID    domain.ID `json:"tenant_id"`
	Reason      string    `json:"reason"`
	RejectedBy  domain.ID `json:"rejected_by"`
	RejectedAt  time.Time `json:"rejected_at"`
}

func (e LeaseAmendmentRejectedEvent) EventName() string { return "rental.lease.amendment_rejected" }

func (e LeaseAmendmentRejectedEvent) AggregateID() string { return e.LeaseID.String() }

func (e LeaseAmendmentRejectedEvent) EventVersion() int { return 1 }

func (e LeaseAmendmentRejectedEvent) OccurredAt() time.Time { return e.RejectedAt }

// DomainEvent interface implementation
func (e LeaseAmendmentRejectedEvent) GetEventID() domain.ID { return domain.NewID() }

func (e LeaseAmendmentRejectedEvent) GetEventType() string { return "rental.lease.amendment_rejected" }

func (e LeaseAmendmentRejectedEvent) GetAggregateID() domain.ID { return e.LeaseID }

func (e LeaseAmendmentRejectedEvent) GetAggregateType() string { return "lease" }

func (e LeaseAmendmentRejectedEvent) GetOccurredAt() time.Time { return e.RejectedAt }

func (e LeaseAmendmentRejectedEvent) GetUserID() domain.ID { return e.RejectedBy }

func (e LeaseAmendmentRejectedEvent) GetTenantID() domain.ID { return e.TenantID }

func (e LeaseAmendmentRejectedEvent) GetPayload() interface{} { return e }

// KeysHandedOverEvent is published when keys are handed over to a prospect/renter
type KeysHandedOverEvent struct {
	ProspectID   domain.ID  `json:"prospect_id"`
	TenantID     domain.ID  `json:"tenant_id"`
	PropertyID   *domain.ID `json:"property_id,omitempty"`
	HandedOverBy domain.ID  `json:"handed_over_by"`
	HandedOverAt time.Time  `json:"occurred_at"`
}

func (e KeysHandedOverEvent) EventName() string {
	return "rental.prospect.keys_handed_over"
}

func (e KeysHandedOverEvent) AggregateID() string {
	return e.ProspectID.String()
}

func (e KeysHandedOverEvent) EventVersion() int {
	return 1
}

func (e KeysHandedOverEvent) OccurredAt() time.Time {
	return e.HandedOverAt
}

// DomainEvent interface implementation
func (e KeysHandedOverEvent) GetEventID() domain.ID { return domain.NewID() }

func (e KeysHandedOverEvent) GetEventType() string { return "rental.prospect.keys_handed_over" }

func (e KeysHandedOverEvent) GetAggregateID() domain.ID { return e.ProspectID }

func (e KeysHandedOverEvent) GetAggregateType() string { return "prospect" }

func (e KeysHandedOverEvent) GetOccurredAt() time.Time { return e.HandedOverAt }

func (e KeysHandedOverEvent) GetUserID() domain.ID { return e.HandedOverBy }

func (e KeysHandedOverEvent) GetTenantID() domain.ID { return e.TenantID }

func (e KeysHandedOverEvent) GetPayload() interface{} { return e }
