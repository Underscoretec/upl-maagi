package handlers

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/financial/domain"
	"maagi/internal/modules/financial/presentation/dto"
	"maagi/internal/shared/documentrender"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/emailutil"
	"maagi/internal/shared/presentation"
)

// RenterStatementInvoiceLookup resolves the period invoice behind a renter
// statement (lease + period_start, billing_role=recurring). Satisfied by
// *repositories.InvoiceRepository's FindRecurringInvoiceForLeasePeriod, which is
// not on the domain.InvoiceRepository interface — this narrow port is how the
// handler consumes it without importing the infrastructure package.
type RenterStatementInvoiceLookup interface {
	FindRecurringInvoiceForLeasePeriod(ctx context.Context, tenantID, leaseID sharedDomain.ID, periodStart time.Time) (*domain.Invoice, error)
}

// StatementDocumentURLResolver generates a time-limited download URL for a
// generated document. Satisfied structurally by
// *documentsServices.DocumentGenerationService.GetDocumentPDFURL — declared
// here as a narrow port so this handler doesn't import the documents module.
type StatementDocumentURLResolver interface {
	GetDocumentPDFURL(ctx context.Context, documentID, tenantID sharedDomain.ID, expiresIn time.Duration) (string, error)
	// GetDocumentPDF returns the raw PDF bytes for inline (same-origin) serving,
	// so the UI can preview the avis in an iframe without depending on a
	// browser-reachable presigned storage URL. Satisfied structurally by
	// *documentsServices.DocumentGenerationService.GetDocumentPDF.
	GetDocumentPDF(ctx context.Context, documentID, tenantID sharedDomain.ID) ([]byte, error)
}

// StatementEnrichmentResolver resolves best-effort display fields for the
// renter-statements list/detail views: lease number + property title (from the
// rental/property modules) and a renter's display name (when no period invoice
// is available to source ClientName from). Nil-safe throughout: a nil resolver,
// or an empty result from a resolution attempt, simply leaves the corresponding
// response field blank — this is agency-facing display metadata, not
// authoritative data, so a lookup failure must never fail the request.
type StatementEnrichmentResolver interface {
	// ResolveLease returns the lease number and property title for a lease.
	// Empty strings when unavailable.
	ResolveLease(ctx context.Context, tenantID, leaseID sharedDomain.ID) (leaseNumber, propertyName string)
	// ResolveClientName returns the renter's display name for a client (renter
	// user) id. Empty string when unavailable.
	ResolveClientName(ctx context.Context, tenantID, clientID sharedDomain.ID) string
}

// RenterIdentityResolver resolves the authenticated user's renter profile id
// (rental.renters.id) — the id that renter statements are keyed on via
// ClientID. Satisfied in wiring over rentalDomain.RenterProfileRepository's
// GetByUserID. Used by the renter-portal /me endpoints so a logged-in renter can
// read their own avis without the agency-facing financial:read permission.
type RenterIdentityResolver interface {
	ResolveRenterProfileID(ctx context.Context, userID, tenantID sharedDomain.ID) (sharedDomain.ID, error)
}

// RenterContact is a renter's best-effort delivery contact, resolved from their
// profile id for the "send avis" action and the agency list's can_send gating.
type RenterContact struct {
	Email string
	Name  string
	// Salutation is the renter's title code; empty for a company renter.
	Salutation string
	Locale     string // "en"/"fr", best-effort; empty when unknown
}

// RenterContactResolver resolves a renter's delivery contact from their profile
// id (statement.ClientID). Satisfied in wiring over the rental renter repo (email
// + name) and, when linked, the user account (preferred language). Nil-safe at
// the call site: a nil resolver simply means can_send is false and sending is
// unavailable.
type RenterContactResolver interface {
	ResolveRenterContact(ctx context.Context, renterProfileID, tenantID sharedDomain.ID) (RenterContact, error)
}

// AvisEmailData is the payload for the "avis available" notification. It carries
// no monetary figures and no attachment — the email's sole job is to tell the
// renter their avis d'échéance is ready and send them to the portal to view it.
type AvisEmailData struct {
	RenterName      string
	AgencyName      string
	PortalURL       string
	StatementNumber string
	PeriodStart     *time.Time
}

// AvisNotificationSender sends the localized "your avis is available" email.
// Satisfied in wiring by an adapter over the notifications EmailService (a new
// avis_available_{en,fr} template), modeled on the renter-invitation adapter.
type AvisNotificationSender interface {
	SendAvisAvailable(ctx context.Context, to, locale string, data AvisEmailData) error
}

// RenterStatementHandler serves the agency Statements UI: list issued renter
// statements (avis d'échéance), generate the period's avis PDF on demand, and
// hand back a download link. It composes three already-existing pieces rather
// than reinventing them: the renter_statements table/repo (persisted, numbered
// statements), the period invoice (billing_role=recurring, resolved via
// invoiceLookup), and the Documents module's PDF generation/download path
// (invoiceService.EnsureInvoicePDF + documentResolver.GetDocumentPDFURL).
type RenterStatementHandler struct {
	statementRepo    domain.RenterStatementRepository
	invoiceLookup    RenterStatementInvoiceLookup
	invoiceService   InvoiceServiceInterface
	documentResolver StatementDocumentURLResolver
	enrichment       StatementEnrichmentResolver // optional; nil = no best-effort display fields
	logger           sharedDomain.Logger

	// Optional cross-module dependencies, wired via setters so the constructor
	// signature (and its tests) stay stable. When a dependency is nil the
	// feature that needs it is unavailable, never a panic.
	identityResolver RenterIdentityResolver // renter-portal /me endpoints
	contactResolver  RenterContactResolver  // can_send gating + send recipient
	avisSender       AvisNotificationSender // "send avis" action
	portalBaseURL    string                 // frontend base URL for the portal link
}

// SetRenterIdentityResolver wires the user→renter-profile resolver used by the
// renter-portal /me endpoints. Optional.
func (h *RenterStatementHandler) SetRenterIdentityResolver(r RenterIdentityResolver) {
	h.identityResolver = r
}

// SetRenterContactResolver wires the renter delivery-contact resolver used for
// can_send gating and the send recipient. Optional.
func (h *RenterStatementHandler) SetRenterContactResolver(r RenterContactResolver) {
	h.contactResolver = r
}

// SetAvisSender wires the "avis available" email sender and the portal base URL
// embedded in the email's link. Optional; both together enable the send action.
func (h *RenterStatementHandler) SetAvisSender(s AvisNotificationSender, portalBaseURL string) {
	h.avisSender = s
	h.portalBaseURL = portalBaseURL
}

// NewRenterStatementHandler creates a new RenterStatementHandler. enrichment
// may be nil (client_name/lease_number/property_name are then left empty
// except where sourced from the period invoice).
func NewRenterStatementHandler(
	statementRepo domain.RenterStatementRepository,
	invoiceLookup RenterStatementInvoiceLookup,
	invoiceService InvoiceServiceInterface,
	documentResolver StatementDocumentURLResolver,
	enrichment StatementEnrichmentResolver,
	logger sharedDomain.Logger,
) *RenterStatementHandler {
	return &RenterStatementHandler{
		statementRepo:    statementRepo,
		invoiceLookup:    invoiceLookup,
		invoiceService:   invoiceService,
		documentResolver: documentResolver,
		enrichment:       enrichment,
		logger:           logger,
	}
}

// resolvePeriodInvoice looks up the billing_role=recurring invoice for a
// statement's (lease_id, period_start) — the same period the statement was
// issued for. Returns (nil, nil) when the statement has no period_start (should
// not happen for issued statements) or no matching invoice was found; both are
// treated as "no invoice" by callers, not an error.
func (h *RenterStatementHandler) resolvePeriodInvoice(ctx context.Context, tenantID sharedDomain.ID, statement *domain.RenterStatement) (*domain.Invoice, error) {
	if h.invoiceLookup == nil || statement.PeriodStart == nil {
		return nil, nil
	}
	return h.invoiceLookup.FindRecurringInvoiceForLeasePeriod(ctx, tenantID, statement.LeaseID, *statement.PeriodStart)
}

// statementForInvoice returns the notice issued for an invoice's lease period,
// or nil when the invoice is not a lease period invoice or has no notice.
func (h *RenterStatementHandler) statementForInvoice(ctx context.Context, tenantID, invoiceID sharedDomain.ID) (*domain.RenterStatement, error) {
	if h.invoiceService == nil {
		return nil, nil
	}
	invoice, err := h.invoiceService.GetInvoice(ctx, invoiceID, tenantID)
	if err != nil || invoice == nil {
		return nil, nil
	}
	leaseID := invoice.LeaseID
	if leaseID == nil || leaseID.IsEmpty() {
		leaseID = invoice.ContractID
	}
	if leaseID == nil || leaseID.IsEmpty() || invoice.PeriodStart == nil {
		return nil, nil
	}
	return h.statementRepo.FindByLeasePeriod(ctx, *leaseID, tenantID, *invoice.PeriodStart)
}

// buildResponse resolves a statement's period invoice and best-effort display
// fields, then maps to the response DTO.
func (h *RenterStatementHandler) buildResponse(ctx context.Context, tenantID sharedDomain.ID, statement *domain.RenterStatement, resolveContact bool) dto.RenterStatementResponse {
	enrichment := dto.StatementEnrichment{}

	if invoice, err := h.resolvePeriodInvoice(ctx, tenantID, statement); err == nil {
		enrichment.Invoice = invoice
	} else if h.logger != nil {
		h.logger.Warn("Renter statement: failed to resolve period invoice",
			sharedDomain.Field{Key: "statement_id", Value: statement.ID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()})
	}

	if h.enrichment != nil {
		enrichment.LeaseNumber, enrichment.PropertyName = h.enrichment.ResolveLease(ctx, tenantID, statement.LeaseID)
		if enrichment.Invoice == nil || enrichment.Invoice.ClientName == "" {
			enrichment.ClientName = h.enrichment.ResolveClientName(ctx, tenantID, statement.ClientID)
		}
	}

	resp := dto.ToRenterStatementResponse(statement, enrichment)

	// Resolve the renter's delivery contact so the agency UI can gate the "Send"
	// button: it is enabled only when the renter has a real, deliverable email on
	// file (imported renters with placeholder addresses get the in-portal PDF but
	// no email). Best-effort — a lookup miss just leaves can_send false. Skipped
	// for the renter-portal /me view, which never surfaces send controls.
	if resolveContact && h.contactResolver != nil {
		if contact, err := h.contactResolver.ResolveRenterContact(ctx, statement.ClientID, tenantID); err == nil {
			resp.ClientSalutation = contact.Salutation
			resp.CanSend = emailutil.IsDeliverable(contact.Email)
			if resp.CanSend {
				resp.RecipientEmail = contact.Email
			}
		} else if h.logger != nil {
			h.logger.Warn("Renter statement: failed to resolve renter contact",
				sharedDomain.Field{Key: "statement_id", Value: statement.ID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()})
		}
	}

	return resp
}

// ListRenterStatements handles GET /api/v1/renter-statements
//
// @Summary List renter statements
// @Description List issued renter statements (avis d'échéance), one per lease
// by default (latest period).
// @Tags RenterStatements
// @Produce json
// @Param renter_id query string false "Filter by renter (client) ID"
// @Param lease_id query string false "Filter by lease ID"
// @Param invoice_id query string false "The notice issued for this invoice's period (zero or one row)"
// @Param latest_per_lease query bool false "One row per lease, most recent period (default true)"
// @Param page query int false "Page number (default: 1)"
// @Param page_size query int false "Page size (default: 20, max: 100)"
// @Success 200 {object} presentation.SuccessResponse{data=dto.RenterStatementListResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /renter-statements [get]
func (h *RenterStatementHandler) ListRenterStatements(c *gin.Context) {
	tenantIDRaw, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}
	tenantID, err := parseContextID(tenantIDRaw, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	var pp presentation.PaginationParams
	_ = c.ShouldBindQuery(&pp)
	pp.Defaults()

	// invoice_id: the notice issued for that invoice's period (zero or one row).
	if invoiceIDStr := c.Query("invoice_id"); invoiceIDStr != "" {
		invoiceID, err := sharedDomain.ParseID(invoiceIDStr)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid invoice_id", err)
			return
		}
		statement, err := h.statementForInvoice(c.Request.Context(), tenantID, invoiceID)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to find the invoice's rent notice", err)
			return
		}
		responses := []dto.RenterStatementResponse{}
		if statement != nil {
			responses = append(responses, h.buildResponse(c.Request.Context(), tenantID, statement, true))
		}
		presentation.SendPaginatedResponse(c, "Renter statements retrieved successfully", responses, int64(len(responses)), pp.Page, pp.PageSize)
		return
	}

	filter := domain.RenterStatementFilter{
		// Agency-facing list defaults to one row per lease (most recent period) —
		// the "who currently owes what" view. Pass latest_per_lease=false to see
		// every issued statement (audit/history view).
		LatestPerLease: true,
	}
	if v := c.Query("latest_per_lease"); v != "" {
		filter.LatestPerLease = v != "false" && v != "0"
	}
	if renterIDStr := c.Query("renter_id"); renterIDStr != "" {
		renterID, err := sharedDomain.ParseID(renterIDStr)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid renter_id", err)
			return
		}
		filter.RenterID = &renterID
	}
	if leaseIDStr := c.Query("lease_id"); leaseIDStr != "" {
		leaseID, err := sharedDomain.ParseID(leaseIDStr)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid lease_id", err)
			return
		}
		filter.LeaseID = &leaseID
	}

	statements, total, err := h.statementRepo.ListForTenant(c.Request.Context(), tenantID, filter, pp.PageSize, pp.Offset())
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list renter statements", err)
		return
	}

	responses := make([]dto.RenterStatementResponse, len(statements))
	for i, statement := range statements {
		responses[i] = h.buildResponse(c.Request.Context(), tenantID, statement, true)
	}

	presentation.SendPaginatedResponse(c, "Renter statements retrieved successfully", responses, total, pp.Page, pp.PageSize)
}

// PatchRenterStatementRequest is the body for the PATCH-with-action renter
// statement dispatcher (per the no-action-verbs-in-URLs convention).
type PatchRenterStatementRequest struct {
	Action string `json:"action" binding:"required"` // generate | regenerate | send
	// RecipientEmail optionally overrides the renter's on-file email for
	// action=send (defaults to the resolved renter contact). Ignored otherwise.
	RecipientEmail string `json:"recipient_email,omitempty"`
}

// PatchRenterStatement handles PATCH /api/v1/renter-statements/:id
//
// action=generate resolves the statement's period invoice and idempotently
// ensures its avis PDF exists (EnsureInvoicePDF skips when already generated),
// then returns the statement with document_id/has_pdf populated.
// action=regenerate renders the PDF again even when one exists.
// action=send emails the renter that the notice is available.
//
// @Summary Renter statement action (generate)
// @Tags RenterStatements
// @Accept json
// @Produce json
// @Param id path string true "Renter Statement ID"
// @Param request body PatchRenterStatementRequest true "Action"
// @Success 200 {object} presentation.SuccessResponse{data=dto.RenterStatementResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /renter-statements/{id} [patch]
func (h *RenterStatementHandler) PatchRenterStatement(c *gin.Context) {
	statement, tenantID, ok := h.loadStatementFromPath(c)
	if !ok {
		return
	}

	var req PatchRenterStatementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}

	switch req.Action {
	case "generate":
		h.renderStatement(c, tenantID, statement, false)
	case "regenerate":
		h.renderStatement(c, tenantID, statement, true)
	case "send":
		h.sendStatement(c, tenantID, statement, req.RecipientEmail)
	default:
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid action; expected 'generate', 'regenerate' or 'send'", nil)
	}
}

// renderStatement handles PATCH action=generate (renders the notice PDF when
// it has none) and action=regenerate (renders it again, e.g. after a template
// or document settings change; the notice keeps its number), then returns the
// statement with document_id/has_pdf populated.
func (h *RenterStatementHandler) renderStatement(c *gin.Context, tenantID sharedDomain.ID, statement *domain.RenterStatement, again bool) {
	ctx := c.Request.Context()
	invoice, err := h.resolvePeriodInvoice(ctx, tenantID, statement)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to resolve statement's period invoice", err)
		return
	}
	if invoice == nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "No invoice found for this statement's period", nil)
		return
	}
	if h.invoiceService == nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Document generation is not available", nil)
		return
	}
	rendering := false
	if again {
		rendering, err = h.invoiceService.RegenerateInvoicePDF(ctx, invoice.ID, tenantID)
	} else {
		err = h.invoiceService.EnsureInvoicePDF(ctx, invoice.ID, tenantID)
		if errors.Is(err, documentrender.ErrRenderPending) {
			rendering, err = true, nil
		}
	}
	if err != nil {
		sendStatementPDFError(c, "Failed to generate statement document", err)
		return
	}
	// Reload so the response reflects the freshly-written pdf_path/document_id.
	refreshed, err := h.invoiceService.GetInvoice(ctx, invoice.ID, tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to reload invoice after generation", err)
		return
	}
	enrichment := dto.StatementEnrichment{Invoice: refreshed}
	if h.enrichment != nil {
		enrichment.LeaseNumber, enrichment.PropertyName = h.enrichment.ResolveLease(ctx, tenantID, statement.LeaseID)
	}
	response := dto.ToRenterStatementResponse(statement, enrichment)
	if rendering {
		// The PDF is still being prepared (a regenerated notice keeps
		// serving its earlier PDF until then).
		response.PDFStatus = dto.PDFStatusRendering
		presentation.SendSuccessResponse(c, http.StatusAccepted, "The PDF is being prepared", response)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Statement document generated successfully", response)
}

// sendStatementPDFError answers a PDF that could not be served: 503 when it is
// still being prepared or the renderer is busy (the user tries again in a
// moment), 500 otherwise.
func sendStatementPDFError(c *gin.Context, message string, err error) {
	if presentation.SendDocumentRenderUnavailable(c, err) {
		return
	}
	presentation.SendErrorResponse(c, http.StatusInternalServerError, message, err)
}

// sendStatement handles PATCH action=send: it emails the renter that their avis
// d'échéance is available and directs them to the portal to view/download it.
// The email carries no attachment, so the avis PDF is (idempotently) ensured
// first — that keeps the "your document is ready" claim truthful. Sending is
// gated on a real, deliverable email: an imported renter with a placeholder
// address (@no-email.com etc.) gets a clear 422 rather than a mail to nowhere.
func (h *RenterStatementHandler) sendStatement(c *gin.Context, tenantID sharedDomain.ID, statement *domain.RenterStatement, recipientOverride string) {
	ctx := c.Request.Context()

	if h.avisSender == nil || h.contactResolver == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Sending avis by email is not available", nil)
		return
	}

	invoice, err := h.resolvePeriodInvoice(ctx, tenantID, statement)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to resolve statement's period invoice", err)
		return
	}
	if invoice == nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "No invoice found for this statement's period", nil)
		return
	}
	if h.invoiceService == nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Document generation is not available", nil)
		return
	}
	// Ensure the PDF exists so the notification is truthful (idempotent).
	if err := h.invoiceService.EnsureInvoicePDF(ctx, invoice.ID, tenantID); err != nil {
		sendStatementPDFError(c, "Failed to prepare statement document", err)
		return
	}

	contact, err := h.contactResolver.ResolveRenterContact(ctx, statement.ClientID, tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to resolve renter contact", err)
		return
	}
	recipient := strings.TrimSpace(recipientOverride)
	if recipient == "" {
		recipient = contact.Email
	}
	if !emailutil.IsDeliverable(recipient) {
		presentation.SendErrorResponseWithCode(c, http.StatusUnprocessableEntity, "RENTER_NO_EMAIL",
			"The renter has no deliverable email address on file; they can still view the avis in their portal", nil)
		return
	}

	locale := contact.Locale
	if locale != "fr" && locale != "en" {
		locale = "fr" // francophone-first default, matching the domain user default
	}
	portalURL := strings.TrimRight(h.portalBaseURL, "/") + "/renter/statements"

	if err := h.avisSender.SendAvisAvailable(ctx, recipient, locale, AvisEmailData{
		RenterName:      contact.Name,
		PortalURL:       portalURL,
		StatementNumber: statement.StatementNumber,
		PeriodStart:     statement.PeriodStart,
	}); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadGateway, "Failed to send avis email", err)
		return
	}

	if h.logger != nil {
		h.logger.Info("Sent avis d'échéance to renter",
			sharedDomain.Field{Key: "statement_id", Value: statement.ID.String()},
			sharedDomain.Field{Key: "statement_number", Value: statement.StatementNumber})
	}

	// Return the refreshed statement (has_pdf now true) so the UI can update the row.
	refreshed, err := h.invoiceService.GetInvoice(ctx, invoice.ID, tenantID)
	if err != nil {
		// The email went out — don't fail the request over a reload miss.
		refreshed = invoice
	}
	enrichment := dto.StatementEnrichment{Invoice: refreshed}
	if h.enrichment != nil {
		enrichment.LeaseNumber, enrichment.PropertyName = h.enrichment.ResolveLease(ctx, tenantID, statement.LeaseID)
	}
	resp := dto.ToRenterStatementResponse(statement, enrichment)
	resp.CanSend = true
	resp.RecipientEmail = recipient
	presentation.SendSuccessResponse(c, http.StatusOK, "Avis sent to renter", resp)
}

// streamStatementDocument writes the statement's avis PDF bytes to the response
// with an inline disposition, so the UI can preview it in an iframe without
// relying on a browser-reachable presigned storage URL (the same reason the
// shared file-preview modal streams through the API). Idempotently ensures the
// PDF exists first. Callers must have already authorized the statement.
func (h *RenterStatementHandler) streamStatementDocument(c *gin.Context, tenantID sharedDomain.ID, statement *domain.RenterStatement) {
	ctx := c.Request.Context()

	invoice, err := h.resolvePeriodInvoice(ctx, tenantID, statement)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to resolve statement's period invoice", err)
		return
	}
	if invoice == nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "This statement has no document available", nil)
		return
	}
	if h.invoiceService == nil || h.documentResolver == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Document preview is not available", nil)
		return
	}

	// Ensure the PDF exists (idempotent) so preview works for any statement.
	if err := h.invoiceService.EnsureInvoicePDF(ctx, invoice.ID, tenantID); err != nil {
		sendStatementPDFError(c, "Failed to prepare statement document", err)
		return
	}
	refreshed, err := h.invoiceService.GetInvoice(ctx, invoice.ID, tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to reload invoice after generation", err)
		return
	}
	documentIDStr, hasPDF := dto.ParseInvoicePDFInfo(refreshed)
	if !hasPDF || documentIDStr == nil || *documentIDStr == "" {
		presentation.SendErrorResponse(c, http.StatusNotFound, "This statement has no document available", nil)
		return
	}
	docID, err := sharedDomain.ParseID(*documentIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Invalid document ID recorded on invoice", err)
		return
	}

	pdf, err := h.documentResolver.GetDocumentPDF(ctx, docID, tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to load statement document", err)
		return
	}

	filename := statement.StatementNumber
	if filename == "" {
		filename = "avis"
	}
	c.Header("Content-Disposition", "inline; filename=\""+filename+".pdf\"")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Data(http.StatusOK, "application/pdf", pdf)
}

// GetRenterStatementDocumentContent handles GET /api/v1/renter-statements/:id/document/content
// (agency). Streams the avis PDF bytes inline for the Statements UI's in-app
// preview.
//
// @Summary Stream a renter statement's PDF inline (agency)
// @Tags RenterStatements
// @Produce application/pdf
// @Param id path string true "Renter Statement ID"
// @Security BearerAuth
// @Router /renter-statements/{id}/document/content [get]
func (h *RenterStatementHandler) GetRenterStatementDocumentContent(c *gin.Context) {
	statement, tenantID, ok := h.loadStatementFromPath(c)
	if !ok {
		return
	}
	h.streamStatementDocument(c, tenantID, statement)
}

// GetMyRenterStatementDocumentContent handles
// GET /api/v1/renter-statements/me/:id/document/content (renter portal). Streams
// the caller's own avis PDF inline (ownership-checked) for the in-app preview.
//
// @Summary Stream one of my renter statements' PDF inline (renter portal)
// @Tags RenterStatements
// @Produce application/pdf
// @Param id path string true "Renter Statement ID"
// @Security BearerAuth
// @Router /renter-statements/me/{id}/document/content [get]
func (h *RenterStatementHandler) GetMyRenterStatementDocumentContent(c *gin.Context) {
	renterID, tenantID, ok := h.resolveMyRenterID(c)
	if !ok {
		return
	}
	statement, _, ok := h.loadStatementFromPath(c)
	if !ok {
		return
	}
	if statement.ClientID != renterID {
		presentation.SendErrorResponse(c, http.StatusNotFound, "Renter statement not found", nil)
		return
	}
	h.streamStatementDocument(c, tenantID, statement)
}

// GetRenterStatementDocument handles GET /api/v1/renter-statements/:id/document
//
// Resolves the statement's period invoice and its generated document, then
// returns a time-limited download URL — the same presigned-URL primitive the
// Documents module exposes at GET /documents/:id/download, scoped through the
// statement so the UI doesn't need to know the underlying document/invoice ID.
//
// @Summary Download a renter statement's PDF
// @Tags RenterStatements
// @Produce json
// @Param id path string true "Renter Statement ID"
// @Success 200 {object} presentation.SuccessResponse{data=map[string]string}
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /renter-statements/{id}/document [get]
func (h *RenterStatementHandler) GetRenterStatementDocument(c *gin.Context) {
	statement, tenantID, ok := h.loadStatementFromPath(c)
	if !ok {
		return
	}

	invoice, err := h.resolvePeriodInvoice(c.Request.Context(), tenantID, statement)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to resolve statement's period invoice", err)
		return
	}
	if invoice == nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "No invoice found for this statement's period", nil)
		return
	}

	documentIDStr, hasPDF := dto.ParseInvoicePDFInfo(invoice)
	if !hasPDF || documentIDStr == nil || *documentIDStr == "" {
		presentation.SendErrorResponse(c, http.StatusNotFound,
			"No document has been generated for this statement yet; PATCH with action=generate first", nil)
		return
	}
	if h.documentResolver == nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Document download is not available", nil)
		return
	}

	docID, err := sharedDomain.ParseID(*documentIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Invalid document ID recorded on invoice", err)
		return
	}
	url, err := h.documentResolver.GetDocumentPDFURL(c.Request.Context(), docID, tenantID, time.Hour)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to generate download URL", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Download URL generated", map[string]string{"download_url": url})
}

// loadStatementFromPath parses the :id path param + tenant context and loads
// the statement, tenant-scoped. On failure it sends the error response and
// returns ok=false.
func (h *RenterStatementHandler) loadStatementFromPath(c *gin.Context) (statement *domain.RenterStatement, tenantID sharedDomain.ID, ok bool) {
	idStr := c.Param("id")
	if idStr == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Renter statement ID is required", nil)
		return nil, sharedDomain.ID{}, false
	}
	statementID, err := sharedDomain.ParseID(idStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid renter statement ID", err)
		return nil, sharedDomain.ID{}, false
	}
	tenantIDRaw, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return nil, sharedDomain.ID{}, false
	}
	tenantID, err = parseContextID(tenantIDRaw, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return nil, sharedDomain.ID{}, false
	}
	statement, err = h.statementRepo.FindByID(c.Request.Context(), statementID, tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to load renter statement", err)
		return nil, sharedDomain.ID{}, false
	}
	if statement == nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "Renter statement not found", nil)
		return nil, sharedDomain.ID{}, false
	}
	return statement, tenantID, true
}

// resolveMyRenterID reads the authenticated user + tenant from context and
// resolves the caller's renter profile id (rental.renters.id) — the id renter
// statements are keyed on via ClientID. Used by the renter-portal /me endpoints.
// On any failure it writes the error response and returns ok=false.
func (h *RenterStatementHandler) resolveMyRenterID(c *gin.Context) (renterID, tenantID sharedDomain.ID, ok bool) {
	if h.identityResolver == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Renter portal is not available", nil)
		return sharedDomain.ID{}, sharedDomain.ID{}, false
	}
	tenantIDRaw, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return sharedDomain.ID{}, sharedDomain.ID{}, false
	}
	tenantID, err := parseContextID(tenantIDRaw, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return sharedDomain.ID{}, sharedDomain.ID{}, false
	}
	userIDRaw, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return sharedDomain.ID{}, sharedDomain.ID{}, false
	}
	userID, err := parseContextID(userIDRaw, "user_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return sharedDomain.ID{}, sharedDomain.ID{}, false
	}
	renterID, err = h.identityResolver.ResolveRenterProfileID(c.Request.Context(), userID, tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "No renter profile is linked to your account", err)
		return sharedDomain.ID{}, sharedDomain.ID{}, false
	}
	return renterID, tenantID, true
}

// ListMyRenterStatements handles GET /api/v1/renter-statements/me
//
// Renter-portal self-scoped list: returns EVERY avis d'échéance issued to the
// authenticated renter (all periods, newest first), never another renter's. No
// financial:* permission required — access is scoped by the resolved renter
// profile id, so it is safe under the renter allowlist.
//
// @Summary List my renter statements (renter portal)
// @Tags RenterStatements
// @Produce json
// @Param page query int false "Page number (default: 1)"
// @Param page_size query int false "Page size (default: 20, max: 100)"
// @Success 200 {object} presentation.SuccessResponse{data=dto.RenterStatementListResponse}
// @Security BearerAuth
// @Router /renter-statements/me [get]
func (h *RenterStatementHandler) ListMyRenterStatements(c *gin.Context) {
	renterID, tenantID, ok := h.resolveMyRenterID(c)
	if !ok {
		return
	}

	var pp presentation.PaginationParams
	_ = c.ShouldBindQuery(&pp)
	pp.Defaults()

	// Full history for the renter's own statements (not latest-per-lease).
	filter := domain.RenterStatementFilter{RenterID: &renterID, LatestPerLease: false}
	statements, total, err := h.statementRepo.ListForTenant(c.Request.Context(), tenantID, filter, pp.PageSize, pp.Offset())
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list your statements", err)
		return
	}

	responses := make([]dto.RenterStatementResponse, len(statements))
	for i, statement := range statements {
		// resolveContact=false: the renter view never surfaces send controls.
		responses[i] = h.buildResponse(c.Request.Context(), tenantID, statement, false)
	}

	presentation.SendPaginatedResponse(c, "Statements retrieved successfully", responses, total, pp.Page, pp.PageSize)
}

// GetMyRenterStatementDocument handles GET /api/v1/renter-statements/me/:id/document
//
// Renter-portal self-scoped download: verifies the statement belongs to the
// caller, then (idempotently) ensures the avis PDF exists and returns a
// time-limited download URL. Generating on demand here — rather than 404-ing when
// only the eager-latest statement was pre-rendered — is what lets a renter open
// ANY of their historical avis from the portal.
//
// @Summary Download one of my renter statements (renter portal)
// @Tags RenterStatements
// @Produce json
// @Param id path string true "Renter Statement ID"
// @Success 200 {object} presentation.SuccessResponse{data=map[string]string}
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /renter-statements/me/{id}/document [get]
func (h *RenterStatementHandler) GetMyRenterStatementDocument(c *gin.Context) {
	renterID, tenantID, ok := h.resolveMyRenterID(c)
	if !ok {
		return
	}

	statement, _, ok := h.loadStatementFromPath(c)
	if !ok {
		return
	}
	// Ownership check — a renter may only download their own avis. Use the same
	// 404 as "not found" so we don't leak the existence of other renters' rows.
	if statement.ClientID != renterID {
		presentation.SendErrorResponse(c, http.StatusNotFound, "Renter statement not found", nil)
		return
	}

	invoice, err := h.resolvePeriodInvoice(c.Request.Context(), tenantID, statement)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to resolve statement's period invoice", err)
		return
	}
	if invoice == nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "This statement has no document available", nil)
		return
	}
	if h.invoiceService == nil || h.documentResolver == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Document download is not available", nil)
		return
	}

	// Generate on demand if the PDF hasn't been rendered yet (idempotent).
	if err := h.invoiceService.EnsureInvoicePDF(c.Request.Context(), invoice.ID, tenantID); err != nil {
		sendStatementPDFError(c, "Failed to prepare statement document", err)
		return
	}
	refreshed, err := h.invoiceService.GetInvoice(c.Request.Context(), invoice.ID, tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to reload invoice after generation", err)
		return
	}

	documentIDStr, hasPDF := dto.ParseInvoicePDFInfo(refreshed)
	if !hasPDF || documentIDStr == nil || *documentIDStr == "" {
		presentation.SendErrorResponse(c, http.StatusNotFound, "This statement has no document available", nil)
		return
	}
	docID, err := sharedDomain.ParseID(*documentIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Invalid document ID recorded on invoice", err)
		return
	}
	url, err := h.documentResolver.GetDocumentPDFURL(c.Request.Context(), docID, tenantID, time.Hour)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to generate download URL", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Download URL generated", map[string]string{"download_url": url})
}
