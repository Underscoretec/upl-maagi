package http

import (
	"maagi/internal/modules/auth/interfaces/http/handlers"
	"maagi/internal/modules/auth/interfaces/http/middleware"

	"github.com/gin-gonic/gin"
)

func SetupAuthRoutes(r *gin.Engine, authHandler *handlers.AuthHandler, magicLinkHandler *handlers.MagicLinkHandler, passkeyHandler *handlers.PasskeyHandler, tenantSwitchingHandler *handlers.TenantSwitchingHandler, discoveryHandler *handlers.DiscoveryHandler, otpHandler *handlers.OTPHandler, passwordResetHandler *handlers.PasswordResetHandler, authMiddleware *middleware.AuthMiddleware, auditMiddleware gin.HandlerFunc) {
	r.Use(authMiddleware.CORS())

	api := r.Group("/api/v1")

	// Apply audit middleware to auth routes
	auth := api.Group("/auth")
	auth.Use(auditMiddleware)
	{
		// Authentication method discovery (public, for unified auth UX)
		auth.POST("/discover", discoveryHandler.DiscoverAuthMethods)

		auth.POST("/login", authHandler.Login)
		auth.POST("/register", authHandler.Register)
		auth.POST("/refresh", authHandler.RefreshToken)
		auth.POST("/logout", authHandler.Logout)
		auth.POST("/activate", authHandler.ActivateUser)
		auth.POST("/resend-activation", authHandler.ResendActivationCode)

		// Password reset (forgot password flow)
		auth.POST("/forgot-password", passwordResetHandler.ForgotPassword)
		auth.GET("/reset-password/validate", passwordResetHandler.ValidateResetToken)
		auth.POST("/reset-password", passwordResetHandler.ResetPassword)

		// Magic link authentication (passwordless)
		auth.POST("/magic-link/request", magicLinkHandler.RequestMagicLink)
		auth.POST("/magic-link/verify", magicLinkHandler.VerifyMagicLink)
		auth.POST("/magic-link/complete-signup", magicLinkHandler.CompleteSignup)
		auth.GET("/wizard-status/:correlation_id", magicLinkHandler.GetWizardStatus)               // Polling fallback for async signup
		auth.GET("/wizard-status/:correlation_id/stream", magicLinkHandler.StreamWizardStatus) // SSE stream for real-time updates

		// OTP/SMS authentication (passwordless - unified auth UX)
		otp := auth.Group("/otp")
		{
			otp.POST("/send", otpHandler.SendOTP)
			otp.POST("/verify", otpHandler.VerifyOTP)
			otp.POST("/resend", otpHandler.ResendOTP)
		}

		// Passkey/WebAuthn authentication (passwordless)
		passkey := auth.Group("/passkey")
		{
			// Public endpoints for registration and login flows (invitation-based)
			passkey.POST("/register/begin", passkeyHandler.BeginRegistration)
			passkey.POST("/register/finish", passkeyHandler.FinishRegistration)
			passkey.POST("/login/begin", passkeyHandler.BeginLogin)
			passkey.POST("/login/finish", passkeyHandler.FinishLogin)

			// Protected endpoints for authenticated users
			passkeyProtected := passkey.Group("")
			passkeyProtected.Use(authMiddleware.RequireAuth())
			{
				// Authenticated passkey registration (add passkey to existing account)
				passkeyProtected.POST("/register/authenticated/begin", passkeyHandler.BeginAuthenticatedRegistration)
				passkeyProtected.POST("/register/authenticated/finish", passkeyHandler.FinishAuthenticatedRegistration)

				// Credential management
				passkeyProtected.GET("/credentials", passkeyHandler.GetCredentials)
				passkeyProtected.DELETE("/credentials/:id", passkeyHandler.DeleteCredential)
				passkeyProtected.PUT("/credentials/:id", passkeyHandler.RenameCredential)
			}
		}

		// Protected tenant switching endpoints
		authProtected := auth.Group("")
		authProtected.Use(authMiddleware.RequireAuth())
		{
			authProtected.POST("/switch-tenant", tenantSwitchingHandler.SwitchTenant)
			authProtected.GET("/available-tenants", tenantSwitchingHandler.GetAvailableTenants)
		}
	}

	protected := api.Group("")
	protected.Use(authMiddleware.RequireAuth())
	protected.Use(auditMiddleware) // Also apply audit middleware to protected routes
	{
		users := protected.Group("/users")
		{
			users.GET("/profile", authHandler.GetProfile)
			users.PUT("/profile", authHandler.UpdateProfile)
		}
	}
}