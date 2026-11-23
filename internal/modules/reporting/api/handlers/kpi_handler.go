package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"maagi/internal/modules/reporting/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// KPIHandler handles HTTP requests for KPI metrics
type KPIHandler struct {
	kpiTrackerService *services.KPITrackerService
	// financialReports supplies the financial reporting reads registered under
	// /api/v1/reporting/* (Phase 7 — reporting is the single owner of that prefix).
	// Wired after startup by the financial module; nil until then → 503.
	financialReports FinancialReportsProvider
}

// NewKPIHandler creates a new KPI handler
func NewKPIHandler(kpiTrackerService *services.KPITrackerService) *KPIHandler {
	return &KPIHandler{
		kpiTrackerService: kpiTrackerService,
	}
}

// SetFinancialReports wires the financial reporting provider (Phase 7). Called by
// the financial module's Startup once it is up (priority 10, after reporting's 3).
func (h *KPIHandler) SetFinancialReports(p FinancialReportsProvider) {
	h.financialReports = p
}

// financialReportsUnavailable writes a uniform 503 when the financial provider is
// not wired (financial module not started).
func (h *KPIHandler) financialReportsUnavailable(c *gin.Context) bool {
	if h.financialReports == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Financial reporting is not available", nil)
		return true
	}
	return false
}

// The following delegate the /reporting financial reads to the financial-provided
// handler (Phase 7 — reporting owns the route, financial owns the logic).
func (h *KPIHandler) FinancialSummary(c *gin.Context) {
	if h.financialReportsUnavailable(c) {
		return
	}
	h.financialReports.GetFinancialSummary(c)
}

func (h *KPIHandler) FinancialReport(c *gin.Context) {
	if h.financialReportsUnavailable(c) {
		return
	}
	h.financialReports.GenerateFinancialReport(c)
}

func (h *KPIHandler) AgentPerformance(c *gin.Context) {
	if h.financialReportsUnavailable(c) {
		return
	}
	h.financialReports.GetAgentPerformanceRanking(c)
}

func (h *KPIHandler) Anomalies(c *gin.Context) {
	if h.financialReportsUnavailable(c) {
		return
	}
	h.financialReports.DetectAnomalies(c)
}

func (h *KPIHandler) TransactionStats(c *gin.Context) {
	if h.financialReportsUnavailable(c) {
		return
	}
	h.financialReports.GetTransactionStats(c)
}

func (h *KPIHandler) CommissionStats(c *gin.Context) {
	if h.financialReportsUnavailable(c) {
		return
	}
	h.financialReports.GetCommissionStats(c)
}

// GetKPIDashboard retrieves current KPI metrics for the tenant
// @Summary Get KPI Dashboard
// @Description Retrieve current KPI metrics including owners, properties, renters, maintenance requests, revenue, and unit-level statistics (total units, occupied units, vacant units, maintenance units, occupancy rate) for the authenticated tenant
// @Tags reporting
// @Produce json
// @Success 200 {object} services.KPIDashboardResponse "KPI dashboard with owner_count, property_count, renter_count, maintenance_count (by status), revenue, and unit_stats (total_units, occupied_units, vacant_units, maintenance_units, occupancy_rate)"
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/reporting/kpi-dashboard [get]
func (h *KPIHandler) GetKPIDashboard(c *gin.Context) {
	// Get tenant ID from context
	tenantIDRaw, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	// Type assert to domain.ID (auth middleware sets it as domain.ID)
	tenantID, ok := tenantIDRaw.(domain.ID)
	if !ok {
		// Fallback: try string for backward compatibility or tests
		tenantIDStr, ok := tenantIDRaw.(string)
		if !ok {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
			return
		}

		var err error
		tenantID, err = domain.ParseID(tenantIDStr)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
			return
		}
	}

	// Get KPI dashboard data
	dashboard, err := h.kpiTrackerService.GetKPIDashboard(c.Request.Context(), tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve KPI dashboard", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "KPI dashboard retrieved successfully", dashboard)
}

// GetAgencyOverview retrieves the agency-wide Home/Overview aggregation for
// the authenticated tenant: KPIs, portfolio, leasing pipeline, mandates
// (engagements), operational "to watch" counts, and recent activity are
// generic and accessible to any authenticated tenant user. The financial_cycle
// block is computed and returned only when the caller holds financial:view
// (docs/proposals/agency/home-and-leasing/permission-matrix.md §4) — it is
// omitted (not merely zeroed) for callers without that permission.
// @Summary Get agency Home/Overview
// @Description Agency-wide portfolio/leasing/mandates/operational snapshot. The financial_cycle block is included only for callers holding financial:view.
// @Tags reporting
// @Produce json
// @Success 200 {object} services.AgencyOverviewResponse "Overview with kpis, portfolio, leasing, mandates, to_watch, recent_activity, and (permission-gated) financial_cycle"
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/reporting/agency-overview [get]
func (h *KPIHandler) GetAgencyOverview(c *gin.Context) {
	tenantID, ok := tenantIDFromGinContext(c)
	if !ok {
		return
	}

	userIDRaw, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not found", nil)
		return
	}
	userID, err := presentation.ParseIDFromContext(userIDRaw)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}

	overview, err := h.kpiTrackerService.GetAgencyOverview(c.Request.Context(), tenantID, userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve agency overview", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Agency overview retrieved successfully", overview)
}

// controlCenterMonthQueryFormat is the accepted ?month= query format.
const controlCenterMonthQueryFormat = "2006-01"

// parseControlCenterMonth parses the "?month=YYYY-MM" query parameter into a
// first-of-month time.Time. Returns the zero time.Time — meaning "default to
// the current month", per KPITrackerService.GetControlCenter's doc comment —
// when raw is empty or fails to parse, so an invalid/absent month never
// errors the request; it silently falls back to the current month.
func parseControlCenterMonth(raw string) time.Time {
	if raw == "" {
		return time.Time{}
	}
	parsed, err := time.Parse(controlCenterMonthQueryFormat, raw)
	if err != nil {
		return time.Time{}
	}
	return parsed
}

// GetControlCenter retrieves the Financial Control Center aggregation (Build
// 2, docs/proposals/agency/finance-control-center-and-clearance.md §4):
// amount to pay, funds in transit, reconciled receipts (+ collection rate),
// expected rental income, receivables/payables to finalize, a derived 6-step
// cycle stepper, and a cross-type priority-exceptions queue.
//
// Unlike GetAgencyOverview (a generic block + one permission-gated
// sub-block), the Control Center is a financial cockpit top to bottom — the
// permission gate is on the WHOLE response, applied inside
// KPITrackerService.GetControlCenter (no route-level RequirePermission; see
// reporting_routes.go). A caller lacking financial:view gets 403, not a
// zeroed/degraded 200.
//
// ?month=YYYY-MM (optional) selects the PERIOD-based blocks' month
// (reconciled_receipts, expected_income, statements, month_end_close);
// absent or unparsable falls back to the current month. CURRENT-QUEUE
// blocks (funds_in_transit, amount_to_pay/payables, receivables, exceptions,
// upcoming_deadlines) always reflect "now", regardless of ?month= — see
// services.ControlCenterResponse.IsCurrentMonth's doc comment, surfaced in
// the response so the FE can caveat those blocks for a past month.
// @Summary Get the Financial Control Center aggregation
// @Description Agency-wide financial cockpit: amount to pay, funds in transit, reconciled receipts, expected income, receivables/payables to finalize, cycle stepper, priority exceptions. Requires financial:view.
// @Tags reporting
// @Produce json
// @Param month query string false "Month in YYYY-MM format for period-based blocks; defaults to the current month if absent/invalid"
// @Success 200 {object} services.ControlCenterResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 403 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/reporting/control-center [get]
func (h *KPIHandler) GetControlCenter(c *gin.Context) {
	tenantID, ok := tenantIDFromGinContext(c)
	if !ok {
		return
	}

	userIDRaw, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not found", nil)
		return
	}
	userID, err := presentation.ParseIDFromContext(userIDRaw)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}

	month := parseControlCenterMonth(c.Query("month"))

	controlCenter, err := h.kpiTrackerService.GetControlCenter(c.Request.Context(), tenantID, userID, month)
	if err != nil {
		if errors.Is(err, services.ErrControlCenterAccessDenied) {
			presentation.SendErrorResponse(c, http.StatusForbidden, "financial:view permission required", nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve control center", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Control center retrieved successfully", controlCenter)
}

// ToggleCloseTaskRequest is the body of PATCH /reporting/control-center/close.
type ToggleCloseTaskRequest struct {
	TaskKey string `json:"task_key" binding:"required"`
	Done    bool   `json:"done"`
}

// ToggleMonthEndCloseTask flips one MANUAL month-end-close task for the
// current month (Financial Control Center, Increment 3). AUTO tasks (derived
// live from the cockpit's own counts) cannot be toggled — 400. Gated on
// financial:view, matching GetControlCenter's whole-response gate.
// @Summary Toggle a month-end close checklist task
// @Description Flip one MANUAL close task (done/undone) for the current month. Rejects AUTO-derived tasks. Requires financial:view.
// @Tags reporting
// @Accept json
// @Produce json
// @Param request body ToggleCloseTaskRequest true "task_key + done"
// @Success 200 {object} services.ControlCenterMonthEndClose
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 403 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/reporting/control-center/close [patch]
func (h *KPIHandler) ToggleMonthEndCloseTask(c *gin.Context) {
	tenantID, ok := tenantIDFromGinContext(c)
	if !ok {
		return
	}

	userIDRaw, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not found", nil)
		return
	}
	userID, err := presentation.ParseIDFromContext(userIDRaw)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}

	var req ToggleCloseTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	close, err := h.kpiTrackerService.ToggleMonthEndCloseTask(c.Request.Context(), tenantID, userID, req.TaskKey, req.Done)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrControlCenterAccessDenied):
			presentation.SendErrorResponse(c, http.StatusForbidden, "financial:view permission required", nil)
		case errors.Is(err, services.ErrCloseTaskIsAuto):
			presentation.SendErrorResponse(c, http.StatusBadRequest, "cannot toggle an auto-derived close task", nil)
		case errors.Is(err, services.ErrUnknownCloseTask):
			presentation.SendErrorResponse(c, http.StatusBadRequest, "unknown close task key", nil)
		case errors.Is(err, services.ErrPeriodCloseStoreUnavailable):
			presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "month-end close is not available", nil)
		default:
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update close task", err)
		}
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Close task updated successfully", close)
}

// GetMyWork retrieves the personal, per-user Home/My Work aggregation for the
// authenticated user: today's agenda, portfolio activity (properties the
// caller manages), assigned maintenance case counts ("my files"), and KPI
// counts (overdue, awaiting third party, to-do today/this week). Unlike
// GetAgencyOverview (agency-wide), every block here is scoped to the caller.
// @Summary Get personal Home/My Work aggregation
// @Description Personal, per-user daily-work snapshot: my_agenda, portfolio_activity, my_files (case counts), and kpi_counts.
// @Tags reporting
// @Produce json
// @Success 200 {object} services.MyWorkResponse "My Work aggregation with my_agenda, portfolio_activity, my_files, and kpi_counts"
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/reporting/my-work [get]
func (h *KPIHandler) GetMyWork(c *gin.Context) {
	tenantID, ok := tenantIDFromGinContext(c)
	if !ok {
		return
	}

	userIDRaw, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not found", nil)
		return
	}
	userID, err := presentation.ParseIDFromContext(userIDRaw)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}

	myWork, err := h.kpiTrackerService.GetMyWork(c.Request.Context(), tenantID, userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve my work", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "My work retrieved successfully", myWork)
}

// GetMyWorkItems handles GET /api/v1/reporting/my-work/items.
// @Summary Get My Work unified queue
// @Description Unified, cross-module work queue: open tasks + non-terminal maintenance cases as one normalized list, with mine/agency/unassigned counts. Scope one of mine|all|unassigned (default mine).
// @Tags Reporting
// @Produce json
// @Param scope query string false "mine | all | unassigned (default mine)"
// @Param limit query int false "Max items (default 100, max 200)"
// @Success 200 {object} services.WorkItemsResponse "Unified work items with per-scope counts"
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/reporting/my-work/items [get]
func (h *KPIHandler) GetMyWorkItems(c *gin.Context) {
	tenantID, ok := tenantIDFromGinContext(c)
	if !ok {
		return
	}

	userIDRaw, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not found", nil)
		return
	}
	userID, err := presentation.ParseIDFromContext(userIDRaw)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}

	limit := 0
	if v, perr := strconv.Atoi(c.Query("limit")); perr == nil {
		limit = v
	}

	items, err := h.kpiTrackerService.GetMyWorkItems(c.Request.Context(), tenantID, userID, c.Query("scope"), limit)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve my work items", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "My work items retrieved successfully", items)
}

// tenantIDFromGinContext extracts and normalizes the tenant ID set by the auth
// middleware (domain.ID, or a string for tests/back-compat), sending the
// appropriate error response and returning ok=false on failure.
func tenantIDFromGinContext(c *gin.Context) (domain.ID, bool) {
	tenantIDRaw, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return domain.ID{}, false
	}

	if tenantID, ok := tenantIDRaw.(domain.ID); ok {
		return tenantID, true
	}

	tenantIDStr, ok := tenantIDRaw.(string)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return domain.ID{}, false
	}

	tenantID, err := domain.ParseID(tenantIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return domain.ID{}, false
	}
	return tenantID, true
}
