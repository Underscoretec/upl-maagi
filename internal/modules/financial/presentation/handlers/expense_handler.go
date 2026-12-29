package handlers

import (
	"context"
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

// ExpenseHandler handles HTTP requests for the Expense resource.
type ExpenseHandler struct {
	expenseService services.ExpenseServiceInterface
	validator      *validator.Validate
	summarizer     ExpenseSummarizer        // nil-safe; adds amount_total to the list
	openPayments   expenseOpenPaymentReader // nil-safe; adds payment_in_progress
}

// expenseOpenPaymentReader finds the vendor payment under way for each bill. Implemented by
// *repositories.DisbursementBillRepository.
type expenseOpenPaymentReader interface {
	OpenPayments(ctx context.Context, tenantID sharedDomain.ID, expenseIDs []sharedDomain.ID) (map[string]services.OpenBillPayment, error)
}

// WithOpenBillPayments shows, on each bill, the vendor payment under way that pays it.
func (h *ExpenseHandler) WithOpenBillPayments(r expenseOpenPaymentReader) *ExpenseHandler {
	h.openPayments = r
	return h
}

// addOpenPayments fills payment_in_progress. A failed lookup leaves it out.
func (h *ExpenseHandler) addOpenPayments(c *gin.Context, tenantID sharedDomain.ID, responses []*dto.ExpenseResponse) {
	if h.openPayments == nil || len(responses) == 0 {
		return
	}
	ids := make([]sharedDomain.ID, 0, len(responses))
	for _, r := range responses {
		if id, err := sharedDomain.ParseID(r.ID); err == nil {
			ids = append(ids, id)
		}
	}
	open, err := h.openPayments.OpenPayments(c.Request.Context(), tenantID, ids)
	if err != nil {
		return
	}
	for _, r := range responses {
		if p, ok := open[r.ID]; ok {
			p := p
			r.PaymentInProgress = &p
		}
	}
}

// ExpenseSummarizer totals every expense matching a filter (minor units). Implemented by
// *repositories.ExpenseRepository.
type ExpenseSummarizer interface {
	Summarize(ctx context.Context, tenantID sharedDomain.ID, filter domain.ExpenseFilter) (count, total int64, currency string, err error)
}

// WithSummarizer adds the total of every matching expense to the list (the Payment Center bills
// card and History period).
func (h *ExpenseHandler) WithSummarizer(s ExpenseSummarizer) *ExpenseHandler {
	h.summarizer = s
	return h
}

// NewExpenseHandler creates a new ExpenseHandler.
func NewExpenseHandler(expenseService services.ExpenseServiceInterface) *ExpenseHandler {
	return &ExpenseHandler{expenseService: expenseService, validator: validator.New()}
}

// contextIDs is a small helper that extracts and parses tenant_id and user_id in one call.
func contextIDs(c *gin.Context) (tenantID, userID sharedDomain.ID, ok bool) {
	raw, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}
	var err error
	tenantID, err = parseContextID(raw, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}
	rawU, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}
	userID, err = parseContextID(rawU, "user_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}
	ok = true
	return
}

func handleExpenseDomainError(c *gin.Context, err error, notFoundMsg string) bool {
	if domainErr, ok := err.(*sharedDomain.DomainError); ok {
		if domainErr.Type == "expense_not_found" {
			presentation.SendErrorResponse(c, http.StatusNotFound, notFoundMsg, err)
			return true
		}
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, string(domainErr.Type), domainErr.Message, nil)
		return true
	}
	return false
}

// CreateExpense creates a new expense.
// @Summary Create a new expense
// @Description Create a new expense record for the tenant
// @Tags Expenses
// @Accept json
// @Produce json
// @Param expense body dto.CreateExpenseRequest true "Expense data"
// @Success 201 {object} presentation.SuccessResponse{data=dto.ExpenseResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /expenses [post]
func (h *ExpenseHandler) CreateExpense(c *gin.Context) {
	var req dto.CreateExpenseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}
	tenantID, userID, ok := contextIDs(c)
	if !ok {
		return
	}
	incurredDate, err := dto.ParseFlexibleDate(req.IncurredDate)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid incurred_date format", err)
		return
	}
	svcReq := services.CreateExpenseRequest{
		Category:     domain.ExpenseCategory(req.Category),
		Subcategory:  req.Subcategory,
		Description:  req.Description,
		Reference:    req.Reference,
		Amount:       mustNewMoney(req.Amount.Amount, req.Amount.Currency),
		BearerType:   domain.ExpenseBearerType(req.BearerType),
		IncurredDate: incurredDate,
		Metadata:     req.Metadata,
		Line:         req.ExpenseLineDTO.ToDomain(),
	}
	if req.TaxAmount != nil {
		m := mustNewMoney(req.TaxAmount.Amount, req.TaxAmount.Currency)
		svcReq.TaxAmount = &m
	}
	if req.DueDate != nil {
		if d, err := dto.ParseFlexibleDate(*req.DueDate); err == nil {
			svcReq.DueDate = &d
		}
	}
	if req.BearerID != nil {
		id, err := sharedDomain.ParseID(*req.BearerID)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid bearer_id", err)
			return
		}
		svcReq.BearerID = &id
	}
	if err := parseOptionalIDPtr(c, req.PropertyID, "property_id", &svcReq.PropertyID); err != nil {
		return
	}
	if err := parseOptionalIDPtr(c, req.UnitID, "unit_id", &svcReq.UnitID); err != nil {
		return
	}
	if err := parseOptionalIDPtr(c, req.LeaseID, "lease_id", &svcReq.LeaseID); err != nil {
		return
	}
	if err := parseOptionalIDPtr(c, req.VendorID, "vendor_id", &svcReq.VendorID); err != nil {
		return
	}
	expense, err := h.expenseService.Create(c.Request.Context(), svcReq, tenantID, userID)
	if err != nil {
		if !handleExpenseDomainError(c, err, "Expense not found") {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to create expense", err)
		}
		return
	}
	presentation.SendSuccessResponse(c, http.StatusCreated, "Expense created successfully", dto.ExpenseToResponse(expense))
}

// GetExpense retrieves an expense by ID.
// @Summary Get expense by ID
// @Description Retrieve a specific expense by its ID
// @Tags Expenses
// @Produce json
// @Param id path string true "Expense ID"
// @Success 200 {object} presentation.SuccessResponse{data=dto.ExpenseResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /expenses/{id} [get]
func (h *ExpenseHandler) GetExpense(c *gin.Context) {
	rawID := c.Param("id")
	expenseID, err := sharedDomain.ParseID(rawID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid expense ID", err)
		return
	}
	rawT, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}
	tenantID, err := parseContextID(rawT, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}
	expense, err := h.expenseService.GetByID(c.Request.Context(), expenseID, tenantID)
	if err != nil {
		if !handleExpenseDomainError(c, err, "Expense not found") {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve expense", err)
		}
		return
	}
	resp := dto.ExpenseToResponse(expense)
	h.addOpenPayments(c, tenantID, []*dto.ExpenseResponse{resp})
	presentation.SendSuccessResponse(c, http.StatusOK, "Expense retrieved successfully", resp)
}

// ListExpenses lists expenses with filtering and pagination.
// @Summary List expenses
// @Description List expenses with optional filtering and pagination
// @Tags Expenses
// @Produce json
// @Param category query string false "Filter by category"
// @Param bearer_type query string false "Filter by bearer type"
// @Param bearer_id query string false "Filter by bearer ID"
// @Param property_id query string false "Filter by property ID"
// @Param vendor_id query string false "Filter by vendor ID"
// @Param status query string false "Filter by status"
// @Param source_type query string false "Filter by source type"
// @Param incurred_from query string false "Filter from incurred date (RFC3339)"
// @Param incurred_to query string false "Filter to incurred date (RFC3339)"
// @Param min_amount query number false "Minimum amount filter"
// @Param max_amount query number false "Maximum amount filter"
// @Param search query string false "Free-text search"
// @Param page query int false "Page number (default: 1)"
// @Param page_size query int false "Page size (default: 20, max: 100; limit is accepted too)"
// @Success 200 {object} presentation.SuccessResponse{data=presentation.PaginatedData}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /expenses [get]
func (h *ExpenseHandler) ListExpenses(c *gin.Context) {
	rawT, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}
	tenantID, err := parseContextID(rawT, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit := presentation.QueryPageSize(c, 20, 100) // page_size, or the older limit
	if page < 1 {
		page = 1
	}
	filter := domain.ExpenseFilter{Search: c.Query("search")}
	if v := c.Query("category"); v != "" {
		cat := domain.ExpenseCategory(v)
		filter.Category = &cat
	}
	if v := c.Query("bearer_type"); v != "" {
		bt := domain.ExpenseBearerType(v)
		filter.BearerType = &bt
	}
	if v := c.Query("bearer_id"); v != "" {
		id, err := sharedDomain.ParseID(v)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid bearer_id", err)
			return
		}
		filter.BearerID = &id
	}
	if v := c.Query("property_id"); v != "" {
		id, err := sharedDomain.ParseID(v)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid property_id", err)
			return
		}
		filter.PropertyID = &id
	}
	if v := c.Query("vendor_id"); v != "" {
		id, err := sharedDomain.ParseID(v)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid vendor_id", err)
			return
		}
		filter.VendorID = &id
	}
	if v := c.Query("status"); v != "" {
		st := domain.ExpenseStatus(v)
		filter.Status = &st
	}
	if v := c.Query("source_type"); v != "" {
		st := domain.ExpenseSourceType(v)
		filter.SourceType = &st
	}
	if v := c.Query("incurred_from"); v != "" {
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid incurred_from format", err)
			return
		}
		filter.IncurredFrom = &t
	}
	if v := c.Query("incurred_to"); v != "" {
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid incurred_to format", err)
			return
		}
		filter.IncurredTo = &t
	}
	// paid_from / paid_to (YYYY-MM-DD): the day a bill was paid (Payment Center History).
	for param, dst := range map[string]**time.Time{"paid_from": &filter.PaidFrom, "paid_to": &filter.PaidTo} {
		if v := c.Query(param); v != "" {
			t, err := time.Parse("2006-01-02", v)
			if err != nil {
				presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid "+param+" format", err)
				return
			}
			*dst = &t
		}
	}
	if v := c.Query("min_amount"); v != "" {
		f, err := strconv.ParseFloat(v, 64)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid min_amount", err)
			return
		}
		filter.MinAmount = &f
	}
	if v := c.Query("max_amount"); v != "" {
		f, err := strconv.ParseFloat(v, 64)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid max_amount", err)
			return
		}
		filter.MaxAmount = &f
	}
	expenses, total, err := h.expenseService.List(c.Request.Context(), tenantID, filter, page, limit)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list expenses", err)
		return
	}
	responses := make([]*dto.ExpenseResponse, len(expenses))
	for i, e := range expenses {
		responses[i] = dto.ExpenseToResponse(e)
	}
	h.addOpenPayments(c, tenantID, responses)
	if h.summarizer == nil {
		presentation.SendPaginatedResponse(c, "Expenses retrieved successfully", responses, total, page, limit)
		return
	}
	resp := expenseListWithTotal{PaginatedData: presentation.NewPaginatedData(responses, total, page, limit)}
	if _, sum, currency, err := h.summarizer.Summarize(c.Request.Context(), tenantID, filter); err == nil {
		resp.AmountTotal, resp.Currency = &sum, currency
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Expenses retrieved successfully", resp)
}

// expenseListWithTotal is the paginated list plus the total of every matching expense.
type expenseListWithTotal struct {
	presentation.PaginatedData
	AmountTotal *int64 `json:"amount_total,omitempty"`
	Currency    string `json:"currency,omitempty"`
}

// UpdateExpense updates a draft expense.
// @Summary Update expense
// @Description Update a draft expense's fields
// @Tags Expenses
// @Accept json
// @Produce json
// @Param id path string true "Expense ID"
// @Param expense body dto.UpdateExpenseRequest true "Fields to update"
// @Success 200 {object} presentation.SuccessResponse{data=dto.ExpenseResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /expenses/{id} [patch]
func (h *ExpenseHandler) UpdateExpense(c *gin.Context) {
	expenseID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid expense ID", err)
		return
	}
	var req dto.UpdateExpenseRequest
	// ShouldBindBodyWith (not ShouldBindJSON) so the body can also be peeked by
	// PatchExpense's action dispatcher before this field-update path runs.
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}
	tenantID, userID, ok := contextIDs(c)
	if !ok {
		return
	}
	svcReq := services.UpdateExpenseRequest{
		Description: req.Description,
		Reference:   req.Reference,
		Subcategory: req.Subcategory,
		Metadata:    req.Metadata,
	}
	if req.ExpenseLineDTO != nil {
		line := req.ExpenseLineDTO.ToDomain()
		svcReq.Line = &line
	}
	if req.Amount != nil {
		m := mustNewMoney(req.Amount.Amount, req.Amount.Currency)
		svcReq.Amount = &m
	}
	if req.TaxAmount != nil {
		m := mustNewMoney(req.TaxAmount.Amount, req.TaxAmount.Currency)
		svcReq.TaxAmount = &m
	}
	if req.DueDate != nil {
		if d, err := dto.ParseFlexibleDate(*req.DueDate); err == nil {
			svcReq.DueDate = &d
		}
	}
	expense, err := h.expenseService.Update(c.Request.Context(), expenseID, svcReq, tenantID, userID)
	if err != nil {
		if !handleExpenseDomainError(c, err, "Expense not found") {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update expense", err)
		}
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Expense updated successfully", dto.ExpenseToResponse(expense))
}

// PatchExpense handles PATCH /api/v1/expenses/:id.
//
// PATCH-with-action dispatcher: when the body carries an `action`
// (submit | approve | reject | mark-paid | void) it performs that state
// transition; otherwise it falls through to a partial field update. Supersedes
// the POST /expenses/:id/{submit,approve,reject,mark-paid,void} routes.
//
// @Summary Update expense or perform an expense action
// @Tags Expenses
// @Accept json
// @Produce json
// @Param id path string true "Expense ID"
// @Success 200 {object} presentation.SuccessResponse{data=dto.ExpenseResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /expenses/{id} [patch]
func (h *ExpenseHandler) PatchExpense(c *gin.Context) {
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
		h.UpdateExpense(c) // no action → partial field update
	case "submit":
		h.SubmitExpense(c)
	case "approve":
		h.ApproveExpense(c)
	case "reject":
		h.RejectExpense(c)
	case "mark-paid":
		h.MarkExpensePaid(c)
	case "void":
		h.VoidExpense(c)
	default:
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid action; expected submit, approve, reject, mark-paid, or void", nil)
	}
}

// DeleteExpense deletes a draft expense.
// @Summary Delete expense
// @Description Delete a draft expense
// @Tags Expenses
// @Produce json
// @Param id path string true "Expense ID"
// @Success 204 "No Content"
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /expenses/{id} [delete]
func (h *ExpenseHandler) DeleteExpense(c *gin.Context) {
	expenseID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid expense ID", err)
		return
	}
	tenantID, userID, ok := contextIDs(c)
	if !ok {
		return
	}
	if err := h.expenseService.Delete(c.Request.Context(), expenseID, tenantID, userID); err != nil {
		if !handleExpenseDomainError(c, err, "Expense not found") {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to delete expense", err)
		}
		return
	}
	c.Status(http.StatusNoContent)
}

// SubmitExpense transitions an expense to pending_approval.
// @Summary Submit expense for approval
// @Description Transition a draft expense to pending_approval status
// @Tags Expenses
// @Produce json
// @Param id path string true "Expense ID"
// @Success 200 {object} presentation.SuccessResponse{data=dto.ExpenseResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /expenses/{id}/submit [post]
func (h *ExpenseHandler) SubmitExpense(c *gin.Context) {
	expenseID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid expense ID", err)
		return
	}
	tenantID, userID, ok := contextIDs(c)
	if !ok {
		return
	}
	expense, err := h.expenseService.Submit(c.Request.Context(), expenseID, tenantID, userID)
	if err != nil {
		if !handleExpenseDomainError(c, err, "Expense not found") {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to submit expense", err)
		}
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Expense submitted successfully", dto.ExpenseToResponse(expense))
}

// ApproveExpense approves a pending expense.
// @Summary Approve expense
// @Description Approve a pending expense
// @Tags Expenses
// @Produce json
// @Param id path string true "Expense ID"
// @Success 200 {object} presentation.SuccessResponse{data=dto.ExpenseResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /expenses/{id}/approve [post]
func (h *ExpenseHandler) ApproveExpense(c *gin.Context) {
	expenseID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid expense ID", err)
		return
	}
	tenantID, userID, ok := contextIDs(c)
	if !ok {
		return
	}
	expense, err := h.expenseService.Approve(c.Request.Context(), expenseID, tenantID, userID)
	if err != nil {
		if !handleExpenseDomainError(c, err, "Expense not found") {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to approve expense", err)
		}
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Expense approved successfully", dto.ExpenseToResponse(expense))
}

// RejectExpense rejects a pending expense.
// @Summary Reject expense
// @Description Reject a pending expense with a reason
// @Tags Expenses
// @Accept json
// @Produce json
// @Param id path string true "Expense ID"
// @Param request body dto.RejectExpenseRequest true "Rejection reason"
// @Success 200 {object} presentation.SuccessResponse{data=dto.ExpenseResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /expenses/{id}/reject [post]
func (h *ExpenseHandler) RejectExpense(c *gin.Context) {
	expenseID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid expense ID", err)
		return
	}
	var req dto.RejectExpenseRequest
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}
	tenantID, userID, ok := contextIDs(c)
	if !ok {
		return
	}
	svcReq := services.RejectExpenseRequest{Reason: req.Reason}
	expense, err := h.expenseService.Reject(c.Request.Context(), expenseID, svcReq, tenantID, userID)
	if err != nil {
		if !handleExpenseDomainError(c, err, "Expense not found") {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to reject expense", err)
		}
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Expense rejected successfully", dto.ExpenseToResponse(expense))
}

// MarkExpensePaid marks an approved expense as paid.
// @Summary Mark expense as paid
// @Description Mark an approved expense as paid
// @Tags Expenses
// @Accept json
// @Produce json
// @Param id path string true "Expense ID"
// @Param request body dto.MarkExpensePaidRequest true "Payment date"
// @Success 200 {object} presentation.SuccessResponse{data=dto.ExpenseResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /expenses/{id}/mark-paid [post]
func (h *ExpenseHandler) MarkExpensePaid(c *gin.Context) {
	expenseID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid expense ID", err)
		return
	}
	var req dto.MarkExpensePaidRequest
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}
	paidAt, err := time.Parse(time.RFC3339, req.PaidAt)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid paid_at format, use RFC3339", err)
		return
	}
	tenantID, userID, ok := contextIDs(c)
	if !ok {
		return
	}
	svcReq := services.MarkExpensePaidRequest{
		PaidAt:           paidAt.UTC(),
		Channel:          req.Channel,
		ChannelDetail:    req.ChannelDetail,
		PaymentReference: req.PaymentReference,
	}
	expense, err := h.expenseService.MarkPaid(c.Request.Context(), expenseID, svcReq, tenantID, userID)
	if err != nil {
		if !handleExpenseDomainError(c, err, "Expense not found") {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to mark expense as paid", err)
		}
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Expense marked as paid successfully", dto.ExpenseToResponse(expense))
}

// VoidExpense voids an approved or paid expense.
// @Summary Void expense
// @Description Void an approved or paid expense with a reason
// @Tags Expenses
// @Accept json
// @Produce json
// @Param id path string true "Expense ID"
// @Param request body dto.VoidExpenseRequest true "Void reason"
// @Success 200 {object} presentation.SuccessResponse{data=dto.ExpenseResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /expenses/{id}/void [post]
func (h *ExpenseHandler) VoidExpense(c *gin.Context) {
	expenseID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid expense ID", err)
		return
	}
	var req dto.VoidExpenseRequest
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}
	tenantID, userID, ok := contextIDs(c)
	if !ok {
		return
	}
	svcReq := services.VoidExpenseRequest{Reason: req.Reason}
	expense, err := h.expenseService.Void(c.Request.Context(), expenseID, svcReq, tenantID, userID)
	if err != nil {
		if !handleExpenseDomainError(c, err, "Expense not found") {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to void expense", err)
		}
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Expense voided successfully", dto.ExpenseToResponse(expense))
}

// AttachExpenseReceipt attaches a file to an expense.
// @Summary Attach receipt to expense
// @Description Attach a file ID as a receipt to the expense
// @Tags Expenses
// @Accept json
// @Produce json
// @Param id path string true "Expense ID"
// @Param request body dto.AttachReceiptRequest true "File ID"
// @Success 200 {object} presentation.SuccessResponse{data=dto.ExpenseResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /expenses/{id}/receipts [post]
func (h *ExpenseHandler) AttachExpenseReceipt(c *gin.Context) {
	expenseID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid expense ID", err)
		return
	}
	var req dto.AttachReceiptRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}
	fileID, err := sharedDomain.ParseID(req.FileID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid file_id", err)
		return
	}
	tenantID, userID, ok := contextIDs(c)
	if !ok {
		return
	}
	expense, err := h.expenseService.AttachReceipt(c.Request.Context(), expenseID, fileID, tenantID, userID)
	if err != nil {
		if !handleExpenseDomainError(c, err, "Expense not found") {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to attach receipt", err)
		}
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Receipt attached successfully", dto.ExpenseToResponse(expense))
}

// RemoveExpenseReceipt removes a receipt from an expense.
// @Summary Remove receipt from expense
// @Description Remove a specific file from the expense's receipts
// @Tags Expenses
// @Produce json
// @Param id path string true "Expense ID"
// @Param file_id path string true "File ID"
// @Success 204 "No Content"
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /expenses/{id}/receipts/{file_id} [delete]
func (h *ExpenseHandler) RemoveExpenseReceipt(c *gin.Context) {
	expenseID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid expense ID", err)
		return
	}
	fileID, err := sharedDomain.ParseID(c.Param("file_id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid file_id", err)
		return
	}
	tenantID, userID, ok := contextIDs(c)
	if !ok {
		return
	}
	_, err = h.expenseService.RemoveReceipt(c.Request.Context(), expenseID, fileID, tenantID, userID)
	if err != nil {
		if !handleExpenseDomainError(c, err, "Expense not found") {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to remove receipt", err)
		}
		return
	}
	c.Status(http.StatusNoContent)
}

// GetExpenseStatistics returns expense statistics for the tenant.
//
// Deprecated: superseded by POST /api/v1/analytics/agency/reports with
// report_type="expenses_by_bearer", which provides the same aggregation
// plus per-bearer / per-year breakdowns. Will be removed in a future release.
//
// @Summary Get expense statistics
// @Description [DEPRECATED — use POST /api/v1/analytics/agency/reports with report_type="expenses_by_bearer"] Retrieve aggregate expense statistics for the tenant. Optional ?from=YYYY-MM-DD&to=YYYY-MM-DD (defaults to last 12 months).
// @Tags Expenses
// @Deprecated
// @Produce json
// @Param from query string false "Start date YYYY-MM-DD (default: 12 months ago)"
// @Param to   query string false "End date YYYY-MM-DD (default: today)"
// @Param bearer_type query string false "Only expenses this party bears (owner, renter, agency, ...)"
// @Param bearer_id   query string false "Only expenses borne by this party (e.g. an owner id)"
// @Success 200 {object} presentation.SuccessResponse{data=dto.ExpenseStatisticsResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /expenses/statistics [get]
func (h *ExpenseHandler) GetExpenseStatistics(c *gin.Context) {
	// RFC 8594 deprecation signaling — points clients at the agency-rollup successor.
	c.Header("Deprecation", "true")
	c.Header("Sunset", "Wed, 31 Dec 2026 23:59:59 GMT")
	c.Header("Link", `</api/v1/analytics/agency/reports>; rel="successor-version"`)

	rawT, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}
	tenantID, err := parseContextID(rawT, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	var from, to time.Time
	if v := c.Query("from"); v != "" {
		if from, err = time.Parse("2006-01-02", v); err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid from date, use YYYY-MM-DD", err)
			return
		}
	}
	if v := c.Query("to"); v != "" {
		if to, err = time.Parse("2006-01-02", v); err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid to date, use YYYY-MM-DD", err)
			return
		}
	}

	// bearer_type / bearer_id narrow every figure to what one party bears (an owner's
	// Expenses tab); without them the statistics cover the whole agency.
	statsCtx := c.Request.Context()
	var scopeType domain.ExpenseBearerType
	var scopeID *sharedDomain.ID
	if v := c.Query("bearer_type"); v != "" {
		scopeType = domain.ExpenseBearerType(v)
		if !scopeType.IsValid() {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_bearer_type", "Invalid bearer_type", nil)
			return
		}
	}
	if v := c.Query("bearer_id"); v != "" {
		id, err := sharedDomain.ParseID(v)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid bearer_id", err)
			return
		}
		scopeID = &id
	}
	statsCtx = domain.WithExpenseBearerScope(statsCtx, scopeType, scopeID)

	stats, err := h.expenseService.GetStatistics(statsCtx, tenantID, from, to)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve expense statistics", err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Expense statistics retrieved successfully", dto.ExpenseStatisticsToResponse(stats))
}

// parseOptionalIDPtr parses an optional UUID string pointer into a *sharedDomain.ID.
// Writes an error response and returns a non-nil error on failure.
func parseOptionalIDPtr(c *gin.Context, raw *string, field string, dst **sharedDomain.ID) error {
	if raw == nil {
		return nil
	}
	id, err := sharedDomain.ParseID(*raw)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid "+field, err)
		return err
	}
	*dst = &id
	return nil
}

// mustNewMoney converts a user-entered major-unit amount to the internal Money
// representation using the currency's ISO 4217 exponent. For XOF (exponent=0)
// the value is stored as-is; for USD (exponent=2) it's multiplied by 100.
// This replaces the previous hardcoded `int64(amount * 100)` which was wrong
// for zero-decimal currencies like XOF.
func mustNewMoney(amount float64, currency string) sharedDomain.Money {
	m, _ := sharedDomain.NewMoney(amount, currency)
	return m
}
