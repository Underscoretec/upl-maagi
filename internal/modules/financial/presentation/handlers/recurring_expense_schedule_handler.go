package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	"maagi/internal/modules/financial/presentation/dto"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// RecurringExpenseScheduleHandler handles HTTP requests for the
// RecurringExpenseSchedule resource (/api/v1/expenses/schedules).
type RecurringExpenseScheduleHandler struct {
	svc       services.RecurringExpenseScheduleServiceInterface
	validator *validator.Validate
}

// NewRecurringExpenseScheduleHandler creates a new handler.
func NewRecurringExpenseScheduleHandler(svc services.RecurringExpenseScheduleServiceInterface) *RecurringExpenseScheduleHandler {
	return &RecurringExpenseScheduleHandler{svc: svc, validator: validator.New()}
}

// ---------------------------------------------------------------------------
// Request / Response DTOs
// ---------------------------------------------------------------------------

// createRecurringExpenseScheduleRequest is the request body for POST /expenses/schedules.
type createRecurringExpenseScheduleRequest struct {
	Name        string                 `json:"name"         binding:"required,min=1,max=255"`
	Description string                 `json:"description"  binding:"required,min=1"`
	Category    string                 `json:"category"     binding:"required"`
	BearerType  string                 `json:"bearer_type"  binding:"required,oneof=owner renter agency passthrough"`
	BearerID    *string                `json:"bearer_id,omitempty"`
	PropertyID  *string                `json:"property_id,omitempty"`
	VendorID    *string                `json:"vendor_id,omitempty"`
	Amount      dto.MoneyDTO           `json:"amount"       binding:"required"`
	TaxAmount   *dto.MoneyDTO          `json:"tax_amount,omitempty"`
	Frequency   string                 `json:"frequency"    binding:"required,oneof=weekly biweekly monthly quarterly semiannual annually"`
	StartDate   string                 `json:"start_date"   binding:"required"`
	EndDate     *string                `json:"end_date,omitempty"`
	AutoApprove bool                   `json:"auto_approve"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// updateRecurringExpenseScheduleRequest is the request body for PATCH /expenses/schedules/:id.
type updateRecurringExpenseScheduleRequest struct {
	Name        *string                `json:"name,omitempty"`
	Description *string                `json:"description,omitempty"`
	Amount      *dto.MoneyDTO          `json:"amount,omitempty"`
	TaxAmount   *dto.MoneyDTO          `json:"tax_amount,omitempty"`
	EndDate     *string                `json:"end_date,omitempty"`
	AutoApprove *bool                  `json:"auto_approve,omitempty"`
	VendorID    *string                `json:"vendor_id,omitempty"`
	PropertyID  *string                `json:"property_id,omitempty"`
	BearerID    *string                `json:"bearer_id,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// pauseRecurringExpenseScheduleRequest is the request body for POST /expenses/schedules/:id/pause.
type pauseRecurringExpenseScheduleRequest struct {
	Reason string `json:"reason" binding:"required,min=1,max=500"`
}

// cancelRecurringExpenseScheduleRequest is the request body for POST /expenses/schedules/:id/cancel.
type cancelRecurringExpenseScheduleRequest struct {
	Reason string `json:"reason" binding:"required,min=1,max=500"`
}

// recurringExpenseScheduleResponse is the API response shape for a single schedule.
type recurringExpenseScheduleResponse struct {
	ID                     string                 `json:"id"`
	TenantID               string                 `json:"tenant_id"`
	Name                   string                 `json:"name"`
	Description            string                 `json:"description"`
	Category               string                 `json:"category"`
	BearerType             string                 `json:"bearer_type"`
	BearerID               *string                `json:"bearer_id,omitempty"`
	PropertyID             *string                `json:"property_id,omitempty"`
	VendorID               *string                `json:"vendor_id,omitempty"`
	Amount                 dto.MoneyResponseDTO   `json:"amount"`
	TaxAmount              *dto.MoneyResponseDTO  `json:"tax_amount,omitempty"`
	Frequency              string                 `json:"frequency"`
	StartDate              string                 `json:"start_date"`
	EndDate                *string                `json:"end_date,omitempty"`
	NextGenerationDate     string                 `json:"next_generation_date"`
	LastGeneratedAt        *string                `json:"last_generated_at,omitempty"`
	LastGeneratedExpenseID *string                `json:"last_generated_expense_id,omitempty"`
	AutoApprove            bool                   `json:"auto_approve"`
	Status                 string                 `json:"status"`
	FailureCount           int                    `json:"failure_count"`
	LastFailureAt          *string                `json:"last_failure_at,omitempty"`
	LastFailureReason      string                 `json:"last_failure_reason,omitempty"`
	PausedAt               *string                `json:"paused_at,omitempty"`
	PausedReason           string                 `json:"paused_reason,omitempty"`
	GeneratedCount         int                    `json:"generated_count"`
	Metadata               map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt              string                 `json:"created_at"`
	UpdatedAt              string                 `json:"updated_at"`
	CreatedBy              string                 `json:"created_by"`
}

// schedMoneyToDTO converts a Money value to the DTO shape (minor + major units).
func schedMoneyToDTO(m sharedDomain.Money) dto.MoneyResponseDTO {
	return dto.MoneyResponseDTO{
		Amount:      m.Amount,
		AmountMajor: float64(m.Amount) / 100.0,
		Currency:    m.Currency,
	}
}

// schedMoneyPtrToDTO converts an optional Money pointer.
func schedMoneyPtrToDTO(m *sharedDomain.Money) *dto.MoneyResponseDTO {
	if m == nil {
		return nil
	}
	r := schedMoneyToDTO(*m)
	return &r
}

func scheduleToResponse(s *domain.RecurringExpenseSchedule) recurringExpenseScheduleResponse {
	resp := recurringExpenseScheduleResponse{
		ID:                 s.ID.String(),
		TenantID:           s.TenantID.String(),
		Name:               s.Name,
		Description:        s.Description,
		Category:           string(s.Category),
		BearerType:         string(s.BearerType),
		Amount:             schedMoneyToDTO(s.Amount),
		TaxAmount:          schedMoneyPtrToDTO(s.TaxAmount),
		Frequency:          string(s.Frequency),
		StartDate:          s.StartDate.Format("2006-01-02"),
		NextGenerationDate: s.NextGenerationDate.Format(time.RFC3339),
		AutoApprove:        s.AutoApprove,
		Status:             string(s.Status),
		FailureCount:       s.FailureCount,
		LastFailureReason:  s.LastFailureReason,
		PausedReason:       s.PausedReason,
		GeneratedCount:     s.GeneratedCount,
		Metadata:           s.Metadata,
		CreatedAt:          s.CreatedAt.Format(time.RFC3339),
		UpdatedAt:          s.UpdatedAt.Format(time.RFC3339),
		CreatedBy:          s.CreatedBy.String(),
	}
	if s.BearerID != nil {
		v := s.BearerID.String()
		resp.BearerID = &v
	}
	if s.PropertyID != nil {
		v := s.PropertyID.String()
		resp.PropertyID = &v
	}
	if s.VendorID != nil {
		v := s.VendorID.String()
		resp.VendorID = &v
	}
	if s.EndDate != nil {
		v := s.EndDate.Format("2006-01-02")
		resp.EndDate = &v
	}
	if s.LastGeneratedAt != nil {
		v := s.LastGeneratedAt.Format(time.RFC3339)
		resp.LastGeneratedAt = &v
	}
	if s.LastGeneratedExpenseID != nil {
		v := s.LastGeneratedExpenseID.String()
		resp.LastGeneratedExpenseID = &v
	}
	if s.LastFailureAt != nil {
		v := s.LastFailureAt.Format(time.RFC3339)
		resp.LastFailureAt = &v
	}
	if s.PausedAt != nil {
		v := s.PausedAt.Format(time.RFC3339)
		resp.PausedAt = &v
	}
	return resp
}

// ---------------------------------------------------------------------------
// Endpoint handlers
// ---------------------------------------------------------------------------

// ListSchedules returns a paginated list of recurring expense schedules.
//
// @Summary List recurring expense schedules
// @Tags RecurringExpenseSchedules
// @Produce json
// @Param page  query int    false "Page number (default 1)"
// @Param page_size query int false "Page size (default 20, max 100; limit is accepted too)"
// @Param status query string false "Filter by status"
// @Success 200 {object} presentation.SuccessResponse
// @Security BearerAuth
// @Router /expenses/schedules [get]
func (h *RecurringExpenseScheduleHandler) ListSchedules(c *gin.Context) {
	tenantID, userID, ok := contextIDs(c)
	if !ok {
		return
	}
	_ = userID

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit := presentation.QueryPageSize(c, 20, 100) // page_size, or the older limit

	var filter domain.RecurringExpenseScheduleFilter

	if s := c.Query("status"); s != "" {
		status := domain.RecurringExpenseScheduleStatus(s)
		filter.Status = &status
	}
	if f := c.Query("frequency"); f != "" {
		freq := domain.ExpenseFrequency(f)
		filter.Frequency = &freq
	}
	if s := c.Query("search"); s != "" {
		filter.Search = s
	}
	if pid := c.Query("property_id"); pid != "" {
		id, err := sharedDomain.ParseID(pid)
		if err == nil {
			filter.PropertyID = &id
		}
	}
	if vid := c.Query("vendor_id"); vid != "" {
		id, err := sharedDomain.ParseID(vid)
		if err == nil {
			filter.VendorID = &id
		}
	}

	schedules, total, err := h.svc.List(c.Request.Context(), tenantID, filter, page, limit)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list schedules", err)
		return
	}

	var items []recurringExpenseScheduleResponse
	for _, s := range schedules {
		items = append(items, scheduleToResponse(s))
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Schedules retrieved successfully", gin.H{
		"items": items,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}

// CreateSchedule creates a new recurring expense schedule.
//
// @Summary Create recurring expense schedule
// @Tags RecurringExpenseSchedules
// @Accept json
// @Produce json
// @Param schedule body createRecurringExpenseScheduleRequest true "Schedule data"
// @Success 201 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /expenses/schedules [post]
func (h *RecurringExpenseScheduleHandler) CreateSchedule(c *gin.Context) {
	var req createRecurringExpenseScheduleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}
	tenantID, userID, ok := contextIDs(c)
	if !ok {
		return
	}

	startDate, err := parseFlexDate(req.StartDate)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid start_date format", err)
		return
	}

	svcReq := services.CreateRecurringExpenseScheduleRequest{
		Name:        req.Name,
		Description: req.Description,
		Category:    domain.ExpenseCategory(req.Category),
		BearerType:  domain.ExpenseBearerType(req.BearerType),
		Amount:      sharedDomain.Money{Amount: int64(req.Amount.Amount * 100), Currency: req.Amount.Currency}, //nolint:gosec
		Frequency:   domain.ExpenseFrequency(req.Frequency),
		StartDate:   startDate,
		AutoApprove: req.AutoApprove,
		Metadata:    req.Metadata,
	}
	if req.TaxAmount != nil {
		m := sharedDomain.Money{Amount: int64(req.TaxAmount.Amount * 100), Currency: req.TaxAmount.Currency} //nolint:gosec
		svcReq.TaxAmount = &m
	}
	if req.EndDate != nil {
		d, err := parseFlexDate(*req.EndDate)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid end_date format", err)
			return
		}
		svcReq.EndDate = &d
	}
	if err := parseOptionalIDPtr(c, req.BearerID, "bearer_id", &svcReq.BearerID); err != nil {
		return
	}
	if err := parseOptionalIDPtr(c, req.PropertyID, "property_id", &svcReq.PropertyID); err != nil {
		return
	}
	if err := parseOptionalIDPtr(c, req.VendorID, "vendor_id", &svcReq.VendorID); err != nil {
		return
	}

	schedule, err := h.svc.Create(c.Request.Context(), svcReq, tenantID, userID)
	if err != nil {
		if !handleScheduleDomainError(c, err, "Schedule not found") {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to create schedule", err)
		}
		return
	}
	presentation.SendSuccessResponse(c, http.StatusCreated, "Schedule created successfully", scheduleToResponse(schedule))
}

// GetSchedule retrieves a schedule by ID.
//
// @Summary Get recurring expense schedule
// @Tags RecurringExpenseSchedules
// @Produce json
// @Param id path string true "Schedule ID"
// @Success 200 {object} presentation.SuccessResponse
// @Security BearerAuth
// @Router /expenses/schedules/{id} [get]
func (h *RecurringExpenseScheduleHandler) GetSchedule(c *gin.Context) {
	id, err := parseParamID(c, "id")
	if err != nil {
		return
	}
	tenantID, _, ok := contextIDs(c)
	if !ok {
		return
	}
	schedule, err := h.svc.GetByID(c.Request.Context(), id, tenantID)
	if err != nil {
		if !handleScheduleDomainError(c, err, "Schedule not found") {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve schedule", err)
		}
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Schedule retrieved successfully", scheduleToResponse(schedule))
}

// PatchSchedule is the PATCH /expenses/schedules/:id dispatcher (no action verbs
// in URLs — API item 8). It peeks the `action` field and routes to the matching
// lifecycle handler, or to a partial field update when absent. Supersedes the
// POST /expenses/schedules/:id/{pause,resume,cancel} routes.
//
// @Summary Update recurring expense schedule or perform an action
// @Description PATCH with `{"action":"pause|resume|cancel"}` to transition; omit `action` for a partial field update. Supersedes the POST /expenses/schedules/:id/{pause,resume,cancel} verbs.
// @Tags RecurringExpenseSchedules
// @Accept json
// @Produce json
// @Param id path string true "Schedule ID"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /expenses/schedules/{id} [patch]
func (h *RecurringExpenseScheduleHandler) PatchSchedule(c *gin.Context) {
	var peek struct {
		Action string `json:"action"`
	}
	// ShouldBindBodyWith caches the body so the delegated handler can re-read it.
	if err := c.ShouldBindBodyWith(&peek, binding.JSON); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}
	switch peek.Action {
	case "":
		h.UpdateSchedule(c) // no action → partial field update
	case "pause":
		h.PauseSchedule(c)
	case "resume":
		h.ResumeSchedule(c)
	case "cancel":
		h.CancelSchedule(c)
	default:
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid action; expected pause, resume, or cancel", nil)
	}
}

// UpdateSchedule applies a partial field update. Reached via PatchSchedule
// (PATCH /expenses/schedules/:id with no `action`); not routed directly, so it
// carries no @Router annotation (PatchSchedule owns the PATCH path in the spec).
func (h *RecurringExpenseScheduleHandler) UpdateSchedule(c *gin.Context) {
	id, err := parseParamID(c, "id")
	if err != nil {
		return
	}
	tenantID, userID, ok := contextIDs(c)
	if !ok {
		return
	}

	var req updateRecurringExpenseScheduleRequest
	// ShouldBindBodyWith (not ShouldBindJSON) so this works when reached via the
	// PatchSchedule dispatcher, which has already consumed+cached the body.
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}

	svcReq := services.UpdateRecurringExpenseScheduleRequest{
		Name:        req.Name,
		Description: req.Description,
		AutoApprove: req.AutoApprove,
		Metadata:    req.Metadata,
	}
	if req.Amount != nil {
		m := sharedDomain.Money{Amount: int64(req.Amount.Amount * 100), Currency: req.Amount.Currency} //nolint:gosec
		svcReq.Amount = &m
	}
	if req.TaxAmount != nil {
		m := sharedDomain.Money{Amount: int64(req.TaxAmount.Amount * 100), Currency: req.TaxAmount.Currency} //nolint:gosec
		svcReq.TaxAmount = &m
	}
	if req.EndDate != nil {
		d, err := parseFlexDate(*req.EndDate)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid end_date format", err)
			return
		}
		svcReq.EndDate = &d
	}
	if err := parseOptionalIDPtr(c, req.VendorID, "vendor_id", &svcReq.VendorID); err != nil {
		return
	}
	if err := parseOptionalIDPtr(c, req.PropertyID, "property_id", &svcReq.PropertyID); err != nil {
		return
	}
	if err := parseOptionalIDPtr(c, req.BearerID, "bearer_id", &svcReq.BearerID); err != nil {
		return
	}

	schedule, err := h.svc.Update(c.Request.Context(), id, svcReq, tenantID, userID)
	if err != nil {
		if !handleScheduleDomainError(c, err, "Schedule not found") {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update schedule", err)
		}
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Schedule updated successfully", scheduleToResponse(schedule))
}

// DeleteSchedule deletes a cancelled schedule.
//
// @Summary Delete recurring expense schedule
// @Tags RecurringExpenseSchedules
// @Param id path string true "Schedule ID"
// @Success 204
// @Security BearerAuth
// @Router /expenses/schedules/{id} [delete]
func (h *RecurringExpenseScheduleHandler) DeleteSchedule(c *gin.Context) {
	id, err := parseParamID(c, "id")
	if err != nil {
		return
	}
	tenantID, userID, ok := contextIDs(c)
	if !ok {
		return
	}
	if err := h.svc.Delete(c.Request.Context(), id, tenantID, userID); err != nil {
		if !handleScheduleDomainError(c, err, "Schedule not found") {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to delete schedule", err)
		}
		return
	}
	presentation.SendSuccessResponse(c, http.StatusNoContent, "Schedule deleted successfully", nil)
}

// PauseSchedule transitions an active schedule to paused.
//
// @Summary Pause recurring expense schedule
// @Tags RecurringExpenseSchedules
// @Accept json
// @Param id path string true "Schedule ID"
// @Success 200 {object} presentation.SuccessResponse
// @Security BearerAuth
// @Router /expenses/schedules/{id}/pause [post]
func (h *RecurringExpenseScheduleHandler) PauseSchedule(c *gin.Context) {
	id, err := parseParamID(c, "id")
	if err != nil {
		return
	}
	tenantID, userID, ok := contextIDs(c)
	if !ok {
		return
	}
	var req pauseRecurringExpenseScheduleRequest
	// ShouldBindBodyWith so this works when reached via the PatchSchedule dispatcher.
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}
	schedule, err := h.svc.Pause(c.Request.Context(), id, services.PauseRecurringExpenseScheduleRequest{Reason: req.Reason}, tenantID, userID)
	if err != nil {
		if !handleScheduleDomainError(c, err, "Schedule not found") {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to pause schedule", err)
		}
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Schedule paused successfully", scheduleToResponse(schedule))
}

// ResumeSchedule transitions a paused schedule back to active.
//
// @Summary Resume recurring expense schedule
// @Tags RecurringExpenseSchedules
// @Param id path string true "Schedule ID"
// @Success 200 {object} presentation.SuccessResponse
// @Security BearerAuth
// @Router /expenses/schedules/{id}/resume [post]
func (h *RecurringExpenseScheduleHandler) ResumeSchedule(c *gin.Context) {
	id, err := parseParamID(c, "id")
	if err != nil {
		return
	}
	tenantID, userID, ok := contextIDs(c)
	if !ok {
		return
	}
	schedule, err := h.svc.Resume(c.Request.Context(), id, tenantID, userID)
	if err != nil {
		if !handleScheduleDomainError(c, err, "Schedule not found") {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to resume schedule", err)
		}
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Schedule resumed successfully", scheduleToResponse(schedule))
}

// CancelSchedule permanently cancels a schedule.
//
// @Summary Cancel recurring expense schedule
// @Tags RecurringExpenseSchedules
// @Accept json
// @Param id path string true "Schedule ID"
// @Success 200 {object} presentation.SuccessResponse
// @Security BearerAuth
// @Router /expenses/schedules/{id}/cancel [post]
func (h *RecurringExpenseScheduleHandler) CancelSchedule(c *gin.Context) {
	id, err := parseParamID(c, "id")
	if err != nil {
		return
	}
	tenantID, userID, ok := contextIDs(c)
	if !ok {
		return
	}
	var req cancelRecurringExpenseScheduleRequest
	// ShouldBindBodyWith so this works when reached via the PatchSchedule dispatcher.
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}
	schedule, err := h.svc.Cancel(c.Request.Context(), id, services.CancelRecurringExpenseScheduleRequest{Reason: req.Reason}, tenantID, userID)
	if err != nil {
		if !handleScheduleDomainError(c, err, "Schedule not found") {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to cancel schedule", err)
		}
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Schedule cancelled successfully", scheduleToResponse(schedule))
}

// RunNow triggers immediate generation of all due expenses. Admin-only endpoint.
//
// @Summary Trigger immediate expense generation
// @Tags RecurringExpenseSchedules
// @Produce json
// @Success 200 {object} presentation.SuccessResponse
// @Security BearerAuth
// @Router /expenses/schedules/run-now [post]
func (h *RecurringExpenseScheduleHandler) RunNow(c *gin.Context) {
	_, _, ok := contextIDs(c)
	if !ok {
		return
	}
	generated, failed, err := h.svc.GenerateDueExpenses(c.Request.Context(), time.Now().UTC())
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to run expense generation", err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Expense generation triggered", gin.H{
		"generated": generated,
		"failed":    failed,
	})
}

// ---------------------------------------------------------------------------
// Local helpers
// ---------------------------------------------------------------------------

// parseParamID parses a UUID path parameter and writes error response on failure.
func parseParamID(c *gin.Context, param string) (sharedDomain.ID, error) {
	raw := c.Param(param)
	id, err := sharedDomain.ParseID(raw)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid "+param, err)
		return sharedDomain.ID{}, err
	}
	return id, nil
}

// parseFlexDate parses YYYY-MM-DD or RFC3339 into a time.Time.
func parseFlexDate(s string) (time.Time, error) {
	if t, err := time.Parse("2006-01-02", s); err == nil {
		return t.UTC(), nil
	}
	return time.Parse(time.RFC3339, s)
}

// handleScheduleDomainError maps domain errors to HTTP responses.
// Returns true if an error response was written.
func handleScheduleDomainError(c *gin.Context, err error, notFoundMsg string) bool {
	domainErr, ok := err.(*sharedDomain.DomainError)
	if !ok {
		return false
	}
	switch domainErr.Type {
	case "recurring_expense_schedule_not_found":
		presentation.SendErrorResponse(c, http.StatusNotFound, notFoundMsg, err)
	default:
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, string(domainErr.Type), domainErr.Message, nil)
	}
	return true
}
