package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/maintenance/application/services"
	// "maagi/internal/modules/maintenance/infrastructure/adapters" // Temporarily unused
	"maagi/internal/modules/auth/interfaces/http/middleware"
	fileServices "maagi/internal/modules/files/application/services"
	"maagi/internal/modules/maintenance/infrastructure/repositories"
	"maagi/internal/modules/maintenance/presentation/handlers"
	"maagi/internal/shared/presentation"
	sharedMiddleware "maagi/internal/shared/presentation/middleware"
)

// maintenanceSearchSunset is the Sunset advertised on the deprecated
// POST /maintenance/*/search endpoints, superseded by the GET list endpoints
// (which already accept the same filters as query params) — API item 9.
const maintenanceSearchSunset = "Thu, 31 Dec 2026 00:00:00 GMT"

// maintenanceActionSunset is the Sunset advertised on the deprecated
// POST /maintenance/*/:id/{verb} action endpoints, superseded by
// PATCH /maintenance/*/:id with {"action": "<verb>", ...} — API item 6.
const maintenanceActionSunset = "Mon, 15 Mar 2027 00:00:00 GMT"

// maintenanceActionDeprecated builds the shared Deprecated middleware for a
// legacy POST /:id/<verb> action endpoint on the given resource, pointing
// clients at PATCH /:id with the equivalent action.
func maintenanceActionDeprecated(resourcePath, verb string) gin.HandlerFunc {
	successor := "/api/v1/maintenance/" + resourcePath
	return presentation.Deprecated(presentation.DeprecationInfo{
		Successor: successor,
		Sunset:    maintenanceActionSunset,
		Message:   `Use PATCH ` + successor + `/{id} with {"action":"` + verb + `", ...}.`,
	})
}

// SetupMaintenanceRoutes sets up all maintenance-related routes
func SetupMaintenanceRoutes(
	r *gin.Engine,
	pool *pgxpool.Pool,
	authMiddleware *middleware.AuthMiddleware,
	maintenanceRequestService *services.MaintenanceRequestService,
	workOrderService *services.WorkOrderService,
	contractorService *services.ContractorService,
	fileService *fileServices.FileService,
) {
	// Main services (request, workOrder, contractor) are now provided by the module bootstrap with event publisher

	// Initialize repositories for advanced services
	maintenanceRequestRepo := repositories.NewMaintenanceRequestRepository(pool)
	workOrderRepo := repositories.NewWorkOrderRepository(pool)
	contractorRepo := repositories.NewContractorRepository(pool)

	// Initialize advanced contractor services
	contractorSelectionService := services.NewContractorSelectionService(contractorRepo, workOrderRepo)
	contractorPerformanceService := services.NewContractorPerformanceService(contractorRepo, workOrderRepo)
	contractorOnboardingService := services.NewContractorOnboardingService(
		contractorRepo,
		contractorService,
		nil, // eventPublisher - can be added later
	)

	// Advanced work order services are temporarily disabled
	// TODO: Re-enable when services are implemented
	// workOrderLifecycleService := services.NewWorkOrderLifecycleService(...)
	// workOrderSchedulerService := services.NewWorkOrderSchedulerService(...)

	// Initialize preventive maintenance service
	preventiveMaintenanceService := services.NewPreventiveMaintenanceService(
		workOrderRepo,
		contractorRepo,
		nil, // eventPublisher - can be added later
	)

	// Initialize reporting service
	reportingService := services.NewReportingService(
		maintenanceRequestRepo,
		workOrderRepo,
		contractorRepo,
		nil, // eventPublisher - can be added later
	)

	// Initialize integration adapters
	// TODO: Temporarily disabled - causing runtime issues
	// propertyServiceAdapter := adapters.NewPropertyServiceAdapter("http://property-service:8080")
	// rentalServiceAdapter := adapters.NewRentalServiceAdapter("http://rental-service:8080")

	// propertyIntegrationService := services.NewPropertyIntegrationService(
	//	maintenanceRequestRepo,
	//	workOrderRepo,
	//	propertyServiceAdapter,
	//	nil, // eventPublisher - can be added later
	// )

	// rentalIntegrationService := services.NewRentalIntegrationService(
	//	maintenanceRequestRepo,
	//	workOrderRepo,
	//	rentalServiceAdapter,
	//	propertyServiceAdapter,
	//	nil, // eventPublisher - can be added later
	// )

	// Initialize handlers
	maintenanceRequestHandler := handlers.NewMaintenanceRequestHandler(maintenanceRequestService, fileService)
	workOrderHandler := handlers.NewWorkOrderHandler(workOrderService)
	preventiveMaintenanceHandler := handlers.NewPreventiveMaintenanceHandler(preventiveMaintenanceService)
	// TODO: Temporarily disabled - integration services not available
	// integrationHandler := handlers.NewIntegrationHandler(
	//	propertyIntegrationService,
	//	rentalIntegrationService,
	// )
	contractorHandler := handlers.NewContractorHandler(
		contractorService,
		contractorSelectionService,
		contractorPerformanceService,
		contractorOnboardingService,
	)
	reportingHandler := handlers.NewReportingHandler(reportingService)

	// Apply authentication and data access middleware to all maintenance routes
	api := r.Group("/api/v1")

	// Maintenance module routes with authentication and data access control
	maintenance := api.Group("/maintenance")
	maintenance.Use(authMiddleware.RequireAuth())
	maintenance.Use(sharedMiddleware.TenantContextMiddleware())
	maintenance.Use(sharedMiddleware.DataAccessMiddleware())

	// Maintenance request routes
	requests := maintenance.Group("/requests")
	{
		// CRUD operations
		requests.POST("", maintenanceRequestHandler.CreateMaintenanceRequest)
		requests.GET("", maintenanceRequestHandler.ListMaintenanceRequests)
		requests.GET("/:id", maintenanceRequestHandler.GetMaintenanceRequest)
		requests.PUT("/:id", maintenanceRequestHandler.UpdateMaintenanceRequest)
		// PATCH-with-action dispatcher (API item 6): "" → field update (same as
		// PUT above), or action=approve|reject|assign|complete|cancel. Supersedes
		// the individual POST /:id/{verb} endpoints below.
		requests.PATCH("/:id", maintenanceRequestHandler.PatchMaintenanceRequest)

		// Request lifecycle management — deprecated individual endpoints
		// (API item 6). Use PATCH /:id {"action":"<verb>"} instead.
		requests.POST("/:id/approve",
			maintenanceActionDeprecated("requests", "approve"),
			maintenanceRequestHandler.ApproveMaintenanceRequest)
		requests.POST("/:id/reject",
			maintenanceActionDeprecated("requests", "reject"),
			maintenanceRequestHandler.RejectMaintenanceRequest)
		requests.POST("/:id/assign",
			maintenanceActionDeprecated("requests", "assign"),
			maintenanceRequestHandler.AssignMaintenanceRequest)
		requests.POST("/:id/complete",
			maintenanceActionDeprecated("requests", "complete"),
			maintenanceRequestHandler.CompleteMaintenanceRequest)
		requests.POST("/:id/cancel",
			maintenanceActionDeprecated("requests", "cancel"),
			maintenanceRequestHandler.CancelMaintenanceRequest)

		// Unified transition endpoint (preferred - supports all status transitions)
		requests.POST("/:id/transition", maintenanceRequestHandler.TransitionMaintenanceRequest)
		requests.GET("/:id/transitions", maintenanceRequestHandler.GetAvailableTransitions)

		// Attachments
		requests.POST("/:id/attachments", maintenanceRequestHandler.AddAttachments)

		// Rating and feedback
		requests.POST("/:id/rating", maintenanceRequestHandler.SetSatisfactionRating)

		// Request queries
		requests.GET("/overdue", maintenanceRequestHandler.GetOverdueMaintenanceRequests)
		requests.GET("/emergency", maintenanceRequestHandler.GetEmergencyMaintenanceRequests)
		// Deprecated: GET /maintenance/requests already accepts the same filters as
		// query params (status, priority/urgency, propertyId, search, sort). API item 9.
		requests.POST("/search",
			presentation.Deprecated(presentation.DeprecationInfo{
				Successor: "/api/v1/maintenance/requests",
				Sunset:    maintenanceSearchSunset,
				Message:   "Use GET /api/v1/maintenance/requests with query params (e.g. ?status=open&priority=high&search=leak).",
			}),
			maintenanceRequestHandler.SearchMaintenanceRequests)
	}

	// Work order routes
	workOrders := maintenance.Group("/work-orders")
	{
		// CRUD operations
		workOrders.POST("", workOrderHandler.CreateWorkOrder)
		workOrders.GET("", workOrderHandler.ListWorkOrders)
		workOrders.GET("/:id", workOrderHandler.GetWorkOrder)
		workOrders.PUT("/:id", workOrderHandler.UpdateWorkOrder)
		// PATCH-with-action dispatcher (API item 6): "" → field update (same as
		// PUT above), or action=assign|schedule|start|complete|cancel|suspend|resume.
		// Supersedes the individual POST /:id/{verb} endpoints below.
		workOrders.PATCH("/:id", workOrderHandler.PatchWorkOrder)

		// Work order lifecycle management — deprecated individual endpoints
		// (API item 6). Use PATCH /:id {"action":"<verb>"} instead.
		workOrders.POST("/:id/assign",
			maintenanceActionDeprecated("work-orders", "assign"),
			workOrderHandler.AssignWorkOrder)
		workOrders.POST("/:id/schedule",
			maintenanceActionDeprecated("work-orders", "schedule"),
			workOrderHandler.ScheduleWorkOrder)
		workOrders.POST("/:id/start",
			maintenanceActionDeprecated("work-orders", "start"),
			workOrderHandler.StartWorkOrder)
		workOrders.POST("/:id/complete",
			maintenanceActionDeprecated("work-orders", "complete"),
			workOrderHandler.CompleteWorkOrder)
		workOrders.POST("/:id/cancel",
			maintenanceActionDeprecated("work-orders", "cancel"),
			workOrderHandler.CancelWorkOrder)

		// Budget management
		workOrders.POST("/:id/approve-budget", workOrderHandler.ApproveBudget)

		// Quality management
		workOrders.POST("/:id/rating", workOrderHandler.SetQualityRating)

		// Work order queries
		workOrders.GET("/overdue", workOrderHandler.GetOverdueWorkOrders)
		// Deprecated: use GET /maintenance/work-orders with query params. API item 9.
		workOrders.POST("/search",
			presentation.Deprecated(presentation.DeprecationInfo{
				Successor: "/api/v1/maintenance/work-orders",
				Sunset:    maintenanceSearchSunset,
				Message:   "Use GET /api/v1/maintenance/work-orders with query params.",
			}),
			workOrderHandler.SearchWorkOrders)

		// Advanced work order lifecycle management
		workOrders.POST("/:id/progress", workOrderHandler.UpdateWorkOrderProgress)
		workOrders.GET("/:id/timeline", workOrderHandler.GetWorkOrderTimeline)
		workOrders.POST("/:id/suspend",
			maintenanceActionDeprecated("work-orders", "suspend"),
			workOrderHandler.SuspendWorkOrder)
		workOrders.POST("/:id/resume",
			maintenanceActionDeprecated("work-orders", "resume"),
			workOrderHandler.ResumeWorkOrder)

		// Work order scheduling and optimization
		workOrders.POST("/auto-schedule", workOrderHandler.AutoScheduleWorkOrders)
		workOrders.POST("/recurring-template", workOrderHandler.CreateRecurringTemplate)
		workOrders.GET("/routes/optimize/:contractor_id", workOrderHandler.OptimizeRoutes)
		workOrders.POST("/batch", workOrderHandler.CreateWorkOrderBatch)
	}

	// Contractor routes
	contractors := maintenance.Group("/contractors")
	{
		// CRUD operations
		contractors.POST("", contractorHandler.CreateContractor)
		contractors.GET("", contractorHandler.ListContractors)
		contractors.GET("/:id", contractorHandler.GetContractor)
		contractors.PUT("/:id", contractorHandler.UpdateContractor)
		// PATCH-with-action dispatcher (API item 6): "" → field update (same as
		// PUT above), or action=activate|deactivate|suspend|blacklist. Supersedes
		// the individual POST /:id/{verb} endpoints below.
		contractors.PATCH("/:id", contractorHandler.PatchContractor)

		// Contractor status management — deprecated individual endpoints
		// (API item 6). Use PATCH /:id {"action":"<verb>"} instead.
		contractors.POST("/:id/activate",
			maintenanceActionDeprecated("contractors", "activate"),
			contractorHandler.ActivateContractor)
		contractors.POST("/:id/deactivate",
			maintenanceActionDeprecated("contractors", "deactivate"),
			contractorHandler.DeactivateContractor)
		contractors.POST("/:id/suspend",
			maintenanceActionDeprecated("contractors", "suspend"),
			contractorHandler.SuspendContractor)
		contractors.POST("/:id/blacklist",
			maintenanceActionDeprecated("contractors", "blacklist"),
			contractorHandler.BlacklistContractor)

		// Performance management
		contractors.POST("/:id/rating", contractorHandler.UpdateContractorRating)

		// Availability management
		contractors.PUT("/:id/availability", contractorHandler.UpdateAvailability)

		// Contractor queries
		// Deprecated: use GET /maintenance/contractors with query params. API item 9.
		contractors.POST("/search",
			presentation.Deprecated(presentation.DeprecationInfo{
				Successor: "/api/v1/maintenance/contractors",
				Sunset:    maintenanceSearchSunset,
				Message:   "Use GET /api/v1/maintenance/contractors with query params.",
			}),
			contractorHandler.SearchContractors)
		contractors.GET("/available", contractorHandler.FindAvailableContractors)
		contractors.GET("/emergency", contractorHandler.FindContractorsForEmergency)
		contractors.GET("/expiring-insurance", contractorHandler.GetContractorsWithExpiringInsurance)
		contractors.GET("/expiring-certifications", contractorHandler.GetContractorsWithExpiringCertifications)

		// Advanced contractor features
		contractors.POST("/find-best", contractorHandler.FindBestContractors)
		// TODO: Implement missing handler methods
		// contractors.GET("/:id/performance", contractorHandler.GetContractorPerformance)
		contractors.POST("/performance/report", contractorHandler.GeneratePerformanceReport)
		// contractors.GET("/alerts", contractorHandler.GetContractorAlerts)

		// Onboarding management
		// TODO: Implement missing handler methods
		// contractors.POST("/onboarding", contractorHandler.StartOnboarding)
		contractors.GET("/onboarding", contractorHandler.ListPendingOnboardings)
		contractors.GET("/onboarding/:id", contractorHandler.GetOnboardingStatus)
		contractors.POST("/onboarding/:id/advance", contractorHandler.AdvanceOnboardingStage)
		contractors.POST("/onboarding/:id/reject", contractorHandler.RejectOnboarding)
		// contractors.POST("/onboarding/:id/note", contractorHandler.AddOnboardingNote)
	}

	// Preventive maintenance routes
	preventive := maintenance.Group("/preventive")
	{
		// Preventive maintenance schedules
		schedules := preventive.Group("/schedules")
		{
			schedules.POST("", preventiveMaintenanceHandler.CreatePreventiveSchedule)
			schedules.GET("", preventiveMaintenanceHandler.GetPreventiveSchedules)
			schedules.GET("/:id", preventiveMaintenanceHandler.GetPreventiveSchedule)
			schedules.PUT("/:id", preventiveMaintenanceHandler.UpdatePreventiveSchedule)
			schedules.DELETE("/:id", preventiveMaintenanceHandler.DeletePreventiveSchedule)

			// Schedule execution and history - using :id to avoid route conflicts
			schedules.POST("/:id/execute", preventiveMaintenanceHandler.ExecutePreventiveMaintenance)
			schedules.GET("/:id/history", preventiveMaintenanceHandler.GetScheduleExecutionHistory)
			schedules.GET("/:id/effectiveness", preventiveMaintenanceHandler.AnalyzeMaintenanceEffectiveness)
		}

		// Preventive maintenance operations
		preventive.POST("/generate-work-orders", preventiveMaintenanceHandler.GeneratePreventiveWorkOrders)
		preventive.GET("/calendar", preventiveMaintenanceHandler.GetMaintenanceCalendar)
	}

	// Integration routes - TODO: Re-enable when integration services are fixed
	// integration := maintenance.Group("/integration")
	// {
	//	// Property integration
	//	properties := integration.Group("/properties")
	//	{
	//		properties.GET("/:property_id/insights", integrationHandler.GetPropertyMaintenanceInsights)
	//		properties.POST("/:property_id/requests", integrationHandler.CreateMaintenanceRequestFromProperty)
	//		properties.GET("/overview", integrationHandler.GetPropertiesMaintenanceOverview)
	//		properties.POST("/:property_id/validate-access", integrationHandler.ValidateMaintenanceAccess)
	//	}
	//
	//	// Rental/Tenant integration
	//	tenant := integration.Group("/tenant")
	//	{
	//		tenant.POST("/requests", integrationHandler.CreateMaintenanceRequestFromTenant)
	//		tenant.GET("/report", integrationHandler.GetTenantMaintenanceReport)
	//	}
	//
	//	// General integration endpoints
	//	integration.POST("/requests/:request_id/notify", integrationHandler.NotifyMaintenanceUpdate)
	//	integration.GET("/notifications", integrationHandler.GetMaintenanceNotifications)
	//	integration.GET("/status", integrationHandler.GetIntegrationStatus)
	// }

	// Reporting and Analytics routes
	reports := maintenance.Group("/reports")
	{
		// Report generation
		reports.POST("/generate", reportingHandler.GenerateMaintenanceReport)
		reports.GET("/history", reportingHandler.GetReportHistory)
		reports.POST("/:report_id/export", reportingHandler.ExportReport)
	}

	// Analytics routes
	analytics := maintenance.Group("/analytics")
	{
		analytics.GET("", reportingHandler.GetMaintenanceAnalytics)
		analytics.GET("/metrics", reportingHandler.GetMaintenanceMetrics)
		analytics.GET("/kpis", reportingHandler.GetMaintenanceKPIs)
	}

	// Dashboard routes
	maintenance.GET("/dashboard", reportingHandler.GetMaintenanceDashboard)
	maintenance.GET("/activity", reportingHandler.GetRecentActivity)
}
