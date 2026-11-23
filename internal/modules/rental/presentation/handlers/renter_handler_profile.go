package handlers

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/jackc/pgx/v5"

	"maagi/internal/modules/rental/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/presentation"
)

// SetEmploymentInfo updates employment information
// @Summary Set employment info
// @Description Update tenant employment information
// @Tags Renter Profiles
// @Accept json
// @Produce json
// @Param id path string true "Renter Profile ID"
// @Param employment body services.SetEmploymentInfoRequest true "Employment information"
// @Success 200 {object} services.RenterProfileResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /renters/{id}/employment [put]
func (h *RenterProfileHandler) SetEmploymentInfo(c *gin.Context) {
	profileID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid renter profile ID", err)
		return
	}

	var req services.SetEmploymentInfoRequest
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Get user context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	userIDParsed, err := presentation.ParseIDFromContext(userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", err)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	response, err := h.renterProfileService.SetEmploymentInfo(c.Request.Context(), profileID, req, tenantIDParsed, userIDParsed)
	if err != nil {
		statusCode := http.StatusInternalServerError
		message := "Failed to set employment info"

		if err == services.ErrRenterProfileNotFound {
			statusCode = http.StatusNotFound
			message = "Renter profile not found"
		}

		presentation.SendErrorResponse(c, statusCode, message, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// SetFinancialInfo updates financial information
// @Summary Set financial info
// @Description Update tenant financial information
// @Tags Renter Profiles
// @Accept json
// @Produce json
// @Param id path string true "Renter Profile ID"
// @Param financial body services.SetFinancialInfoRequest true "Financial information"
// @Success 200 {object} services.RenterProfileResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /renters/{id}/financial [put]
func (h *RenterProfileHandler) SetFinancialInfo(c *gin.Context) {
	profileID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid renter profile ID", err)
		return
	}

	var req services.SetFinancialInfoRequest
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Get user context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	userIDParsed, err := presentation.ParseIDFromContext(userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	response, err := h.renterProfileService.SetFinancialInfo(c.Request.Context(), profileID, req, tenantIDParsed, userIDParsed)
	if err != nil {
		statusCode := http.StatusInternalServerError
		message := "Failed to set financial info"

		if err == services.ErrRenterProfileNotFound {
			statusCode = http.StatusNotFound
			message = "Renter profile not found"
		}

		presentation.SendErrorResponse(c, statusCode, message, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// AddRentalHistory adds a rental history entry
// @Summary Add rental history
// @Description Add a rental history entry to renter profile
// @Tags Renter Profiles
// @Accept json
// @Produce json
// @Param id path string true "Renter Profile ID"
// @Param history body services.AddRentalHistoryRequest true "Rental history entry"
// @Success 200 {object} services.RenterProfileResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /renters/{id}/rental-history [post]
func (h *RenterProfileHandler) AddRentalHistory(c *gin.Context) {
	profileID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid renter profile ID", err)
		return
	}

	var req services.AddRentalHistoryRequest
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Get user context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	userIDParsed, err := presentation.ParseIDFromContext(userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	response, err := h.renterProfileService.AddRentalHistory(c.Request.Context(), profileID, req, tenantIDParsed, userIDParsed)
	if err != nil {
		statusCode := http.StatusInternalServerError
		message := "Failed to add rental history"

		if err == services.ErrRenterProfileNotFound {
			statusCode = http.StatusNotFound
			message = "Renter profile not found"
		}

		presentation.SendErrorResponse(c, statusCode, message, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// AddReference adds a character reference
// @Summary Add reference
// @Description Add a character reference to renter profile
// @Tags Renter Profiles
// @Accept json
// @Produce json
// @Param id path string true "Renter Profile ID"
// @Param reference body services.AddReferenceRequest true "Reference information"
// @Success 200 {object} services.RenterProfileResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /renters/{id}/references [post]
func (h *RenterProfileHandler) AddReference(c *gin.Context) {
	profileID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid renter profile ID", err)
		return
	}

	var req services.AddReferenceRequest
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Get user context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	userIDParsed, err := presentation.ParseIDFromContext(userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", err)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	response, err := h.renterProfileService.AddReference(c.Request.Context(), profileID, req, tenantIDParsed, userIDParsed)
	if err != nil {
		statusCode := http.StatusInternalServerError
		message := "Failed to add reference"

		if err == services.ErrRenterProfileNotFound {
			statusCode = http.StatusNotFound
			message = "Renter profile not found"
		}

		presentation.SendErrorResponse(c, statusCode, message, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// UploadDocument uploads a document for the renter profile
// @Summary Upload document
// @Description Upload a document for renter profile verification
// @Tags Renter Profiles
// @Accept json
// @Produce json
// @Param id path string true "Renter Profile ID"
// @Param document body services.UploadDocumentRequest true "Document information"
// @Success 200 {object} services.RenterProfileResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /renters/{id}/documents [post]
func (h *RenterProfileHandler) UploadDocument(c *gin.Context) {
	profileID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid renter profile ID", err)
		return
	}

	var req services.UploadDocumentRequest
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Get user context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	userIDParsed, err := presentation.ParseIDFromContext(userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", err)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	response, err := h.renterProfileService.UploadDocument(c.Request.Context(), profileID, req, tenantIDParsed, userIDParsed)
	if err != nil {
		statusCode := http.StatusInternalServerError
		message := "Failed to upload document"

		if err == services.ErrRenterProfileNotFound {
			statusCode = http.StatusNotFound
			message = "Renter profile not found"
		}

		presentation.SendErrorResponse(c, statusCode, message, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// ListDocuments retrieves documents for a renter (agency-side).
// Queries the centralized Files and Documents modules.
// @Summary List renter documents
// @Description Get all documents for a renter — uploaded files and generated documents (invoices, receipts, lease agreements)
// @Tags Renter Management
// @Produce json
// @Param id path string true "Renter ID"
// @Param document_type query string false "Filter by document type"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /renters/{id}/documents [get]
func (h *RenterProfileHandler) ListDocuments(c *gin.Context) {
	renterID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid renter ID", err)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}
	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	documentType := c.Query("document_type")

	var pp presentation.PaginationParams
	_ = c.ShouldBindQuery(&pp)
	pp.Defaults()

	if h.pool == nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Database not configured", nil)
		return
	}

	type docRow struct {
		ID           string    `json:"id" db:"id"`
		DocumentType string    `json:"document_type" db:"document_type"`
		Title        string    `json:"title" db:"title"`
		FileName     string    `json:"file_name" db:"file_name"`
		FileSize     int64     `json:"file_size" db:"file_size"`
		MimeType     string    `json:"mime_type" db:"mime_type"`
		Source       string    `json:"source" db:"source"`
		CreatedAt    time.Time `json:"created_at" db:"created_at"`
	}

	var extraWhere string
	var extraArgs []interface{}
	if documentType != "" {
		extraWhere = " AND sub.document_type = ?"
		extraArgs = append(extraArgs, documentType)
	}

	renterEntityRef := fmt.Sprintf("renter:%s", renterID.String())

	unionSQL := `
		SELECT * FROM (
			-- Uploaded files (via Files Module)
			SELECT
				f.id::text AS id,
				COALESCE(f.metadata->>'document_type', f.file_category::text, 'other') AS document_type,
				COALESCE(f.metadata->>'title', f.original_name, f.file_name) AS title,
				f.file_name,
				f.file_size,
				f.content_type AS mime_type,
				'upload' AS source,
				f.created_at
			FROM storage.files f
			WHERE f.entity_type = 'renter'
			  AND f.entity_id = ?
			  AND f.tenant_id = ?

			UNION ALL

			-- Generated documents linked to renter's leases
			SELECT
				d.id::text,
				d.document_type,
				COALESCE(d.document_number, d.title),
				COALESCE(d.document_number, d.title),
				0,
				'application/pdf',
				'generated',
				d.created_at
			FROM documents.documents d
			WHERE d.tenant_id = ?
			  AND d.status != 'deleted'
			  AND d.pdf_path IS NOT NULL AND d.pdf_path != ''
			  AND (
				d.related_entity = ?
				OR d.related_entity IN (
				  SELECT CONCAT('lease:', l.id::text)
				  FROM rental.leases l
				  WHERE l.renter_id = ?
				)
				OR d.related_entity IN (
				  SELECT CONCAT('payment:', rp.id::text)
				  FROM rental.rent_payments rp
				  JOIN rental.leases l ON l.id = rp.lease_id
				  WHERE l.renter_id = ?
				)
			  )
		) sub
		WHERE 1=1 %s`

	baseArgs := []interface{}{renterID.String(), tenantIDParsed.String(), tenantIDParsed.String(), renterEntityRef, renterID.String(), renterID.String()}
	allArgs := append(baseArgs, extraArgs...)

	countSQL := rebindPositional(fmt.Sprintf("SELECT COUNT(*) FROM (%s) counted", fmt.Sprintf(unionSQL, extraWhere)))
	pageSQL := rebindPositional(fmt.Sprintf("%s ORDER BY sub.created_at DESC LIMIT ? OFFSET ?", fmt.Sprintf(unionSQL, extraWhere)))
	pageArgs := append(append([]interface{}{}, allArgs...), pp.PageSize, pp.Offset())

	var total int64
	var documents []docRow
	if err := database.RunInTenantTx(c.Request.Context(), h.pool, tenantIDParsed.String(), "", func(ctx context.Context, tx pgx.Tx) error {
		if e := tx.QueryRow(ctx, countSQL, allArgs...).Scan(&total); e != nil {
			return e
		}
		rows, e := tx.Query(ctx, pageSQL, pageArgs...)
		if e != nil {
			return e
		}
		defer rows.Close()
		documents, e = pgx.CollectRows(rows, pgx.RowToStructByName[docRow])
		return e
	}); err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve documents", err)
		return
	}

	if documents == nil {
		documents = []docRow{}
	}

	presentation.SendPaginatedResponse(c, "Documents retrieved successfully", documents, total, pp.Page, pp.PageSize)
}

// SetRentalPreferences updates rental preferences
// @Summary Set rental preferences
// @Description Update tenant rental preferences
// @Tags Renter Profiles
// @Accept json
// @Produce json
// @Param id path string true "Renter Profile ID"
// @Param preferences body services.SetRentalPreferencesRequest true "Rental preferences"
// @Success 200 {object} services.RenterProfileResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /renters/{id}/preferences [put]
func (h *RenterProfileHandler) SetRentalPreferences(c *gin.Context) {
	profileID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid renter profile ID", err)
		return
	}

	var req services.SetRentalPreferencesRequest
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Get user context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	userIDParsed, err := presentation.ParseIDFromContext(userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", err)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	response, err := h.renterProfileService.SetRentalPreferences(c.Request.Context(), profileID, req, tenantIDParsed, userIDParsed)
	if err != nil {
		statusCode := http.StatusInternalServerError
		message := "Failed to set rental preferences"

		if err == services.ErrRenterProfileNotFound {
			statusCode = http.StatusNotFound
			message = "Renter profile not found"
		}

		presentation.SendErrorResponse(c, statusCode, message, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}
