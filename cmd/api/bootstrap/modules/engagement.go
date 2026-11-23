package modules

import (
	"context"
	"fmt"

	"maagi/cmd/api/bootstrap"
	"maagi/internal/modules/auth/interfaces/http/middleware"
	engagementServices "maagi/internal/modules/engagement/application/services"
	engagementRepos "maagi/internal/modules/engagement/infrastructure/repositories"
	engagementHandlers "maagi/internal/modules/engagement/presentation/handlers"
	engagementRoutes "maagi/internal/modules/engagement/presentation/routes"
	financialServices "maagi/internal/modules/financial/application/services"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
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
