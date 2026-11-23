package events

import (
	"github.com/jackc/pgx/v5/pgxpool"

	ownerInterfaces "maagi/internal/modules/owner/application/interfaces"
	ownerServices "maagi/internal/modules/owner/application/services"
	ownerDomain "maagi/internal/modules/owner/domain"
	realtimeHub "maagi/internal/modules/realtime/hub"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/inbox"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// EventSubscriberRegistry manages all event subscriber registrations for the owner module
type EventSubscriberRegistry struct {
	eventBus               sharedDomain.EventBus
	paymentEventHandler    *PaymentEventHandler
	rentalEventHandler     *RentalEventHandler
	financialEventHandler  *FinancialEventHandler
	invitationEventHandler *InvitationEventHandler
	logger                 sharedDomain.Logger
}

// NewEventSubscriberRegistry creates a new event subscriber registry
func NewEventSubscriberRegistry(
	eventBus sharedDomain.EventBus,
	ownerService *ownerServices.OwnerService,
	ownerRepo ownerDomain.OwnerRepository,
	statementService *ownerServices.OwnerStatementService,
	payoutService *ownerServices.OwnerPayoutService,
	integrationService *ownerServices.FinancialIntegrationService,
	rentalQuery ownerInterfaces.RentalQueryServiceInterface,
	realtimeHub *realtimeHub.Hub,
	logger sharedDomain.Logger,
	pilotPool *pgxpool.Pool,
	outboxStore outbox.Writer,
	inboxStore inbox.Store,
) *EventSubscriberRegistry {
	return &EventSubscriberRegistry{
		eventBus: eventBus,
		paymentEventHandler: NewPaymentEventHandler(
			ownerService,
			eventBus,
			realtimeHub,
			logger,
			outboxStore,
			inboxStore,
		),
		rentalEventHandler: NewRentalEventHandler(
			integrationService,
			rentalQuery,
			logger,
			inboxStore,
			pilotPool,
		),
		financialEventHandler: NewFinancialEventHandler(
			statementService,
			payoutService,
			integrationService,
			eventBus,
			realtimeHub,
			logger,
			outboxStore,
			inboxStore,
		),
		invitationEventHandler: NewInvitationEventHandler(
			ownerRepo,
			logger,
			pilotPool,
			inboxStore,
		),
		logger: logger,
	}
}

// RegisterAllSubscribers registers all event subscribers with the event bus
func (r *EventSubscriberRegistry) RegisterAllSubscribers() error {
	r.logger.Info("Registering owner module event subscribers")

	// Register Payment Event Handler
	if err := r.registerPaymentEventHandlers(); err != nil {
		return err
	}

	// Register Rental Event Handler
	if err := r.registerRentalEventHandlers(); err != nil {
		return err
	}

	// Register Financial Event Handler
	if err := r.registerFinancialEventHandlers(); err != nil {
		return err
	}

	// Register Invitation Event Handler (for owner portal invitations)
	if err := r.registerInvitationEventHandlers(); err != nil {
		return err
	}

	r.logger.Info("Successfully registered all owner module event subscribers")
	return nil
}

// registerPaymentEventHandlers registers payment-related event handlers
func (r *EventSubscriberRegistry) registerPaymentEventHandlers() error {
	// Payment batch events
	if err := r.eventBus.Subscribe(ownerDomain.PaymentBatchCreatedEventType, r.paymentEventHandler); err != nil {
		r.logger.Error("Failed to subscribe to PaymentBatchCreatedEvent", sharedDomain.Field{Key: "error", Value: err})
		return err
	}

	if err := r.eventBus.Subscribe(ownerDomain.PaymentBatchProcessedEventType, r.paymentEventHandler); err != nil {
		r.logger.Error("Failed to subscribe to PaymentBatchProcessedEvent", sharedDomain.Field{Key: "error", Value: err})
		return err
	}

	// Commission events
	if err := r.eventBus.Subscribe(ownerDomain.CommissionCalculatedEventType, r.paymentEventHandler); err != nil {
		r.logger.Error("Failed to subscribe to CommissionCalculatedEvent", sharedDomain.Field{Key: "error", Value: err})
		return err
	}

	// Statement generation events (legacy)
	if err := r.eventBus.Subscribe(ownerDomain.StatementGeneratedEventType, r.paymentEventHandler); err != nil {
		r.logger.Error("Failed to subscribe to StatementGeneratedEvent", sharedDomain.Field{Key: "error", Value: err})
		return err
	}

	// Transfer order events
	if err := r.eventBus.Subscribe(ownerDomain.TransferOrderCreatedEventType, r.paymentEventHandler); err != nil {
		r.logger.Error("Failed to subscribe to TransferOrderCreatedEvent", sharedDomain.Field{Key: "error", Value: err})
		return err
	}

	r.logger.Info("Registered payment event handlers")
	return nil
}

// registerRentalEventHandlers registers rental-related event handlers
func (r *EventSubscriberRegistry) registerRentalEventHandlers() error {
	// Note: Rental event types would need to be imported from rental module
	// For now, we'll use string constants

	// Payment events from rental module
	if err := r.eventBus.Subscribe("rental.payment.received", r.rentalEventHandler); err != nil {
		r.logger.Warn("Failed to subscribe to rental.payment.received", sharedDomain.Field{Key: "error", Value: err})
		// Non-critical - rental module might not be available
	}

	if err := r.eventBus.Subscribe("rental.payment.overdue", r.rentalEventHandler); err != nil {
		r.logger.Warn("Failed to subscribe to rental.payment.overdue", sharedDomain.Field{Key: "error", Value: err})
	}

	// Lease lifecycle events
	if err := r.eventBus.Subscribe("rental.lease.activated", r.rentalEventHandler); err != nil {
		r.logger.Warn("Failed to subscribe to rental.lease.activated", sharedDomain.Field{Key: "error", Value: err})
	}

	if err := r.eventBus.Subscribe("rental.lease.terminated", r.rentalEventHandler); err != nil {
		r.logger.Warn("Failed to subscribe to rental.lease.terminated", sharedDomain.Field{Key: "error", Value: err})
	}

	r.logger.Info("Registered rental event handlers")
	return nil
}

// registerFinancialEventHandlers registers financial-related event handlers
func (r *EventSubscriberRegistry) registerFinancialEventHandlers() error {
	// Statement events
	if err := r.eventBus.Subscribe(ownerDomain.OwnerStatementIssuedEventType, r.financialEventHandler); err != nil {
		r.logger.Error("Failed to subscribe to OwnerStatementIssuedEvent", sharedDomain.Field{Key: "error", Value: err})
		return err
	}

	if err := r.eventBus.Subscribe(ownerDomain.OwnerStatementSentEventType, r.financialEventHandler); err != nil {
		r.logger.Error("Failed to subscribe to OwnerStatementSentEvent", sharedDomain.Field{Key: "error", Value: err})
		return err
	}

	if err := r.eventBus.Subscribe(ownerDomain.OwnerStatementPaidEventType, r.financialEventHandler); err != nil {
		r.logger.Error("Failed to subscribe to OwnerStatementPaidEvent", sharedDomain.Field{Key: "error", Value: err})
		return err
	}

	// Payment wave events
	if err := r.eventBus.Subscribe(ownerDomain.PaymentWaveScheduledEventType, r.financialEventHandler); err != nil {
		r.logger.Error("Failed to subscribe to PaymentWaveScheduledEvent", sharedDomain.Field{Key: "error", Value: err})
		return err
	}

	if err := r.eventBus.Subscribe(ownerDomain.PaymentWaveProcessedEventType, r.financialEventHandler); err != nil {
		r.logger.Error("Failed to subscribe to PaymentWaveProcessedEvent", sharedDomain.Field{Key: "error", Value: err})
		return err
	}

	// Financial entry events
	if err := r.eventBus.Subscribe(ownerDomain.RentalIncomeRecordedEventType, r.financialEventHandler); err != nil {
		r.logger.Error("Failed to subscribe to RentalIncomeRecordedEvent", sharedDomain.Field{Key: "error", Value: err})
		return err
	}

	// ExpenseRecordedEventType and ExpenseApprovedEventType subscriptions removed
	// in F3: the cross-module expense bridge is replaced by the aggregator reading
	// financial.expenses directly at statement-generation time. No event needed.

	if err := r.eventBus.Subscribe(ownerDomain.AdjustmentRecordedEventType, r.financialEventHandler); err != nil {
		r.logger.Error("Failed to subscribe to AdjustmentRecordedEvent", sharedDomain.Field{Key: "error", Value: err})
		return err
	}

	// Balance events
	if err := r.eventBus.Subscribe(ownerDomain.OwnerBalanceUpdatedEventType, r.financialEventHandler); err != nil {
		r.logger.Error("Failed to subscribe to OwnerBalanceUpdatedEvent", sharedDomain.Field{Key: "error", Value: err})
		return err
	}

	r.logger.Info("Registered financial event handlers")
	return nil
}

// registerInvitationEventHandlers registers invitation-related event handlers
// This handles the TeamInvitationAcceptedEvent to link owners to user accounts
func (r *EventSubscriberRegistry) registerInvitationEventHandlers() error {
	// Subscribe to team invitation accepted events
	// When an owner portal invitation is accepted, we link the owner to the user
	if err := r.eventBus.Subscribe("user.invitation.accepted", r.invitationEventHandler); err != nil {
		r.logger.Error("Failed to subscribe to user.invitation.accepted", sharedDomain.Field{Key: "error", Value: err})
		return err
	}

	r.logger.Info("Registered invitation event handlers")
	return nil
}

// UnregisterAll unregisters all event subscribers (for cleanup)
func (r *EventSubscriberRegistry) UnregisterAll() error {
	r.logger.Info("Unregistering owner module event subscribers")
	// Event bus implementation should handle unsubscribe if needed
	// This is typically called during application shutdown
	return nil
}

// GetPaymentEventHandler returns the payment event handler
func (r *EventSubscriberRegistry) GetPaymentEventHandler() *PaymentEventHandler {
	return r.paymentEventHandler
}

// GetRentalEventHandler returns the rental event handler
func (r *EventSubscriberRegistry) GetRentalEventHandler() *RentalEventHandler {
	return r.rentalEventHandler
}

// GetFinancialEventHandler returns the financial event handler
func (r *EventSubscriberRegistry) GetFinancialEventHandler() *FinancialEventHandler {
	return r.financialEventHandler
}

// GetInvitationEventHandler returns the invitation event handler
func (r *EventSubscriberRegistry) GetInvitationEventHandler() *InvitationEventHandler {
	return r.invitationEventHandler
}
