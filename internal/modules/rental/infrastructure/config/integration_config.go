package config

import (
	"context"
	"fmt"

	// Property module
	propertyServices "maagi/internal/modules/property/application/services"
	propertyRepositories "maagi/internal/modules/property/infrastructure/repositories"

	// Financial module
	financialServices "maagi/internal/modules/financial/application/services"
	financialRepositories "maagi/internal/modules/financial/infrastructure/repositories"

	// Rental module
	"maagi/internal/modules/rental/application/interfaces"
	"maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/modules/rental/infrastructure/adapters"
	"maagi/internal/modules/rental/infrastructure/events"
	rentalRepositories "maagi/internal/modules/rental/infrastructure/repositories"

	// Tenant module
	tenantRepositories "maagi/internal/modules/tenant/infrastructure/repositories"

	// gRPC client and shared config
	grpcClient "maagi/internal/grpc/client"
	sharedConfig "maagi/internal/shared/config"

	// Shared
	"maagi/internal/shared/domain"
	sharedEvents "maagi/internal/shared/infrastructure/events"
	"maagi/internal/shared/infrastructure/messaging/outbox"

	"github.com/jackc/pgx/v5/pgxpool"
)

// IntegrationConfig contains all the dependencies for rental module integration
type IntegrationConfig struct {
	// PilotPool is the sqlc/pgx pool every repository here requires. Must be
	// non-nil. This config is fully GORM-free.
	PilotPool *pgxpool.Pool

	// Event bus and logger
	EventBus domain.EventBus
	Logger   domain.Logger

	// Outbox store for transactional event publishing
	OutboxStore *outbox.OutboxStore

	// Rental repositories
	LeaseRepository         rentalDomain.LeaseRepository
	PaymentRepository       rentalDomain.RentPaymentRepository
	RenterProfileRepository rentalDomain.RenterProfileRepository

	// Rental services
	LeaseService         *services.LeaseService
	PaymentService       *services.PaymentService
	RenterProfileService *services.RenterProfileService

	// Integration services
	PropertyService         interfaces.PropertyServiceInterface
	FinancialPaymentService interfaces.PaymentServiceInterface
	InvoiceService          interfaces.InvoiceServiceInterface
	IntegrationService      *services.RentalIntegrationService

	// Event handlers
	EventHandlers        *events.RentalEventHandlers
	SharedEventPublisher *sharedEvents.EventPublisherService
	EventPublisher       *events.RentalEventPublisher
	OwnerEventPublisher  *events.OwnerEventPublisher
}

// NewIntegrationConfig creates a new integration configuration. pilotPool is the
// sqlc/pgx pool every repository here requires (this config is fully off GORM).
func NewIntegrationConfig(pilotPool *pgxpool.Pool, eventBus domain.EventBus, logger domain.Logger, outboxStore *outbox.OutboxStore) (*IntegrationConfig, error) {
	config := &IntegrationConfig{
		PilotPool:   pilotPool,
		EventBus:    eventBus,
		Logger:      logger,
		OutboxStore: outboxStore,
	}

	if err := config.initializeRepositories(); err != nil {
		return nil, fmt.Errorf("failed to initialize repositories: %w", err)
	}

	if err := config.initializeServices(); err != nil {
		return nil, fmt.Errorf("failed to initialize services: %w", err)
	}

	if err := config.initializeIntegrationServices(); err != nil {
		return nil, fmt.Errorf("failed to initialize integration services: %w", err)
	}

	if err := config.initializeEventHandlers(); err != nil {
		return nil, fmt.Errorf("failed to initialize event handlers: %w", err)
	}

	return config, nil
}

// initializeRepositories initializes all repository dependencies
func (c *IntegrationConfig) initializeRepositories() error {
	// Rental repositories
	c.LeaseRepository = rentalRepositories.NewLeaseRepository(c.PilotPool)
	c.PaymentRepository = rentalRepositories.NewRentPaymentRepository(c.PilotPool)
	c.RenterProfileRepository = rentalRepositories.NewRenterProfileRepository(c.PilotPool)

	return nil
}

// initializeServices initializes core rental services
func (c *IntegrationConfig) initializeServices() error {
	// Rental services
	c.LeaseService = services.NewLeaseService(
		c.LeaseRepository,
		c.PaymentRepository,
		c.RenterProfileRepository,
		nil, // documentService - TODO: Initialize Documents Module service
		c.SharedEventPublisher,
		nil, // kpiTracker - TODO: Initialize KPI Tracker service
	)

	periodLabel := services.NewPeriodLabelService()
	resolver := services.NewLeaseSettingsResolver()
	bootstrapper := services.NewScheduleGeneratorBootstrapper(c.PaymentRepository, resolver)
	c.PaymentService = services.NewPaymentService(
		c.PaymentRepository,
		c.LeaseRepository,
	).
		WithPeriodLabel(periodLabel).
		WithLeaseSettingsResolver(resolver).
		WithBootstrapper(bootstrapper)

	// Wire the payment-method catalog and feature flags so ProcessPayment can
	// distinguish sync (cash/mobile/card) from async (cheque/transfer/deposit)
	// methods. NewPaymentMethodCatalog panics on YAML parse failure, which is
	// caught at startup — treat as fatal.
	if catalog, err := financialServices.NewPaymentMethodCatalog(); err == nil {
		c.PaymentService.SetMethodCatalog(catalog)
	} else {
		// Non-fatal: fall back to sync-only mode. The flag gate will also be off
		// (featureFlags remains nil), so ProcessPayment stays on the pre-Wave-1 path.
		_ = err // already logged by NewPaymentMethodCatalog if needed
	}
	c.PaymentService.SetFeatureFlags(sharedConfig.GetGlobalFlags())

	tenantRepo := tenantRepositories.NewSqlcTenantRepository(c.PilotPool)
	c.RenterProfileService = services.NewRenterProfileService(
		c.RenterProfileRepository,
		tenantRepo,
	)

	return nil
}

// stubCurrencyResolver is a minimal implementation of the property
// module's CurrencyResolver port. IntegrationConfig is a legacy path
// not wired into production bootstrap today (search for `IntegrationConfig`
// — no callers); if it ever is, replace this stub with the real
// tenant-module resolver via ServiceRegistry lookup.
type stubCurrencyResolver struct{}

func (stubCurrencyResolver) Resolve(context.Context, domain.ID) (string, error) {
	return "XOF", nil
}

// initializeIntegrationServices initializes integration services and adapters
func (c *IntegrationConfig) initializeIntegrationServices() error {
	// Initialize property module dependencies
	propertyRepo := propertyRepositories.NewPropertyRepository(c.PilotPool)
	propertyService := propertyServices.NewPropertyService(propertyRepo, nil, stubCurrencyResolver{}) // kpiTracker - TODO: Initialize KPI Tracker service

	// Create property service adapter
	c.PropertyService = adapters.NewPropertyServiceAdapter(propertyService, c.Logger)

	// Initialize financial module dependencies
	paymentRepo := financialRepositories.NewPaymentRepository(c.PilotPool)
	invoiceRepo := financialRepositories.NewInvoiceRepository(c.PilotPool)

	financialPaymentService := financialServices.NewPaymentService(
		paymentRepo,
		c.EventBus,
		c.Logger,
		financialRepositories.NewPropertyOwnerReader(c.PilotPool),
		c.OutboxStore,
	)

	financialInvoiceService := financialServices.NewInvoiceService(
		invoiceRepo,
		nil, // documentService - TODO: Initialize Documents Module service
		c.EventBus,
		c.Logger,
		c.OutboxStore,
	)

	// Create legacy financial service adapter
	legacyPaymentAdapter := adapters.NewPaymentServiceAdapter(financialPaymentService, c.Logger)
	c.InvoiceService = adapters.NewInvoiceServiceAdapter(financialInvoiceService, c.Logger)

	// Initialize gRPC client for financial service
	grpcPaymentClient, err := grpcClient.NewGRPCPaymentServiceClient("localhost:9090", c.Logger)
	if err != nil {
		c.Logger.Error("Failed to initialize gRPC client, falling back to legacy adapter",
			domain.Field{Key: "error", Value: err.Error()},
		)
		// Fallback to legacy adapter if gRPC client fails to initialize
		c.FinancialPaymentService = legacyPaymentAdapter
	} else {
		// Create feature flags for bridge configuration - Phase 5: Complete Rollout
		featureFlags := &sharedConfig.FeatureFlags{
			UseGRPCForFinancial: true,
			EnableFallback:      true, // Keep fallback enabled for safety
			GRPCTrafficPercent:  100,  // Phase 5: Complete migration to 100% gRPC traffic
		}

		// Create payment service bridge with dual interface pattern
		c.FinancialPaymentService = adapters.NewPaymentServiceBridge(
			legacyPaymentAdapter,
			grpcPaymentClient,
			featureFlags,
			c.Logger,
		)
		c.Logger.Info("Payment service bridge initialized successfully",
			domain.Field{Key: "grpc_traffic_percent", Value: featureFlags.GRPCTrafficPercent},
			domain.Field{Key: "enable_fallback", Value: featureFlags.EnableFallback},
		)
	}

	// Create integration service
	c.IntegrationService = services.NewRentalIntegrationService(
		c.LeaseRepository,
		c.PaymentRepository,
		c.RenterProfileRepository,
		c.PropertyService,
		c.FinancialPaymentService,
		c.InvoiceService,
		c.EventBus,
		c.Logger,
	)

	return nil
}

// initializeEventHandlers initializes event handlers and publishers
func (c *IntegrationConfig) initializeEventHandlers() error {
	// Create event handlers
	c.EventHandlers = events.NewRentalEventHandlers(c.IntegrationService, c.Logger)

	// Create event publishers with outbox support
	c.SharedEventPublisher = sharedEvents.NewEventPublisherService(c.EventBus, c.Logger)
	c.EventPublisher = events.NewRentalEventPublisher(c.EventBus, c.Logger, c.OutboxStore)
	c.OwnerEventPublisher = events.NewOwnerEventPublisher(c.EventBus, c.OutboxStore, c.Logger)

	return nil
}

// RegisterEventHandlers registers all event handlers with the event bus
func (c *IntegrationConfig) RegisterEventHandlers() error {
	return c.EventHandlers.RegisterEventHandlers(c.EventBus)
}

// GetLeaseServiceWithIntegration returns lease service with integration capabilities
func (c *IntegrationConfig) GetLeaseServiceWithIntegration() *LeaseServiceWithIntegration {
	return &LeaseServiceWithIntegration{
		LeaseService:       c.LeaseService,
		IntegrationService: c.IntegrationService,
		PropertyService:    c.PropertyService,
		PaymentService:     c.FinancialPaymentService,
		EventPublisher:     c.EventPublisher,
		Logger:             c.Logger,
	}
}

// GetPaymentServiceWithIntegration returns payment service with integration capabilities
func (c *IntegrationConfig) GetPaymentServiceWithIntegration() *PaymentServiceWithIntegration {
	return &PaymentServiceWithIntegration{
		PaymentService:     c.PaymentService,
		IntegrationService: c.IntegrationService,
		FinancialService:   c.FinancialPaymentService,
		InvoiceService:     c.InvoiceService,
		EventPublisher:     c.EventPublisher,
		Logger:             c.Logger,
	}
}

// Enhanced service wrappers with integration

// LeaseServiceWithIntegration wraps lease service with integration capabilities
type LeaseServiceWithIntegration struct {
	*services.LeaseService
	IntegrationService *services.RentalIntegrationService
	PropertyService    interfaces.PropertyServiceInterface
	PaymentService     interfaces.PaymentServiceInterface
	EventPublisher     *events.RentalEventPublisher
	Logger             domain.Logger
}

// CreateLeaseWithIntegration creates a lease with full integration support
func (s *LeaseServiceWithIntegration) CreateLeaseWithIntegration(ctx context.Context, req services.CreateLeaseRequest, tenantID, createdBy domain.ID) (*services.LeaseResponse, error) {
	// Validate property availability if property_id is provided
	// Note: property_id might be derived from unit_id in the core service
	if req.PropertyID != nil && !req.PropertyID.IsZero() {
		availability, err := s.PropertyService.ValidatePropertyAvailability(ctx, *req.PropertyID, tenantID)
		if err != nil {
			return nil, fmt.Errorf("failed to validate property availability: %w", err)
		}

		if !availability.IsAvailable {
			return nil, fmt.Errorf("property is not available: %s", availability.ReasonUnavailable)
		}
	}

	// Create lease using core service
	response, err := s.LeaseService.CreateLease(ctx, req, tenantID, createdBy)
	if err != nil {
		return nil, err
	}

	s.Logger.Info("Lease created with integration",
		domain.Field{Key: "lease_id", Value: response.Lease.ID},
		domain.Field{Key: "property_id", Value: response.Lease.PropertyID},
	)

	return response, nil
}

// ActivateLeaseWithIntegration activates a lease with full integration support
func (s *LeaseServiceWithIntegration) ActivateLeaseWithIntegration(ctx context.Context, leaseID domain.ID, activatedBy, tenantID domain.ID) (*services.LeaseResponse, error) {
	// Activate lease using core service
	response, err := s.LeaseService.ActivateLease(ctx, leaseID, activatedBy, tenantID)
	if err != nil {
		return nil, err
	}

	// Notify other modules
	if err := s.IntegrationService.NotifyLeaseActivated(ctx, response.Lease); err != nil {
		s.Logger.Error("Failed to notify lease activation",
			domain.Field{Key: "lease_id", Value: leaseID},
			domain.Field{Key: "error", Value: err.Error()},
		)
		// Don't fail the operation for notification errors
	}

	return response, nil
}

// TerminateLeaseWithIntegration terminates a lease with full integration support
func (s *LeaseServiceWithIntegration) TerminateLeaseWithIntegration(ctx context.Context, leaseID domain.ID, req services.TerminateLeaseRequest, terminatedBy, tenantID domain.ID) (*services.LeaseResponse, error) {
	// Terminate lease using core service
	response, err := s.LeaseService.TerminateLease(ctx, leaseID, req, tenantID, terminatedBy)
	if err != nil {
		return nil, err
	}

	// Notify other modules
	if err := s.IntegrationService.NotifyLeaseTerminated(ctx, response.Lease); err != nil {
		s.Logger.Error("Failed to notify lease termination",
			domain.Field{Key: "lease_id", Value: leaseID},
			domain.Field{Key: "error", Value: err.Error()},
		)
	}

	return response, nil
}

// PaymentServiceWithIntegration wraps payment service with integration capabilities
type PaymentServiceWithIntegration struct {
	*services.PaymentService
	IntegrationService *services.RentalIntegrationService
	FinancialService   interfaces.PaymentServiceInterface
	InvoiceService     interfaces.InvoiceServiceInterface
	EventPublisher     *events.RentalEventPublisher
	Logger             domain.Logger
}

// InitiateRentPaymentWithIntegration initiates rent payment with full integration
func (s *PaymentServiceWithIntegration) InitiateRentPaymentWithIntegration(ctx context.Context, req services.CreatePaymentRequest, tenantID, userID domain.ID) (*services.PaymentResponse, error) {
	// Create rental payment record first
	response, err := s.PaymentService.CreatePayment(ctx, req, tenantID, userID)
	if err != nil {
		return nil, err
	}

	// Initiate payment with financial service
	financialRequest := interfaces.RentPaymentRequest{
		LeaseID:       req.LeaseID,
		PaymentAmount: req.AmountDue,
		PaymentType:   "rent",
		Description:   "Rent payment for lease " + req.LeaseID.String(),
	}

	financialResponse, err := s.FinancialService.InitiateRentPayment(ctx, financialRequest, tenantID, userID)
	if err != nil {
		s.Logger.Error("Failed to initiate payment with financial service",
			domain.Field{Key: "payment_id", Value: response.Payment.ID},
			domain.Field{Key: "error", Value: err.Error()},
		)
		// Return rental payment response even if financial integration fails
	} else {
		// Update rental payment with financial payment details
		response.Payment.ExternalTransactionID = &financialResponse.Reference
		response.Payment.FinancialTransactionID = &financialResponse.PaymentID
		// Note: PaymentURL and Instructions would typically be handled in the response
		// or through separate API endpoints for payment initiation
	}

	return response, nil
}

// HealthCheck validates that all integration components are properly configured
func (c *IntegrationConfig) HealthCheck(ctx context.Context) error {
	if c.PilotPool == nil {
		return fmt.Errorf("database connection pool is nil")
	}

	if c.EventBus == nil {
		return fmt.Errorf("event bus is nil")
	}

	if c.Logger == nil {
		return fmt.Errorf("logger is nil")
	}

	if c.IntegrationService == nil {
		return fmt.Errorf("integration service is nil")
	}

	if c.PropertyService == nil {
		return fmt.Errorf("property service is nil")
	}

	if c.FinancialPaymentService == nil {
		return fmt.Errorf("financial payment service is nil")
	}

	if c.InvoiceService == nil {
		return fmt.Errorf("invoice service is nil")
	}

	c.Logger.Info("Rental module integration health check passed")
	return nil
}
