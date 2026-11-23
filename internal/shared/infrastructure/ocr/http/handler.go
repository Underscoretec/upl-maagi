// Package http provides the REST HTTP handlers for the shared OCR service.
// Phase 10 deliverable — see §9bis.4 for the API contract.
//
// Endpoints:
//
//	POST   /api/v1/ocr/jobs              Submit a file for async extraction
//	GET    /api/v1/ocr/jobs/:id          Get job status + result
//	POST   /api/v1/ocr/extract           Synchronous extraction (small files)
//	GET    /api/v1/ocr/cache             Check cached result by file_id + type
//
// All endpoints require authentication (AuthMiddleware). No c.JSON() calls —
// all responses go through presentation.SendSuccessResponse / SendErrorResponse.
package http

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/ocr"
	"maagi/internal/shared/presentation"
)

// Handler handles the OCR API endpoints.
type Handler struct {
	service ocr.OCRService
	logger  domain.Logger
	enabled bool
}

// NewHandler creates a Handler.
// Pass enabled=false to have every endpoint return 404 feature_disabled.
func NewHandler(service ocr.OCRService, logger domain.Logger, enabled bool) *Handler {
	return &Handler{service: service, logger: logger, enabled: enabled}
}

// checkEnabled returns false and writes a 404 response when OCR is disabled.
func (h *Handler) checkEnabled(c *gin.Context) bool {
	if !h.enabled {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "feature_disabled",
			"message": "OCR is not enabled for this tenant",
		})
		return false
	}
	return true
}

// ---- request / response DTOs ------------------------------------------------

type submitJobRequest struct {
	FileID       string            `json:"file_id" binding:"required"`
	DocumentType string            `json:"document_type" binding:"required"`
	Language     string            `json:"language"`
	Metadata     map[string]string `json:"metadata"`
}

type extractSyncRequest struct {
	FileID       string            `json:"file_id" binding:"required"`
	DocumentType string            `json:"document_type" binding:"required"`
	Language     string            `json:"language"`
	Metadata     map[string]string `json:"metadata"`
}

type jobResponse struct {
	ID         string      `json:"id"`
	Status     string      `json:"status"`
	Progress   int         `json:"progress"`
	Provider   string      `json:"provider"`
	LatencyMS  int         `json:"latency_ms"`
	Result     interface{} `json:"result,omitempty"`
	Error      string      `json:"error,omitempty"`
	CreatedAt  string      `json:"created_at"`
	FinishedAt string      `json:"finished_at,omitempty"`
}

// ---- helpers ----------------------------------------------------------------

func tenantIDFromContext(c *gin.Context) (domain.ID, bool) {
	raw, exists := c.Get("tenant_id")
	if !exists {
		return domain.ID{}, false
	}
	switch v := raw.(type) {
	case domain.ID:
		return v, true
	case string:
		id, err := domain.ParseID(v)
		if err != nil {
			return domain.ID{}, false
		}
		return id, true
	}
	return domain.ID{}, false
}

func userIDFromContext(c *gin.Context) domain.ID {
	raw, exists := c.Get("user_id")
	if !exists {
		return domain.NewID() // fallback; should not happen after AuthMiddleware
	}
	switch v := raw.(type) {
	case domain.ID:
		return v
	case string:
		id, _ := domain.ParseID(v)
		return id
	}
	return domain.NewID()
}

func jobToResponse(j *ocr.OCRJob) jobResponse {
	resp := jobResponse{
		ID:        j.ID.String(),
		Status:    string(j.Status),
		Progress:  j.Progress,
		Provider:  j.Provider,
		LatencyMS: j.LatencyMS,
		Error:     j.Error,
		CreatedAt: j.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"),
	}
	if j.FinishedAt != nil {
		resp.FinishedAt = j.FinishedAt.UTC().Format("2006-01-02T15:04:05Z")
	}
	if j.Result != nil {
		resp.Result = j.Result
	}
	return resp
}

// ---- handlers ---------------------------------------------------------------

// SubmitJob handles POST /api/v1/ocr/jobs.
//
// @Summary      Submit a file for OCR extraction
// @Description  Enqueues an async OCR job. Returns a job ID immediately. Poll GET /ocr/jobs/:id for status.
// @Tags         OCR
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      submitJobRequest  true  "Job parameters"
// @Success      202   {object}  presentation.SuccessResponse
// @Failure      400   {object}  presentation.APIErrorResponse
// @Failure      401   {object}  presentation.APIErrorResponse
// @Failure      500   {object}  presentation.APIErrorResponse
// @Router       /api/v1/ocr/jobs [post]
func (h *Handler) SubmitJob(c *gin.Context) {
	if !h.checkEnabled(c) {
		return
	}
	tenantID, ok := tenantIDFromContext(c)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant context missing", nil)
		return
	}

	var req submitJobRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	fileID, err := domain.ParseID(req.FileID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid file_id", err)
		return
	}

	// POST /ocr/jobs is always asynchronous (202). Synchronous extraction is a
	// separate, explicit endpoint — POST /ocr/extract — so callers pick the mode
	// by path rather than by branching on the response status code.
	submitReq := ocr.SubmitRequest{
		TenantID:     tenantID,
		FileID:       fileID,
		DocumentType: ocr.DocumentType(req.DocumentType),
		Language:     req.Language,
		Metadata:     req.Metadata,
		CreatedBy:    userIDFromContext(c),
	}

	job, err := h.service.Submit(c.Request.Context(), submitReq)
	if err != nil {
		h.logger.Error("ocr: job submission failed: " + err.Error())
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to submit OCR job", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusAccepted, "OCR job submitted", jobToResponse(job))
}

// GetJob handles GET /api/v1/ocr/jobs/:id.
//
// @Summary      Get OCR job status
// @Description  Returns the current status and result (when complete) of an OCR job.
// @Tags         OCR
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "Job ID"
// @Success      200  {object}  presentation.SuccessResponse
// @Failure      400  {object}  presentation.APIErrorResponse
// @Failure      401  {object}  presentation.APIErrorResponse
// @Failure      404  {object}  presentation.APIErrorResponse
// @Failure      500  {object}  presentation.APIErrorResponse
// @Router       /api/v1/ocr/jobs/{id} [get]
func (h *Handler) GetJob(c *gin.Context) {
	if !h.checkEnabled(c) {
		return
	}
	_, ok := tenantIDFromContext(c)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant context missing", nil)
		return
	}

	jobID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid job ID", err)
		return
	}

	job, err := h.service.GetJob(c.Request.Context(), jobID)
	if err != nil {
		if domErr, ok := err.(*domain.DomainError); ok && domErr.Type == "ocr_job_not_found" {
			presentation.SendErrorResponse(c, http.StatusNotFound, "OCR job not found", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve OCR job", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "OCR job retrieved", jobToResponse(job))
}

// ExtractSync handles POST /api/v1/ocr/extract.
//
// @Summary      Synchronous OCR extraction
// @Description  Blocks until extraction is complete (max 10 s). Use for small files only.
// @Tags         OCR
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      extractSyncRequest  true  "Extraction parameters"
// @Success      200   {object}  presentation.SuccessResponse
// @Failure      400   {object}  presentation.APIErrorResponse
// @Failure      401   {object}  presentation.APIErrorResponse
// @Failure      500   {object}  presentation.APIErrorResponse
// @Router       /api/v1/ocr/extract [post]
func (h *Handler) ExtractSync(c *gin.Context) {
	if !h.checkEnabled(c) {
		return
	}
	tenantID, ok := tenantIDFromContext(c)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant context missing", nil)
		return
	}

	var req extractSyncRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	fileID, err := domain.ParseID(req.FileID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid file_id", err)
		return
	}

	submitReq := ocr.SubmitRequest{
		TenantID:     tenantID,
		FileID:       fileID,
		DocumentType: ocr.DocumentType(req.DocumentType),
		Language:     req.Language,
		Metadata:     req.Metadata,
		Sync:         true,
		CreatedBy:    userIDFromContext(c),
	}

	result, err := h.service.ExtractSync(c.Request.Context(), submitReq)
	if err != nil {
		h.logger.Error("ocr: sync extraction failed: " + err.Error())
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "OCR extraction failed", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Extraction complete", result)
}

// LookupCache handles GET /api/v1/ocr/cache?file_id=X&type=receipt.
//
// @Summary      Check OCR cache
// @Description  Returns a cached OCR result if the file was previously extracted.
// @Tags         OCR
// @Produce      json
// @Security     BearerAuth
// @Param        file_id  query     string  true  "File ID"
// @Param        type     query     string  true  "Document type"
// @Success      200      {object}  presentation.SuccessResponse
// @Failure      400      {object}  presentation.APIErrorResponse
// @Failure      401      {object}  presentation.APIErrorResponse
// @Failure      404      {object}  presentation.APIErrorResponse
// @Router       /api/v1/ocr/cache [get]
func (h *Handler) LookupCache(c *gin.Context) {
	if !h.checkEnabled(c) {
		return
	}
	_, ok := tenantIDFromContext(c)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant context missing", nil)
		return
	}

	fileIDStr := c.Query("file_id")
	docTypeStr := c.Query("type")
	if fileIDStr == "" || docTypeStr == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "file_id and type query parameters are required", nil)
		return
	}

	fileID, err := domain.ParseID(fileIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid file_id", err)
		return
	}

	result, hit, err := h.service.LookupCached(c.Request.Context(), fileID, ocr.DocumentType(docTypeStr))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Cache lookup failed", err)
		return
	}
	if !hit {
		presentation.SendErrorResponse(c, http.StatusNotFound, "No cached result for this file", nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Cached result found", result)
}
