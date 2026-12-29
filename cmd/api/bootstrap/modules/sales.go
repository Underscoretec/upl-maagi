package modules

import (
	"context"
	"fmt"
	"maagi/internal/shared/infrastructure/database"

	"maagi/cmd/api/bootstrap"
	"maagi/internal/modules/auth/interfaces/http/middleware"
	financialServices "maagi/internal/modules/financial/application/services"
	salesServices "maagi/internal/modules/sales/application/services"
	"maagi/internal/modules/sales/infrastructure/adapters"
	salesEvents "maagi/internal/modules/sales/infrastructure/events"
	salesRepos "maagi/internal/modules/sales/infrastructure/repositories"
	salesHandlers "maagi/internal/modules/sales/presentation/handlers"
	salesRoutes "maagi/internal/modules/sales/presentation/routes"
)

// SalesModule handles sales management initialization.
type SalesModule struct {
	// Repositories
	listingRepo     *salesRepos.SalesListingRepository
	viewingRepo     *salesRepos.SalesViewingRepository
	offerRepo       *salesRepos.SalesOfferRepository
	transactionRepo *salesRepos.SalesTransactionRepository

	// Services
	listingService *salesServices.SalesListingService
	viewingService *salesServices.SalesViewingService
	offerService   *salesServices.SalesOfferService

	// Handlers
	listingHandler *salesHandlers.SalesListingHandler
	viewingHandler *salesHandlers.SalesViewingHandler
	offerHandler   *salesHandlers.SalesOfferHandler
}

// NewSalesModule creates a new sales module.
func NewSalesModule() *SalesModule {
	return &SalesModule{}
}

// Name returns the module name for logging.
func (m *SalesModule) Name() string {
	return "Sales"
}

// Startup initializes the sales module with all dependencies.
func (m *SalesModule) Startup(ctx context.Context, app *bootstrap.Application) error {
	app.Logger.Info("Starting Sales module...")

	// Phase 1: Initialize repositories
	m.listingRepo = salesRepos.NewSalesListingRepository(app.PilotPgxPool)
	m.viewingRepo = salesRepos.NewSalesViewingRepository(app.PilotPgxPool)
	m.offerRepo = salesRepos.NewSalesOfferRepository(app.PilotPgxPool)
	m.transactionRepo = salesRepos.NewSalesTransactionRepository(app.PilotPgxPool)

	app.RepositoryRegistry.MustRegister("sales.listing", m.listingRepo)
	app.RepositoryRegistry.MustRegister("sales.viewing", m.viewingRepo)
	app.RepositoryRegistry.MustRegister("sales.offer", m.offerRepo)
	app.RepositoryRegistry.MustRegister("sales.transaction", m.transactionRepo)

	// Phase 2: Initialize services
	m.listingService = salesServices.NewSalesListingService(m.listingRepo)
	m.viewingService = salesServices.NewSalesViewingService(m.viewingRepo, m.listingRepo)
	m.offerService = salesServices.NewSalesOfferService(m.offerRepo, m.listingRepo)

	// The listings', viewings' and offers' domain events go to the outbox with each
	// save, in one transaction.
	if app.PilotPgxPool != nil && app.OutboxStore != nil {
		tx := database.NewPgxTxManager(app.PilotPgxPool)
		m.listingService.WithEvents(tx, app.OutboxStore)
		m.viewingService.WithEvents(tx, app.OutboxStore)
		m.offerService.WithEvents(tx, app.OutboxStore)
	}

	app.ServiceRegistry.MustRegister("sales.listingService", m.listingService)
	app.ServiceRegistry.MustRegister("sales.viewingService", m.viewingService)
	app.ServiceRegistry.MustRegister("sales.offerService", m.offerService)

	app.Logger.Info("Sales module started successfully")
	app.Logger.Info(fmt.Sprintf("  - Repositories: 4 (listing, viewing, offer, transaction)"))
	app.Logger.Info(fmt.Sprintf("  - Services: 3 (listing, viewing, offer)"))

	return nil
}

// RegisterRoutes sets up sales HTTP routes.
func (m *SalesModule) RegisterRoutes(app *bootstrap.Application, authMiddleware *middleware.AuthMiddleware) error {
	app.Logger.Info("Registering sales HTTP routes...")

	m.listingHandler = salesHandlers.NewSalesListingHandler(m.listingService)
	m.viewingHandler = salesHandlers.NewSalesViewingHandler(m.viewingService)
	m.offerHandler = salesHandlers.NewSalesOfferHandler(m.offerService)

	salesRoutes.SetupSalesRoutes(app.Router, m.listingHandler, m.viewingHandler, m.offerHandler, authMiddleware)

	app.Logger.Info("Sales routes registered successfully")
	return nil
}

// GetSalesListingService returns the listing service for use by other modules.
func (m *SalesModule) GetSalesListingService() *salesServices.SalesListingService {
	return m.listingService
}

// GetSalesViewingService returns the viewing service for use by other modules.
func (m *SalesModule) GetSalesViewingService() *salesServices.SalesViewingService {
	return m.viewingService
}

// GetSalesOfferService returns the offer service for use by other modules.
func (m *SalesModule) GetSalesOfferService() *salesServices.SalesOfferService {
	return m.offerService
}

// GetSalesListingRepository returns the listing repository for use by other modules.
func (m *SalesModule) GetSalesListingRepository() *salesRepos.SalesListingRepository {
	return m.listingRepo
}

// GetSalesTransactionRepository returns the transaction repository for use by other modules.
func (m *SalesModule) GetSalesTransactionRepository() *salesRepos.SalesTransactionRepository {
	return m.transactionRepo
}

// RegisterEventHandlers registers sales module event handlers with the event bus.
func (m *SalesModule) RegisterEventHandlers(app *bootstrap.Application) error {
	app.Logger.Info("Registering sales event handlers...")

	eventBus := app.EventSystem.GetEventBus()

	// Get financial module dependencies for the adapter
	financialModule := app.ModuleRegistry.GetModule("Financial").(*FinancialModule)
	ledgerService := financialModule.GetLedgerService()
	ownerAccountService := financialModule.GetOwnerAccountService()

	// P4.2: Inject TransactionService into SalesOfferService — AcceptOffer routes
	// its commission through it (the only path; fails loud if unwired).
	m.offerService.WithTransactionService(financialModule.GetTransactionService())
	// The sale is charged at its sales engagement's commission when it has one.
	m.offerService.WithCommissionResolver(financialModule.GetCommissionResolver())
	m.offerService.WithLogger(app.Logger)
	app.Logger.Info("Sales offer service wired with financial TransactionService (P4.2 Alt-B)")

	// Create the financial adapter
	financialAdapter := adapters.NewSalesFinancialAdapter(ledgerService, app.Logger)

	// Register SaleCompletedHandler (sales.transaction.completed → post commission to ledger)
	saleCompletedHandler := salesEvents.NewSaleCompletedHandler(
		financialAdapter,
		ownerAccountService,
		app.Logger,
		app.InboxStore,
	)
	if err := eventBus.Subscribe(saleCompletedHandler.GetEventType(), saleCompletedHandler); err != nil {
		return fmt.Errorf("failed to register sale completed handler: %w", err)
	}

	// Register EngagementActivatedHandler (engagement.activated → auto-create draft listing)
	engagementHandler := salesEvents.NewEngagementActivatedHandler(
		m.listingService,
		app.Logger,
		app.InboxStore,
	)
	if err := eventBus.Subscribe(engagementHandler.GetEventType(), engagementHandler); err != nil {
		return fmt.Errorf("failed to register engagement activated handler: %w", err)
	}

	// Register EngagementPausedHandler (engagement.paused → pause listings, cancel scheduled viewings)
	engagementPausedHandler := salesEvents.NewEngagementPausedHandler(
		m.listingService,
		m.viewingService,
		app.Logger,
		app.InboxStore,
	)
	if err := eventBus.Subscribe(engagementPausedHandler.GetEventType(), engagementPausedHandler); err != nil {
		return fmt.Errorf("failed to register engagement paused handler: %w", err)
	}

	// Register EngagementClosedHandler (engagement.closed → withdraw listings, cancel viewings, reject offers)
	engagementClosedHandler := salesEvents.NewEngagementClosedHandler(
		m.listingService,
		m.viewingService,
		m.offerService,
		app.Logger,
		app.InboxStore,
	)
	if err := eventBus.Subscribe(engagementClosedHandler.GetEventType(), engagementClosedHandler); err != nil {
		return fmt.Errorf("failed to register engagement closed handler: %w", err)
	}

	app.Logger.Info("Sales event handlers registered successfully")
	app.Logger.Info(fmt.Sprintf("  - SaleCompletedHandler: %s", saleCompletedHandler.GetEventType()))
	app.Logger.Info(fmt.Sprintf("  - EngagementActivatedHandler: %s", engagementHandler.GetEventType()))
	app.Logger.Info(fmt.Sprintf("  - EngagementPausedHandler: %s", engagementPausedHandler.GetEventType()))
	app.Logger.Info(fmt.Sprintf("  - EngagementClosedHandler: %s", engagementClosedHandler.GetEventType()))

	return nil
}

// SetFinancialDependencies allows wiring financial dependencies after all modules are initialized.
// This is used for cross-module integration.
func (m *SalesModule) SetFinancialDependencies(
	ledgerService *financialServices.LedgerService,
	ownerAccountService *financialServices.OwnerAccountService,
) {
	_ = ledgerService
	_ = ownerAccountService
}
