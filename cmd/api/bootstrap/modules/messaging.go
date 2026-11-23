package modules

import (
	"context"
	"fmt"
	"os"
	"time"

	"maagi/cmd/api/bootstrap"
	authMiddleware "maagi/internal/modules/auth/interfaces/http/middleware"
	messagingEvents "maagi/internal/modules/messaging/application/events"
	messagingServices "maagi/internal/modules/messaging/application/services"
	messagingDomain "maagi/internal/modules/messaging/domain"
	messagingJobs "maagi/internal/modules/messaging/infrastructure/jobs"
	messagingNotifications "maagi/internal/modules/messaging/infrastructure/notifications"
	messagingRepos "maagi/internal/modules/messaging/infrastructure/repositories"
	messagingHttp "maagi/internal/modules/messaging/interfaces/http"
	notificationInterfaces "maagi/internal/modules/notifications/application/interfaces"
	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
	sharedMiddleware "maagi/internal/shared/presentation/middleware"
	sharedRepos "maagi/internal/shared/repositories"
)

// MessagingModule handles messaging (conversations, announcements, templates) initialization
// Following the Hybrid Modular Bootstrapping pattern (Alternative 1+)
//
// Responsibilities:
// - Initialize messaging repositories (conversation, message, announcement, template)
// - Create messaging services (conversation, announcement, template)
// - Create HTTP handlers for messaging endpoints
// - Register HTTP routes for messaging operations
type MessagingModule struct {
	// Repositories
	conversationRepo messagingDomain.ConversationRepository
	messageRepo      messagingDomain.MessageRepository
	announcementRepo messagingDomain.AnnouncementRepository
	templateRepo     messagingDomain.TemplateRepository

	// Services
	conversationService *messagingServices.ConversationService
	announcementService *messagingServices.AnnouncementService
	templateService     *messagingServices.TemplateService

	// Handlers (created during RegisterRoutes)
	conversationHandler *messagingHttp.ConversationHandler
	announcementHandler *messagingHttp.AnnouncementHandler
	templateHandler     *messagingHttp.TemplateHandler
}

// NewMessagingModule creates a new messaging module
func NewMessagingModule() *MessagingModule {
	return &MessagingModule{}
}

// Name returns the module name for logging
func (m *MessagingModule) Name() string {
	return "Messaging"
}

// Startup initializes the messaging module with all dependencies
//
// Initialization flow:
// 1. Create repositories (conversation, message, announcement, template)
// 2. Initialize services with repository dependencies
// 3. Register services in ServiceRegistry
//
// NOTE: Routes are deferred to RegisterRoutes (needs auth middleware)
func (m *MessagingModule) Startup(ctx context.Context, app *bootstrap.Application) error {
	app.Logger.Info("Starting Messaging module...")

	// === Phase 1: Initialize Repositories ===
	app.Logger.Info("Initializing messaging repositories...")

	m.conversationRepo = messagingRepos.NewConversationRepository(app.PilotPgxPool)
	m.messageRepo = messagingRepos.NewMessageRepository(app.PilotPgxPool)
	m.announcementRepo = messagingRepos.NewAnnouncementRepository(app.PilotPgxPool)
	m.templateRepo = messagingRepos.NewTemplateRepository(app.PilotPgxPool)

	// Register repositories
	app.RepositoryRegistry.MustRegister("messaging.conversation", m.conversationRepo)
	app.RepositoryRegistry.MustRegister("messaging.message", m.messageRepo)
	app.RepositoryRegistry.MustRegister("messaging.announcement", m.announcementRepo)
	app.RepositoryRegistry.MustRegister("messaging.template", m.templateRepo)

	app.Logger.Info("Messaging repositories registered successfully")

	// === Phase 2: Initialize Services ===
	app.Logger.Info("Initializing messaging services...")

	// Get event bus from event system for NATS integration
	// The EventSystem uses NATS JetStream for event-driven architecture
	var eventBus sharedDomain.EventBus
	if app.EventSystem != nil {
		eventBus = app.EventSystem.GetEventBus()
	}

	// Create services with event bus for domain event publishing
	m.conversationService = messagingServices.NewConversationService(
		m.conversationRepo,
		m.messageRepo,
		eventBus,
	)

	m.announcementService = messagingServices.NewAnnouncementService(
		m.announcementRepo,
		eventBus,
	)

	m.templateService = messagingServices.NewTemplateService(
		m.templateRepo,
		eventBus,
	)

	// Register services
	app.ServiceRegistry.MustRegister("messaging.conversationService", m.conversationService)
	app.ServiceRegistry.MustRegister("messaging.announcementService", m.announcementService)
	app.ServiceRegistry.MustRegister("messaging.templateService", m.templateService)

	app.Logger.Info("Messaging services registered successfully")

	// === Phase 3: Initialize Scheduler (River) ===
	// Announcement publish (1m) + expiration (5m) run as River periodic jobs on a
	// dedicated "messaging" queue — replacing the old robfig/cron + GORM
	// RunInSystemContext scheduler. The cross-tenant reads go through SECURITY
	// DEFINER functions under RunInSystemTx inside the (now pgx) announcement repo,
	// so the worker just calls the service with a plain context.
	app.Logger.Info("Initializing messaging scheduler (River)...")

	publishInterval := parseDurationEnv("MESSAGING_PUBLISH_INTERVAL")
	expireInterval := parseDurationEnv("MESSAGING_EXPIRE_INTERVAL")
	host := riverJobHost(app)
	if err := host.Add("messaging", messagingJobs.AnnouncementJobConfig(host.Workers(), m.announcementService, publishInterval, expireInterval, riverJobsLogger())); err != nil {
		return err
	}

	app.Logger.Info("Messaging scheduler initialized (River)")

	// === Phase 4: HTTP Routes (Deferred) ===
	// NOTE: Route registration deferred to RegisterRoutes (needs auth middleware)

	app.Logger.Info("Messaging module started successfully")
	app.Logger.Info(fmt.Sprintf("  - Repositories: 4 (conversation, message, announcement, template)"))
	app.Logger.Info(fmt.Sprintf("  - Services: conversationService, announcementService, templateService"))
	app.Logger.Info(fmt.Sprintf("  - Event Bus: %v", eventBus != nil))

	return nil
}

// RegisterRoutes sets up messaging routes
// Following Pattern B: Creates handlers and passes them to route setup function
func (m *MessagingModule) RegisterRoutes(
	app *bootstrap.Application,
	authMw *authMiddleware.AuthMiddleware,
) error {
	app.Logger.Info("Registering messaging HTTP routes...")

	// Create handlers
	m.conversationHandler = messagingHttp.NewConversationHandler(
		m.conversationService,
		app.Logger,
	)

	m.announcementHandler = messagingHttp.NewAnnouncementHandler(
		m.announcementService,
		app.Logger,
	)

	m.templateHandler = messagingHttp.NewTemplateHandler(
		m.templateService,
		app.Logger,
	)

	// Create router
	router := messagingHttp.NewRouter(
		m.conversationHandler,
		m.announcementHandler,
		m.templateHandler,
		app.Logger,
	)

	// Register routes with auth middleware
	// The messaging router expects a RouterGroup with auth middleware applied
	apiGroup := app.Router.Group("")
	apiGroup.Use(authMw.RequireAuth())
	apiGroup.Use(sharedMiddleware.TenantContextMiddleware())
	router.RegisterRoutes(apiGroup)

	app.Logger.Info("Messaging routes registered successfully")
	app.Logger.Info("  - /api/v1/conversations")
	app.Logger.Info("  - /api/v1/announcements")
	app.Logger.Info("  - /api/v1/message-templates")

	return nil
}

// GetConversationService returns the conversation service for use by other modules
func (m *MessagingModule) GetConversationService() *messagingServices.ConversationService {
	return m.conversationService
}

// GetAnnouncementService returns the announcement service for use by other modules
func (m *MessagingModule) GetAnnouncementService() *messagingServices.AnnouncementService {
	return m.announcementService
}

// GetTemplateService returns the template service for use by other modules
func (m *MessagingModule) GetTemplateService() *messagingServices.TemplateService {
	return m.templateService
}

// GetConversationRepository returns the conversation repository
func (m *MessagingModule) GetConversationRepository() messagingDomain.ConversationRepository {
	return m.conversationRepo
}

// GetMessageRepository returns the message repository
func (m *MessagingModule) GetMessageRepository() messagingDomain.MessageRepository {
	return m.messageRepo
}

// GetAnnouncementRepository returns the announcement repository
func (m *MessagingModule) GetAnnouncementRepository() messagingDomain.AnnouncementRepository {
	return m.announcementRepo
}

// GetTemplateRepository returns the template repository
func (m *MessagingModule) GetTemplateRepository() messagingDomain.TemplateRepository {
	return m.templateRepo
}

// RegisterEventHandlers registers event handlers for the messaging module
// This should be called after all modules are initialized to ensure dependencies are available
func (m *MessagingModule) RegisterEventHandlers(
	app *bootstrap.Application,
	emailService notificationInterfaces.EmailService,
	smsService notificationInterfaces.SMSService,
	userRepo sharedRepos.UserRepository,
	leaseRepo rentalDomain.LeaseRepository,
	frontendBaseURL string,
) error {
	app.Logger.Info("Registering messaging event handlers...")

	// Get event bus
	eventBus := app.GetEventBus()
	if eventBus == nil {
		app.Logger.Warn("Event bus not available, skipping announcement delivery handler registration")
		return nil
	}

	// Create the notification adapter with email and SMS support
	notificationAdapter := messagingNotifications.NewEmailNotificationAdapter(
		emailService,
		userRepo,
		newLeaseRenterReaderAdapter(leaseRepo),
		app.Logger,
		frontendBaseURL,
	)

	// Add SMS service if available
	if smsService != nil {
		notificationAdapter = notificationAdapter.WithSMSService(smsService)
		app.Logger.Info("SMS service configured for announcements")
	} else {
		app.Logger.Warn("SMS service not available, SMS notifications will be skipped")
	}

	// Create a simple realtime adapter (for now, we'll use NoOp since WebSocket is handled elsewhere)
	realtimeAdapter := &messagingEvents.NoOpRealtimeAdapter{}

	// Register announcement delivery handler
	if err := messagingEvents.RegisterAnnouncementDeliveryHandler(
		eventBus,
		m.announcementRepo,
		notificationAdapter,
		realtimeAdapter,
		app.Logger,
		app.InboxStore,
	); err != nil {
		return fmt.Errorf("failed to register announcement delivery handler: %w", err)
	}

	app.Logger.Info("Messaging event handlers registered successfully")
	app.Logger.Info("  - AnnouncementDeliveryHandler: messaging.announcement.published")

	return nil
}

// parseDurationEnv returns the duration from the named env var, or 0 (use default)
// when unset/invalid.
func parseDurationEnv(name string) time.Duration {
	if v := os.Getenv(name); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			return d
		}
	}
	return 0
}
