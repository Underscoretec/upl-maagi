package domain

import (
	"maagi/internal/shared/domain"
)

// Owner Portal Domain Events
// These events are published when significant changes occur in the owner portal domain

// RenterPaymentStatusUpdatedEvent is published when renter payment status changes
type RenterPaymentStatusUpdatedEvent struct {
	domain.BaseDomainEvent
	PaymentStatusID domain.ID     `json:"payment_status_id"`
	OwnerID         domain.ID     `json:"owner_id"`
	PropertyID      domain.ID     `json:"property_id"`
	RenterID        domain.ID     `json:"renter_id"`
	MonthYear       string        `json:"month_year"`
	OldStatus       PaymentStatus `json:"old_status"`
	NewStatus       PaymentStatus `json:"new_status"`
}

// NewRenterPaymentStatusUpdatedEvent creates a new renter payment status updated event
func NewRenterPaymentStatusUpdatedEvent(
	paymentStatusID, ownerID, propertyID, renterID, userID, tenantProfileID domain.ID,
	monthYear string,
	oldStatus, newStatus PaymentStatus,
) *RenterPaymentStatusUpdatedEvent {
	event := &RenterPaymentStatusUpdatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"owner.renter_payment_status.updated",
			paymentStatusID,
			"RenterPaymentStatus",
			userID,
			tenantProfileID,
		),
		PaymentStatusID: paymentStatusID,
		OwnerID:         ownerID,
		PropertyID:      propertyID,
		RenterID:        renterID,
		MonthYear:       monthYear,
		OldStatus:       oldStatus,
		NewStatus:       newStatus,
	}

	event.Payload["payment_status_id"] = paymentStatusID
	event.Payload["owner_id"] = ownerID
	event.Payload["property_id"] = propertyID
	event.Payload["renter_id"] = renterID
	event.Payload["month_year"] = monthYear
	event.Payload["old_status"] = oldStatus
	event.Payload["new_status"] = newStatus

	return event
}

// LegalDocumentUploadedEvent is published when a legal document is uploaded
type LegalDocumentUploadedEvent struct {
	domain.BaseDomainEvent
	DocumentID    domain.ID         `json:"document_id"`
	OwnerID       domain.ID         `json:"owner_id"`
	PropertyID    *domain.ID        `json:"property_id,omitempty"`
	DocumentType  LegalDocumentType `json:"document_type"`
	DocumentTitle string            `json:"document_title"`
}

// NewLegalDocumentUploadedEvent creates a new legal document uploaded event
func NewLegalDocumentUploadedEvent(
	documentID, ownerID, userID, tenantProfileID domain.ID,
	propertyID *domain.ID,
	documentType LegalDocumentType,
	documentTitle string,
) *LegalDocumentUploadedEvent {
	event := &LegalDocumentUploadedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"owner.legal_document.uploaded",
			documentID,
			"LegalDocument",
			userID,
			tenantProfileID,
		),
		DocumentID:    documentID,
		OwnerID:       ownerID,
		PropertyID:    propertyID,
		DocumentType:  documentType,
		DocumentTitle: documentTitle,
	}

	event.Payload["document_id"] = documentID
	event.Payload["owner_id"] = ownerID
	if propertyID != nil {
		event.Payload["property_id"] = propertyID
	}
	event.Payload["document_type"] = documentType
	event.Payload["document_title"] = documentTitle

	return event
}

// OwnerMessageSentEvent is published when a message is sent to/from owner
type OwnerMessageSentEvent struct {
	domain.BaseDomainEvent
	MessageID     domain.ID              `json:"message_id"`
	OwnerID       domain.ID              `json:"owner_id"`
	SenderType    MessageParticipantType `json:"sender_type"`
	RecipientType MessageParticipantType `json:"recipient_type"`
	Topic         string                 `json:"topic"`
}

// NewOwnerMessageSentEvent creates a new owner message sent event
func NewOwnerMessageSentEvent(
	messageID, ownerID, senderID, tenantProfileID domain.ID,
	senderType, recipientType MessageParticipantType,
	topic string,
) *OwnerMessageSentEvent {
	event := &OwnerMessageSentEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"owner.message.sent",
			messageID,
			"OwnerMessage",
			senderID,
			tenantProfileID,
		),
		MessageID:     messageID,
		OwnerID:       ownerID,
		SenderType:    senderType,
		RecipientType: recipientType,
		Topic:         topic,
	}

	event.Payload["message_id"] = messageID
	event.Payload["owner_id"] = ownerID
	event.Payload["sender_type"] = senderType
	event.Payload["recipient_type"] = recipientType
	event.Payload["topic"] = topic

	return event
}

// OwnerMessageReadEvent is published when a message is read
type OwnerMessageReadEvent struct {
	domain.BaseDomainEvent
	MessageID domain.ID `json:"message_id"`
	OwnerID   domain.ID `json:"owner_id"`
	ReaderID  domain.ID `json:"reader_id"`
}

// NewOwnerMessageReadEvent creates a new owner message read event
func NewOwnerMessageReadEvent(
	messageID, ownerID, readerID, tenantProfileID domain.ID,
) *OwnerMessageReadEvent {
	event := &OwnerMessageReadEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"owner.message.read",
			messageID,
			"OwnerMessage",
			readerID,
			tenantProfileID,
		),
		MessageID: messageID,
		OwnerID:   ownerID,
		ReaderID:  readerID,
	}

	event.Payload["message_id"] = messageID
	event.Payload["owner_id"] = ownerID
	event.Payload["reader_id"] = readerID

	return event
}

// OwnerActivityCreatedEvent is published when a new activity is created
type OwnerActivityCreatedEvent struct {
	domain.BaseDomainEvent
	ActivityID   domain.ID        `json:"activity_id"`
	OwnerID      domain.ID        `json:"owner_id"`
	ActivityType ActivityType     `json:"activity_type"`
	Severity     ActivitySeverity `json:"severity"`
}

// NewOwnerActivityCreatedEvent creates a new owner activity created event
func NewOwnerActivityCreatedEvent(
	activityID, ownerID, userID, tenantProfileID domain.ID,
	activityType ActivityType,
	severity ActivitySeverity,
) *OwnerActivityCreatedEvent {
	event := &OwnerActivityCreatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"owner.activity.created",
			activityID,
			"OwnerActivity",
			userID,
			tenantProfileID,
		),
		ActivityID:   activityID,
		OwnerID:      ownerID,
		ActivityType: activityType,
		Severity:     severity,
	}

	event.Payload["activity_id"] = activityID
	event.Payload["owner_id"] = ownerID
	event.Payload["activity_type"] = activityType
	event.Payload["severity"] = severity

	return event
}
