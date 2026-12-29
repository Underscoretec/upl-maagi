package modules

import (
	"context"
	"fmt"
	"os"

	"maagi/cmd/api/bootstrap"
	"maagi/internal/modules/auth/interfaces/http/middleware"
	engagementServices "maagi/internal/modules/engagement/application/services"
	engagementJobs "maagi/internal/modules/engagement/infrastructure/jobs"
	engagementRepos "maagi/internal/modules/engagement/infrastructure/repositories"
	engagementHandlers "maagi/internal/modules/engagement/presentation/handlers"
	engagementRoutes "maagi/internal/modules/engagement/presentation/routes"
	financialServices "maagi/internal/modules/financial/application/services"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	"maagi/internal/shared/infrastructure/database"
)

// EngagementModule handles engagement management initialization.
type EngagementModule struct {
	repo    *engagementRepos.EngagementRepository
	service *engagementServices.EngagementService
	handler *engagementHandlers.EngagementHandler
}

// NewEngagementModule creates a new engagement module.
func NewEngagementModule() *EngagementModule {
	return &EngagementModule{}
}

// Name returns the module name for logging.
func (m *EngagementModule) Name() string {
	return "Engagement"
}

// Startup initializes the engagement module with all dependencies.
func (m *EngagementModule) Startup(ctx context.Context, app *bootstrap.Application) error {
	app.Logger.Info("Starting Engagement module...")

	// Phase 1: Initialize repository
	m.repo = engagementRepos.NewEngagementRepository(app.PilotPgxPool)
	app.RepositoryRegistry.MustRegister("engagement.engagement", m.repo)

	// Phase 2: Initialize service
	m.service = engagementServices.NewEngagementService(m.repo)
	app.ServiceRegistry.MustRegister("engagement.engagementService", m.service)

	// Scheduled engagements and the handover between engagements: a daily River
	// job activates the scheduled ones on their start date, closing the engagement
	// each replaces and moving its current leases over in one transaction.
	m.service.WithPropertyListing(m.repo)
	// The engagement's domain events go to the outbox with each change, so the
	// sales and financial handlers on engagement.* receive them.
	if app.OutboxStore != nil {
		m.service.WithOutbox(app.OutboxStore)
	}
	if app.PilotPgxPool != nil {
		m.service.WithHandover(m.repo, database.NewPgxTxManager(app.PilotPgxPool),
			engagementLeaseTransferAdapter{pool: app.PilotPgxPool})
		host := riverJobHost(app)
		cfg, err := engagementJobs.HandoverJobConfig(host.Workers(), m.service, os.Getenv("ENGAGEMENT_HANDOVER_CRON"), riverJobsLogger())
		if err != nil {
			return err
		}
		if err := host.Add("engagement", cfg); err != nil {
			return err
		}
		app.Logger.Info("Engagement handover job registered (River, daily 00:05 UTC)")
	}

	app.Logger.Info("Engagement module started successfully")
	app.Logger.Info(fmt.Sprintf("  - Repositories: 1 (engagement)"))
	app.Logger.Info(fmt.Sprintf("  - Services: 1 (engagementService)"))

	return nil
}

// RegisterRoutes sets up engagement HTTP routes.
func (m *EngagementModule) RegisterRoutes(app *bootstrap.Application, authMiddleware *middleware.AuthMiddleware) error {
	app.Logger.Info("Registering engagement HTTP routes...")

	// Engagement commission → commission rule (payments use the rule). Wired here,
	// after every module's Startup, so the tenant repository is registered.
	if app.PilotPgxPool != nil {
		sync := engagementCommissionSyncAdapter{
			svc: financialServices.NewCommissionRuleService(
				financialRepos.NewCommissionRuleRepository(app.PilotPgxPool), nil),
		}
		if cr, ok := app.RepositoryRegistry.Get("tenant.tenant").(tenantCurrencyReader); ok {
			sync.currency = cr
		}
		m.service.WithCommissionSync(sync)
	}

	// Yearly tax management fee: charged by the daily engagement job through the
	// financial transaction service (wired here, after every module's Startup).
	if fm, ok := app.ModuleRegistry.GetModule("Financial").(*FinancialModule); ok && fm != nil && fm.GetTransactionService() != nil {
		poster := engagementTaxFeePosterAdapter{tx: fm.GetTransactionService()}
		if cr, ok := app.RepositoryRegistry.Get("tenant.tenant").(tenantCurrencyReader); ok {
			poster.currency = cr
		}
		m.service.WithTaxFees(m.repo, poster)
	}

	m.handler = engagementHandlers.NewEngagementHandler(m.service)
	engagementRoutes.SetupEngagementRoutes(app.Router, m.handler, authMiddleware)

	app.Logger.Info("Engagement routes registered successfully")
	return nil
}

// GetEngagementService returns the engagement service for use by other modules.
func (m *EngagementModule) GetEngagementService() *engagementServices.EngagementService {
	return m.service
}

// GetEngagementRepository returns the engagement repository for use by other modules.
func (m *EngagementModule) GetEngagementRepository() *engagementRepos.EngagementRepository {
	return m.repo
}
