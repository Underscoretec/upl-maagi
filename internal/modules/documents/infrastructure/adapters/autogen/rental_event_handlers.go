package autogen

import (
	"context"
	"encoding/json"
	"fmt"

	documentsServices "maagi/internal/modules/documents/application/services"
	documentDomain "maagi/internal/modules/documents/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/inbox"
)

// systemUserID is the well-known system user used as GeneratedBy for auto-generated documents.
var systemUserID = domain.MustParseID("00000000-0000-0000-0000-000000000001")

// --- RentPaymentRecordedHandler ---

// RentPaymentRecordedHandler generates a receipt when a rent payment is recorded,
// if the tenant's automation settings enable it.
type RentPaymentRecordedHandler struct {
	genService     *documentsServices.DocumentGenerationService
	automationRepo documentDomain.AutomationSettingsRepository
	leaseRepo      rentalDomain.LeaseRepository
	logger         domain.Logger
	inboxStore     inbox.Store
}

// NewRentPaymentRecordedHandler creates a new handler.
func NewRentPaymentRecordedHandler(
	genService *documentsServices.DocumentGenerationService,
	automationRepo documentDomain.AutomationSettingsRepository,
	leaseRepo rentalDomain.LeaseRepository,
	logger domain.Logger,
	inboxStore inbox.Store,
) *RentPaymentRecordedHandler {
	return &RentPaymentRecordedHandler{
		genService:     genService,
		automationRepo: automationRepo,
		leaseRepo:      leaseRepo,
		logger:         logger,
		inboxStore:     inboxStore,
	}
}

// Handle processes rental.payment.received events.
func (h *RentPaymentRecordedHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
	messageID := event.GetEventID().String()
	handlerName := "RentPaymentRecordedHandler.Handle"

	payload, err := json.Marshal(event.GetPayload())
	if err != nil {
		return fmt.Errorf("failed to marshal event payload: %w", err)
	}

	return h.inboxStore.ProcessIdempotent(
		ctx,
		event.GetTenantID().String(),
		messageID,
		handlerName,
		event.GetEventType(),
		payload,
		func(ctx context.Context) error {
			// Extract the concrete event — try direct cast first (in-memory bus),
			// then JSON unmarshal (NATS bus deserializes payload to map[string]interface{})
			var paymentEvent rentalDomain.PaymentReceivedEvent
			if concrete, ok := event.GetPayload().(rentalDomain.PaymentReceivedEvent); ok {
				paymentEvent = concrete
			} else {
				if err := json.Unmarshal(payload, &paymentEvent); err != nil {
					if h.logger != nil {
						h.logger.Warn("Could not deserialize PaymentReceivedEvent payload",
							domain.Field{Key: "event_id", Value: event.GetEventID().String()},
							domain.Field{Key: "error", Value: err.Error()})
					}
					return nil
				}
			}

			// Look up lease to get tenant ID (payment events return zero tenant ID)
			lease, err := h.leaseRepo.GetByID(ctx, paymentEvent.LeaseID)
			if err != nil {
				if h.logger != nil {
					h.logger.Error("Failed to look up lease for payment event",
						domain.Field{Key: "lease_id", Value: paymentEvent.LeaseID.String()},
						domain.Field{Key: "error", Value: err.Error()})
				}
				return nil // Non-fatal: don't fail event processing
			}

			tenantID := lease.TenantID

			// Check automation settings
			settings, err := h.automationRepo.GetByTenantID(ctx, tenantID)
			if err != nil {
				if h.logger != nil {
					h.logger.Error("Failed to get automation settings",
						domain.Field{Key: "tenant_id", Value: tenantID.String()},
						domain.Field{Key: "error", Value: err.Error()})
				}
				return nil
			}

			if !settings.AutoReceiptOnPayment {
				if h.logger != nil {
					h.logger.Info("Auto receipt on payment disabled, skipping",
						domain.Field{Key: "tenant_id", Value: tenantID.String()})
				}
				return nil
			}

			// Generate receipt document — pass paymentID so the assembler knows which payment
			entityRef := fmt.Sprintf("lease:%s", paymentEvent.LeaseID.String())
			_, err = h.genService.GenerateDocument(ctx, documentsServices.GenerateDocumentRequest{
				// Nobody waits: the PDF renders as a background job.
				RenderInBackground: true,
				TenantID:           tenantID,
				DocumentType:       documentDomain.TypeReceipt,
				Language:           settings.DefaultDocumentLanguage,
				EntityRef:          &entityRef,
				RelatedEntity:      entityRef,
				GeneratedBy:        systemUserID,
				Data: map[string]interface{}{
					"paymentID": paymentEvent.PaymentID.String(),
					"agentName": paymentEvent.AgentName,
				},
			})
			if err != nil {
				if h.logger != nil {
					h.logger.Error("Failed to auto-generate receipt",
						domain.Field{Key: "lease_id", Value: paymentEvent.LeaseID.String()},
						domain.Field{Key: "tenant_id", Value: tenantID.String()},
						domain.Field{Key: "error", Value: err.Error()})
				}
				return nil // Non-fatal
			}

			if h.logger != nil {
				h.logger.Info("Auto-generated receipt for payment",
					domain.Field{Key: "lease_id", Value: paymentEvent.LeaseID.String()},
					domain.Field{Key: "payment_id", Value: paymentEvent.PaymentID.String()},
					domain.Field{Key: "tenant_id", Value: tenantID.String()})
			}

			return nil
		},
	)
}

// GetEventType returns the event type this handler processes.
func (h *RentPaymentRecordedHandler) GetEventType() string {
	return "rental.payment.received"
}

// --- LeaseActivatedHandler ---

// LeaseActivatedHandler generates an invoice when a lease is activated,
// if the tenant's automation settings enable it.
type LeaseActivatedHandler struct {
	genService     *documentsServices.DocumentGenerationService
	automationRepo documentDomain.AutomationSettingsRepository
	logger         domain.Logger
	inboxStore     inbox.Store
}

// NewLeaseActivatedHandler creates a new handler.
func NewLeaseActivatedHandler(
	genService *documentsServices.DocumentGenerationService,
	automationRepo documentDomain.AutomationSettingsRepository,
	logger domain.Logger,
	inboxStore inbox.Store,
) *LeaseActivatedHandler {
	return &LeaseActivatedHandler{
		genService:     genService,
		automationRepo: automationRepo,
		logger:         logger,
		inboxStore:     inboxStore,
	}
}

// Handle processes rental.lease.activated events.
func (h *LeaseActivatedHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
	messageID := event.GetEventID().String()
	handlerName := "LeaseActivatedHandler.Handle"

	payload, err := json.Marshal(event.GetPayload())
	if err != nil {
		return fmt.Errorf("failed to marshal event payload: %w", err)
	}

	return h.inboxStore.ProcessIdempotent(
		ctx,
		event.GetTenantID().String(),
		messageID,
		handlerName,
		event.GetEventType(),
		payload,
		func(ctx context.Context) error {
			// Extract the concrete event — try direct cast first (in-memory bus),
			// then JSON unmarshal (NATS bus deserializes payload to map[string]interface{})
			var leaseEvent rentalDomain.LeaseActivatedEvent
			if concrete, ok := event.GetPayload().(rentalDomain.LeaseActivatedEvent); ok {
				leaseEvent = concrete
			} else {
				if err := json.Unmarshal(payload, &leaseEvent); err != nil {
					if h.logger != nil {
						h.logger.Warn("Could not deserialize LeaseActivatedEvent payload",
							domain.Field{Key: "event_id", Value: event.GetEventID().String()},
							domain.Field{Key: "error", Value: err.Error()})
					}
					return nil
				}
			}

			tenantID := leaseEvent.TenantID

			// Check automation settings
			settings, err := h.automationRepo.GetByTenantID(ctx, tenantID)
			if err != nil {
				if h.logger != nil {
					h.logger.Error("Failed to get automation settings",
						domain.Field{Key: "tenant_id", Value: tenantID.String()},
						domain.Field{Key: "error", Value: err.Error()})
				}
				return nil
			}

			if !settings.AutoInvoiceOnLeaseActivation {
				if h.logger != nil {
					h.logger.Info("Auto invoice on lease activation disabled, skipping",
						domain.Field{Key: "tenant_id", Value: tenantID.String()})
				}
				return nil
			}

			// Generate invoice document
			entityRef := fmt.Sprintf("lease:%s", leaseEvent.LeaseID.String())
			_, err = h.genService.GenerateDocument(ctx, documentsServices.GenerateDocumentRequest{
				// Nobody waits: the PDF renders as a background job.
				RenderInBackground: true,
				TenantID:           tenantID,
				DocumentType:       documentDomain.TypeInvoice,
				Language:           settings.DefaultDocumentLanguage,
				EntityRef:          &entityRef,
				RelatedEntity:      entityRef,
				GeneratedBy:        systemUserID,
			})
			if err != nil {
				if h.logger != nil {
					h.logger.Error("Failed to auto-generate invoice on lease activation",
						domain.Field{Key: "lease_id", Value: leaseEvent.LeaseID.String()},
						domain.Field{Key: "tenant_id", Value: tenantID.String()},
						domain.Field{Key: "error", Value: err.Error()})
				}
				return nil // Non-fatal
			}

			if h.logger != nil {
				h.logger.Info("Auto-generated invoice for lease activation",
					domain.Field{Key: "lease_id", Value: leaseEvent.LeaseID.String()},
					domain.Field{Key: "tenant_id", Value: tenantID.String()})
			}

			return nil
		},
	)
}

// GetEventType returns the event type this handler processes.
func (h *LeaseActivatedHandler) GetEventType() string {
	return "rental.lease.activated"
}

// --- OverduePaymentHandler ---

// OverduePaymentHandler generates a notice when a payment becomes overdue,
// if the tenant's automation settings enable it and the configured delay has passed.
type OverduePaymentHandler struct {
	genService     *documentsServices.DocumentGenerationService
	automationRepo documentDomain.AutomationSettingsRepository
	leaseRepo      rentalDomain.LeaseRepository
	logger         domain.Logger
	inboxStore     inbox.Store
}

// NewOverduePaymentHandler creates a new handler.
func NewOverduePaymentHandler(
	genService *documentsServices.DocumentGenerationService,
	automationRepo documentDomain.AutomationSettingsRepository,
	leaseRepo rentalDomain.LeaseRepository,
	logger domain.Logger,
	inboxStore inbox.Store,
) *OverduePaymentHandler {
	return &OverduePaymentHandler{
		genService:     genService,
		automationRepo: automationRepo,
		leaseRepo:      leaseRepo,
		logger:         logger,
		inboxStore:     inboxStore,
	}
}

// Handle processes rental.payment.overdue events.
func (h *OverduePaymentHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
	messageID := event.GetEventID().String()
	handlerName := "OverduePaymentHandler.Handle"

	payload, err := json.Marshal(event.GetPayload())
	if err != nil {
		return fmt.Errorf("failed to marshal event payload: %w", err)
	}

	return h.inboxStore.ProcessIdempotent(
		ctx,
		event.GetTenantID().String(),
		messageID,
		handlerName,
		event.GetEventType(),
		payload,
		func(ctx context.Context) error {
			// Extract the concrete event — try direct cast first (in-memory bus),
			// then JSON unmarshal (NATS bus deserializes payload to map[string]interface{})
			var overdueEvent rentalDomain.PaymentOverdueEvent
			if concrete, ok := event.GetPayload().(rentalDomain.PaymentOverdueEvent); ok {
				overdueEvent = concrete
			} else {
				if err := json.Unmarshal(payload, &overdueEvent); err != nil {
					if h.logger != nil {
						h.logger.Warn("Could not deserialize PaymentOverdueEvent payload",
							domain.Field{Key: "event_id", Value: event.GetEventID().String()},
							domain.Field{Key: "error", Value: err.Error()})
					}
					return nil
				}
			}

			// Look up lease to get tenant ID (overdue events return zero tenant ID)
			lease, err := h.leaseRepo.GetByID(ctx, overdueEvent.LeaseID)
			if err != nil {
				if h.logger != nil {
					h.logger.Error("Failed to look up lease for overdue event",
						domain.Field{Key: "lease_id", Value: overdueEvent.LeaseID.String()},
						domain.Field{Key: "error", Value: err.Error()})
				}
				return nil // Non-fatal
			}

			tenantID := lease.TenantID

			// Check automation settings
			settings, err := h.automationRepo.GetByTenantID(ctx, tenantID)
			if err != nil {
				if h.logger != nil {
					h.logger.Error("Failed to get automation settings",
						domain.Field{Key: "tenant_id", Value: tenantID.String()},
						domain.Field{Key: "error", Value: err.Error()})
				}
				return nil
			}

			if !settings.AutoOverdueNotice {
				if h.logger != nil {
					h.logger.Info("Auto overdue notice disabled, skipping",
						domain.Field{Key: "tenant_id", Value: tenantID.String()})
				}
				return nil
			}

			// Check if enough days have passed
			if overdueEvent.DaysOverdue < settings.OverdueNoticeDelayDays {
				if h.logger != nil {
					h.logger.Info("Overdue notice delay not reached, skipping",
						domain.Field{Key: "days_overdue", Value: overdueEvent.DaysOverdue},
						domain.Field{Key: "delay_days", Value: settings.OverdueNoticeDelayDays},
						domain.Field{Key: "tenant_id", Value: tenantID.String()})
				}
				return nil
			}

			// Generate notice document
			entityRef := fmt.Sprintf("lease:%s", overdueEvent.LeaseID.String())
			_, err = h.genService.GenerateDocument(ctx, documentsServices.GenerateDocumentRequest{
				// Nobody waits: the PDF renders as a background job.
				RenderInBackground: true,
				TenantID:           tenantID,
				DocumentType:       documentDomain.TypeNotice,
				Language:           settings.DefaultDocumentLanguage,
				EntityRef:          &entityRef,
				RelatedEntity:      entityRef,
				GeneratedBy:        systemUserID,
			})
			if err != nil {
				if h.logger != nil {
					h.logger.Error("Failed to auto-generate overdue notice",
						domain.Field{Key: "lease_id", Value: overdueEvent.LeaseID.String()},
						domain.Field{Key: "tenant_id", Value: tenantID.String()},
						domain.Field{Key: "error", Value: err.Error()})
				}
				return nil // Non-fatal
			}

			if h.logger != nil {
				h.logger.Info("Auto-generated overdue notice",
					domain.Field{Key: "lease_id", Value: overdueEvent.LeaseID.String()},
					domain.Field{Key: "payment_id", Value: overdueEvent.PaymentID.String()},
					domain.Field{Key: "days_overdue", Value: overdueEvent.DaysOverdue},
					domain.Field{Key: "tenant_id", Value: tenantID.String()})
			}

			return nil
		},
	)
}

// GetEventType returns the event type this handler processes.
func (h *OverduePaymentHandler) GetEventType() string {
	return "rental.payment.overdue"
}

// --- ProspectApprovedHandler ---

// ProspectApprovedHandler generates documents when a prospect is approved,
// using workflow document outputs configured on the "approved" stage of the
// "prospect_to_renter" workflow.
type ProspectApprovedHandler struct {
	outputService *documentsServices.WorkflowDocumentOutputService
	prospectRepo  rentalDomain.ProspectRepository
	logger        domain.Logger
	inboxStore    inbox.Store
}

// NewProspectApprovedHandler creates a new handler.
func NewProspectApprovedHandler(
	outputService *documentsServices.WorkflowDocumentOutputService,
	prospectRepo rentalDomain.ProspectRepository,
	logger domain.Logger,
	inboxStore inbox.Store,
) *ProspectApprovedHandler {
	return &ProspectApprovedHandler{
		outputService: outputService,
		prospectRepo:  prospectRepo,
		logger:        logger,
		inboxStore:    inboxStore,
	}
}

// GetEventType returns the event type this handler processes.
func (h *ProspectApprovedHandler) GetEventType() string {
	return "rental.prospect.approved"
}

// Handle processes rental.prospect.approved events.
func (h *ProspectApprovedHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
	messageID := event.GetEventID().String()
	handlerName := "ProspectApprovedHandler.Handle"

	payload, err := json.Marshal(event.GetPayload())
	if err != nil {
		return fmt.Errorf("failed to marshal event payload: %w", err)
	}

	// Use the tenant ID from the event for inbox idempotency.
	// Falls back to the system tenant UUID if the event doesn't carry a tenant ID.
	inboxTenantKey := event.GetTenantID().String()
	if inboxTenantKey == "" || inboxTenantKey == "00000000-0000-0000-0000-000000000000" {
		inboxTenantKey = "00000000-0000-0000-0000-000000000001" // system tenant
	}

	return h.inboxStore.ProcessIdempotent(
		ctx,
		inboxTenantKey,
		messageID,
		handlerName,
		event.GetEventType(),
		payload,
		func(ctx context.Context) error {
			// Extract the concrete event — try direct cast first (in-memory bus),
			// then JSON unmarshal (NATS bus deserializes payload to map[string]interface{}).
			var approvedEvent rentalDomain.ProspectApprovedEvent
			if concrete, ok := event.GetPayload().(rentalDomain.ProspectApprovedEvent); ok {
				approvedEvent = concrete
			} else {
				if err := json.Unmarshal(payload, &approvedEvent); err != nil {
					if h.logger != nil {
						h.logger.Warn("Could not deserialize ProspectApprovedEvent payload",
							domain.Field{Key: "event_id", Value: event.GetEventID().String()},
							domain.Field{Key: "error", Value: err.Error()})
					}
					return nil
				}
			}

			tenantID := approvedEvent.TenantID
			if tenantID.IsEmpty() {
				if h.logger != nil {
					h.logger.Warn("ProspectApprovedEvent missing TenantID, skipping document generation",
						domain.Field{Key: "prospect_id", Value: approvedEvent.ProspectID.String()})
				}
				return nil
			}

			// Set up RLS-scoped context so all DB queries see the tenant's data.
			// This is necessary because NATS handlers run in background goroutines
			// without the HTTP middleware's RLS transaction.
			rlsCtx, cleanup, err := h.setupRLSContext(ctx, tenantID.String())
			if err != nil {
				if h.logger != nil {
					h.logger.Error("Failed to setup RLS context for prospect approval",
						domain.Field{Key: "tenant_id", Value: tenantID.String()},
						domain.Field{Key: "error", Value: err.Error()})
				}
				return nil
			}
			defer cleanup()

			// Use the approving user as GeneratedBy; fall back to system user if empty.
			generatedBy := approvedEvent.ApprovedBy
			if generatedBy.IsEmpty() {
				generatedBy = systemUserID
			}

			entityRef := fmt.Sprintf("prospect:%s", approvedEvent.ProspectID.String())

			err = h.outputService.ProcessStageOutputs(
				rlsCtx,
				tenantID,
				"prospect_to_renter",
				"approved",
				entityRef,
				generatedBy,
			)
			if err != nil {
				if h.logger != nil {
					h.logger.Error("Document outputs failed for prospect approval — will retry",
						domain.Field{Key: "prospect_id", Value: approvedEvent.ProspectID.String()},
						domain.Field{Key: "tenant_id", Value: tenantID.String()},
						domain.Field{Key: "error", Value: err.Error()})
				}
				return err // Return error so NATS/inbox retries
			}

			if h.logger != nil {
				h.logger.Info("Document outputs processed for prospect approval",
					domain.Field{Key: "prospect_id", Value: approvedEvent.ProspectID.String()},
					domain.Field{Key: "tenant_id", Value: tenantID.String()})
			}

			return nil
		},
	)
}

// setupRLSContext seeds the tenant into ctx when absent (background/NATS goroutine).
// The downstream WorkflowDocumentOutputService / DocumentGenerationService each open
// their own tenant-scoped pgx tx on the RLS-fenced pilot pool, so no explicit DB tx
// boundary is set up here.
func (h *ProspectApprovedHandler) setupRLSContext(ctx context.Context, tenantID string) (context.Context, func(), error) {
	if database.TenantFromContext(ctx) != "" {
		return ctx, func() {}, nil
	}
	return database.ContextWithTenant(ctx, tenantID), func() {}, nil
}

// --- ProspectLeaseCreatedHandler ---

// ProspectLeaseCreatedHandler generates documents when a prospect reaches the lease_created stage.
// Uses the same pattern as ProspectApprovedHandler but for the "lease_created" stage.
type ProspectLeaseCreatedHandler struct {
	outputService *documentsServices.WorkflowDocumentOutputService
	logger        domain.Logger
	inboxStore    inbox.Store
}

func NewProspectLeaseCreatedHandler(
	outputService *documentsServices.WorkflowDocumentOutputService,
	logger domain.Logger,
	inboxStore inbox.Store,
) *ProspectLeaseCreatedHandler {
	return &ProspectLeaseCreatedHandler{
		outputService: outputService,
		logger:        logger,
		inboxStore:    inboxStore,
	}
}

func (h *ProspectLeaseCreatedHandler) GetEventType() string {
	return "rental.prospect.lease_created"
}

func (h *ProspectLeaseCreatedHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
	messageID := event.GetEventID().String()
	handlerName := "ProspectLeaseCreatedHandler.Handle"

	payload, err := json.Marshal(event.GetPayload())
	if err != nil {
		return fmt.Errorf("failed to marshal event payload: %w", err)
	}

	tenantID := event.GetTenantID()
	inboxTenantKey := tenantID.String()
	if inboxTenantKey == "" || inboxTenantKey == "00000000-0000-0000-0000-000000000000" {
		inboxTenantKey = "00000000-0000-0000-0000-000000000001"
	}

	return h.inboxStore.ProcessIdempotent(
		ctx, inboxTenantKey, messageID, handlerName, event.GetEventType(), payload,
		func(ctx context.Context) error {
			if tenantID.IsEmpty() {
				if h.logger != nil {
					h.logger.Warn("LeaseCreatedForProspectEvent missing TenantID")
				}
				return nil
			}

			rlsCtx, cleanup, err := h.setupRLSContext(ctx, tenantID.String())
			if err != nil {
				if h.logger != nil {
					h.logger.Error("Failed to setup RLS context for lease_created",
						domain.Field{Key: "error", Value: err.Error()})
				}
				return nil
			}
			defer cleanup()

			prospectID := event.GetAggregateID()
			generatedBy := event.GetUserID()
			if generatedBy.IsEmpty() {
				generatedBy = systemUserID
			}

			entityRef := fmt.Sprintf("prospect:%s", prospectID.String())

			err = h.outputService.ProcessStageOutputs(
				rlsCtx, tenantID, "prospect_to_renter", "lease_created", entityRef, generatedBy,
			)
			if err != nil {
				if h.logger != nil {
					h.logger.Error("Document outputs failed for lease_created stage — will retry",
						domain.Field{Key: "prospect_id", Value: prospectID.String()},
						domain.Field{Key: "error", Value: err.Error()})
				}
				return err // Return error so NATS/inbox retries
			}

			if h.logger != nil {
				h.logger.Info("Document outputs processed for lease_created stage",
					domain.Field{Key: "prospect_id", Value: prospectID.String()})
			}
			return nil
		},
	)
}

// setupRLSContext seeds the tenant into ctx when absent (background/NATS goroutine).
// Downstream pgx services open their own tenant-scoped tx on the RLS-fenced pilot pool.
func (h *ProspectLeaseCreatedHandler) setupRLSContext(ctx context.Context, tenantID string) (context.Context, func(), error) {
	if database.TenantFromContext(ctx) != "" {
		return ctx, func() {}, nil
	}
	return database.ContextWithTenant(ctx, tenantID), func() {}, nil
}

// --- Registration ---

// RegisterRentalDocumentHandlers registers all rental-triggered document event handlers
// with the event bus.
func RegisterRentalDocumentHandlers(
	eventBus domain.EventBus,
	genService *documentsServices.DocumentGenerationService,
	automationRepo documentDomain.AutomationSettingsRepository,
	leaseRepo rentalDomain.LeaseRepository,
	logger domain.Logger,
	inboxStore inbox.Store,
) error {
	handlers := []domain.EventHandler{
		NewRentPaymentRecordedHandler(genService, automationRepo, leaseRepo, logger, inboxStore),
		NewLeaseActivatedHandler(genService, automationRepo, logger, inboxStore),
		NewOverduePaymentHandler(genService, automationRepo, leaseRepo, logger, inboxStore),
	}

	for _, handler := range handlers {
		if err := eventBus.Subscribe(handler.GetEventType(), handler); err != nil {
			return fmt.Errorf("failed to subscribe rental document handler %s: %w", handler.GetEventType(), err)
		}
	}

	if logger != nil {
		logger.Info("Rental document event handlers registered",
			domain.Field{Key: "handlers_count", Value: len(handlers)})
	}

	return nil
}

// RegisterProspectDocumentHandlers registers the ProspectApprovedHandler with the
// event bus. This is a separate registration function so that it can be wired
// independently of the existing rental automation handlers, without modifying the
// RegisterRentalDocumentHandlers signature.
func RegisterProspectDocumentHandlers(
	eventBus domain.EventBus,
	outputService *documentsServices.WorkflowDocumentOutputService,
	prospectRepo rentalDomain.ProspectRepository,
	logger domain.Logger,
	inboxStore inbox.Store,
) error {
	// NOTE: ProspectApproved and LeaseCreated stages now use synchronous document
	// generation via StageDocumentGeneratorAdapter wired into ProspectService.
	// The async handlers are kept in code but NOT registered — they serve as a
	// reference for stages that don't have synchronous generation yet.
	handlers := []domain.EventHandler{
		// Intentionally empty — synchronous generation handles approved + lease_created.
		// Future stages (payment_received, keys_handed_over) can be added here
		// if they don't need synchronous generation.
	}
	_ = prospectRepo // Used by ProspectApprovedHandler if re-enabled

	for _, handler := range handlers {
		if err := eventBus.Subscribe(handler.GetEventType(), handler); err != nil {
			return fmt.Errorf("failed to subscribe prospect document handler %s: %w", handler.GetEventType(), err)
		}
	}

	if logger != nil {
		logger.Info("Prospect document event handlers registered",
			domain.Field{Key: "handler_count", Value: len(handlers)})
	}

	return nil
}
