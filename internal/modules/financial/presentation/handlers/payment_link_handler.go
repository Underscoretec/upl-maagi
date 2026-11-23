package handlers

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	"maagi/internal/modules/financial/presentation/dto"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/presentation"
)

// payment_link_handler.go — paying a lease balance without signing in.
//
//   Agency (auth, financial:create):
//     POST /api/v1/payment-links            {lease_id, channel}  → issue + send
//   Public (no auth; the token is the credential):
//     GET  /api/v1/public/payment-links/:token
//     POST /api/v1/public/payment-links/:token/payments
//     GET  /api/v1/public/payment-links/:token/payments/:payment_id
//     GET  /api/v1/public/payment-links/:token/payments/:payment_id/receipt (PDF)
//
// Public responses carry only what the payer needs to recognise and pay the
// bill: agency, first name, property, balance, gateways. Saved phone numbers and
// aliases are only ever returned masked; the payer can reuse them without
// seeing them ("use_saved").

// SetPaymentLinkSupport wires the link service and the renter payment
// preferences. Nil-safe: the link endpoints answer 503 until wired.
func (h *PaymentHandler) SetPaymentLinkSupport(links *services.PaymentLinkService, prefs domain.RenterPaymentPreferenceRepository) {
	h.paymentLinks = links
	h.paymentPreferences = prefs
}

type issuePaymentLinkRequest struct {
	LeaseID string `json:"lease_id" binding:"required"`
	// Channel is how to send it: "email", or "none" to only get the link.
	Channel string `json:"channel"`
}

// IssuePaymentLink handles POST /payment-links.
func (h *PaymentHandler) IssuePaymentLink(c *gin.Context) {
	if h.paymentLinks == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Payment links are not available", nil)
		return
	}
	tenantID, userID, ok := credentialContext(c)
	if !ok {
		return
	}
	var req issuePaymentLinkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}
	leaseID, err := sharedDomain.ParseID(req.LeaseID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid lease ID", err)
		return
	}
	issued, err := h.paymentLinks.IssueForLease(c.Request.Context(), tenantID, userID, leaseID, req.Channel)
	if err != nil {
		var de *sharedDomain.DomainError
		if errors.As(err, &de) {
			status := http.StatusBadRequest
			switch de.Type {
			case "payment_link_lease_not_found":
				status = http.StatusNotFound
			case "payment_link_delivery_failed":
				status = http.StatusBadGateway
			}
			presentation.SendErrorResponseWithCode(c, status, de.Type, de.Message, err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to issue payment link", err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusCreated, "Payment link issued", issued)
}

// ListPaymentLinks handles GET /payment-links?lease_id= (agency).
func (h *PaymentHandler) ListPaymentLinks(c *gin.Context) {
	if h.paymentLinks == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Payment links are not available", nil)
		return
	}
	tenantID, _, ok := credentialContext(c)
	if !ok {
		return
	}
	leaseID, err := sharedDomain.ParseID(c.Query("lease_id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid or missing lease_id", err)
		return
	}
	links, err := h.paymentLinks.ListForLease(c.Request.Context(), tenantID, leaseID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list payment links", err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Payment links", gin.H{"items": links})
}

// PatchPaymentLink handles PATCH /payment-links/:id {action: "revoke"} (agency).
func (h *PaymentHandler) PatchPaymentLink(c *gin.Context) {
	if h.paymentLinks == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Payment links are not available", nil)
		return
	}
	tenantID, _, ok := credentialContext(c)
	if !ok {
		return
	}
	linkID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid payment link ID", err)
		return
	}
	var body struct {
		Action string `json:"action" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.Action != "revoke" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "action must be 'revoke'", err)
		return
	}
	if err := h.paymentLinks.Revoke(c.Request.Context(), tenantID, linkID); err != nil {
		if errors.Is(err, domain.ErrPaymentLinkNotFound) {
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound, "payment_link_not_found", "Payment link not found", nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to revoke payment link", err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Payment link revoked", gin.H{"id": linkID.String(), "state": "revoked"})
}

// publicPaymentLinkSummary is what the public page shows.
type publicPaymentLinkSummary struct {
	Status        string                         `json:"status"` // active | used | revoked | expired
	ExpiresAt     time.Time                      `json:"expires_at"`
	AgencyName    string                         `json:"agency_name"`
	RenterName    string                         `json:"renter_first_name"`
	PropertyLabel string                         `json:"property_label"`
	Balance       *dto.RenterLeasePaymentSummary `json:"balance,omitempty"`
	AllowPartial  bool                           `json:"allow_partial"`
	AllowOverpay  bool                           `json:"allow_overpay"`
	Providers     []string                       `json:"providers"`
	Saved         *publicSavedPaymentPreference  `json:"saved,omitempty"`
	Payment       *publicLinkPayment             `json:"payment,omitempty"`
}

type publicSavedPaymentPreference struct {
	Provider    string `json:"provider"`
	PhoneMasked string `json:"phone_masked,omitempty"`
	AliasMasked string `json:"alias_masked,omitempty"`
}

// publicLinkPayment is the payer-facing view of a payment (no payer details).
type publicLinkPayment struct {
	ID          string                 `json:"id"`
	Status      string                 `json:"status"`
	Provider    string                 `json:"provider"`
	Amount      int64                  `json:"amount"`
	Currency    string                 `json:"currency"`
	RedirectURL string                 `json:"redirect_url,omitempty"`
	PaymentData map[string]interface{} `json:"payment_data,omitempty"`
	// ReceiptNumber is set once the payment's receipt is issued; the PDF is
	// then downloadable through the link for PaymentLinkReceiptWindow.
	ReceiptNumber string `json:"receipt_number,omitempty"`
}

// resolvePublicLink resolves the token and scopes the request to the link's
// tenant. Unknown and malformed tokens answer the same 404.
func (h *PaymentHandler) resolvePublicLink(c *gin.Context) (*domain.PaymentLink, bool) {
	if h.paymentLinks == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Payment links are not available", nil)
		return nil, false
	}
	link, err := h.paymentLinks.Resolve(c.Request.Context(), c.Param("token"))
	if err != nil {
		if errors.Is(err, domain.ErrPaymentLinkNotFound) {
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound, "payment_link_not_found", "This payment link is not valid", nil)
			return nil, false
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to open payment link", err)
		return nil, false
	}
	c.Request = c.Request.WithContext(database.ContextWithTenant(c.Request.Context(), link.TenantID.String()))
	return link, true
}

// GetPublicPaymentLink handles GET /public/payment-links/:token.
func (h *PaymentHandler) GetPublicPaymentLink(c *gin.Context) {
	link, ok := h.resolvePublicLink(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	h.paymentLinks.MarkOpened(ctx, link)
	payment := h.linkPayment(ctx, link)
	if payment != nil && payment.Status == string(domain.PaymentStatusCompleted) {
		_ = h.paymentLinks.MarkUsed(ctx, link)
	}

	contact, err := h.paymentLinks.Contact(ctx, link)
	if err != nil || contact == nil {
		presentation.SendErrorResponseWithCode(c, http.StatusNotFound, "payment_link_not_found", "This payment link is not valid", err)
		return
	}
	out := publicPaymentLinkSummary{
		Status: link.State(h.paymentLinks.Now()), ExpiresAt: link.ExpiresAt,
		AgencyName: h.agencyName(ctx, link.TenantID), RenterName: contact.FirstName,
		PropertyLabel: contact.PropertyLabel, Providers: []string{}, Payment: payment,
	}
	out.AllowPartial, out.AllowOverpay = h.renterPaymentPolicy(ctx, link.TenantID)

	if out.Status == "active" {
		if h.leaseInvoiceReader != nil {
			open, err := h.leaseInvoiceReader.FindOpenByClientAndLease(ctx, link.TenantID, link.RenterID, link.LeaseID)
			if err == nil {
				summary := dto.ToRenterLeasePaymentSummary(link.LeaseID.String(), leaseOutstanding(open), open)
				out.Balance = &summary
			}
		}
		if h.credentialService != nil {
			country := ""
			if h.tenantRepo != nil {
				country, _ = h.tenantRepo.GetCountry(ctx, link.TenantID)
			}
			if enabled, err := h.credentialService.EnabledProviders(ctx, link.TenantID, country); err == nil {
				for _, p := range enabled {
					out.Providers = append(out.Providers, string(p))
				}
			}
		}
		if h.paymentPreferences != nil {
			if pref, err := h.paymentPreferences.Get(ctx, link.TenantID, link.RenterID); err == nil && pref != nil && pref.Provider != "" {
				out.Saved = &publicSavedPaymentPreference{
					Provider: pref.Provider, PhoneMasked: services.MaskPhone(pref.Phone), AliasMasked: services.MaskAlias(pref.PISPIAlias),
				}
			}
		}
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Payment link", out)
}

type publicLinkPaymentRequest struct {
	Provider   string `json:"provider" binding:"required"`
	Phone      string `json:"phone,omitempty"`
	PayerAlias string `json:"payer_alias,omitempty"`
	// UseSaved pays with the renter's saved phone / alias for this provider.
	UseSaved bool `json:"use_saved,omitempty"`
	// Amount in minor units; omit for the full balance.
	Amount int64 `json:"amount,omitempty"`
}

// StartPublicLinkPayment handles POST /public/payment-links/:token/payments.
func (h *PaymentHandler) StartPublicLinkPayment(c *gin.Context) {
	link, ok := h.resolvePublicLink(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	if !link.Usable(h.paymentLinks.Now()) {
		presentation.SendErrorResponseWithCode(c, http.StatusGone, "payment_link_"+link.State(h.paymentLinks.Now()),
			"This payment link can no longer be used", nil)
		return
	}
	var body publicLinkPaymentRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}
	if body.UseSaved && h.paymentPreferences != nil {
		if pref, err := h.paymentPreferences.Get(ctx, link.TenantID, link.RenterID); err == nil && pref != nil {
			if body.Phone == "" {
				body.Phone = pref.Phone
			}
			if body.PayerAlias == "" {
				body.PayerAlias = pref.PISPIAlias
			}
		}
	}

	systemUser, _ := sharedDomain.ParseID(sharedDomain.SystemUserID)
	req := dto.InitiateMyPaymentRequest{
		Provider: body.Provider, Phone: body.Phone, PayerAlias: body.PayerAlias,
		LeaseID: link.LeaseID.String(), Amount: body.Amount,
	}
	resp, ok := h.initiateRenterPayment(c, req, link.RenterID, systemUser, link.TenantID, "payment_link", h.linkReturnURL(c))
	if !ok {
		return
	}
	_ = h.paymentLinks.AttachPayment(ctx, link, resp.Payment.ID)
	presentation.SendSuccessResponse(c, http.StatusCreated, "Payment started", publicPaymentFromResponse(resp))
}

// GetPublicLinkPayment handles GET /public/payment-links/:token/payments/:payment_id.
// Only the link's own latest payment is readable.
func (h *PaymentHandler) GetPublicLinkPayment(c *gin.Context) {
	link, ok := h.resolvePublicLink(c)
	if !ok {
		return
	}
	if link.PaymentID == nil || link.PaymentID.String() != c.Param("payment_id") {
		presentation.SendErrorResponseWithCode(c, http.StatusNotFound, "payment_not_found", "Payment not found", nil)
		return
	}
	payment := h.linkPayment(c.Request.Context(), link)
	if payment == nil {
		presentation.SendErrorResponseWithCode(c, http.StatusNotFound, "payment_not_found", "Payment not found", nil)
		return
	}
	if payment.Status == string(domain.PaymentStatusCompleted) {
		_ = h.paymentLinks.MarkUsed(c.Request.Context(), link)
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Payment", payment)
}

// linkPayment loads the link's latest payment for the public view.
func (h *PaymentHandler) linkPayment(ctx context.Context, link *domain.PaymentLink) *publicLinkPayment {
	if link.PaymentID == nil {
		return nil
	}
	p, err := h.paymentService.GetPayment(ctx, *link.PaymentID, link.TenantID)
	if err != nil || p == nil {
		return nil
	}
	redirect, _, data := dto.ExtractProviderRedirect(p.ProviderDetails)
	out := &publicLinkPayment{
		ID: p.ID.String(), Status: string(p.Status), Provider: p.Provider,
		Amount: p.Amount.Amount, Currency: p.Amount.Currency, RedirectURL: redirect, PaymentData: data,
	}
	if r := h.linkReceipt(ctx, link, p); r != nil {
		out.ReceiptNumber = r.ReceiptNumber
	}
	return out
}

// linkReceipt is the receipt of the link's completed payment while it can still
// be downloaded through the link; nil otherwise.
func (h *PaymentHandler) linkReceipt(ctx context.Context, link *domain.PaymentLink, p *domain.Payment) *domain.Receipt {
	if h.receiptRepo == nil || p == nil || p.Status != domain.PaymentStatusCompleted {
		return nil
	}
	if p.CompletedAt != nil && !h.paymentLinks.Now().Before(p.CompletedAt.Add(domain.PaymentLinkReceiptWindow)) {
		return nil
	}
	r, err := h.receiptRepo.FindByPaymentID(ctx, p.ID, link.TenantID)
	if err != nil {
		return nil
	}
	return r
}

// DownloadPublicLinkReceipt handles
// GET /public/payment-links/:token/payments/:payment_id/receipt: the PDF receipt
// of the link's own completed payment (the token is the credential).
func (h *PaymentHandler) DownloadPublicLinkReceipt(c *gin.Context) {
	link, ok := h.resolvePublicLink(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	if link.PaymentID == nil || link.PaymentID.String() != c.Param("payment_id") {
		presentation.SendErrorResponseWithCode(c, http.StatusNotFound, "payment_not_found", "Payment not found", nil)
		return
	}
	p, err := h.paymentService.GetPayment(ctx, *link.PaymentID, link.TenantID)
	if err != nil || p == nil {
		presentation.SendErrorResponseWithCode(c, http.StatusNotFound, "payment_not_found", "Payment not found", nil)
		return
	}
	receipt := h.linkReceipt(ctx, link, p)
	if receipt == nil || h.receiptPDFGenerator == nil {
		presentation.SendErrorResponseWithCode(c, http.StatusNotFound, "receipt_not_available", "No receipt is available for this payment", nil)
		return
	}
	docID, err := h.ensureReceiptDocument(ctx, link.TenantID, receipt)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusNotFound, "receipt_not_available", "No receipt is available for this payment", err)
		return
	}
	pdf, err := h.receiptPDFGenerator.GetDocumentPDF(ctx, docID, link.TenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to load receipt document", err)
		return
	}
	filename := receipt.ReceiptNumber
	if filename == "" {
		filename = "receipt"
	}
	c.Header("Content-Disposition", "attachment; filename=\""+filename+".pdf\"")
	c.Header("Cache-Control", "no-store")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Data(http.StatusOK, "application/pdf", pdf)
}

func publicPaymentFromResponse(resp *services.PaymentResponse) publicLinkPayment {
	p := resp.Payment
	out := publicLinkPayment{
		ID: p.ID.String(), Status: string(p.Status), Provider: p.Provider,
		Amount: p.Amount.Amount, Currency: p.Amount.Currency, RedirectURL: resp.RedirectURL,
	}
	out.PaymentData = resp.PaymentData
	return out
}

// linkReturnURL is where redirect providers send the payer back: the link's
// own page on the frontend.
func (h *PaymentHandler) linkReturnURL(c *gin.Context) string {
	if h.publicFrontendURL == "" {
		return ""
	}
	return strings.TrimRight(h.publicFrontendURL, "/") + "/pay/" + c.Param("token")
}

// agencyName is the tenant's display name ("" when unavailable).
func (h *PaymentHandler) agencyName(ctx context.Context, tenantID sharedDomain.ID) string {
	if h.tenantRepo == nil {
		return ""
	}
	t, err := h.tenantRepo.FindByID(ctx, tenantID)
	if err != nil || t == nil {
		return ""
	}
	return t.Name
}

// AgencyName exposes agencyName for the link service's messages.
func (h *PaymentHandler) AgencyName(ctx context.Context, tenantID sharedDomain.ID) string {
	return h.agencyName(ctx, tenantID)
}

// SetPublicFrontendURL sets the frontend base used for payment-link return URLs.
func (h *PaymentHandler) SetPublicFrontendURL(u string) { h.publicFrontendURL = u }

// TenantCountry is the tenant's ISO country ("" when unknown), for completing
// renter phone numbers stored without a calling code.
func (h *PaymentHandler) TenantCountry(ctx context.Context, tenantID sharedDomain.ID) string {
	if h.tenantRepo == nil {
		return ""
	}
	c, _ := h.tenantRepo.GetCountry(ctx, tenantID)
	return c
}
