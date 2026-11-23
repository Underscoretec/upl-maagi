package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	documentsServices "maagi/internal/modules/documents/application/services"
	rentalServices "maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	rentalRepos "maagi/internal/modules/rental/infrastructure/repositories"
	"maagi/internal/shared/config"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// isURL checks if a string looks like a URL (http/https) rather than an S3 storage path.
func isURL(s string) bool {
	return strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://")
}

// RenterPortalHandler handles the /api/v1/rental/renters/me/* endpoints.
// It follows the same /me pattern as the Owner Portal: the authenticated user's
// JWT is used to look up the linked RenterProfile, and all data is scoped to
// that renter's identity.
type RenterPortalHandler struct {
	service        *rentalServices.RenterPortalService
	renterRepo     rentalDomain.RenterProfileRepository
	storageService domain.FileStorageService // Optional: for presigned URLs

	// statementService backs GET /renters/me/account-statement (Renter Account
	// Statement, build-order step 2). Optional — nil when not wired.
	statementService *rentalServices.RenterAccountStatementService

	// documentService backs GET /renters/me/account-statement/preview — the
	// no-persist HTML preview of the Renter Account Statement. Optional —
	// nil when not wired.
	documentService *documentsServices.DocumentGenerationService
}

// SetAccountStatementService wires the computed Renter Account Statement
// service (docs/proposals/agency/renter-statements-and-document-culture.md
// §4/§6, build order step 2) onto the renter-portal self-service endpoint.
func (h *RenterPortalHandler) SetAccountStatementService(svc *rentalServices.RenterAccountStatementService) {
	h.statementService = svc
}

// SetDocumentService wires the DocumentGenerationService used to render the
// no-persist HTML preview of the Renter Account Statement
// (GET /renters/me/account-statement/preview).
func (h *RenterPortalHandler) SetDocumentService(svc *documentsServices.DocumentGenerationService) {
	h.documentService = svc
}

// SetStorageService sets the file storage service for generating presigned download URLs.
func (h *RenterPortalHandler) SetStorageService(svc domain.FileStorageService) {
	h.storageService = svc
}

// SetArrearsResolver wires the billing-mode-routed arrears resolver onto the
// service (IF-7). The bootstrap layer builds it with the cross-module invoice
// reader so this package stays free of a financial import.
func (h *RenterPortalHandler) SetArrearsResolver(r *rentalServices.LeaseArrearsResolver) {
	h.service.SetArrearsResolver(r)
}

// SetFeatureFlags wires the feature-flag snapshot gating the outstanding re-point.
func (h *RenterPortalHandler) SetFeatureFlags(flags *config.FeatureFlags) {
	h.service.SetFeatureFlags(flags)
}

// SetInvoiceFiguresReader wires the per-lease invoice figures reader so the
// account summary's money fields re-point onto the invoice ledger for
// invoice-mode leases (IF-11 G2).
func (h *RenterPortalHandler) SetInvoiceFiguresReader(r rentalServices.LeaseInvoiceFiguresReader) {
	h.service.SetInvoiceFiguresReader(r)
}

// SetInvoicePaymentsReader wires the invoice-native renter payment-history reader
// so an all-invoice renter's payment history lists their invoices (IF-11 G2b).
func (h *RenterPortalHandler) SetInvoicePaymentsReader(r rentalServices.RenterInvoicePaymentsReader) {
	h.service.SetInvoicePaymentsReader(r)
}

// SetInvoiceDashboardReader wires the invoice-native dashboard payment-cards
// reader so an all-invoice renter's dashboard shows next/recent payments (IF-11 G2c).
func (h *RenterPortalHandler) SetInvoiceDashboardReader(r rentalServices.RenterInvoiceDashboardReader) {
	h.service.SetInvoiceDashboardReader(r)
}

// NewRenterPortalHandler creates a new RenterPortalHandler.
func NewRenterPortalHandler(
	renterRepo rentalDomain.RenterProfileRepository,
	pool *pgxpool.Pool,
) *RenterPortalHandler {
	portalRepo := rentalRepos.NewRenterPortalRepository(pool)
	// Logger is optional — use a no-op wrapper when not injected.
	// The service will still work; errors are propagated to the handler.
	svc := rentalServices.NewRenterPortalService(portalRepo, renterRepo, &noopLogger{})
	return &RenterPortalHandler{
		service:    svc,
		renterRepo: renterRepo,
	}
}

// noopLogger is a minimal domain.Logger implementation used when no real logger
// is available at construction time.
type noopLogger struct{}

func (n *noopLogger) Debug(msg string, fields ...domain.Field)  {}
func (n *noopLogger) Info(msg string, fields ...domain.Field)   {}
func (n *noopLogger) Warn(msg string, fields ...domain.Field)   {}
func (n *noopLogger) Error(msg string, fields ...domain.Field)  {}
func (n *noopLogger) Fatal(msg string, fields ...domain.Field)  {}
func (n *noopLogger) With(fields ...domain.Field) domain.Logger { return n }

// getRenterIDFromUserContext resolves the authenticated user's renter profile.
// Returns (renterID, tenantID, error).  There is NO user_id == renter_id
// fallback — if no profile is linked the caller receives a 404.
func (h *RenterPortalHandler) getRenterIDFromUserContext(c *gin.Context) (domain.ID, domain.ID, error) {
	tenantID, err := getTenantIDFromContext(c)
	if err != nil {
		return domain.ID{}, domain.ID{}, fmt.Errorf("tenant context missing: %w", err)
	}

	userID, err := getUserIDFromContext(c)
	if err != nil {
		return domain.ID{}, domain.ID{}, fmt.Errorf("user not authenticated: %w", err)
	}

	profile, err := h.renterRepo.GetByUserID(c.Request.Context(), userID, tenantID)
	if err != nil {
		return domain.ID{}, domain.ID{}, fmt.Errorf("renter profile not linked to user account (user_id=%s, tenant_id=%s): %w", userID, tenantID, err)
	}
	if profile == nil {
		return domain.ID{}, domain.ID{}, fmt.Errorf("no renter profile found for user_id=%s, tenant_id=%s", userID, tenantID)
	}

	return profile.ID, tenantID, nil
}

// parseIntQuery parses an integer query parameter with a default value.
// Duplicated from the owner module since they are in different packages.
func parseIntQuery(c *gin.Context, key string, defaultValue int) int {
	valStr := c.Query(key)
	if valStr == "" {
		return defaultValue
	}
	val, err := strconv.Atoi(valStr)
	if err != nil || val < 0 {
		return defaultValue
	}
	return val
}

// parsePageSize reads page size from query params, preferring "page_size" over legacy "limit"
func parsePageSize(c *gin.Context, defaultValue int) int {
	for _, key := range []string{"page_size", "limit"} {
		if v := c.Query(key); v != "" {
			if n, err := strconv.Atoi(v); err == nil && n > 0 {
				if n > 100 {
					return 100
				}
				return n
			}
		}
	}
	return defaultValue
}

// ─── GET /rental/renters/me ──────────────────────────────────────────────────

// GetMyProfile returns the renter's own profile.
// GET /api/v1/rental/renters/me
func (h *RenterPortalHandler) GetMyProfile(c *gin.Context) {
	tenantID, err := getTenantIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant context missing", nil)
		return
	}

	userID, err := getUserIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	profile, err := h.renterRepo.GetByUserID(c.Request.Context(), userID, tenantID)
	if err != nil || profile == nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "No renter account linked to this user", nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Renter profile retrieved successfully", profile)
}

// ─── GET /rental/renters/me/home ─────────────────────────────────────────────

// GetMyHome returns aggregated dashboard data for the renter portal landing page.
// GET /api/v1/rental/renters/me/home
func (h *RenterPortalHandler) GetMyHome(c *gin.Context) {
	renterID, tenantID, err := h.getRenterIDFromUserContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "No renter account linked to this user", nil)
		return
	}

	data, err := h.service.GetRenterDashboard(c.Request.Context(), renterID, tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve dashboard data", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Home dashboard retrieved successfully", data)
}

// ─── GET /rental/renters/me/leases ───────────────────────────────────────────

// GetMyLeases returns the renter's paginated lease list.
// GET /api/v1/rental/renters/me/leases
// Query params: ?status=active (default), ?page=1, ?limit=20
func (h *RenterPortalHandler) GetMyLeases(c *gin.Context) {
	renterID, tenantID, err := h.getRenterIDFromUserContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "No renter account linked to this user", nil)
		return
	}

	filters := rentalRepos.LeaseFilters{
		Status: c.DefaultQuery("status", "active"),
		Page:   parseIntQuery(c, "page", 1),
		Limit:  parsePageSize(c, 20),
	}

	result, err := h.service.GetRenterLeases(c.Request.Context(), renterID, tenantID, filters)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve leases", err)
		return
	}

	presentation.SendPaginatedResponse(c, "Leases retrieved successfully", result.Leases, result.Total, result.Page, result.Limit)
}

// ─── GET /rental/renters/me/payments ─────────────────────────────────────────

// GetMyPayments returns the renter's paginated payment history.
// GET /api/v1/rental/renters/me/payments
// Query params: ?year=2026, ?lease_id=..., ?status=paid|pending|overdue, ?page=1, ?limit=20
func (h *RenterPortalHandler) GetMyPayments(c *gin.Context) {
	renterID, tenantID, err := h.getRenterIDFromUserContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "No renter account linked to this user", nil)
		return
	}

	filters := rentalRepos.PaymentFilters{
		Year:   parseIntQuery(c, "year", 0),
		Status: c.Query("status"),
		Page:   parseIntQuery(c, "page", 1),
		Limit:  parsePageSize(c, 20),
	}

	if leaseIDStr := c.Query("lease_id"); leaseIDStr != "" {
		if lid, parseErr := domain.ParseID(leaseIDStr); parseErr == nil {
			filters.LeaseID = &lid
		}
	}

	result, err := h.service.GetRenterPayments(c.Request.Context(), renterID, tenantID, filters)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve payments", err)
		return
	}

	presentation.SendPaginatedResponse(c, "Payments retrieved successfully", result.Payments, result.Total, result.Page, result.Limit)
}

// ─── GET /rental/renters/me/messages ─────────────────────────────────────────

// GetMyMessages returns the renter's paginated messages with the agency.
// GET /api/v1/rental/renters/me/messages
// Query params: ?page=1, ?limit=20, ?unread=true
func (h *RenterPortalHandler) GetMyMessages(c *gin.Context) {
	_, tenantID, err := h.getRenterIDFromUserContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "No renter account linked to this user", nil)
		return
	}

	// Messages are keyed by the user's own ID (the sender/recipient), not the renter profile ID.
	userID, err := getUserIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	filters := rentalRepos.MessageFilters{
		Unread: c.Query("unread") == "true",
		Page:   parseIntQuery(c, "page", 1),
		Limit:  parsePageSize(c, 20),
	}

	result, err := h.service.GetRenterMessages(c.Request.Context(), userID, tenantID, filters)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve messages", err)
		return
	}

	presentation.SendPaginatedResponse(c, "Messages retrieved successfully", result.Messages, result.Total, result.Page, result.Limit)
}

// ─── GET /rental/renters/me/documents ────────────────────────────────────────

// GetMyDocuments returns the renter's paginated documents (invoices, receipts, lease agreements).
// GET /api/v1/rental/renters/me/documents
// Query params: ?lease_id=..., ?type=invoice|receipt|lease_agreement, ?page=1, ?limit=20
func (h *RenterPortalHandler) GetMyDocuments(c *gin.Context) {
	renterID, tenantID, err := h.getRenterIDFromUserContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "No renter account linked to this user", nil)
		return
	}

	filters := rentalRepos.DocumentFilters{
		DocumentType: c.Query("type"),
		Page:         parseIntQuery(c, "page", 1),
		Limit:        parsePageSize(c, 20),
	}

	if leaseIDStr := c.Query("lease_id"); leaseIDStr != "" {
		if lid, parseErr := domain.ParseID(leaseIDStr); parseErr == nil {
			filters.LeaseID = &lid
		}
	}

	result, err := h.service.GetRenterDocuments(c.Request.Context(), renterID, tenantID, filters)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve documents", err)
		return
	}

	presentation.SendPaginatedResponse(c, "Documents retrieved successfully", result.Documents, result.Total, result.Page, result.Limit)
}

// ─── GET /rental/renters/me/documents/:id/download ───────────────────────────

// DownloadDocument returns a download URL for a specific document.
// GET /api/v1/rental/renters/me/documents/:id/download
// Query params: ?type=invoice|receipt|lease_agreement (required)
func (h *RenterPortalHandler) DownloadDocument(c *gin.Context) {
	renterID, tenantID, err := h.getRenterIDFromUserContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "No renter account linked to this user", nil)
		return
	}

	documentID := c.Param("id")
	if documentID == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Document ID is required", nil)
		return
	}

	documentType := c.Query("type")
	if documentType == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Document type query parameter is required", nil)
		return
	}

	storagePath, err := h.service.GetDocumentDownloadURL(c.Request.Context(), renterID, tenantID, documentID, documentType)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "Document not found or not available for download", err)
		return
	}

	// If we have a storage service and the path looks like an S3 key (not already a URL),
	// generate a pre-signed download URL.
	downloadURL := storagePath
	if h.storageService != nil && storagePath != "" && !isURL(storagePath) {
		if presigned, presignErr := h.storageService.GeneratePresignedURL(c.Request.Context(), storagePath, 3600); presignErr == nil {
			downloadURL = presigned
		}
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Download URL retrieved successfully", gin.H{
		"download_url": downloadURL,
	})
}

// ─── POST /rental/renters/me/messages ────────────────────────────────────────

// sendMessageBody defines the JSON body for sending a message.
type sendMessageBody struct {
	Topic       string `json:"topic" binding:"required"`
	MessageText string `json:"message_text" binding:"required"`
	PropertyID  string `json:"property_id"`
}

// SendMyMessage sends a message from the renter to the agency.
// POST /api/v1/rental/renters/me/messages
func (h *RenterPortalHandler) SendMyMessage(c *gin.Context) {
	_, tenantID, err := h.getRenterIDFromUserContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "No renter account linked to this user", nil)
		return
	}

	userID, err := getUserIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	var req sendMessageBody
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	var propertyID *domain.ID
	if req.PropertyID != "" {
		if pid, parseErr := domain.ParseID(req.PropertyID); parseErr == nil {
			propertyID = &pid
		}
	}

	messageID, err := h.service.SendMessage(c.Request.Context(), userID, tenantID, req.Topic, req.MessageText, propertyID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to send message", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Message sent successfully", gin.H{
		"message_id": messageID,
	})
}
