package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"maagi/internal/modules/tax/application/services"
	"maagi/internal/shared/presentation"
)

// tax_document_handler.go — a taxpayer's documents and the tax certificates (property tax redesign P0.5b).

// TaxDocumentHandler serves /tax/accounts/{id}/documents and /tax/certificates.
type TaxDocumentHandler struct {
	*FiscalHandler
	docs  *services.TaxDocumentService
	owner OwnerResolver // the owner portal endpoints (P0.5b2)
}

// NewTaxDocumentHandler builds the handler.
func NewTaxDocumentHandler(docs *services.TaxDocumentService, country TenantCountryFunc) *TaxDocumentHandler {
	return &TaxDocumentHandler{FiscalHandler: &FiscalHandler{country: country, validator: validator.New()}, docs: docs}
}

func fromYearQuery(c *gin.Context) (int, bool) {
	raw := strings.TrimSpace(c.Query("from_year"))
	if raw == "" {
		return 0, true
	}
	y, err := strconv.Atoi(raw)
	return y, err == nil && y >= 2000 && y <= 2200
}

// GetDocuments godoc
// @Summary A taxpayer's documents
// @Description Every document the taxpayer's tax calls for from from_year (default: the year of the first tax file) to the current year: the notice of each tax file, the account statement of each year, the receipt of each payment (Payment Center payments per disbursement, payments by the owner per payment), and the certificates recorded or asked for. Each has a key and a status: held (read from the records; held_by is the notice, statement, receipt or certificate, and file_missing says it has no file), missing, requested (requested_from owner or tax_office, requested_at, request_id), received or not_available (reason). counts sums them by status. certificate_kinds are the certificates the country's authority issues (name, issuer, requirements, days_to_issue, default_year, blocked when unpaid_due, what is overdue on the taxpayer's tax files, would generally refuse it); certificates are those recorded (valid when filed and not expired). Error codes tax.document.taxpayer_not_found, tax.invalid_fiscal_year. Requires tax:view.
// @Tags Tax Files
// @Param id path string true "Taxpayer profile ID"
// @Param from_year query int false "First year (default: the first tax file's year)"
// @Success 200 {object} services.TaxpayerDocumentsResponse
// @Security BearerAuth
// @Router /api/v1/tax/accounts/{id}/documents [get]
func (h *TaxDocumentHandler) GetDocuments(c *gin.Context) {
	_, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	id, ok := h.idParam(c, "id")
	if !ok {
		return
	}
	from, ok := fromYearQuery(c)
	if !ok {
		h.badRequest(c, "tax.invalid_fiscal_year", nil)
		return
	}
	res, err := h.docs.Documents(c.Request.Context(), tenantID, id, from)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
}

// UpdateDocuments godoc
// @Summary Ask the tax office for documents, mark them not available, or reset them
// @Description action request_at_office: keys (documents not held) are asked for at the tax office in one request; the tax office task of their accounting post lists them until each is held. A key certificate:<kind>:<year> asks for a certificate the country pack lists. action mark_not_available: keys cannot be had; reason is required (tax.document.reason_required). action reset: forgets what was recorded for keys. A held document cannot be requested or marked (tax.document.held); an unknown key is refused (tax.document.unknown, data key). Returns the taxpayer's documents. Requires tax:manage.
// @Tags Tax Files
// @Param id path string true "Taxpayer profile ID"
// @Param body body services.UpdateDocumentsRequest true "Action"
// @Success 200 {object} services.TaxpayerDocumentsResponse
// @Security BearerAuth
// @Router /api/v1/tax/accounts/{id}/documents [patch]
func (h *TaxDocumentHandler) UpdateDocuments(c *gin.Context) {
	userID, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	id, ok := h.idParam(c, "id")
	if !ok {
		return
	}
	var req services.UpdateDocumentsRequest
	if !h.bind(c, &req) {
		return
	}
	res, err := h.docs.UpdateDocuments(c.Request.Context(), tenantID, id, req, userID)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
}

// CreateCertificate godoc
// @Summary Record a tax certificate
// @Description Records a certificate the tax authority issued to a taxpayer: taxpayer_profile_id, kind (a certificate the country pack lists, tax.certificate.unknown_kind otherwise), fiscal_year (the year it attests), issued_on, issuing_office, valid_until (default from the kind: 31 December of the issue year for Côte d'Ivoire's tax compliance certificate), file_id and notes. Requires tax:manage.
// @Tags Tax Files
// @Param body body services.CertificateRequest true "Certificate"
// @Success 201 {object} services.TaxCertificateResponse
// @Security BearerAuth
// @Router /api/v1/tax/certificates [post]
func (h *TaxDocumentHandler) CreateCertificate(c *gin.Context) {
	userID, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	var req services.CertificateRequest
	if !h.bind(c, &req) {
		return
	}
	res, err := h.docs.CreateCertificate(c.Request.Context(), tenantID, req, userID)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusCreated, "ok", res)
}

// UpdateCertificate godoc
// @Summary Edit a tax certificate or attach its file
// @Description The fields given replace what is stored; file_id attaches or replaces the file. Error codes tax.certificate.not_found, tax.certificate.unknown_kind. Requires tax:manage.
// @Tags Tax Files
// @Param id path string true "Certificate ID"
// @Param body body services.CertificateRequest true "Changes"
// @Success 200 {object} services.TaxCertificateResponse
// @Security BearerAuth
// @Router /api/v1/tax/certificates/{id} [patch]
func (h *TaxDocumentHandler) UpdateCertificate(c *gin.Context) {
	_, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	id, ok := h.idParam(c, "id")
	if !ok {
		return
	}
	var req services.CertificateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.badRequest(c, "tax.invalid_request", err)
		return
	}
	res, err := h.docs.UpdateCertificate(c.Request.Context(), tenantID, id, req)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
}

// DeleteCertificate godoc
// @Summary Remove a tax certificate recorded by mistake
// @Description Error code tax.certificate.not_found. Requires tax:manage.
// @Tags Tax Files
// @Param id path string true "Certificate ID"
// @Success 200 {object} presentation.APIResponse
// @Security BearerAuth
// @Router /api/v1/tax/certificates/{id} [delete]
func (h *TaxDocumentHandler) DeleteCertificate(c *gin.Context) {
	_, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	id, ok := h.idParam(c, "id")
	if !ok {
		return
	}
	if err := h.docs.DeleteCertificate(c.Request.Context(), tenantID, id); err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", gin.H{"id": id.String(), "deleted": true})
}
