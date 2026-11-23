package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	authServices "maagi/internal/modules/auth/application/services"
	"maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/modules/rental/presentation/dto"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// SetAuthzService wires the authorization service into PaymentHandler so that
// PatchPayment can perform per-action permission checks via RBAC. When unset
// the handler falls through to a permissive mode (tests + unwired envs).
func (h *PaymentHandler) SetAuthzService(svc *authServices.AuthorizationService) {
	h.authzService = svc
}

// checkPermission returns true when the calling user has the given resource:action
// permission. When authzService is not wired it always returns true (permissive).
func (h *PaymentHandler) checkPermission(c *gin.Context, userID domain.ID, resource, action string) (bool, error) {
	if h.authzService == nil {
		return true, nil
	}
	return h.authzService.CanAccessResource(c.Request.Context(), userID, resource, action)
}

// PatchPayment is the unified state-transition dispatcher for rent payments.
// It accepts an action field in the JSON body and routes to the appropriate
// service method. All five actions are supported from day one:
//
//   - clear         → PaymentService.Clear       (lease:payment:clear)
//   - reverse       → PaymentService.Reverse     (lease:payment:reverse)
//   - process       → PaymentService.ProcessPayment  (financial:write)
//   - apply_late_fee → PaymentService.ApplyLateFee   (financial:write)
//   - refund        → PaymentService.RefundPayment   (financial:write)
//
// @Summary Transition a rent payment (action dispatcher)
// @Description Apply a state transition to a rent payment. The action field selects the operation: clear, reverse, process, apply_late_fee, or refund. Free-form field edits without an action are not yet supported.
// @Tags rental-payments
// @Accept json
// @Produce json
// @Param id path string true "Payment ID (UUID)"
// @Param body body dto.PatchPaymentRequest true "Transition payload"
// @Success 200 {object} services.PaymentResponse
// @Failure 400 {object} presentation.APIErrorResponse "UNKNOWN_ACTION | NOT_IMPLEMENTED | BODY_MIXES_TRANSITION_AND_EDIT | INVALID_PAYLOAD"
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 403 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 409 {object} presentation.APIErrorResponse "PAYMENT_ALREADY_REVERSED | PAYMENT_NOT_PENDING_CLEARANCE"
// @Failure 422 {object} presentation.APIErrorResponse "INVALID_STATEMENT_TRANSITION"
// @Security BearerAuth
// @Router /rent-payments/{id} [patch]
func (h *PaymentHandler) PatchPayment(c *gin.Context) {
	// --- Parse path param ---
	paymentID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_PAYMENT_ID",
			"Invalid payment ID", err)
		return
	}

	// --- Extract JWT context ---
	tenantID, err := getTenantIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "TENANT_NOT_FOUND",
			"Tenant not found", err)
		return
	}

	userID, err := getUserIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "USER_NOT_AUTHENTICATED",
			"User not authenticated", err)
		return
	}

	// --- Bind body ---
	var req dto.PatchPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_PAYLOAD",
			"Invalid request payload", err)
		return
	}

	// --- Guard: mixed action + edit fields ---
	// When an action is present, the body must not include fields that belong to
	// a different action family. isActionFieldsOnly enforces this per-action.
	if req.Action != "" && req.HasEditFields() && !isActionFieldsOnly(req) {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
			"BODY_MIXES_TRANSITION_AND_EDIT",
			"Request body mixes a state transition action with unsupported edit fields; "+
				"include only the fields relevant to the chosen action", nil)
		return
	}

	// --- Dispatch ---
	switch req.Action {
	case "clear":
		h.dispatchClear(c, paymentID, tenantID, userID, req)

	case "reverse":
		h.dispatchReverse(c, paymentID, tenantID, userID, req)

	case "process":
		h.dispatchProcess(c, paymentID, tenantID, userID, req)

	case "apply_late_fee":
		h.dispatchApplyLateFee(c, paymentID, tenantID, userID, req)

	case "refund":
		h.dispatchRefund(c, paymentID, tenantID, userID, req)

	case "":
		// action="" means caller wants a free-form field edit — not yet supported.
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
			"NOT_IMPLEMENTED",
			"Free-form field edits via PATCH are not yet supported; provide an action field", nil)

	default:
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
			"UNKNOWN_ACTION",
			"Unknown action '"+req.Action+"'; supported actions: clear, reverse, process, apply_late_fee, refund", nil)
	}
}

// isActionFieldsOnly returns true when the request body contains no fields that
// are foreign to the chosen action — i.e. the body doesn't mix action families.
// This is intentionally lenient: shared fields (notes) are allowed for all actions.
func isActionFieldsOnly(req dto.PatchPaymentRequest) bool {
	switch req.Action {
	case "clear":
		// clear only touches clearance_reference + notes; reject process/refund/late-fee fields
		return req.Reason == "" &&
			req.Amount == nil &&
			req.Currency == "" &&
			req.PaymentMethod == "" &&
			req.Reference == "" &&
			req.Description == "" &&
			req.ProcessedAt == nil &&
			req.LateFeeAmount == nil &&
			req.RefundAmount == nil &&
			req.OverpaymentPolicy == ""
	case "reverse":
		// reverse only touches reason + notes
		return req.ClearanceReference == "" &&
			req.Amount == nil &&
			req.Currency == "" &&
			req.PaymentMethod == "" &&
			req.Reference == "" &&
			req.Description == "" &&
			req.ProcessedAt == nil &&
			req.LateFeeAmount == nil &&
			req.RefundAmount == nil &&
			req.OverpaymentPolicy == ""
	case "process":
		// process accepts overpayment_policy as a process-action field.
		return req.ClearanceReference == "" &&
			req.Reason == "" &&
			req.LateFeeAmount == nil &&
			req.RefundAmount == nil
	case "apply_late_fee":
		// apply_late_fee fields: late_fee_amount, currency (for denomination), notes
		return req.ClearanceReference == "" &&
			req.Reason == "" &&
			req.Amount == nil &&
			req.PaymentMethod == "" &&
			req.Reference == "" &&
			req.Description == "" &&
			req.ProcessedAt == nil &&
			req.RefundAmount == nil &&
			req.OverpaymentPolicy == ""
	case "refund":
		// refund fields: refund_amount, currency (for denomination), reason, notes
		return req.ClearanceReference == "" &&
			req.Amount == nil &&
			req.PaymentMethod == "" &&
			req.Reference == "" &&
			req.Description == "" &&
			req.ProcessedAt == nil &&
			req.LateFeeAmount == nil &&
			req.OverpaymentPolicy == ""
	}
	return true
}

// dispatchClear handles action == "clear".
func (h *PaymentHandler) dispatchClear(c *gin.Context, paymentID, tenantID, userID domain.ID, req dto.PatchPaymentRequest) {
	allowed, err := h.checkPermission(c, userID, "lease:payment", "clear")
	if err != nil || !allowed {
		presentation.SendErrorResponseWithCode(c, http.StatusForbidden,
			"FORBIDDEN", "You do not have permission to clear payments", nil)
		return
	}

	svcReq := services.ClearPaymentRequest{
		PaymentID:          paymentID,
		ClearanceReference: req.ClearanceReference,
		Notes:              req.Notes,
	}

	// Per-cheque selective clearance: when event_id is present on the body,
	// only that pending_recorded event is settled. Otherwise the row's full
	// pending amount clears in one operation (legacy bulk behavior).
	if req.EventID != "" {
		eventID, parseErr := domain.ParseID(req.EventID)
		if parseErr != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				"INVALID_EVENT_ID", "event_id must be a valid UUID", parseErr)
			return
		}
		svcReq.EventID = &eventID
	}

	resp, err := h.paymentService.Clear(c.Request.Context(), svcReq, tenantID, userID)
	if err != nil {
		h.mapClearanceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Payment cleared successfully", resp)
}

// dispatchReverse handles action == "reverse".
func (h *PaymentHandler) dispatchReverse(c *gin.Context, paymentID, tenantID, userID domain.ID, req dto.PatchPaymentRequest) {
	allowed, err := h.checkPermission(c, userID, "lease:payment", "reverse")
	if err != nil || !allowed {
		presentation.SendErrorResponseWithCode(c, http.StatusForbidden,
			"FORBIDDEN", "You do not have permission to reverse payments", nil)
		return
	}

	svcReq := services.ReversePaymentRequest{
		PaymentID: paymentID,
		Reason:    req.Reason,
		Notes:     req.Notes,
	}

	resp, err := h.paymentService.Reverse(c.Request.Context(), svcReq, tenantID, userID)
	if err != nil {
		h.mapClearanceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Payment reversed successfully", resp)
}

// dispatchProcess handles action == "process", delegating to the existing
// ProcessPayment service method. Wave 3.5 owns the legacy POST handler.
//
// Phase 3 contract addition: overpayment_policy is validated here at the
// HTTP edge. Service-layer matcher integration (split applications across
// periods, hold-as-credit on lease) ships in Phase 3b alongside the
// extended PaymentResponse shape — current dispatch preserves today's
// "overpaid status with full amount on this row" behaviour when the
// policy field is absent or set to the default.
func (h *PaymentHandler) dispatchProcess(c *gin.Context, paymentID, tenantID, userID domain.ID, req dto.PatchPaymentRequest) {
	allowed, err := h.checkPermission(c, userID, "financial", "write")
	if err != nil || !allowed {
		presentation.SendErrorResponseWithCode(c, http.StatusForbidden,
			"FORBIDDEN", "You do not have permission to process payments", nil)
		return
	}

	// Validate overpayment_policy enum at the edge (empty = legacy default).
	if req.OverpaymentPolicy != "" &&
		req.OverpaymentPolicy != "apply-to-next" &&
		req.OverpaymentPolicy != "hold-as-credit" {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
			"INVALID_OVERPAYMENT_POLICY",
			"overpayment_policy must be 'apply-to-next' or 'hold-as-credit'", nil)
		return
	}

	var notesPtr *string
	if req.Notes != "" {
		notes := req.Notes
		notesPtr = &notes
	}
	svcReq := services.ProcessPaymentRequest{
		PaymentID:           paymentID,
		AmountPaid:          req.ResolveAmountPaid(),
		PaymentMethod:       req.PaymentMethod,
		TransactionID:       req.ResolveTransactionID(),
		ChequeBank:          req.ChequeBank,
		ChequeNumber:        req.ChequeNumber,
		ChequeScanID:        req.ChequeScanID,
		Notes:               notesPtr,
		OverpaymentPolicy:   rentalDomain.OverpaymentPolicy(req.OverpaymentPolicy),
		AutoGenerateReceipt: req.AutoGenerateReceipt,
	}

	// Phase 4 — when the caller opted-in to overpayment handling, route
	// through ProcessPaymentWithOverpayment so the matcher orchestrates
	// the split (apply-to-next bootstraps the next-period row; hold-as-
	// credit parks the excess on lease.credit_balance). When the policy
	// is empty, we delegate to the legacy ProcessPayment path inside the
	// new method, preserving today's "mark this row overpaid" behaviour
	// for callers that haven't migrated.
	if req.OverpaymentPolicy != "" {
		splitResp, err := h.paymentService.ProcessPaymentWithOverpayment(
			c.Request.Context(), svcReq, tenantID, userID)
		if err != nil {
			switch err {
			case services.ErrPaymentNotFound:
				presentation.SendErrorResponseWithCode(c, http.StatusNotFound,
					"PAYMENT_NOT_FOUND", "Payment not found", err)
			default:
				presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError,
					"PROCESS_FAILED", "Failed to process payment", err)
			}
			return
		}
		presentation.SendSuccessResponse(c, http.StatusOK, "Payment processed successfully", splitResp)
		return
	}

	resp, err := h.paymentService.ProcessPayment(c.Request.Context(), svcReq, tenantID, userID)
	if err != nil {
		switch err {
		case services.ErrPaymentNotFound:
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound,
				"PAYMENT_NOT_FOUND", "Payment not found", err)
		case services.ErrPaymentAlreadyPaid:
			presentation.SendErrorResponseWithCode(c, http.StatusConflict,
				"PAYMENT_ALREADY_PAID", "Payment is already paid", err)
		case services.ErrInvalidPaymentAmount:
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				"INVALID_PAYMENT_AMOUNT", "Invalid payment amount", err)
		default:
			presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError,
				"PROCESS_FAILED", "Failed to process payment", err)
		}
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Payment processed successfully", resp)
}

// dispatchApplyLateFee handles action == "apply_late_fee".
func (h *PaymentHandler) dispatchApplyLateFee(c *gin.Context, paymentID, tenantID, userID domain.ID, req dto.PatchPaymentRequest) {
	allowed, err := h.checkPermission(c, userID, "financial", "write")
	if err != nil || !allowed {
		presentation.SendErrorResponseWithCode(c, http.StatusForbidden,
			"FORBIDDEN", "You do not have permission to apply late fees", nil)
		return
	}

	svcReq := services.ApplyLateFeeRequest{
		PaymentID:     paymentID,
		LateFeeAmount: req.ResolveLateFeeAmount(),
	}

	resp, err := h.paymentService.ApplyLateFee(c.Request.Context(), svcReq, tenantID, userID)
	if err != nil {
		if err == services.ErrPaymentNotFound {
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound,
				"PAYMENT_NOT_FOUND", "Payment not found", err)
			return
		}
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError,
			"APPLY_LATE_FEE_FAILED", "Failed to apply late fee", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Late fee applied successfully", resp)
}

// dispatchRefund handles action == "refund".
func (h *PaymentHandler) dispatchRefund(c *gin.Context, paymentID, tenantID, userID domain.ID, req dto.PatchPaymentRequest) {
	allowed, err := h.checkPermission(c, userID, "financial", "write")
	if err != nil || !allowed {
		presentation.SendErrorResponseWithCode(c, http.StatusForbidden,
			"FORBIDDEN", "You do not have permission to refund payments", nil)
		return
	}

	svcReq := services.RefundPaymentRequest{
		PaymentID:    paymentID,
		RefundAmount: req.ResolveRefundAmount(),
		Reason:       req.Reason,
	}

	resp, err := h.paymentService.RefundPayment(c.Request.Context(), svcReq, tenantID, userID)
	if err != nil {
		if err == services.ErrPaymentNotFound {
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound,
				"PAYMENT_NOT_FOUND", "Payment not found", err)
			return
		}
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError,
			"REFUND_FAILED", "Failed to process refund", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Payment refunded successfully", resp)
}

// mapClearanceError translates clearance-specific service errors to HTTP
// responses. Used by both dispatchClear and dispatchReverse.
func (h *PaymentHandler) mapClearanceError(c *gin.Context, err error) {
	switch err {
	case services.ErrPaymentNotFound:
		presentation.SendErrorResponseWithCode(c, http.StatusNotFound,
			"PAYMENT_NOT_FOUND", "Payment not found", err)
	case services.ErrPaymentAlreadyReversed:
		// 409 — payment was already reversed; Wave 2.5 may map this to
		// statement_already_superseded in a future iteration.
		presentation.SendErrorResponseWithCode(c, http.StatusConflict,
			"PAYMENT_ALREADY_REVERSED", "Payment has already been reversed", err)
	case services.ErrPaymentNotPendingClearance:
		presentation.SendErrorResponseWithCode(c, http.StatusConflict,
			"PAYMENT_NOT_PENDING_CLEARANCE",
			"Payment is not in pending clearance state and cannot be cleared", err)
	default:
		// Propagate domain errors (statement_already_superseded → 409,
		// invalid_statement_transition → 422) when they surface from Reverse.
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError,
			"CLEARANCE_FAILED", "Failed to process clearance operation", err)
	}
}
