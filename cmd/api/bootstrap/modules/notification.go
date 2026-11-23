package modules

import (
	"context"
	"fmt"
	"os"
	"strings"

	"maagi/cmd/api/bootstrap"
	authServices "maagi/internal/modules/auth/application/services"
	notificationInterfaces "maagi/internal/modules/notifications/application/interfaces"
	notificationServices "maagi/internal/modules/notifications/application/services"
	notificationDomain "maagi/internal/modules/notifications/domain"
	notificationEmail "maagi/internal/modules/notifications/infrastructure/email"
	notificationRepos "maagi/internal/modules/notifications/infrastructure/repositories"
	notificationSMS "maagi/internal/modules/notifications/infrastructure/sms"
	notificationWhatsApp "maagi/internal/modules/notifications/infrastructure/whatsapp"
	notificationHandlers "maagi/internal/modules/notifications/presentation/handlers"
	notificationRoutes "maagi/internal/modules/notifications/presentation/routes"
	reportingServices "maagi/internal/modules/reporting/application/services"
	"maagi/internal/shared/domain"
)

// NotificationModule handles notification management initialization
// Following the Hybrid Modular Bootstrapping pattern (Alternative 1+)
//
// Responsibilities:
// - Initialize notification repositories (notification, preferences)
// - Create notification services (email, SMS, push, template)
// - Create core notification service for multi-channel delivery
// - Register HTTP routes for notification endpoints
type NotificationModule struct {
	// Repositories
	notificationRepo notificationDomain.NotificationRepository
	preferencesRepo  notificationDomain.NotificationPreferencesRepository

	// Infrastructure services
	emailService    notificationInterfaces.EmailService
	smsService      notificationInterfaces.SMSService
	whatsAppService notificationInterfaces.WhatsAppService
	pushService     notificationInterfaces.PushService
	templateService notificationInterfaces.TemplateService

	// Application service
	notificationService *notificationServices.NotificationService

	// Handlers (created during RegisterRoutes)
	notificationHandler *notificationHandlers.NotificationHandler
	preferencesHandler  *notificationHandlers.NotificationPreferencesHandler
}

// NewNotificationModule creates a new notification module
func NewNotificationModule() *NotificationModule {
	return &NotificationModule{}
}

// Name returns the module name for logging
func (m *NotificationModule) Name() string {
	return "Notification"
}

// Startup initializes the notification module with all dependencies
//
// Initialization flow:
// 1. Create repositories (notification, preferences)
// 2. Initialize infrastructure services (email, SMS, push, template)
// 3. Create notification service with multi-channel support
// 4. Register services in ServiceRegistry
//
// NOTE: Routes are deferred to helper method (needs auth service)
func (m *NotificationModule) Startup(ctx context.Context, app *bootstrap.Application) error {
	app.Logger.Info("Starting Notification module...")

	// === Phase 1: Initialize Repositories ===
	app.Logger.Info("Initializing notification repositories...")

	m.notificationRepo = notificationRepos.NewNotificationRepository(app.PilotPgxPool)
	m.preferencesRepo = notificationRepos.NewNotificationPreferencesRepository(app.PilotPgxPool)

	// Register repositories
	app.RepositoryRegistry.MustRegister("notification.notification", m.notificationRepo)
	app.RepositoryRegistry.MustRegister("notification.preferences", m.preferencesRepo)

	app.Logger.Info("Notification repositories registered successfully")

	// === Phase 2: Initialize Infrastructure Services ===
	app.Logger.Info("Initializing notification infrastructure services...")

	// Email service configuration from environment variables
	smtpPort := fmt.Sprintf("%d", app.Config.Email.Port)
	if smtpPort == "0" {
		smtpPort = "1025" // Default to Mailhog port for local development
	}

	emailConfig := notificationEmail.EmailConfig{
		SMTPHost:     app.Config.Email.Host,
		SMTPPort:     smtpPort,
		SMTPUsername: app.Config.Email.Username,
		SMTPPassword: app.Config.Email.Password,
		FromEmail:    app.Config.Email.From,
		FromName:     "MAAGI Real Estate",
	}

	// Log SMTP configuration (without password) for debugging
	app.Logger.Info("Email service configuration",
		domain.Field{Key: "smtp_host", Value: emailConfig.SMTPHost},
		domain.Field{Key: "smtp_port", Value: emailConfig.SMTPPort},
		domain.Field{Key: "smtp_username", Value: emailConfig.SMTPUsername},
		domain.Field{Key: "from_email", Value: emailConfig.FromEmail})

	m.emailService = notificationEmail.NewEmailService(emailConfig, app.Logger)

	// Load email templates from embedded HTML files (preferred).
	// Falls back to legacy hardcoded templates if embedded loading fails.
	if err := m.emailService.LoadEmbeddedTemplates(); err != nil {
		app.Logger.Warn("Failed to load embedded email templates, falling back to legacy defaults",
			domain.Field{Key: "error", Value: err.Error()})
		if fallbackErr := m.emailService.LoadDefaultTemplates(); fallbackErr != nil {
			return fmt.Errorf("failed to load email templates (both embedded and legacy): %w", fallbackErr)
		}
		app.Logger.Info("Email service initialized with legacy default templates (fallback)")
	} else {
		app.Logger.Info("Email service initialized with embedded templates")
	}

	// SMS: one platform-wide provider, from the environment. SMS_PROVIDER=mock
	// delivers to the mail catcher (MailHog on dev); unset = not configured
	// (sending fails loudly); real providers plug in as they are implemented.
	mailCatcher := app.Config.Email.Host + ":" + smtpPort
	smsConfig := notificationSMS.SMSConfig{
		Provider:        notificationSMS.SMSProvider(strings.TrimSpace(os.Getenv("SMS_PROVIDER"))),
		FromNumber:      os.Getenv("SMS_FROM"),
		APIKey:          os.Getenv("SMS_API_KEY"),
		APISecret:       os.Getenv("SMS_API_SECRET"),
		BaseURL:         os.Getenv("SMS_BASE_URL"),
		DefaultDialCode: os.Getenv("SMS_DEFAULT_DIAL_CODE"),
		MockSMTPAddr:    mailCatcher,
	}
	m.smsService = notificationSMS.NewSMSService(smsConfig, app.Logger)
	app.Logger.Info("SMS service initialized", domain.Field{Key: "provider", Value: string(smsConfig.Provider)})

	// WhatsApp: one platform-wide provider (WHATSAPP_PROVIDER), same pattern.
	m.whatsAppService = notificationWhatsApp.NewService(notificationWhatsApp.Config{
		Provider:     notificationWhatsApp.Provider(strings.TrimSpace(os.Getenv("WHATSAPP_PROVIDER"))),
		FromNumber:   os.Getenv("WHATSAPP_FROM"),
		MockSMTPAddr: mailCatcher,
	}, app.Logger)
	app.Logger.Info("WhatsApp service initialized", domain.Field{Key: "provider", Value: os.Getenv("WHATSAPP_PROVIDER")})

	// Push service and template service (not implemented yet)
	m.pushService = nil
	m.templateService = nil

	// === Phase 3: Initialize Notification Service ===
	app.Logger.Info("Initializing notification service...")

	notificationServiceConfig := notificationServices.NotificationServiceConfig{
		DefaultRetries:  3,
		BatchSize:       100,
		EnableRateLimit: false,
		RateLimit:       100,
	}

	m.notificationService = notificationServices.NewNotificationService(
		m.notificationRepo,
		m.preferencesRepo,
		m.emailService,
		m.smsService,
		m.pushService,
		m.templateService,
		notificationServiceConfig,
		app.Logger,
	)

	// Register services
	app.ServiceRegistry.MustRegister("notification.notificationService", m.notificationService)
	app.ServiceRegistry.MustRegister("notification.emailService", m.emailService)
	app.ServiceRegistry.MustRegister("notification.smsService", m.smsService)
	app.ServiceRegistry.MustRegister("notification.whatsAppService", m.whatsAppService)

	app.Logger.Info("Notification services registered successfully")

	// === Phase 3b: Wire Home/My Work's notification-count read-port ===
	// Reporting (priority 3) starts before Notification (priority 4), so its
	// KPI tracker is already registered here.
	if reportingModuleAny := app.ModuleRegistry.GetModule("Reporting"); reportingModuleAny != nil {
		if reportingModule, ok := reportingModuleAny.(*ReportingModule); ok {
			kpiTracker := reportingModule.GetKPITrackerService()
			if kpiTrackerTyped, ok := kpiTracker.(*reportingServices.KPITrackerService); ok {
				kpiTrackerTyped.SetNotificationCountReader(newNotificationCountAdapter(m.notificationRepo))
				app.Logger.Info("  - My Work wired with notification-count reader")
			}
		}
	}

	// === Phase 4: HTTP Routes (Deferred) ===
	// NOTE: Route registration deferred to helper method (needs auth services)

	// === Phase 5: Event Handlers (Placeholder) ===
	// NOTE: Notification module subscribes to various domain events:
	// - UserCreated -> send welcome email
	// - PropertyCreated -> notify interested parties
	// - PaymentReceived -> send confirmation
	// Event handler registration will be added in Phase 2.2

	app.Logger.Info("Notification module started successfully")
	app.Logger.Info(fmt.Sprintf("  - Repositories: 2 (notification, preferences)"))
	app.Logger.Info(fmt.Sprintf("  - Services: notificationService, emailService, smsService"))

	return nil
}

// RegisterRoutes sets up notification routes
// Following Pattern B: Creates handlers and passes them to route setup function
func (m *NotificationModule) RegisterRoutes(
	app *bootstrap.Application,
	authService *authServices.AuthService,
	authzService *authServices.AuthorizationService,
) error {
	app.Logger.Info("Registering notification HTTP routes...")

	// Create handlers (Pattern B: handlers created by module, not by route function)
	m.notificationHandler = notificationHandlers.NewNotificationHandler(
		m.notificationService,
		app.Logger,
	)

	m.preferencesHandler = notificationHandlers.NewNotificationPreferencesHandler(
		m.preferencesRepo,
		app.Logger,
	)

	// Register routes with handlers passed as parameters (eliminates service duplication)
	notificationRoutes.SetupNotificationRoutes(
		app.Router,
		m.notificationHandler,
		m.preferencesHandler,
		m.notificationService,
		m.emailService,
		m.smsService,
		authService,
		authzService,
	)

	smtpPort := fmt.Sprintf("%d", app.Config.Email.Port)
	if smtpPort == "0" {
		smtpPort = "1025"
	}
	notificationRoutes.SetupChannelStatusRoute(app.Router,
		notificationHandlers.NewChannelStatusHandler(app.Config.Email.Host, smtpPort, os.Getenv("SMS_PROVIDER"), os.Getenv("WHATSAPP_PROVIDER")),
		authService, authzService)

	app.Logger.Info("Notification routes registered successfully")
	return nil
}

// GetNotificationService returns the notification service for use by other modules
func (m *NotificationModule) GetNotificationService() *notificationServices.NotificationService {
	return m.notificationService
}

// GetEmailService returns the email service
func (m *NotificationModule) GetEmailService() notificationInterfaces.EmailService {
	return m.emailService
}

// GetSMSService returns the SMS service
func (m *NotificationModule) GetSMSService() notificationInterfaces.SMSService {
	return m.smsService
}

// GetNotificationRepository returns the notification repository
func (m *NotificationModule) GetNotificationRepository() notificationDomain.NotificationRepository {
	return m.notificationRepo
}

// GetPreferencesRepository returns the preferences repository
func (m *NotificationModule) GetPreferencesRepository() notificationDomain.NotificationPreferencesRepository {
	return m.preferencesRepo
}
