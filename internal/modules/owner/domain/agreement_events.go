package domain

import (
	"time"

	"maagi/internal/shared/domain"
)

// Agreement domain events

// AgreementCreatedEvent is raised when a new agreement is created
type AgreementCreatedEvent struct {
	EventID       domain.ID            `json:"event_id"`
	AggregateID   domain.ID            `json:"aggregate_id"`
	TenantID      domain.ID            `json:"tenant_id"`
	UserID        domain.ID            `json:"user_id"`
	AgreementData *ManagementAgreement `json:"agreement_data"`
	OccurredAt    time.Time            `json:"occurred_at"`
}

func NewAgreementCreatedEvent(agreementID, tenantID, userID domain.ID, agreement *ManagementAgreement) *AgreementCreatedEvent {
	return &AgreementCreatedEvent{
		EventID:       domain.NewID(),
		AggregateID:   agreementID,
		TenantID:      tenantID,
		UserID:        userID,
		AgreementData: agreement,
		OccurredAt:    time.Now(),
	}
}

func (e *AgreementCreatedEvent) GetEventID() domain.ID     { return e.EventID }
func (e *AgreementCreatedEvent) GetAggregateID() domain.ID { return e.AggregateID }
func (e *AgreementCreatedEvent) GetTenantID() domain.ID    { return e.TenantID }
func (e *AgreementCreatedEvent) GetUserID() domain.ID      { return e.UserID }
func (e *AgreementCreatedEvent) GetEventType() string      { return "owner.agreement.created" }
func (e *AgreementCreatedEvent) GetAggregateType() string  { return "agreement" }
func (e *AgreementCreatedEvent) GetOccurredAt() time.Time  { return e.OccurredAt }
func (e *AgreementCreatedEvent) GetPayload() interface{}   { return e.AgreementData }

// AgreementSubmittedForSignatureEvent is raised when an agreement is submitted for signature
type AgreementSubmittedForSignatureEvent struct {
	EventID     domain.ID `json:"event_id"`
	AggregateID domain.ID `json:"aggregate_id"`
	TenantID    domain.ID `json:"tenant_id"`
	UserID      domain.ID `json:"user_id"`
	OccurredAt  time.Time `json:"occurred_at"`
}

func NewAgreementSubmittedForSignatureEvent(agreementID, tenantID, userID domain.ID) *AgreementSubmittedForSignatureEvent {
	return &AgreementSubmittedForSignatureEvent{
		EventID:     domain.NewID(),
		AggregateID: agreementID,
		TenantID:    tenantID,
		UserID:      userID,
		OccurredAt:  time.Now(),
	}
}

func (e *AgreementSubmittedForSignatureEvent) GetEventID() domain.ID     { return e.EventID }
func (e *AgreementSubmittedForSignatureEvent) GetAggregateID() domain.ID { return e.AggregateID }
func (e *AgreementSubmittedForSignatureEvent) GetTenantID() domain.ID    { return e.TenantID }
func (e *AgreementSubmittedForSignatureEvent) GetUserID() domain.ID      { return e.UserID }
func (e *AgreementSubmittedForSignatureEvent) GetEventType() string {
	return "owner.agreement.submitted_for_signature"
}
func (e *AgreementSubmittedForSignatureEvent) GetAggregateType() string { return "agreement" }
func (e *AgreementSubmittedForSignatureEvent) GetOccurredAt() time.Time { return e.OccurredAt }
func (e *AgreementSubmittedForSignatureEvent) GetPayload() interface{}  { return nil }

// AgreementSignedByOwnerEvent is raised when an agreement is signed by the owner
type AgreementSignedByOwnerEvent struct {
	EventID     domain.ID `json:"event_id"`
	AggregateID domain.ID `json:"aggregate_id"`
	TenantID    domain.ID `json:"tenant_id"`
	UserID      domain.ID `json:"user_id"`
	OwnerID     domain.ID `json:"owner_id"`
	OccurredAt  time.Time `json:"occurred_at"`
}

func NewAgreementSignedByOwnerEvent(agreementID, tenantID, userID, ownerID domain.ID) *AgreementSignedByOwnerEvent {
	return &AgreementSignedByOwnerEvent{
		EventID:     domain.NewID(),
		AggregateID: agreementID,
		TenantID:    tenantID,
		UserID:      userID,
		OwnerID:     ownerID,
		OccurredAt:  time.Now(),
	}
}

func (e *AgreementSignedByOwnerEvent) GetEventID() domain.ID     { return e.EventID }
func (e *AgreementSignedByOwnerEvent) GetAggregateID() domain.ID { return e.AggregateID }
func (e *AgreementSignedByOwnerEvent) GetTenantID() domain.ID    { return e.TenantID }
func (e *AgreementSignedByOwnerEvent) GetUserID() domain.ID      { return e.UserID }
func (e *AgreementSignedByOwnerEvent) GetEventType() string      { return "owner.agreement.signed_by_owner" }
func (e *AgreementSignedByOwnerEvent) GetAggregateType() string  { return "agreement" }
func (e *AgreementSignedByOwnerEvent) GetOccurredAt() time.Time  { return e.OccurredAt }
func (e *AgreementSignedByOwnerEvent) GetPayload() interface{}   { return e }

// AgreementSignedByAgencyEvent is raised when an agreement is signed by the agency
type AgreementSignedByAgencyEvent struct {
	EventID     domain.ID `json:"event_id"`
	AggregateID domain.ID `json:"aggregate_id"`
	TenantID    domain.ID `json:"tenant_id"`
	UserID      domain.ID `json:"user_id"`
	AgencyID    domain.ID `json:"agency_id"`
	OccurredAt  time.Time `json:"occurred_at"`
}

func NewAgreementSignedByAgencyEvent(agreementID, tenantID, userID, agencyID domain.ID) *AgreementSignedByAgencyEvent {
	return &AgreementSignedByAgencyEvent{
		EventID:     domain.NewID(),
		AggregateID: agreementID,
		TenantID:    tenantID,
		UserID:      userID,
		AgencyID:    agencyID,
		OccurredAt:  time.Now(),
	}
}

func (e *AgreementSignedByAgencyEvent) GetEventID() domain.ID     { return e.EventID }
func (e *AgreementSignedByAgencyEvent) GetAggregateID() domain.ID { return e.AggregateID }
func (e *AgreementSignedByAgencyEvent) GetTenantID() domain.ID    { return e.TenantID }
func (e *AgreementSignedByAgencyEvent) GetUserID() domain.ID      { return e.UserID }
func (e *AgreementSignedByAgencyEvent) GetEventType() string {
	return "owner.agreement.signed_by_agency"
}
func (e *AgreementSignedByAgencyEvent) GetAggregateType() string { return "agreement" }
func (e *AgreementSignedByAgencyEvent) GetOccurredAt() time.Time { return e.OccurredAt }
func (e *AgreementSignedByAgencyEvent) GetPayload() interface{}  { return e }

// AgreementActivatedEvent is raised when an agreement becomes active
type AgreementActivatedEvent struct {
	EventID     domain.ID `json:"event_id"`
	AggregateID domain.ID `json:"aggregate_id"`
	TenantID    domain.ID `json:"tenant_id"`
	UserID      domain.ID `json:"user_id"`
	OccurredAt  time.Time `json:"occurred_at"`
}

func NewAgreementActivatedEvent(agreementID, tenantID, userID domain.ID) *AgreementActivatedEvent {
	return &AgreementActivatedEvent{
		EventID:     domain.NewID(),
		AggregateID: agreementID,
		TenantID:    tenantID,
		UserID:      userID,
		OccurredAt:  time.Now(),
	}
}

func (e *AgreementActivatedEvent) GetEventID() domain.ID     { return e.EventID }
func (e *AgreementActivatedEvent) GetAggregateID() domain.ID { return e.AggregateID }
func (e *AgreementActivatedEvent) GetTenantID() domain.ID    { return e.TenantID }
func (e *AgreementActivatedEvent) GetUserID() domain.ID      { return e.UserID }
func (e *AgreementActivatedEvent) GetEventType() string      { return "owner.agreement.activated" }
func (e *AgreementActivatedEvent) GetAggregateType() string  { return "agreement" }
func (e *AgreementActivatedEvent) GetOccurredAt() time.Time  { return e.OccurredAt }
func (e *AgreementActivatedEvent) GetPayload() interface{}   { return nil }

// AgreementTerminatedEvent is raised when an agreement is terminated
type AgreementTerminatedEvent struct {
	EventID     domain.ID `json:"event_id"`
	AggregateID domain.ID `json:"aggregate_id"`
	TenantID    domain.ID `json:"tenant_id"`
	UserID      domain.ID `json:"user_id"`
	Reason      string    `json:"reason"`
	OccurredAt  time.Time `json:"occurred_at"`
}

func NewAgreementTerminatedEvent(agreementID, tenantID, userID domain.ID, reason string) *AgreementTerminatedEvent {
	return &AgreementTerminatedEvent{
		EventID:     domain.NewID(),
		AggregateID: agreementID,
		TenantID:    tenantID,
		UserID:      userID,
		Reason:      reason,
		OccurredAt:  time.Now(),
	}
}

func (e *AgreementTerminatedEvent) GetEventID() domain.ID     { return e.EventID }
func (e *AgreementTerminatedEvent) GetAggregateID() domain.ID { return e.AggregateID }
func (e *AgreementTerminatedEvent) GetTenantID() domain.ID    { return e.TenantID }
func (e *AgreementTerminatedEvent) GetUserID() domain.ID      { return e.UserID }
func (e *AgreementTerminatedEvent) GetEventType() string      { return "owner.agreement.terminated" }
func (e *AgreementTerminatedEvent) GetAggregateType() string  { return "agreement" }
func (e *AgreementTerminatedEvent) GetOccurredAt() time.Time  { return e.OccurredAt }
func (e *AgreementTerminatedEvent) GetPayload() interface{}   { return e }

// AgreementExpiredEvent is raised when an agreement expires
type AgreementExpiredEvent struct {
	EventID     domain.ID `json:"event_id"`
	AggregateID domain.ID `json:"aggregate_id"`
	TenantID    domain.ID `json:"tenant_id"`
	UserID      domain.ID `json:"user_id"`
	OccurredAt  time.Time `json:"occurred_at"`
}

func NewAgreementExpiredEvent(agreementID, tenantID, userID domain.ID) *AgreementExpiredEvent {
	return &AgreementExpiredEvent{
		EventID:     domain.NewID(),
		AggregateID: agreementID,
		TenantID:    tenantID,
		UserID:      userID,
		OccurredAt:  time.Now(),
	}
}

func (e *AgreementExpiredEvent) GetEventID() domain.ID     { return e.EventID }
func (e *AgreementExpiredEvent) GetAggregateID() domain.ID { return e.AggregateID }
func (e *AgreementExpiredEvent) GetTenantID() domain.ID    { return e.TenantID }
func (e *AgreementExpiredEvent) GetUserID() domain.ID      { return e.UserID }
func (e *AgreementExpiredEvent) GetEventType() string      { return "owner.agreement.expired" }
func (e *AgreementExpiredEvent) GetAggregateType() string  { return "agreement" }
func (e *AgreementExpiredEvent) GetOccurredAt() time.Time  { return e.OccurredAt }
func (e *AgreementExpiredEvent) GetPayload() interface{}   { return nil }

// PropertyAddedToAgreementEvent is raised when a property is added to an agreement
type PropertyAddedToAgreementEvent struct {
	EventID     domain.ID `json:"event_id"`
	AggregateID domain.ID `json:"aggregate_id"`
	TenantID    domain.ID `json:"tenant_id"`
	UserID      domain.ID `json:"user_id"`
	PropertyID  domain.ID `json:"property_id"`
	OccurredAt  time.Time `json:"occurred_at"`
}

func NewPropertyAddedToAgreementEvent(agreementID, tenantID, userID, propertyID domain.ID) *PropertyAddedToAgreementEvent {
	return &PropertyAddedToAgreementEvent{
		EventID:     domain.NewID(),
		AggregateID: agreementID,
		TenantID:    tenantID,
		UserID:      userID,
		PropertyID:  propertyID,
		OccurredAt:  time.Now(),
	}
}

func (e *PropertyAddedToAgreementEvent) GetEventID() domain.ID     { return e.EventID }
func (e *PropertyAddedToAgreementEvent) GetAggregateID() domain.ID { return e.AggregateID }
func (e *PropertyAddedToAgreementEvent) GetTenantID() domain.ID    { return e.TenantID }
func (e *PropertyAddedToAgreementEvent) GetUserID() domain.ID      { return e.UserID }
func (e *PropertyAddedToAgreementEvent) GetEventType() string {
	return "owner.agreement.property_added"
}
func (e *PropertyAddedToAgreementEvent) GetAggregateType() string { return "agreement" }
func (e *PropertyAddedToAgreementEvent) GetOccurredAt() time.Time { return e.OccurredAt }
func (e *PropertyAddedToAgreementEvent) GetPayload() interface{}  { return e }

// PropertyRemovedFromAgreementEvent is raised when a property is removed from an agreement
type PropertyRemovedFromAgreementEvent struct {
	EventID     domain.ID `json:"event_id"`
	AggregateID domain.ID `json:"aggregate_id"`
	TenantID    domain.ID `json:"tenant_id"`
	UserID      domain.ID `json:"user_id"`
	PropertyID  domain.ID `json:"property_id"`
	OccurredAt  time.Time `json:"occurred_at"`
}

func NewPropertyRemovedFromAgreementEvent(agreementID, tenantID, userID, propertyID domain.ID) *PropertyRemovedFromAgreementEvent {
	return &PropertyRemovedFromAgreementEvent{
		EventID:     domain.NewID(),
		AggregateID: agreementID,
		TenantID:    tenantID,
		UserID:      userID,
		PropertyID:  propertyID,
		OccurredAt:  time.Now(),
	}
}

func (e *PropertyRemovedFromAgreementEvent) GetEventID() domain.ID     { return e.EventID }
func (e *PropertyRemovedFromAgreementEvent) GetAggregateID() domain.ID { return e.AggregateID }
func (e *PropertyRemovedFromAgreementEvent) GetTenantID() domain.ID    { return e.TenantID }
func (e *PropertyRemovedFromAgreementEvent) GetUserID() domain.ID      { return e.UserID }
func (e *PropertyRemovedFromAgreementEvent) GetEventType() string {
	return "owner.agreement.property_removed"
}
func (e *PropertyRemovedFromAgreementEvent) GetAggregateType() string { return "agreement" }
func (e *PropertyRemovedFromAgreementEvent) GetOccurredAt() time.Time { return e.OccurredAt }
func (e *PropertyRemovedFromAgreementEvent) GetPayload() interface{}  { return e }
