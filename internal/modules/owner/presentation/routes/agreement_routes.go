package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/owner/application/services"
	"maagi/internal/modules/owner/infrastructure/repositories"
	"maagi/internal/modules/owner/presentation/handlers"
	"maagi/internal/shared/presentation/middleware"
)

// SetupAgreementRoutes sets up all agreement-related routes. Both the agreement
// and owner repositories are now pgx-backed (pilotPool) — no GORM handle needed.
func SetupAgreementRoutes(r *gin.Engine, pilotPool *pgxpool.Pool) {
	// Initialize repositories
	infrastructureAgreementRepo := repositories.NewAgreementRepository(pilotPool)
	domainOwnerRepo := repositories.NewOwnerRepository(pilotPool)

	// Initialize services
	agreementService := services.NewAgreementService(infrastructureAgreementRepo, domainOwnerRepo)

	// Initialize handlers
	agreementHandler := handlers.NewAgreementHandler(agreementService)

	// Apply authentication middleware to all agreement routes
	api := r.Group("/api/v1")
	api.Use(middleware.AuthMiddleware())
	api.Use(middleware.TenantContextMiddleware())

	// Management Agreement routes
	agreements := api.Group("/agreements")
	{
		// Basic CRUD operations
		agreements.POST("", agreementHandler.CreateAgreement)
		agreements.GET("", agreementHandler.ListAgreements)
		agreements.GET("/:id", agreementHandler.GetAgreement)
		agreements.PUT("/:id", agreementHandler.UpdateAgreement)
		agreements.PATCH("/:id", agreementHandler.PatchAgreement) // canonical: partial update + lifecycle actions
		agreements.DELETE("/:id", agreementHandler.DeleteAgreement)

		// Agreement lifecycle operations (API item 6): deprecated action-verb POSTs —
		// use PATCH /agreements/:id { "action": "submit|sign_owner|sign_agency|terminate" }.
		agreements.POST("/:id/submit", ownerActionDeprecated("/api/v1/agreements/:id", "submit"), agreementHandler.SubmitAgreementForSignature)
		agreements.POST("/:id/sign/owner", ownerActionDeprecated("/api/v1/agreements/:id", "sign_owner"), agreementHandler.SignAgreementByOwner)
		agreements.POST("/:id/sign/agency", ownerActionDeprecated("/api/v1/agreements/:id", "sign_agency"), agreementHandler.SignAgreementByAgency)
		agreements.POST("/:id/terminate", ownerActionDeprecated("/api/v1/agreements/:id", "terminate"), agreementHandler.TerminateAgreement)

		// Utility operations
		agreements.GET("/:id/calculate-fee", agreementHandler.CalculateManagementFee)
		agreements.GET("/expiring", agreementHandler.GetExpiringAgreements)
	}

	// Owner-specific agreement routes. Param MUST be ":id" to match the
	// /owners/:id/* routes registered by SetupOwnerRoutes — gin rejects two
	// different wildcard names on the same prefix (this mismatch is why
	// SetupAgreementRoutes had never been wired). Handler reads c.Param("id").
	owners := api.Group("/owners")
	{
		owners.GET("/:id/agreements", agreementHandler.GetAgreementsByOwner)
	}
}
