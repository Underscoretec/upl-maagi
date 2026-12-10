package handlers

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/financial/application/services"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// InvoiceSettlementHandler exposes the invoice-first payment-recording path:
// record a received payment for a renter and correlate it to their open
// invoices (allocate → settle → overpayment→credit).
type InvoiceSettlementHandler struct {
	svc    *services.InvoicePaymentService
	logger sharedDomain.Logger
}

// NewInvoiceSettlementHandler constructs the handler.
func NewInvoiceSettlementHandler(svc *services.InvoicePaymentService, logger sharedDomain.Logger) *InvoiceSettlementHandler {
	return &InvoiceSettlementHandler{svc: svc, logger: logger}
}

type recordInvoicePaymentRequest struct {
	ClientID    sharedDomain.ID    `json:"client_id"`
	InvoiceID   *sharedDomain.ID   `json:"invoice_id"`
	Amount      sharedDomain.Money `json:"amount"`
	Method      string             `json:"method"`
	ReceiptRef  string             `json:"receipt_ref"`
	Description string             `json:"description"`
	PaidAt      *time.Time         `json:"paid_at"`
	// GenerateReceipt renders the receipt PDF as soon as the payment completes
	// (default true; the numbered receipt is issued either way).
	GenerateReceipt *bool `json:"generate_receipt"`
	// LeaseID: the lease the payment is for, when it settles no specific
	// invoice (an advance). Without an invoice the payment settles the renter's
	// open invoices oldest first and the rest becomes their credit.
	LeaseID *sharedDomain.ID `json:"lease_id"`
	// Cheque details, for a cheque payment.
	ChequeBank   string  `json:"cheque_bank"`
	ChequeNumber string  `json:"cheque_number"`
	ChequeScanID *string `json:"cheque_scan_id"`
	// CollectionAccountID: the agency collection account the payment was
	// received in (optional).
	CollectionAccountID *sharedDomain.ID `json:"collection_account_id"`
}

type clearInvoicePaymentRequest struct {
	Action string `json:"action"`
	Reason string `json:"reason"`
	// Reference and Notes (action=clear): the bank's clearance reference and
	// the agent's notes, kept on the payment's status history.
	Reference string `json:"reference"`
	Notes     string `json:"notes"`
}

// clearanceDetails joins the clearance reference and notes for the status history.
func clearanceDetails(reference, notes string) string {
	parts := []string{}
	if r := strings.TrimSpace(reference); r != "" {
		parts = append(parts, "reference: "+r)
	}
	if n := strings.TrimSpace(notes); n != "" {
		parts = append(parts, "notes: "+n)
	}
	return strings.Join(parts, "; ")
}

// RecordPayment handles POST /api/v1/payments/invoice-settlement.
func (h *InvoiceSettlementHandler) RecordPayment(c *gin.Context) {
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "unauthorized", "Tenant ID not found in context", nil)
		return
	}
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "unauthorized", "User ID not found in context", nil)
		return
	}

	var req recordInvoicePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_request", "Invalid request body", err)
		return
	}
	if req.ClientID.IsEmpty() {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_request", "client_id is required", nil)
		return
	}

	in := services.RecordInvoicePaymentInput{
		TenantID:    tenantID.(sharedDomain.ID),
		ClientID:    req.ClientID,
		InvoiceID:   req.InvoiceID,
		By:          userID.(sharedDomain.ID),
		Amount:      req.Amount,
		Method:      req.Method,
		ReceiptRef:  req.ReceiptRef,
		Description: req.Description,
	}
	in.GenerateReceipt = req.GenerateReceipt == nil || *req.GenerateReceipt
	in.LeaseID = req.LeaseID
	in.ChequeBank, in.ChequeNumber, in.ChequeScanID = req.ChequeBank, req.ChequeNumber, req.ChequeScanID
	in.CollectionAccountID = req.CollectionAccountID
	if req.PaidAt != nil {
		in.PaidAt = *req.PaidAt
	}

	result, err := h.svc.RecordInvoicePayment(c.Request.Context(), in)
	if err != nil {
		var domErr *sharedDomain.DomainError
		if errors.As(err, &domErr) {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, domErr.Type, domErr.Message, nil)
			return
		}
		if h.logger != nil {
			h.logger.Error("RecordInvoicePayment failed", sharedDomain.Field{Key: "error", Value: err.Error()})
		}
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "recording_failed", "Failed to record invoice payment", err)
		return
	}

	msg := "Invoice payment recorded"
	if result.PendingClearance {
		msg = "Payment staged for clearance"
	}
	presentation.SendSuccessResponse(c, http.StatusCreated, msg, result)
}

// PatchPayment handles PATCH /api/v1/payments/invoice-settlement/:paymentId —
// a PATCH-with-action dispatcher for a staged invoice-mode payment:
//   - {action:"clear"}   settle the invoice once the cheque/bank funds clear
//     (universal-clearance parity with schedule-mode PATCH /rent-payments/:id).
//   - {action:"reverse"} cancel a still-pending staged cheque (won't clear /
//     recorded in error) — the invoice was never settled, so it's a clean cancel.
func (h *InvoiceSettlementHandler) PatchPayment(c *gin.Context) {
	tenantIDVal, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "unauthorized", "Tenant ID not found in context", nil)
		return
	}
	userIDVal, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "unauthorized", "User ID not found in context", nil)
		return
	}

	paymentID, err := sharedDomain.ParseID(c.Param("paymentId"))
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_request", "Invalid payment id", err)
		return
	}

	var req clearInvoicePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_request", "Invalid request body", err)
		return
	}

	tenantID := tenantIDVal.(sharedDomain.ID)
	userID := userIDVal.(sharedDomain.ID)

	var (
		result  services.RecordInvoicePaymentResult
		okMsg   string
		failMsg string
		failErr string
	)
	switch req.Action {
	case "clear":
		result, err = h.svc.ClearInvoiceSettlement(c.Request.Context(), paymentID, tenantID, userID, clearanceDetails(req.Reference, req.Notes))
		okMsg, failMsg, failErr = "Invoice payment cleared", "Failed to clear invoice payment", "clearance_failed"
	case "reverse":
		result, err = h.svc.ReverseInvoiceSettlement(c.Request.Context(), paymentID, tenantID, userID, req.Reason)
		okMsg, failMsg, failErr = "Invoice payment reversed", "Failed to reverse invoice payment", "reversal_failed"
	default:
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_request", "Unsupported action; expected 'clear' or 'reverse'", nil)
		return
	}

	if err != nil {
		var domErr *sharedDomain.DomainError
		if errors.As(err, &domErr) {
			status := http.StatusBadRequest
			if domErr.Type == "payment_not_found" {
				status = http.StatusNotFound
			}
			presentation.SendErrorResponseWithCode(c, status, domErr.Type, domErr.Message, nil)
			return
		}
		if h.logger != nil {
			h.logger.Error(failMsg, sharedDomain.Field{Key: "error", Value: err.Error()})
		}
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, failErr, failMsg, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, okMsg, result)
}
