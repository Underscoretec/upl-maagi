package handlers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"

	fileServices "maagi/internal/modules/files/application/services"
	fileDomain "maagi/internal/modules/files/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/presentation"
)

// UploadDocument uploads a document for an owner (multipart file upload)
// @Summary Upload owner document
// @Description Upload a document file for an owner (identity card, title deed, bank statement, etc.)
// @Tags Owner Documents
// @Accept multipart/form-data
// @Produce json
// @Param id path string true "Owner ID"
// @Param file formData file true "Document file"
// @Param document_type formData string true "Document type (identity_card, passport, title_deed, etc.)"
// @Param title formData string false "Document title"
// @Success 201 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /owners/{id}/documents [post]
func (h *OwnerHandler) UploadDocument(c *gin.Context) {
	ownerID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner ID", err)
		return
	}

	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}
	userIDParsed, err := presentation.ParseIDFromContext(userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", err)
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

	// Parse multipart form
	documentType := c.PostForm("document_type")
	if documentType == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "document_type is required", nil)
		return
	}
	title := c.PostForm("title")
	if title == "" {
		title = documentType // Default title to document type
	}

	fileHeader, err := c.FormFile("file")
	if err != nil {
		// Fallback: try "document" field name
		fileHeader, err = c.FormFile("document")
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "File is required (use 'file' or 'document' field)", err)
			return
		}
	}

	file, err := fileHeader.Open()
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to read uploaded file", err)
		return
	}
	defer file.Close()

	// Upload to centralized Files Module (stores in S3 + creates storage.files record)
	if h.fileService == nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "File service not configured", nil)
		return
	}

	resp, uploadErr := h.fileService.UploadFile(c.Request.Context(), fileServices.UploadFileRequest{
		FileName:     fileHeader.Filename,
		Content:      file,
		ContentType:  fileHeader.Header.Get("Content-Type"),
		FileSize:     fileHeader.Size,
		Category:     fileDomain.FileCategoryOwnerDocument,
		EntityType:   "owner",
		EntityID:     &ownerID,
		UploadedBy:   userIDParsed,
		TenantID:     tenantIDParsed,
		ProcessImage: false,
		Metadata: domain.JSONMap{
			"document_type": documentType,
			"title":         title,
		},
	})
	if uploadErr != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to upload file", uploadErr)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Document uploaded successfully", gin.H{
		"id":            resp.File.ID.String(),
		"file_name":     resp.File.FileName,
		"document_type": documentType,
		"title":         title,
		"file_size":     resp.File.FileSize,
		"mime_type":     resp.File.ContentType,
		"storage_url":   resp.File.StorageURL,
		"owner_id":      ownerID.String(),
	})
}

// ListDocuments retrieves documents for an owner
// @Summary List owner documents
// @Description Get all documents for an owner, optionally filtered by type
// @Tags Owner Documents
// @Produce json
// @Param id path string true "Owner ID"
// @Param document_type query string false "Filter by document type"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /owners/{id}/documents [get]
func (h *OwnerHandler) ListDocuments(c *gin.Context) {
	ownerID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner ID", err)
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

	if h.pilotPool == nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Database not configured", nil)
		return
	}

	type docRow struct {
		ID           string    `json:"id"`
		DocumentType string    `json:"document_type"`
		Title        string    `json:"title"`
		FileName     string    `json:"file_name"`
		FileSize     int64     `json:"file_size"`
		MimeType     string    `json:"mime_type"`
		Source       string    `json:"source"`
		CreatedAt    time.Time `json:"created_at"`
	}

	// Base union over uploaded files + generated documents. Placeholders $1..$6 are
	// fixed; the optional document_type filter takes $7 when present, and the page
	// query appends LIMIT/OFFSET after that. UUID comparisons cast the text args to
	// ::uuid so pgx's text-encoded params bind against the uuid columns.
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
			WHERE f.entity_type = 'owner'
			  AND f.entity_id = $1::uuid
			  AND f.tenant_id = $2::uuid

			UNION ALL

			-- Generated documents linked to the owner's leases/properties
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
			WHERE d.tenant_id = $3::uuid
			  AND d.status != 'deleted'
			  AND d.pdf_path IS NOT NULL AND d.pdf_path != ''
			  AND (
				-- Directly linked to owner
				d.related_entity = $4
				-- Or linked to a lease on owner's property
				OR d.related_entity IN (
				  SELECT CONCAT('lease:', l.id::text)
				  FROM rental.leases l
				  JOIN property.properties p ON p.id = l.property_id
				  WHERE p.owner_id = $5::uuid
				)
			  )
		) sub
		WHERE 1=1%s`

	ownerEntityRef := fmt.Sprintf("owner:%s", ownerID.String())
	args := []interface{}{
		ownerID.String(), tenantIDParsed.String(), tenantIDParsed.String(),
		ownerEntityRef, ownerID.String(),
	}

	extraWhere := ""
	if documentType != "" {
		args = append(args, documentType)
		extraWhere = fmt.Sprintf(" AND sub.document_type = $%d", len(args))
	}

	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM (%s) counted", fmt.Sprintf(unionSQL, extraWhere))
	pageSQL := fmt.Sprintf("%s ORDER BY sub.created_at DESC LIMIT $%d OFFSET $%d",
		fmt.Sprintf(unionSQL, extraWhere), len(args)+1, len(args)+2)
	pageArgs := append(append([]interface{}{}, args...), pp.PageSize, pp.Offset())

	var total int64
	documents := []docRow{}

	// Tenant-scoped pgx tx so RLS on files/documents/leases/properties sees the
	// current tenant (belt-and-suspenders with the explicit tenant_id filters).
	txErr := database.RunInTenantTx(c.Request.Context(), h.pilotPool, tenantIDParsed.String(), database.RoleAppUser,
		func(txCtx context.Context, tx pgx.Tx) error {
			if err := tx.QueryRow(txCtx, countSQL, args...).Scan(&total); err != nil {
				return fmt.Errorf("count documents: %w", err)
			}

			rows, err := tx.Query(txCtx, pageSQL, pageArgs...)
			if err != nil {
				return fmt.Errorf("query documents: %w", err)
			}
			defer rows.Close()

			for rows.Next() {
				var d docRow
				if err := rows.Scan(&d.ID, &d.DocumentType, &d.Title, &d.FileName,
					&d.FileSize, &d.MimeType, &d.Source, &d.CreatedAt); err != nil {
					return fmt.Errorf("scan document row: %w", err)
				}
				documents = append(documents, d)
			}
			return rows.Err()
		})
	if txErr != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve documents", txErr)
		return
	}

	presentation.SendPaginatedResponse(c, "Documents retrieved successfully", documents, total, pp.Page, pp.PageSize)
}

// SendInvitation sends a portal invitation to an existing owner
func (h *OwnerHandler) SendInvitation(c *gin.Context) {
	ownerID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner ID", err)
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
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	err = h.ownerService.SendOwnerInvitation(c.Request.Context(), ownerID, userIDParsed, tenantIDParsed)
	if err != nil {
		// Check if it's a validation error (e.g., owner already has access)
		if validationErr, ok := err.(*domain.ValidationError); ok {
			presentation.SendErrorResponse(c, http.StatusBadRequest, validationErr.Error(), nil)
			return
		}
		// A rule of the invitation service (for example an invitation is already
		// pending) is the caller's to resolve, not a server fault.
		var bizErr *domain.BusinessLogicError
		if errors.As(err, &bizErr) {
			status := http.StatusBadRequest
			if bizErr.Code == "invitation_already_exists" {
				status = http.StatusConflict
			}
			presentation.SendErrorResponseWithCode(c, status, bizErr.Code, bizErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to send invitation", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Invitation sent successfully", nil)
}
