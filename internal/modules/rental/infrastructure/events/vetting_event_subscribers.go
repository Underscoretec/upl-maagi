package events

import (
	"context"
	"encoding/json"

	rentalHandlers "maagi/internal/modules/rental/application/handlers"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// VettingEventSubscriberRegistry manages all vetting-related event subscriber registrations
type VettingEventSubscriberRegistry struct {
	eventBus                      domain.EventBus
	backgroundCheckHandler        *rentalHandlers.BackgroundCheckHandler
	employmentVerificationHandler *rentalHandlers.EmploymentVerificationHandler
	creditCheckHandler            *rentalHandlers.CreditCheckHandler
	referenceCheckHandler         *rentalHandlers.ReferenceCheckHandler
	vettingSagaCoordinator        *rentalHandlers.VettingSagaCoordinator
	logger                        domain.Logger
}

// NewVettingEventSubscriberRegistry creates a new vetting event subscriber registry
func NewVettingEventSubscriberRegistry(
	eventBus domain.EventBus,
	backgroundCheckHandler *rentalHandlers.BackgroundCheckHandler,
	employmentVerificationHandler *rentalHandlers.EmploymentVerificationHandler,
	creditCheckHandler *rentalHandlers.CreditCheckHandler,
	referenceCheckHandler *rentalHandlers.ReferenceCheckHandler,
	vettingSagaCoordinator *rentalHandlers.VettingSagaCoordinator,
	logger domain.Logger,
) *VettingEventSubscriberRegistry {
	return &VettingEventSubscriberRegistry{
		eventBus:                      eventBus,
		backgroundCheckHandler:        backgroundCheckHandler,
		employmentVerificationHandler: employmentVerificationHandler,
		creditCheckHandler:            creditCheckHandler,
		referenceCheckHandler:         referenceCheckHandler,
		vettingSagaCoordinator:        vettingSagaCoordinator,
		logger:                        logger,
	}
}

// RegisterAllSubscribers registers all vetting event subscribers with the event bus
func (r *VettingEventSubscriberRegistry) RegisterAllSubscribers() error {
	r.logger.Info("Registering rental module vetting event subscribers")

	// Register VettingWorkflowStartedEvent handlers
	// All 5 handlers subscribe to this event
	if err := r.registerVettingWorkflowStartedHandlers(); err != nil {
		return err
	}

	r.logger.Info("Successfully registered all rental module vetting event subscribers")
	return nil
}

// registerVettingWorkflowStartedHandlers registers all handlers for VettingWorkflowStartedEvent
func (r *VettingEventSubscriberRegistry) registerVettingWorkflowStartedHandlers() error {
	eventType := "rental.vetting.workflow_started"

	// Register Background Check Handler
	if err := r.eventBus.Subscribe(eventType, &vettingWorkflowStartedEventAdapter{
		handler: r.backgroundCheckHandler.HandleVettingStarted,
		name:    "BackgroundCheckHandler",
		logger:  r.logger,
	}); err != nil {
		r.logger.Error("Failed to subscribe BackgroundCheckHandler to VettingWorkflowStartedEvent", domain.Field{Key: "error", Value: err})
		return err
	}
	r.logger.Info("Registered BackgroundCheckHandler for VettingWorkflowStartedEvent")

	// Register Employment Verification Handler
	if err := r.eventBus.Subscribe(eventType, &vettingWorkflowStartedEventAdapter{
		handler: r.employmentVerificationHandler.HandleVettingStarted,
		name:    "EmploymentVerificationHandler",
		logger:  r.logger,
	}); err != nil {
		r.logger.Error("Failed to subscribe EmploymentVerificationHandler to VettingWorkflowStartedEvent", domain.Field{Key: "error", Value: err})
		return err
	}
	r.logger.Info("Registered EmploymentVerificationHandler for VettingWorkflowStartedEvent")

	// Register Credit Check Handler
	if err := r.eventBus.Subscribe(eventType, &vettingWorkflowStartedEventAdapter{
		handler: r.creditCheckHandler.HandleVettingStarted,
		name:    "CreditCheckHandler",
		logger:  r.logger,
	}); err != nil {
		r.logger.Error("Failed to subscribe CreditCheckHandler to VettingWorkflowStartedEvent", domain.Field{Key: "error", Value: err})
		return err
	}
	r.logger.Info("Registered CreditCheckHandler for VettingWorkflowStartedEvent")

	// Register Reference Check Handler
	if err := r.eventBus.Subscribe(eventType, &vettingWorkflowStartedEventAdapter{
		handler: r.referenceCheckHandler.HandleVettingStarted,
		name:    "ReferenceCheckHandler",
		logger:  r.logger,
	}); err != nil {
		r.logger.Error("Failed to subscribe ReferenceCheckHandler to VettingWorkflowStartedEvent", domain.Field{Key: "error", Value: err})
		return err
	}
	r.logger.Info("Registered ReferenceCheckHandler for VettingWorkflowStartedEvent")

	// Register Vetting Saga Coordinator
	if err := r.eventBus.Subscribe(eventType, &vettingWorkflowStartedEventAdapter{
		handler: r.vettingSagaCoordinator.HandleVettingStarted,
		name:    "VettingSagaCoordinator",
		logger:  r.logger,
	}); err != nil {
		r.logger.Error("Failed to subscribe VettingSagaCoordinator to VettingWorkflowStartedEvent", domain.Field{Key: "error", Value: err})
		return err
	}
	r.logger.Info("Registered VettingSagaCoordinator for VettingWorkflowStartedEvent")

	return nil
}

// vettingWorkflowStartedEventAdapter adapts VettingWorkflowStartedEvent to the EventBus interface
type vettingWorkflowStartedEventAdapter struct {
	handler func(context.Context, rentalDomain.VettingWorkflowStartedEvent) error
	name    string
	logger  domain.Logger
}

// Handle implements the EventHandler interface
func (a *vettingWorkflowStartedEventAdapter) Handle(ctx context.Context, event domain.DomainEvent) error {
	a.logger.Debug("VettingWorkflowStartedEvent received by " + a.name)

	// Parse event payload
	var vettingEvent rentalDomain.VettingWorkflowStartedEvent

	// The event payload might be in different formats depending on how it's published
	// Try to unmarshal from the event's payload
	payloadBytes, err := json.Marshal(event.GetPayload())
	if err != nil {
		a.logger.Error("Failed to marshal event payload", domain.Field{Key: "handler", Value: a.name}, domain.Field{Key: "error", Value: err})
		return err
	}

	if err := json.Unmarshal(payloadBytes, &vettingEvent); err != nil {
		a.logger.Error("Failed to unmarshal VettingWorkflowStartedEvent", domain.Field{Key: "handler", Value: a.name}, domain.Field{Key: "error", Value: err})
		return err
	}

	// Call the handler
	return a.handler(ctx, vettingEvent)
}

// GetHandlerName returns the name of the handler
func (a *vettingWorkflowStartedEventAdapter) GetHandlerName() string {
	return a.name
}

// GetEventType returns the event type this handler processes
func (a *vettingWorkflowStartedEventAdapter) GetEventType() string {
	return "rental.vetting.workflow_started"
}
