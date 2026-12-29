package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"maagi/internal/modules/tax/application/services"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// TaxReceiptHandler serves the DGI receipts of property tax P0.4d. It reuses the fiscal handler's auth, error and
// binding helpers; errors carry a stable code.
type TaxReceiptHandler struct {
	*FiscalHandler
	receipts *services.TaxReceiptService
}

// NewTaxReceiptHandler creates the handler.
func NewTaxReceiptHandler(receipts *services.TaxReceiptService, country TenantCountryFunc) *TaxReceiptHandler {
	return &TaxReceiptHandler{FiscalHandler: &FiscalHandler{country: country, validator: validator.New()}, receipts: receipts}
}

// Create godoc
// @Summary Record a DGI receipt
// @Description Records a DGI receipt (quittance) with the payments it proves, or from its file alone. number as printed (unique per accounting post), receipt_date (YYYY-MM-DD), accounting_post, amount as printed (minor units), currency (defaults to the payments', the taxpayer's, then the country's), payment_mode, payment_reference, payer_name, taxpayer_profile_id, file_id (files module), dgi_link (the QR link), notes and payments: [{allocation_id or payment_id, amount, article_number}]. allocation_id is a Payment Center payment's allocation that was sent; payment_id a payment by the owner (a row, or the payment_id of the payment, which takes all its rows). amount defaults to the payment's own. The payments must be at the receipt's accounting post and proven by no other receipt. The lines need not add up to the receipt's amount: the gap is returned. Each payment shows receipt_status received. Without payments the receipt needs file_id and is recorded as to_complete. The QR code of file_id is read at once: a link of the country's authority is kept as dgi_link and its receipt number fills number (a number typed must be the same: tax.receipt.link_number_mismatch). Where the country has the receipt lookup and it is on for the agency, the receipt is stored reading and read from the authority in the background (only the link is sent): verified by the DGI when everything matches, else received or to_complete with lookup_issues saying what did not match. Raises tax.receipt.recorded. Error codes tax.receipt.duplicate, tax.receipt.payment_not_found, tax.receipt.payment_already_proven, tax.receipt.other_post, tax.receipt.payments_required, tax.receipt.number_required, tax.receipt.date_required, tax.receipt.invalid_line, tax.receipt.taxpayer_not_found, tax.receipt.link_number_mismatch. Requires tax:manage.
// @Tags Tax Receipts
// @Param body body services.CreateReceiptRequest true "Receipt"
// @Security BearerAuth
// @Router /api/v1/tax/receipts [post]
func (h *TaxReceiptHandler) Create(c *gin.Context) {
	userID, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	var req services.CreateReceiptRequest
	if !h.bind(c, &req) {
		return
	}
	res, err := h.receipts.Create(c.Request.Context(), tenantID, h.country(c, tenantID), req, userID)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusCreated, "ok", res)
}

// List godoc
// @Summary DGI receipts
// @Description One page of receipts, newest receipt date first, without their lines (line_count, lines_total and gap instead). Filters: accounting_post, status (reading, to_complete, received, verified), file_missing (true: receipts without their file), taxpayer_profile_id, date_from and date_to (YYYY-MM-DD, on the receipt's date), search (the receipt's number). Requires tax:view.
// @Tags Tax Receipts
// @Security BearerAuth
// @Router /api/v1/tax/receipts [get]
func (h *TaxReceiptHandler) List(c *gin.Context) {
	_, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	var pp presentation.PaginationParams
	if err := c.ShouldBindQuery(&pp); err != nil {
		h.badRequest(c, "tax.invalid_request", err)
		return
	}
	pp.Defaults()
	q := services.ReceiptListQuery{AccountingPost: strings.TrimSpace(c.Query("accounting_post")), Status: strings.TrimSpace(c.Query("status")),
		Search: strings.TrimSpace(c.Query("search")), Offset: pp.Offset(), Limit: pp.PageSize}
	switch q.Status {
	case "", "reading", "to_complete", "received", "verified":
	default:
		h.badRequest(c, "tax.invalid_status", nil)
		return
	}
	if v := strings.TrimSpace(c.Query("file_missing")); v != "" {
		missing, err := strconv.ParseBool(v)
		if err != nil {
			h.badRequest(c, "tax.invalid_request", err)
			return
		}
		q.FileMissing = &missing
	}
	if v := c.Query("taxpayer_profile_id"); v != "" {
		id, err := sharedDomain.ParseID(v)
		if err != nil {
			h.badRequest(c, "tax.invalid_id", err)
			return
		}
		q.TaxpayerProfileID = &id
	}
	for name, dst := range map[string]**time.Time{"date_from": &q.DateFrom, "date_to": &q.DateTo} {
		if v := strings.TrimSpace(c.Query(name)); v != "" {
			t, err := time.Parse("2006-01-02", v)
			if err != nil {
				h.badRequest(c, "tax.invalid_request", err)
				return
			}
			*dst = &t
		}
	}
	items, total, err := h.receipts.List(c.Request.Context(), tenantID, q)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendPaginatedResponse(c, "ok", items, total, pp.Page, pp.PageSize)
}

// Candidates godoc
// @Summary Payments a receipt may be given
// @Description The payments no receipt proves yet: the sent Payment Center payments (kind allocation) and the completed payments by the owner (kind payment), newest first, up to 500, each with the owner, tax file, instalment, article number, amount and the day it was paid. Filters: accounting_post (a payment whose post is not known fits any), from and to (YYYY-MM-DD, the day it was paid), dossier_id (one tax file). Requires tax:view.
// @Tags Tax Receipts
// @Security BearerAuth
// @Router /api/v1/tax/receipts/candidates [get]
func (h *TaxReceiptHandler) Candidates(c *gin.Context) {
	_, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	q := services.ReceiptCandidateQuery{AccountingPost: strings.TrimSpace(c.Query("accounting_post"))}
	for name, dst := range map[string]**time.Time{"from": &q.DateFrom, "to": &q.DateTo} {
		if v := strings.TrimSpace(c.Query(name)); v != "" {
			t, err := time.Parse("2006-01-02", v)
			if err != nil {
				h.badRequest(c, "tax.invalid_request", err)
				return
			}
			*dst = &t
		}
	}
	if v := strings.TrimSpace(c.Query("dossier_id")); v != "" {
		id, err := sharedDomain.ParseID(v)
		if err != nil {
			h.badRequest(c, "tax.invalid_id", err)
			return
		}
		q.DossierID = &id
	}
	items, err := h.receipts.Candidates(c.Request.Context(), tenantID, q)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", items)
}

// Get godoc
// @Summary A DGI receipt with its lines
// @Description The receipt with its header, status, file, the verification (verified_by, verified_at, verified_source: agent or dgi), lines_total, gap (the receipt's amount less the lines) and one line per payment it proves: allocation_id or payment_id, dossier_id, owner_id, article_number and amount. Error code tax.receipt.not_found. Requires tax:view.
// @Tags Tax Receipts
// @Param id path string true "Receipt ID"
// @Security BearerAuth
// @Router /api/v1/tax/receipts/{id} [get]
func (h *TaxReceiptHandler) Get(c *gin.Context) {
	_, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	id, ok := h.idParam(c, "id")
	if !ok {
		return
	}
	res, err := h.receipts.Get(c.Request.Context(), tenantID, id)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
}

// Update godoc
// @Summary Edit a DGI receipt, attach its file, verify it or reopen it
// @Description Without action, edits a receipt that is not verified: the fields given replace what is stored, and payments replace all the lines (the payments of the old lines go back to receipt missing, the new ones to received). A to_complete receipt typed in full becomes received. action attach_file attaches or replaces the file (file_id; tax.receipt.file_required without it). action verify checks the receipt against its file: it needs the file (tax.receipt.file_required) and its payments; the payments then show receipt_status verified, verified_source is agent and tax.receipt.verified is raised (a receipt already verified is returned as it is). action unverify reopens a verified receipt: it and its payments are received again. A verified receipt cannot be edited or have its file replaced (tax.receipt.verified). The checks of Create apply to the payments. Requires tax:manage.
// @Tags Tax Receipts
// @Param id path string true "Receipt ID"
// @Param body body services.UpdateReceiptRequest true "Changes or action"
// @Security BearerAuth
// @Router /api/v1/tax/receipts/{id} [patch]
func (h *TaxReceiptHandler) Update(c *gin.Context) {
	userID, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	id, ok := h.idParam(c, "id")
	if !ok {
		return
	}
	var req services.UpdateReceiptRequest
	if !h.bind(c, &req) {
		return
	}
	res, err := h.receipts.Update(c.Request.Context(), tenantID, id, req, userID)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
}

// Delete godoc
// @Summary Remove a DGI receipt
// @Description Removes a receipt that is not verified; its payments go back to receipt missing. Error codes tax.receipt.not_found, tax.receipt.verified. Requires tax:manage.
// @Tags Tax Receipts
// @Param id path string true "Receipt ID"
// @Security BearerAuth
// @Router /api/v1/tax/receipts/{id} [delete]
func (h *TaxReceiptHandler) Delete(c *gin.Context) {
	_, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	id, ok := h.idParam(c, "id")
	if !ok {
		return
	}
	if err := h.receipts.Delete(c.Request.Context(), tenantID, id); err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "deleted", nil)
}
