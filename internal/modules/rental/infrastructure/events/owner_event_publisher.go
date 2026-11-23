package events

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	ownerDomain "maagi/internal/modules/owner/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// OwnerEventPublisher publishes events to the owner module from rental events using the Transactional Outbox Pattern
type OwnerEventPublisher struct {
	eventBus    sharedDomain.EventBus
	outboxStore *outbox.OutboxStore
	logger      sharedDomain.Logger
}

// NewOwnerEventPublisher creates a new owner event publisher
func NewOwnerEventPublisher(eventBus sharedDomain.EventBus, outboxStore *outbox.OutboxStore, logger sharedDomain.Logger) *OwnerEventPublisher {
	return &OwnerEventPublisher{
		eventBus:    eventBus,
		outboxStore: outboxStore,
		logger:      logger,
	}
}

// PublishRentCollectedEvent publishes an event when rent is collected for owner processing within a transaction
func (p *OwnerEventPublisher) PublishRentCollectedEvent(ctx context.Context, data RentCollectedData) error {
	event := ownerDomain.RentCollectedEvent{
		EventID:           sharedDomain.NewID(),
		AggregateID:       sharedDomain.IDFromUUID(data.OwnerID),
		EventType:         "owner.rent.collected",
		EventVersion:      1,
		OccurredAt:        data.CollectionDate,
		PropertyID:        data.PropertyID,
		OwnerID:           data.OwnerID,
		LeaseID:           data.LeaseID,
		PaymentID:         data.PaymentID,
		TenantID:          data.TenantID,
		AmountCollected:   data.AmountCollected,
		PaymentMethod:     data.PaymentMethod,
		TransactionID:     data.TransactionID,
		IsPartialPayment:  data.IsPartialPayment,
		RemainingBalance:  data.RemainingBalance,
		CollectionDate:    data.CollectionDate,
	}

	p.logger.Info("Saving owner RentCollectedEvent to outbox",
		sharedDomain.Field{Key: "owner_id", Value: data.OwnerID.String()},
		sharedDomain.Field{Key: "property_id", Value: data.PropertyID.String()},
		sharedDomain.Field{Key: "amount", Value: data.AmountCollected.String()},
	)

	if err := p.outboxStore.SaveEventCtx(ctx, event); err != nil {
		p.logger.Error("Failed to save owner RentCollectedEvent to outbox",
			sharedDomain.Field{Key: "owner_id", Value: data.OwnerID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()},
		)
		return fmt.Errorf("failed to save rent collected event to outbox: %w", err)
	}

	return nil
}

// PublishPropertyOccupancyChangedEvent publishes an event when property occupancy changes within a transaction
func (p *OwnerEventPublisher) PublishPropertyOccupancyChangedEvent(ctx context.Context, data PropertyOccupancyData) error {
	event := ownerDomain.PropertyOccupancyChangedEvent{
		EventID:      sharedDomain.NewID(),
		AggregateID:  data.PropertyID,
		EventType:    "owner.property.occupancy_changed",
		EventVersion: 1,
		OccurredAt:   data.ChangeDate,
		PropertyID:   data.PropertyID,
		OwnerID:      data.OwnerID,
		LeaseID:      data.LeaseID,
		OldStatus:    data.OldStatus,
		NewStatus:    data.NewStatus,
		TenantID:     data.TenantID,
		ChangeReason: data.ChangeReason,
		ChangeDate:   data.ChangeDate,
	}

	p.logger.Info("Saving owner PropertyOccupancyChangedEvent to outbox",
		sharedDomain.Field{Key: "owner_id", Value: data.OwnerID.String()},
		sharedDomain.Field{Key: "property_id", Value: data.PropertyID.String()},
		sharedDomain.Field{Key: "old_status", Value: data.OldStatus},
		sharedDomain.Field{Key: "new_status", Value: data.NewStatus},
	)

	if err := p.outboxStore.SaveEventCtx(ctx, event); err != nil {
		p.logger.Error("Failed to save owner PropertyOccupancyChangedEvent to outbox",
			sharedDomain.Field{Key: "owner_id", Value: data.OwnerID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()},
		)
		return fmt.Errorf("failed to save property occupancy changed event to outbox: %w", err)
	}

	return nil
}

// PublishLeaseExpiredEvent publishes an event when a lease expires affecting owner income within a transaction
func (p *OwnerEventPublisher) PublishLeaseExpiredEvent(ctx context.Context, data LeaseExpiredData) error {
	event := ownerDomain.LeaseExpiredEvent{
		EventID:        sharedDomain.NewID(),
		AggregateID:    data.PropertyID,
		EventType:      "owner.lease.expired",
		EventVersion:   1,
		OccurredAt:     data.ExpirationDate,
		PropertyID:     data.PropertyID,
		OwnerID:        data.OwnerID,
		LeaseID:        data.LeaseID,
		TenantID:       data.TenantID,
		ExpirationDate: data.ExpirationDate,
		FinalRent:      data.FinalRent,
		SecurityDeposit: data.SecurityDeposit,
		PendingCharges: data.PendingCharges,
	}

	p.logger.Info("Saving owner LeaseExpiredEvent to outbox",
		sharedDomain.Field{Key: "owner_id", Value: data.OwnerID.String()},
		sharedDomain.Field{Key: "property_id", Value: data.PropertyID.String()},
		sharedDomain.Field{Key: "expiration_date", Value: data.ExpirationDate.Format("2006-01-02")},
	)

	if err := p.outboxStore.SaveEventCtx(ctx, event); err != nil {
		p.logger.Error("Failed to save owner LeaseExpiredEvent to outbox",
			sharedDomain.Field{Key: "owner_id", Value: data.OwnerID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()},
		)
		return fmt.Errorf("failed to save lease expired event to outbox: %w", err)
	}

	return nil
}

// Supporting data structures
type RentCollectedData struct {
	OwnerID           uuid.UUID
	PropertyID        sharedDomain.ID
	LeaseID           sharedDomain.ID
	PaymentID         sharedDomain.ID
	TenantID          sharedDomain.ID
	AmountCollected   sharedDomain.Money
	PaymentMethod     string
	TransactionID     string
	IsPartialPayment  bool
	RemainingBalance  sharedDomain.Money
	CollectionDate    time.Time
}

type PropertyOccupancyData struct {
	PropertyID   sharedDomain.ID
	OwnerID      uuid.UUID
	LeaseID      *sharedDomain.ID
	TenantID     *sharedDomain.ID
	OldStatus    string // vacant, occupied, maintenance
	NewStatus    string
	ChangeReason string
	ChangeDate   time.Time
}

type LeaseExpiredData struct {
	PropertyID      sharedDomain.ID
	OwnerID         uuid.UUID
	LeaseID         sharedDomain.ID
	TenantID        sharedDomain.ID
	ExpirationDate  time.Time
	FinalRent       sharedDomain.Money
	SecurityDeposit sharedDomain.Money
	PendingCharges  sharedDomain.Money
}

// Event handling methods to be called by rental module services

// OnPaymentReceived handles rental payment received events within a transaction
func (p *OwnerEventPublisher) OnPaymentReceived(ctx context.Context, event rentalDomain.PaymentReceivedEvent) error {
	// Convert rental payment event to owner rent collected event
	data := RentCollectedData{
		PropertyID:        event.LeaseID, // Would need to lookup property from lease
		LeaseID:           event.LeaseID,
		PaymentID:         event.PaymentID,
		AmountCollected:   event.AmountPaid,
		PaymentMethod:     event.PaymentMethod,
		TransactionID:     event.TransactionID,
		IsPartialPayment:  event.IsPartialPayment,
		RemainingBalance:  event.RemainingBalance,
		CollectionDate:    event.PaidAt,
	}

	// Would need to lookup owner from property/lease relationship
	data.OwnerID = uuid.New() // Mock for now

	return p.PublishRentCollectedEvent(ctx, data)
}

// OnLeaseActivated handles lease activation events within a transaction
func (p *OwnerEventPublisher) OnLeaseActivated(ctx context.Context, event rentalDomain.LeaseActivatedEvent) error {
	data := PropertyOccupancyData{
		PropertyID:   event.PropertyID,
		LeaseID:      &event.LeaseID,
		TenantID:     &event.TenantID,
		OldStatus:    "vacant",
		NewStatus:    "occupied",
		ChangeReason: "lease_activated",
		ChangeDate:   event.ActivatedAt,
	}

	// Would need to lookup owner from property relationship
	data.OwnerID = uuid.New() // Mock for now

	return p.PublishPropertyOccupancyChangedEvent(ctx, data)
}

// OnLeaseTerminated handles lease termination events within a transaction
func (p *OwnerEventPublisher) OnLeaseTerminated(ctx context.Context, event rentalDomain.LeaseTerminatedEvent) error {
	data := PropertyOccupancyData{
		PropertyID:   event.PropertyID,
		LeaseID:      &event.LeaseID,
		TenantID:     &event.TenantID,
		OldStatus:    "occupied",
		NewStatus:    "vacant",
		ChangeReason: event.TerminationReason,
		ChangeDate:   event.TerminationDate,
	}

	// Would need to lookup owner from property relationship
	data.OwnerID = uuid.New() // Mock for now

	return p.PublishPropertyOccupancyChangedEvent(ctx, data)
}