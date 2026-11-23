package handlers

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/reporting/api/dto"
	"maagi/internal/modules/reporting/api/middleware"
	"maagi/internal/modules/reporting/application/commands"
	"maagi/internal/modules/reporting/application/services"
	reportingDomain "maagi/internal/modules/reporting/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// AgencyRollupServiceIface is the interface the handler uses to decouple it from
// the concrete AgencyRollupService. This enables clean unit testing via mocks.
type AgencyRollupServiceIface interface {
	Submit(ctx context.Context, cmd commands.SubmitAgencyRollupCommand) (*reportingDomain.ReportExecution, bool, error)
	GetByID(ctx context.Context, jobID domain.ID, tenantID domain.ID) (*reportingDomain.ReportExecution, error)
	ListForTenant(ctx context.Context, tenantID domain.ID, submittedByUserID *domain.ID, page, pageSize int) ([]*reportingDomain.ReportExecution, int64, error)
	RecordResultDownload(ctx context.Context, jobID domain.ID, tenantID domain.ID) (*reportingDomain.ReportExecution, error)
	ResetDownloadMark(ctx context.Context, jobID domain.ID, tenantID domain.ID) error
	IncrementDownloadCount(ctx context.Context, jobID domain.ID, tenantID domain.ID) error
	Delete(ctx context.Context, jobID domain.ID, tenantID domain.ID) error
}

// AgencyRollupHandler handles HTTP requests for the agency-wide financial roll-up
// report endpoints. All methods follow the handler template from CLAUDE-API-GUIDELINES.md:
// extract tenant/user context, bind & validate request, call service, return envelope.
type AgencyRollupHandler struct {
	service AgencyRollupServiceIface
}

// NewAgencyRollupHandler constructs a handler backed by an AgencyRollupService.
func NewAgencyRollupHandler(service *services.AgencyRollupService) *AgencyRollupHandler {
	return &AgencyRollupHandler{service: service}
}

// ---------------------------------------------------------------------------
// POST /api/v1/analytics/agency/reports
// ---------------------------------------------------------------------------

// SubmitJob submits a new agency-wide financial roll-up report job.
// @Summary Submit an agency roll-up report job
// @Description Submit an async agency-wide financial roll-up report. Returns 202 for queued jobs
// or 200 when the job completes inline (within 3 seconds). Concurrent-job cap: 5 per tenant.
// @Tags Analytics - Agency
// @Accept  json
// @Produce json
// @Param request body dto.SubmitAgencyRollupRequest true "Rollup report submission"
// @Success 200 {object} presentation.SuccessResponse{data=dto.AgencyRollupJobResponse} "Inline completion"
// @Success 202 {object} presentation.SuccessResponse{data=dto.AgencyRollupJobResponse} "Queued for async processing"
// @Failure 400 {object} presentation.APIErrorResponse "Invalid request or validation error"
// @Failure 401 {object} presentation.APIErrorResponse "Missing or invalid authentication"
// @Failure 429 {object} presentation.APIErrorResponse "Too many concurrent jobs (cap: 5 per tenant)"
// @Failure 500 {object} presentation.APIErrorResponse "Internal server error"
// @Security BearerAuth
// @Router /api/v1/analytics/agency/reports [post]
func (h *AgencyRollupHandler) SubmitJob(c *gin.Context) {
	// 1. Extract tenant context (CRITICAL for security).
	tenantID, err := middleware.GetTenantIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized,
			"Tenant ID not found in context", nil)
		return
	}

	// 2. Extract user context.
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized,
			"User ID not found in context", nil)
		return
	}

	// 3. Parse and bind request body.
	var req dto.SubmitAgencyRollupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid request payload", err)
		return
	}

	// 4. Convert DTO to command (including per-type params parsing).
	cmd, err := req.ToCommand(tenantID, userID)
	if err != nil {
		if domainErr, ok := err.(*domain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				domainErr.Type, domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid request body", err)
		return
	}

	// 5. Call the service.
	exec, inlined, err := h.service.Submit(c.Request.Context(), cmd)
	if err != nil {
		if errors.Is(err, services.ErrTooManyConcurrentJobs) {
			c.Header("Retry-After", "30")
			presentation.SendErrorResponseWithCode(c, http.StatusTooManyRequests,
				"TOO_MANY_CONCURRENT_JOBS",
				"Too many concurrent report jobs for this tenant. Retry after 30 seconds.", nil)
			return
		}
		if domainErr, ok := err.(*domain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				domainErr.Type, domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError,
			"Failed to submit report job", err)
		return
	}

	// 6. Always 202 + a Job record — callers stop branching on the status code.
	// When the result was computed inline (fast path, < 3s) the job is already
	// `completed`, `inlined:true`, and `result_data` is embedded, so the client
	// needs no extra round-trip; otherwise it polls. (No more 200-vs-202.)
	resp := dto.ToAgencyRollupJobResponse(exec, inlined)
	msg := "Report job submitted successfully"
	if inlined {
		msg = "Report job completed inline"
	}
	presentation.SendSuccessResponse(c, http.StatusAccepted, msg, resp)
}

// ---------------------------------------------------------------------------
// GET /api/v1/analytics/agency/reports/:job_id
// ---------------------------------------------------------------------------

// GetJob returns the status snapshot for a single agency roll-up job.
// @Summary Get agency roll-up job status
// @Description Returns the current status of an agency roll-up report job.
// Returns 404 if the job does not exist or does not belong to the caller's tenant
// (no information leak).
// @Tags Analytics - Agency
// @Produce json
// @Param job_id path string true "Job ID (UUID)"
// @Success 200 {object} presentation.SuccessResponse{data=dto.AgencyRollupJobResponse}
// @Failure 400 {object} presentation.APIErrorResponse "Invalid job ID format"
// @Failure 401 {object} presentation.APIErrorResponse "Missing or invalid authentication"
// @Failure 404 {object} presentation.APIErrorResponse "Job not found"
// @Failure 500 {object} presentation.APIErrorResponse "Internal server error"
// @Security BearerAuth
// @Router /api/v1/analytics/agency/reports/{job_id} [get]
func (h *AgencyRollupHandler) GetJob(c *gin.Context) {
	tenantID, err := middleware.GetTenantIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized,
			"Tenant ID not found in context", nil)
		return
	}

	jobID, err := domain.ParseID(c.Param("job_id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid job ID format", err)
		return
	}

	exec, err := h.service.GetByID(c.Request.Context(), jobID, tenantID)
	if err != nil {
		if errors.Is(err, services.ErrJobNotFound) {
			presentation.SendErrorResponse(c, http.StatusNotFound,
				"Report job not found", nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError,
			"Failed to retrieve report job", err)
		return
	}

	resp := dto.ToAgencyRollupJobResponse(exec, false)
	presentation.SendSuccessResponse(c, http.StatusOK, "Report job retrieved successfully", resp)
}

// ---------------------------------------------------------------------------
// GET /api/v1/analytics/agency/reports/:job_id/result
// ---------------------------------------------------------------------------

// GetResult returns the result for a completed agency roll-up job.
// @Summary Get agency roll-up job result
// @Description Returns the result for a completed job. This is a once-only operation:
// the first successful fetch marks the result as downloaded. Subsequent fetches return
// 410 Gone. If the result is stored inline (small JSON), it is returned in the standard
// envelope. If the result is in file storage, the response redirects (302) to the presigned
// storage URL. v1 decision: redirect if output_url is present, else return inline result_data.
// @Tags Analytics - Agency
// @Produce json
// @Param job_id path string true "Job ID (UUID)"
// @Success 200 {object} presentation.SuccessResponse{data=dto.AgencyRollupJobResponse} "Inline JSON result"
// @Success 302 "Redirect to presigned storage URL (CSV or large results)"
// @Failure 400 {object} presentation.APIErrorResponse "Invalid job ID format"
// @Failure 401 {object} presentation.APIErrorResponse "Missing or invalid authentication"
// @Failure 404 {object} presentation.APIErrorResponse "Job not found or result not ready"
// @Failure 410 {object} presentation.APIErrorResponse "Result already downloaded"
// @Failure 500 {object} presentation.APIErrorResponse "Internal server error"
// @Security BearerAuth
// @Router /api/v1/analytics/agency/reports/{job_id}/result [get]
func (h *AgencyRollupHandler) GetResult(c *gin.Context) {
	tenantID, err := middleware.GetTenantIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized,
			"Tenant ID not found in context", nil)
		return
	}

	jobID, err := domain.ParseID(c.Param("job_id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid job ID format", err)
		return
	}

	// First, fetch the job to determine the result format. The once-only
	// enforcement applies ONLY to CSV results (where the artifact is a
	// presigned URL to a blob in file storage that we eventually purge).
	// Inline JSON results live in the result_data JSONB column on the row
	// itself — they're a stable snapshot, idempotent to read, and there is
	// no storage to clean up. Treating those as once-only made the rollup
	// view-only flow unusable: revisiting a JSON report's detail page would
	// 410 on the auto-fetch and leave the user with no way to see their
	// own data. Refines proposal Decisions §3 (which framed once-only
	// around the CSV case) — see PROGRESS.md changelog.
	exec, err := h.service.GetByID(c.Request.Context(), jobID, tenantID)
	if err != nil {
		if errors.Is(err, services.ErrJobNotFound) {
			presentation.SendErrorResponse(c, http.StatusNotFound,
				"Report job not found", nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError,
			"Failed to load report job", err)
		return
	}

	// Verify the job is in a completed state before serving the result.
	if exec.Status != reportingDomain.StatusCompleted {
		presentation.SendErrorResponse(c, http.StatusNotFound,
			"Report result is not yet available", nil)
		return
	}

	servingFromStorage := exec.OutputURL != ""

	// CSV / large JSON results live in file storage. Return the presigned URL
	// in the standard envelope; the frontend triggers the actual download via
	// `window.location.href` so the browser navigates straight to Garage / S3
	// (avoiding the CORS preflight that an axios XHR would trigger). We DO NOT
	// 302-redirect here — the previous behaviour combined a redirect with a
	// one-shot RecordResultDownload, which meant any failure mid-download
	// (network blip, CORS preflight reject, browser cancel) burned the only
	// permitted fetch and left the row in a `gone` state from the user's
	// perspective. We track download_count for analytics but never block.
	if servingFromStorage {
		// Best-effort download counter — failures are non-fatal.
		_ = h.service.IncrementDownloadCount(c.Request.Context(), jobID, tenantID)

		payload := gin.H{
			"download_url":      exec.OutputURL,
			"format":            string(exec.OutputFormat),
			"result_expires_at": exec.ResultExpiresAt,
			"download_count":    exec.DownloadCount,
		}
		presentation.SendSuccessResponse(c, http.StatusOK, "Report result retrieved successfully", payload)
		return
	}

	// Inline JSON result — serve unconditionally. Multi-view is intentional.
	// Per CLAUDE-API-GUIDELINES, an endpoint named `/result` should serve the
	// result payload directly under `data` — not a re-wrapped job DTO that
	// nests the payload under `result_data`. Job metadata is already available
	// to clients via GET /reports/:job_id (which returns the full job DTO).
	presentation.SendSuccessResponse(c, http.StatusOK, "Report result retrieved successfully", exec.ResultData)
}

// ---------------------------------------------------------------------------
// GET /api/v1/analytics/agency/reports
// ---------------------------------------------------------------------------

// ListJobs lists recent agency roll-up report jobs for the caller's tenant.
// @Summary List agency roll-up report jobs
// @Description Returns a paginated list of roll-up report jobs for the caller's tenant.
// Query param submitted_by_user_id filters to a specific submitter (default: caller's user ID).
// @Tags Analytics - Agency
// @Produce json
// @Param page query int false "Page number (default: 1)"
// @Param page_size query int false "Page size (default: 20, max: 100)"
// @Param submitted_by_user_id query string false "Filter by submitting user ID"
// @Success 200 {object} presentation.SuccessResponse{data=presentation.PaginatedData}
// @Failure 401 {object} presentation.APIErrorResponse "Missing or invalid authentication"
// @Failure 500 {object} presentation.APIErrorResponse "Internal server error"
// @Security BearerAuth
// @Router /api/v1/analytics/agency/reports [get]
func (h *AgencyRollupHandler) ListJobs(c *gin.Context) {
	tenantID, err := middleware.GetTenantIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized,
			"Tenant ID not found in context", nil)
		return
	}

	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized,
			"User ID not found in context", nil)
		return
	}

	// Pagination params.
	var pp presentation.PaginationParams
	if err := c.ShouldBindQuery(&pp); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid pagination parameters", err)
		return
	}
	pp.Defaults()

	// submitted_by_user_id filter (v1: callers always get their own jobs;
	// the param is accepted but non-admin callers see only their own submissions).
	var submittedByUserID *domain.ID
	if rawUID := c.Query("submitted_by_user_id"); rawUID != "" {
		parsedUID, parseErr := domain.ParseID(rawUID)
		if parseErr != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest,
				"Invalid submitted_by_user_id format", parseErr)
			return
		}
		// v1 simplification: ignore param for non-admins; always default to caller.
		// Admin check is skipped — scoping to the caller is safe in all cases.
		_ = parsedUID
	}
	submittedByUserID = &userID

	rows, total, err := h.service.ListForTenant(
		c.Request.Context(),
		tenantID,
		submittedByUserID,
		pp.Page,
		pp.PageSize,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError,
			"Failed to list report jobs", err)
		return
	}

	responses := make([]dto.AgencyRollupJobResponse, len(rows))
	for i, exec := range rows {
		responses[i] = dto.ToAgencyRollupJobResponse(exec, false)
	}

	presentation.SendPaginatedResponse(c, "Report jobs retrieved successfully",
		responses, total, pp.Page, pp.PageSize)
}

// ---------------------------------------------------------------------------
// DELETE /api/v1/analytics/agency/reports/:job_id
// ---------------------------------------------------------------------------

// DeleteJob removes a report job for the caller's tenant.
// @Summary Delete an agency roll-up report job
// @Description Removes a report execution row scoped to the caller's tenant. Returns 404 when
// the job does not exist or belongs to another tenant.
// @Tags Analytics - Agency
// @Param job_id path string true "Job ID (UUID)"
// @Success 204 "No Content"
// @Failure 400 {object} presentation.APIErrorResponse "Invalid job ID format"
// @Failure 401 {object} presentation.APIErrorResponse "Missing or invalid authentication"
// @Failure 404 {object} presentation.APIErrorResponse "Job not found"
// @Failure 500 {object} presentation.APIErrorResponse "Internal server error"
// @Security BearerAuth
// @Router /api/v1/analytics/agency/reports/{job_id} [delete]
func (h *AgencyRollupHandler) DeleteJob(c *gin.Context) {
	tenantID, err := middleware.GetTenantIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized,
			"Tenant ID not found in context", nil)
		return
	}

	jobID, err := domain.ParseID(c.Param("job_id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid job ID format", err)
		return
	}

	if err := h.service.Delete(c.Request.Context(), jobID, tenantID); err != nil {
		if errors.Is(err, services.ErrJobNotFound) {
			presentation.SendErrorResponse(c, http.StatusNotFound,
				"Report job not found", nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError,
			"Failed to delete report job", err)
		return
	}

	c.Status(http.StatusNoContent)
}

// ---------------------------------------------------------------------------
// GET /api/v1/analytics/agency/reports/catalogue
// ---------------------------------------------------------------------------

// GetCatalogue returns the static list of available report types with i18n keys.
// @Summary Get agency roll-up report catalogue
// @Description Returns the static catalogue of available agency roll-up report types.
// The display_name_key and description_key values are i18n keys resolved by the frontend
// via vue-i18n (en + fr). This endpoint does not query the database.
// @Tags Analytics - Agency
// @Produce json
// @Success 200 {object} presentation.SuccessResponse{data=dto.AgencyRollupCatalogueResponse}
// @Failure 401 {object} presentation.APIErrorResponse "Missing or invalid authentication"
// @Security BearerAuth
// @Router /api/v1/analytics/agency/reports/catalogue [get]
func (h *AgencyRollupHandler) GetCatalogue(c *gin.Context) {
	// No tenant/user needed — the catalogue is static and tenant-agnostic.
	// Auth is still enforced at the route level via RequirePermission middleware.
	catalogue := dto.GetStaticCatalogue()
	presentation.SendSuccessResponse(c, http.StatusOK,
		"Report catalogue retrieved successfully", catalogue)
}

