package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/tax/application/services"
	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// owner_tax_report_handler.go — the owner's tax report and the document pack (property tax redesign P0.5c).

// OwnerTaxReportHandler serves /tax/owner-reports, the document packs and their owner portal endpoints.
type OwnerTaxReportHandler struct {
	*TaxDocumentHandler
	reports *services.OwnerTaxReportService
}

// NewOwnerTaxReportHandler builds the handler on the documents handler (its owner resolution and documents service).
func NewOwnerTaxReportHandler(docs *TaxDocumentHandler, reports *services.OwnerTaxReportService) *OwnerTaxReportHandler {
	return &OwnerTaxReportHandler{TaxDocumentHandler: docs, reports: reports}
}

func yearQuery(c *gin.Context, name string) (int, bool) {
	raw := strings.TrimSpace(c.Query(name))
	if raw == "" {
		return 0, true // the caller's default year
	}
	y, err := strconv.Atoi(raw)
	return y, err == nil && y >= 2000 && y <= 2200
}

// OwnerTaxReportResponse is the report with the owner's reports already printed.
type OwnerTaxReportResponse struct {
	Report  *services.OwnerTaxReport                `json:"report"`
	History []services.OwnerTaxReportRecordResponse `json:"history"`
	PDFURL  string                                  `json:"pdf_url,omitempty"`
}

// GetReport godoc
// @Summary The owner's tax report
// @Description The owner's property tax report of fiscal_year (default: the latest year up to this one with a tax file of the owner), read live from the records: per tax file the year's tax (estimated before the notice), what was paid with the receipt numbers, credits, what remains with the reasons for any delay and the agent's note, arrears; for the year the totals, the monthly set-asides, the reserve, the next due dates, the documents and the certificates. history lists the reports printed for the owner. Requires tax:view.
// @Tags Tax Files
// @Param owner_id query string true "Owner ID"
// @Param fiscal_year query int false "Fiscal year"
// @Success 200 {object} OwnerTaxReportResponse
// @Security BearerAuth
// @Router /api/v1/tax/owner-reports [get]
func (h *OwnerTaxReportHandler) GetReport(c *gin.Context) {
	_, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	ownerID, err := sharedDomain.ParseID(strings.TrimSpace(c.Query("owner_id")))
	year, yok := yearQuery(c, "fiscal_year")
	if err != nil || !yok {
		h.badRequest(c, "tax.invalid_request", err)
		return
	}
	if year == 0 {
		if year, err = h.reports.DefaultYear(c.Request.Context(), tenantID, &ownerID); err != nil {
			h.fail(c, err)
			return
		}
	}
	report, err := h.reports.Build(c.Request.Context(), tenantID, ownerID, year)
	if err != nil {
		h.fail(c, err)
		return
	}
	history, err := h.reports.History(c.Request.Context(), tenantID, ownerID)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", OwnerTaxReportResponse{Report: report, History: history})
}

// CreateReport godoc
// @Summary Print the owner's tax report, and send it
// @Description Prints the owner's report of fiscal_year with the agency's tax statement template; send also emails it to the owner (the PDF attached) and texts them where configured. Error codes tax.report.no_tax_file (422), tax.report.unavailable (503). Requires tax:manage.
// @Tags Tax Files
// @Param body body services.GenerateReportRequest true "Report"
// @Success 201 {object} services.OwnerTaxReportRecordResponse
// @Security BearerAuth
// @Router /api/v1/tax/owner-reports [post]
func (h *OwnerTaxReportHandler) CreateReport(c *gin.Context) {
	userID, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	var req services.GenerateReportRequest
	if !h.bind(c, &req) {
		return
	}
	res, err := h.reports.Generate(c.Request.Context(), tenantID, req, userID)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusCreated, "ok", res)
}

// GetReportFile godoc
// @Summary Open a printed report
// @Description A link to the PDF of a printed report (url). Error codes tax.report.not_found (404), tax.report.not_ready (409). Requires tax:view.
// @Tags Tax Files
// @Param id path string true "Report ID"
// @Param owner_id query string true "Owner ID"
// @Success 200 {object} map[string]string
// @Security BearerAuth
// @Router /api/v1/tax/owner-reports/{id}/file [get]
func (h *OwnerTaxReportHandler) GetReportFile(c *gin.Context) {
	_, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	id, ok := h.idParam(c, "id")
	if !ok {
		return
	}
	ownerID, err := sharedDomain.ParseID(strings.TrimSpace(c.Query("owner_id")))
	if err != nil {
		h.badRequest(c, "tax.invalid_request", err)
		return
	}
	url, err := h.reports.PDFURL(c.Request.Context(), tenantID, ownerID, id)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", gin.H{"url": url})
}

// GetMyReport godoc
// @Summary My tax report (owner portal)
// @Description The authenticated owner's property tax report of fiscal_year (default: the latest year up to this one with a tax file), live, with pdf_url, the link to the latest printed report of that year when there is one.
// @Tags Owner Portal
// @Param fiscal_year query int false "Fiscal year"
// @Success 200 {object} OwnerTaxReportResponse
// @Security BearerAuth
// @Router /api/v1/owners/me/tax/report [get]
func (h *OwnerTaxReportHandler) GetMyReport(c *gin.Context) {
	_, tenantID, ownerID, ok := h.resolveOwner(c)
	if !ok {
		return
	}
	year, yok := yearQuery(c, "fiscal_year")
	if !yok {
		h.badRequest(c, "tax.invalid_fiscal_year", nil)
		return
	}
	if year == 0 {
		var err error
		if year, err = h.reports.DefaultYear(c.Request.Context(), tenantID, &ownerID); err != nil {
			h.fail(c, err)
			return
		}
	}
	report, err := h.reports.Build(c.Request.Context(), tenantID, ownerID, year)
	if err != nil {
		h.fail(c, err)
		return
	}
	url, _ := h.reports.LatestPDF(c.Request.Context(), tenantID, ownerID, year)
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", OwnerTaxReportResponse{Report: report, History: []services.OwnerTaxReportRecordResponse{}, PDFURL: url})
}

func packRequest(c *gin.Context) (services.DocumentPackRequest, bool) {
	req := services.DocumentPackRequest{Language: c.Query("lang")}
	for name, dst := range map[string]*int{"from_year": &req.FromYear, "to_year": &req.ToYear} {
		if raw := strings.TrimSpace(c.Query(name)); raw != "" {
			y, err := strconv.Atoi(raw)
			if err != nil || y < 2000 || y > 2200 {
				return req, false
			}
			*dst = y
		}
	}
	if raw := strings.TrimSpace(c.Query("kinds")); raw != "" {
		for _, k := range strings.Split(raw, ",") {
			k = strings.TrimSpace(k)
			switch k {
			case domain.DocumentNotice, domain.DocumentStatement, domain.DocumentReceipt, domain.DocumentCertificate:
				req.Kinds = append(req.Kinds, k)
			default:
				return req, false
			}
		}
	}
	return req, true
}

func sendPack(c *gin.Context, pack *services.DocumentPack) {
	c.Header("Content-Disposition", `attachment; filename="`+pack.Filename+`"`)
	c.Header("X-Files-Count", strconv.Itoa(pack.Files))
	c.Data(http.StatusOK, "application/zip", pack.Content)
}

// GetDocumentPack godoc
// @Summary A taxpayer's document pack
// @Description A ZIP of the documents held for the taxpayer from from_year to to_year (default: the first tax file's year to this year) of the kinds given (notice, statement, receipt, certificate; default all), one folder per year, with a contents list naming every document of the selection and why those not in the pack are missing. lang (en or fr) words the names and the list. Error codes tax.document_pack.empty, tax.document_pack.too_large (422). Requires tax:view.
// @Tags Tax Files
// @Param id path string true "Taxpayer profile ID"
// @Produce application/zip
// @Security BearerAuth
// @Router /api/v1/tax/accounts/{id}/document-pack [get]
func (h *OwnerTaxReportHandler) GetDocumentPack(c *gin.Context) {
	_, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	id, ok := h.idParam(c, "id")
	if !ok {
		return
	}
	req, ok := packRequest(c)
	if !ok {
		h.badRequest(c, "tax.invalid_request", nil)
		return
	}
	pack, err := h.docs.DocumentPack(c.Request.Context(), tenantID, id, req)
	if err != nil {
		h.fail(c, err)
		return
	}
	sendPack(c, pack)
}

// GetMyDocumentPack godoc
// @Summary My document pack (owner portal)
// @Description The document pack of one of the authenticated owner's taxpayer profiles (taxpayer_profile_id), with the same selection as the agency's.
// @Tags Owner Portal
// @Param taxpayer_profile_id query string true "Taxpayer profile ID"
// @Produce application/zip
// @Security BearerAuth
// @Router /api/v1/owners/me/tax/document-pack [get]
func (h *OwnerTaxReportHandler) GetMyDocumentPack(c *gin.Context) {
	_, tenantID, ownerID, ok := h.resolveOwner(c)
	if !ok {
		return
	}
	profileID, err := sharedDomain.ParseID(strings.TrimSpace(c.Query("taxpayer_profile_id")))
	req, rok := packRequest(c)
	if err != nil || !rok {
		h.badRequest(c, "tax.invalid_request", err)
		return
	}
	pack, err := h.docs.MyDocumentPack(c.Request.Context(), tenantID, ownerID, profileID, req)
	if err != nil {
		h.fail(c, err)
		return
	}
	sendPack(c, pack)
}
