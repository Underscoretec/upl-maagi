package routes

import (
	"github.com/gin-gonic/gin"

	"maagi/internal/modules/auth/interfaces/http/middleware"
	"maagi/internal/modules/sales/presentation/handlers"
	"maagi/internal/shared/presentation"
	sharedMiddleware "maagi/internal/shared/presentation/middleware"
)

// salesActionSunset is the Sunset advertised on the deprecated action-verb POSTs
// (API simplification item 6); after this date the legacy verbs may be removed.
const salesActionSunset = "Mon, 15 Mar 2027 00:00:00 GMT"

// salesActionDeprecated builds the shared Deprecated middleware for a legacy
// action-verb POST whose canonical successor is PATCH successorPath {action}.
func salesActionDeprecated(successorPath, action string) gin.HandlerFunc {
	return presentation.Deprecated(presentation.DeprecationInfo{
		Successor: successorPath,
		Sunset:    salesActionSunset,
		Message:   `Use PATCH ` + successorPath + ` with {"action":"` + action + `"}.`,
	})
}

// SetupSalesRoutes sets up all sales-related routes.
func SetupSalesRoutes(
	r *gin.Engine,
	listingHandler *handlers.SalesListingHandler,
	viewingHandler *handlers.SalesViewingHandler,
	offerHandler *handlers.SalesOfferHandler,
	authMiddleware *middleware.AuthMiddleware,
) {
	authAPI := r.Group("/api/v1")
	authAPI.Use(authMiddleware.RequireAuth())
	authAPI.Use(sharedMiddleware.TenantContextMiddleware())
	authAPI.Use(sharedMiddleware.DataAccessMiddleware())

	// Sales Listing CRUD and lifecycle
	listings := authAPI.Group("/sales/listings")
	{
		listings.POST("", listingHandler.CreateListing)
		listings.GET("", listingHandler.ListListings)
		listings.GET("/:id", listingHandler.GetListing)
		// Canonical: partial update + lifecycle transitions via {"action":...}.
		listings.PATCH("/:id", listingHandler.PatchListing)
		// Deprecated action-verb POSTs (item 6) — successor PATCH /sales/listings/:id.
		listings.POST("/:id/publish", salesActionDeprecated("/api/v1/sales/listings/:id", "publish"), listingHandler.PublishListing)
		listings.POST("/:id/pause", salesActionDeprecated("/api/v1/sales/listings/:id", "pause"), listingHandler.PauseListing)
		listings.POST("/:id/withdraw", salesActionDeprecated("/api/v1/sales/listings/:id", "withdraw"), listingHandler.WithdrawListing)
		listings.POST("/:id/sold", salesActionDeprecated("/api/v1/sales/listings/:id", "sold"), listingHandler.MarkSold)

		// Listing-scoped viewings and offers
		listings.GET("/:id/viewings", viewingHandler.ListByListing)
		listings.GET("/:id/offers", offerHandler.ListByListing)
	}

	// Sales Viewings CRUD and lifecycle
	viewings := authAPI.Group("/sales/viewings")
	{
		viewings.POST("", viewingHandler.ScheduleViewing)
		viewings.GET("/:id", viewingHandler.GetViewing)
		// Canonical: lifecycle transitions via PATCH {"action":...}.
		viewings.PATCH("/:id", viewingHandler.PatchViewing)
		// Deprecated action-verb POSTs (item 6) — successor PATCH /sales/viewings/:id.
		viewings.POST("/:id/confirm", salesActionDeprecated("/api/v1/sales/viewings/:id", "confirm"), viewingHandler.ConfirmViewing)
		viewings.POST("/:id/complete", salesActionDeprecated("/api/v1/sales/viewings/:id", "complete"), viewingHandler.CompleteViewing)
		viewings.POST("/:id/cancel", salesActionDeprecated("/api/v1/sales/viewings/:id", "cancel"), viewingHandler.CancelViewing)
		viewings.POST("/:id/no-show", salesActionDeprecated("/api/v1/sales/viewings/:id", "no_show"), viewingHandler.MarkNoShow)
	}

	// Sales Offers CRUD and lifecycle
	offers := authAPI.Group("/sales/offers")
	{
		offers.POST("", offerHandler.SubmitOffer)
		offers.GET("/:id", offerHandler.GetOffer)
		// Canonical: lifecycle transitions via PATCH {"action":...}.
		offers.PATCH("/:id", offerHandler.PatchOffer)
		// Deprecated action-verb POSTs (item 6) — successor PATCH /sales/offers/:id.
		offers.POST("/:id/accept", salesActionDeprecated("/api/v1/sales/offers/:id", "accept"), offerHandler.AcceptOffer)
		offers.POST("/:id/reject", salesActionDeprecated("/api/v1/sales/offers/:id", "reject"), offerHandler.RejectOffer)
		offers.POST("/:id/counter", salesActionDeprecated("/api/v1/sales/offers/:id", "counter"), offerHandler.CounterOffer)
		offers.POST("/:id/withdraw", salesActionDeprecated("/api/v1/sales/offers/:id", "withdraw"), offerHandler.WithdrawOffer)
	}

	// Cross-module scoped routes
	authAPI.GET("/engagements/:id/sales/listings", listingHandler.ListByEngagement)
	authAPI.GET("/engagements/:id/sales/viewings", viewingHandler.ListByEngagement)
	authAPI.GET("/engagements/:id/sales/offers", offerHandler.ListByEngagement)
	authAPI.GET("/properties/:id/sales/listings", listingHandler.ListByProperty)
}
