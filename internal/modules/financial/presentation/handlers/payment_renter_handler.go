package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	"maagi/internal/modules/financial/presentation/dto"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// payment_renter_handler.go — renter-safe, strictly own-scoped payment
// self-service (task #427):
//
//	GET  /api/v1/tenants/current/payment-gateways/enabled  (payment_provider_credential_handler.go)
//	POST /api/v1/payments/me                               (InitiateMyPayment)
//	GET  /api/v1/payments/me/:id                            (GetMyPayment)
//
// A renter authenticates with `payments:make` + `payments:read` (NOT
// financial:*) — see configs/roles/*.yaml. Ownership is enforced by resolving
// the caller's renter profile id (rental.renters.id) from their user id, then
// requiring every touched invoice/payment to be linked to THAT renter — never
// by trusting a caller-supplied id. The amount is ALWAYS derived from the
// invoice's outstanding balance; the request carries no amount field.

// PaymentInvoiceReader is the narrow read port the renter-safe payment
// endpoints use to load + tenant-scope the invoice a self-service payment is
// initiated against or a payment is linked to. Satisfied structurally by
// InvoiceServiceInterface (and so by *services.AuditedInvoiceService) via
// GetInvoice — deliberately narrower than the full InvoiceServiceInterface so
// PaymentHandler doesn't depend on the rest of the invoice service's surface.
type PaymentInvoiceReader interface {
	GetInvoice(ctx context.Context, invoiceID, tenantID sharedDomain.ID) (*domain.Invoice, error)
}

// SetRenterIdentityResolver wires the user→renter-profile resolver backing
// /payments/me* (same RenterIdentityResolver port + adapter as
// RenterStatementHandler's renter-portal endpoints — see
// cmd/api/bootstrap/modules/renter_statement_wiring.go's renterIdentityAdapter).
func (h *PaymentHandler) SetRenterIdentityResolver(r RenterIdentityResolver) {
	h.identityResolver = r
}

// SetInvoiceReader wires the invoice lookup used to derive the payment amount
// and verify invoice ownership for /payments/me.
func (h *PaymentHandler) SetInvoiceReader(r PaymentInvoiceReader) {
	h.invoiceReader = r
}

// RenterLeaseInvoiceReader is the narrow read port for the pay-toward-account
// flow: a renter's open invoices for ONE lease, in allocation order (penalties
// last). Satisfied structurally by *repositories.InvoiceRepository.
type RenterLeaseInvoiceReader interface {
	FindOpenByClientAndLease(ctx context.Context, tenantID, clientID, leaseID sharedDomain.ID) ([]*domain.Invoice, error)
}

// SetLeaseInvoiceReader wires the per-lease open-invoice lookup backing the
// renter pay-toward-account balance + settlement. Nil-safe: when unset, the
// account-level (lease_id) initiate path returns 503; the legacy per-invoice
// path is unaffected.
func (h *PaymentHandler) SetLeaseInvoiceReader(r RenterLeaseInvoiceReader) {
	h.leaseInvoiceReader = r
}

// SetPaymentProviderCredentialService wires the gateway-enablement check so a
// renter can only initiate a payment through a provider the tenant has
// actually enabled.
func (h *PaymentHandler) SetPaymentProviderCredentialService(s *services.PaymentProviderCredentialService) {
	h.credentialService = s
}

// resolveMyRenterID resolves the authenticated caller's renter profile id +
// tenant id. On any failure it writes the error response and returns
// ok=false. Mirrors RenterStatementHandler.resolveMyRenterID — same
// identity-resolution mechanism, reused rather than reimplemented.
// It returns the renter-profile id (rental.renters.id) — the canonical invoice
// billing party (invoice.ClientID) that ownership is checked against — and the
// caller's portal user id, which InitiatePayment records as the acting user.
func (h *PaymentHandler) resolveMyRenterID(c *gin.Context) (renterID, userID, tenantID sharedDomain.ID, ok bool) {
	if h.identityResolver == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Renter payment self-service is not available", nil)
		return
	}
	tenantIDRaw, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}
	tid, err := parseContextID(tenantIDRaw, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}
	userIDRaw, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}
	uid, err := parseContextID(userIDRaw, "user_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}
	rid, err := h.identityResolver.ResolveRenterProfileID(c.Request.Context(), uid, tid)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "No renter profile is linked to your account", err)
		return
	}
	return rid, uid, tid, true
}

// ownsInvoice reports whether an invoice's billing party (ClientID, the canonical
// renter-profile id) is the authenticated caller's renter.
func ownsInvoice(invoice *domain.Invoice, renterID sharedDomain.ID) bool {
	return invoice != nil && invoice.ClientID == renterID
}

// paymentTypeForInvoice derives the PaymentType from the invoice being paid,
// server-side — the renter never chooses this.
func paymentTypeForInvoice(invoiceType domain.InvoiceType) domain.PaymentType {
	switch invoiceType {
	case domain.InvoiceTypeRental:
		return domain.PaymentTypeRent
	case domain.InvoiceTypeMaintenance:
		return domain.PaymentTypeMaintenance
	case domain.InvoiceTypeUtility:
		return domain.PaymentTypeUtility
	case domain.InvoiceTypeDeposit:
		return domain.PaymentTypeDeposit
	case domain.InvoiceTypePenalty:
		return domain.PaymentTypeFee
	default:
		return domain.PaymentTypeOther
	}
}

// InitiateMyPayment initiates a mobile-money payment against ONE OF THE
// CALLER'S OWN invoices (renter self-service). The request carries no amount
// field: amount/currency/description are ALWAYS derived server-side from the
// invoice's outstanding balance, so a renter can never supply an arbitrary
// amount or settle another party's invoice.
//
// @Summary Initiate my payment (renter portal)
// @Description Initiate a mobile-money payment against one of the caller's own invoices. The amount is derived from the invoice's outstanding balance — never accepted from the client.
// @Tags Payments
// @Accept json
// @Produce json
// @Param payment body dto.InitiateMyPaymentRequest true "Payment data"
// @Success 201 {object} presentation.SuccessResponse{data=dto.PaymentResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 409 {object} presentation.APIErrorResponse
// @Failure 503 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /renters/me/payments [post]
func (h *PaymentHandler) InitiateMyPayment(c *gin.Context) {
	renterID, userID, tenantID, ok := h.resolveMyRenterID(c)
	if !ok {
		return
	}
	var req dto.InitiateMyPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}
	resp, ok := h.initiateRenterPayment(c, req, renterID, userID, tenantID, "renter_portal", "")
	if !ok {
		return
	}
	presentation.SendSuccessResponse(c, http.StatusCreated, "Payment initiated successfully", dto.ToPaymentResponseFromService(resp))
}

// initiateRenterPayment is the shared core of a renter's own payment, from the
// portal or from a payment link: validate the payer identifier for the rail,
// resolve the target and the server-authoritative amount (subject to the
// agency's partial/overpay policy), accept only the agency's enabled gateways,
// start the payment and remember how the renter paid. On failure it has already
// written the error response and returns false.
func (h *PaymentHandler) initiateRenterPayment(c *gin.Context, req dto.InitiateMyPaymentRequest, renterID, userID, tenantID sharedDomain.ID, via, returnURL string) (*services.PaymentResponse, bool) {
	if h.invoiceReader == nil || h.credentialService == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Renter payment self-service is not available", nil)
		return nil, false
	}

	// The payer identifier depends on the rail: PI-SPI addresses the payer by
	// alias, mobile-money rails by phone number.
	if req.Provider == string(domain.PaymentProviderPISPI) {
		alias, ok := normalizePISPIAlias(req.PayerAlias)
		if !ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "PISPI_ALIAS_INVALID",
				"Enter the PI-SPI alias from your bank or wallet app", nil)
			return nil, false
		}
		req.PayerAlias = alias
	} else if strings.TrimSpace(req.Phone) == "" {
		presentation.ValidationErrorResponse(c, "phone is required")
		return nil, false
	}

	// Exactly one target: a specific invoice (legacy per-invoice) or the lease
	// account (pay-toward-account). Both go through the same provider check +
	// InitiatePayment; only how the amount + settlement target are resolved differs.
	if (req.InvoiceID == "") == (req.LeaseID == "") {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Provide exactly one of invoice_id or lease_id", nil)
		return nil, false
	}

	// Resolve the target + amount first (invoice existence/ownership 404s before
	// the provider 400 — order the renter-handler tests pin).
	var serviceReq services.InitiatePaymentRequest
	var ok bool
	if req.LeaseID != "" {
		serviceReq, ok = h.buildLeaseAccountPayment(c, req, renterID, tenantID)
	} else {
		serviceReq, ok = h.buildInvoicePayment(c, req, renterID, tenantID)
	}
	if !ok {
		return nil, false
	}
	if serviceReq.Metadata == nil {
		serviceReq.Metadata = map[string]interface{}{}
	}
	serviceReq.Metadata["channel"] = via
	if returnURL != "" {
		// Redirect providers send the payer back here (a payment link's page)
		// instead of the portal's return page.
		serviceReq.ReturnURL = returnURL
	}

	// Provider must be one of the tenant's actually ENABLED gateways — never
	// trust a client-chosen provider the tenant hasn't configured/enabled.
	country := ""
	if h.tenantRepo != nil {
		if cc, tErr := h.tenantRepo.GetCountry(c.Request.Context(), tenantID); tErr == nil {
			country = cc
		}
	}
	enabled, err := h.credentialService.EnabledProviders(c.Request.Context(), tenantID, country)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to resolve payment gateways", err)
		return nil, false
	}
	providerOK := false
	for _, p := range enabled {
		if string(p) == req.Provider {
			providerOK = true
			break
		}
	}
	if !providerOK {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "This payment provider is not available", nil)
		return nil, false
	}

	resp, err := h.paymentService.InitiatePayment(c.Request.Context(), serviceReq, tenantID, userID)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponse(c, http.StatusBadRequest, domainErr.Message, err)
			return nil, false
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to initiate payment", err)
		return nil, false
	}

	// Remember how the renter paid, to prefill the next payment (portal or link).
	// Best effort: a failure here never fails the payment.
	if h.paymentPreferences != nil {
		_ = h.paymentPreferences.Upsert(c.Request.Context(), &domain.RenterPaymentPreference{
			TenantID: tenantID, RenterID: renterID, Provider: req.Provider,
			Phone: strings.TrimSpace(req.Phone), PISPIAlias: req.PayerAlias,
		})
	}
	return resp, true
}

// renterPaymentPolicy resolves the tenant's pay-toward-account policy: both flags
// default ON platform-wide (proposal #988), and an agency opts OUT via its
// TenantSettings.RenterPayment override. Nil-safe: a missing tenant repo or a
// failed lookup falls back to the ON defaults.
func (h *PaymentHandler) renterPaymentPolicy(ctx context.Context, tenantID sharedDomain.ID) (allowPartial, allowOverpay bool) {
	allowPartial, allowOverpay = true, true
	if h.tenantRepo == nil {
		return
	}
	if ap, ao, err := h.tenantRepo.GetRenterPaymentPolicy(ctx, tenantID); err == nil {
		allowPartial, allowOverpay = ap, ao
	}
	return
}

// buildInvoicePayment resolves the legacy per-invoice initiation (amount = the
// invoice's outstanding balance; #427). Returns false after writing an error.
func (h *PaymentHandler) buildInvoicePayment(c *gin.Context, req dto.InitiateMyPaymentRequest, renterID, tenantID sharedDomain.ID) (services.InitiatePaymentRequest, bool) {
	invoiceID, err := sharedDomain.ParseID(req.InvoiceID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid invoice ID", err)
		return services.InitiatePaymentRequest{}, false
	}
	invoice, err := h.invoiceReader.GetInvoice(c.Request.Context(), invoiceID, tenantID)
	if err != nil || invoice == nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "Invoice not found", nil)
		return services.InitiatePaymentRequest{}, false
	}
	// Ownership: same 404 whether the invoice is missing or another renter's.
	if !ownsInvoice(invoice, renterID) {
		presentation.SendErrorResponse(c, http.StatusNotFound, "Invoice not found", nil)
		return services.InitiatePaymentRequest{}, false
	}
	switch invoice.Status {
	case domain.InvoiceStatusPaid:
		presentation.SendErrorResponse(c, http.StatusConflict, "This invoice is already paid", nil)
		return services.InitiatePaymentRequest{}, false
	case domain.InvoiceStatusCancelled, domain.InvoiceStatusRefunded, domain.InvoiceStatusDisputed:
		presentation.SendErrorResponse(c, http.StatusConflict, "This invoice cannot be paid", nil)
		return services.InitiatePaymentRequest{}, false
	}
	if invoice.OutstandingAmount.Amount <= 0 {
		presentation.SendErrorResponse(c, http.StatusConflict, "This invoice has no outstanding balance", nil)
		return services.InitiatePaymentRequest{}, false
	}
	contractID := invoice.ContractID
	if contractID == nil {
		contractID = invoice.LeaseID
	}
	return services.InitiatePaymentRequest{
		Amount:        invoice.OutstandingAmount, // server-derived — never from the client
		Description:   fmt.Sprintf("Payment for invoice %s", invoice.InvoiceNumber),
		PaymentMethod: domain.PaymentMethod(req.Provider),
		Provider:      req.Provider,
		PaymentType:   paymentTypeForInvoice(invoice.Type),
		Payer:         domain.PayerInfo{Name: invoice.ClientName, Email: invoice.ClientEmail, Phone: req.Phone, Alias: req.PayerAlias},
		InvoiceID:     &invoiceID,
		ContractID:    contractID,
		PropertyID:    invoice.PropertyID,
		Metadata:      map[string]interface{}{"initiated_via": "renter_self_service", "renter_id": renterID.String()},
	}, true
}

// buildLeaseAccountPayment resolves the pay-toward-account initiation: settle FIFO
// across the lease's open invoices (penalties last). Amount defaults to the lease
// statement balance; a client-supplied amount is VALIDATED (min 1, currency,
// partial/overpay policy) and the verified amount is what gets persisted (#427).
func (h *PaymentHandler) buildLeaseAccountPayment(c *gin.Context, req dto.InitiateMyPaymentRequest, renterID, tenantID sharedDomain.ID) (services.InitiatePaymentRequest, bool) {
	if h.leaseInvoiceReader == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Pay-toward-account is not available", nil)
		return services.InitiatePaymentRequest{}, false
	}
	leaseID, err := sharedDomain.ParseID(req.LeaseID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid lease ID", err)
		return services.InitiatePaymentRequest{}, false
	}
	// client_id on invoices is the renter-profile id, so this is inherently
	// own-scoped: a renter only ever resolves THEIR OWN lease's open invoices.
	open, err := h.leaseInvoiceReader.FindOpenByClientAndLease(c.Request.Context(), tenantID, renterID, leaseID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to load lease balance", err)
		return services.InitiatePaymentRequest{}, false
	}
	if len(open) == 0 || leaseOutstanding(open).Amount <= 0 {
		// Nothing due: a payment ahead is accepted when the agency allows
		// overpayment; it is recorded as credit on the lease and applied to the
		// next invoices.
		return h.buildAdvancePayment(c, req, renterID, tenantID, leaseID)
	}

	balance := leaseOutstanding(open)
	if balance.Amount <= 0 {
		presentation.SendErrorResponse(c, http.StatusConflict, "This lease has no outstanding balance", nil)
		return services.InitiatePaymentRequest{}, false
	}

	// Resolve the verified amount (server-authoritative), subject to the tenant's
	// partial/overpay policy.
	amount := balance
	if req.Amount > 0 && req.Amount != balance.Amount {
		allowPartial, allowOverpay := h.renterPaymentPolicy(c.Request.Context(), tenantID)
		if req.Amount < balance.Amount && !allowPartial {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Partial payments are not allowed", nil)
			return services.InitiatePaymentRequest{}, false
		}
		if req.Amount > balance.Amount && !allowOverpay {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Overpayment is not allowed", nil)
			return services.InitiatePaymentRequest{}, false
		}
		amount = sharedDomain.Money{Amount: req.Amount, Currency: balance.Currency}
	}
	if amount.Amount < 1 {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Amount must be at least 1", nil)
		return services.InitiatePaymentRequest{}, false
	}

	return services.InitiatePaymentRequest{
		Amount:        amount, // verified server-side; a client amount is only a request
		Description:   "Payment toward lease account",
		PaymentMethod: domain.PaymentMethod(req.Provider),
		Provider:      req.Provider,
		PaymentType:   domain.PaymentTypeRent,
		Payer:         domain.PayerInfo{Name: open[0].ClientName, Email: open[0].ClientEmail, Phone: req.Phone, Alias: req.PayerAlias},
		// InvoiceID nil → account-level; ContractID carries the lease so the
		// settlement handler correlates FIFO across THIS lease and the ledger
		// resolves the renter/owner accounts.
		ContractID: &leaseID,
		PropertyID: open[0].PropertyID,
		Metadata:   map[string]interface{}{"initiated_via": "renter_self_service_account", "renter_id": renterID.String(), "lease_id": leaseID.String()},
	}, true
}

// renterIDFromPaymentMetadata reads the renter-profile id stamped on an
// account-level payment's metadata at initiation — the own-scope key for a
// pay-toward-account payment (which has no linked invoice).
func renterIDFromPaymentMetadata(payment *domain.Payment) (sharedDomain.ID, bool) {
	if payment == nil || len(payment.Metadata) == 0 {
		return sharedDomain.ID{}, false
	}
	var m map[string]interface{}
	if err := json.Unmarshal(payment.Metadata, &m); err != nil {
		return sharedDomain.ID{}, false
	}
	s, ok := m["renter_id"].(string)
	if !ok || s == "" {
		return sharedDomain.ID{}, false
	}
	id, err := sharedDomain.ParseID(s)
	if err != nil {
		return sharedDomain.ID{}, false
	}
	return id, true
}

// leaseOutstanding sums a lease's open invoices' outstanding balance (the
// statement balance). Currency comes from the first invoice; all of a lease's
// invoices share the lease currency.
func leaseOutstanding(open []*domain.Invoice) sharedDomain.Money {
	total := sharedDomain.Money{Currency: "XOF"}
	if len(open) > 0 {
		total.Currency = open[0].OutstandingAmount.Currency
	}
	for _, inv := range open {
		total.Amount += inv.OutstandingAmount.Amount
	}
	return total
}

// GetMyLeasePaymentSummary returns the caller's statement balance for one of
// THEIR leases (arrears + current + penalties = the sum of the lease's open
// invoices), plus a per-invoice breakdown — the default/target amount for the
// pay-toward-account flow.
//
// @Summary Get my lease payment summary (renter portal)
// @Tags Payments
// @Produce json
// @Param lease_id query string true "Lease ID"
// @Success 200 {object} presentation.SuccessResponse{data=dto.RenterLeasePaymentSummary}
// @Security BearerAuth
// @Router /renters/me/payment-summary [get]
func (h *PaymentHandler) GetMyLeasePaymentSummary(c *gin.Context) {
	renterID, _, tenantID, ok := h.resolveMyRenterID(c)
	if !ok {
		return
	}
	if h.leaseInvoiceReader == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Pay-toward-account is not available", nil)
		return
	}
	leaseID, err := sharedDomain.ParseID(c.Query("lease_id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid or missing lease_id", err)
		return
	}
	open, err := h.leaseInvoiceReader.FindOpenByClientAndLease(c.Request.Context(), tenantID, renterID, leaseID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to load lease balance", err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Lease payment summary retrieved successfully",
		dto.ToRenterLeasePaymentSummary(leaseID.String(), leaseOutstanding(open), open))
}

// GetMyPayment polls the status of one of the caller's OWN payments (renter
// self-service). Ownership is verified via the payment's linked invoice's
// ClientID — a payment with no invoice_id (never a renter self-service
// payment) can never resolve as "mine".
//
// @Summary Get my payment status (renter portal)
// @Tags Payments
// @Produce json
// @Param id path string true "Payment ID"
// @Success 200 {object} presentation.SuccessResponse{data=dto.PaymentResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 503 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /renters/me/payments/{id} [get]
func (h *PaymentHandler) GetMyPayment(c *gin.Context) {
	renterID, _, tenantID, ok := h.resolveMyRenterID(c)
	if !ok {
		return
	}
	if h.invoiceReader == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Renter payment self-service is not available", nil)
		return
	}

	paymentID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid payment ID", err)
		return
	}

	payment, err := h.paymentService.GetPayment(c.Request.Context(), paymentID, tenantID)
	if err != nil || payment == nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "Payment not found", nil)
		return
	}
	// Own-scope. Per-invoice payments verify via the linked invoice's ClientID;
	// account-level (pay-toward-account) payments have no linked invoice, so
	// verify via the renter_id stamped on the payment metadata at initiation.
	if payment.InvoiceID != nil {
		invoice, ierr := h.invoiceReader.GetInvoice(c.Request.Context(), *payment.InvoiceID, tenantID)
		if ierr != nil || !ownsInvoice(invoice, renterID) {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Payment not found", nil)
			return
		}
	} else if mid, ok := renterIDFromPaymentMetadata(payment); !ok || mid != renterID {
		presentation.SendErrorResponse(c, http.StatusNotFound, "Payment not found", nil)
		return
	}

	response := dto.ToPaymentResponse(payment)
	response.RedirectURL, response.QRCode, response.PaymentData = dto.ExtractProviderRedirect(payment.ProviderDetails)
	response.Instructions = h.paymentService.GetPaymentInstructions(payment.PaymentMethod, payment.Provider)
	presentation.SendSuccessResponse(c, http.StatusOK, "Payment retrieved successfully", response)
}

var (
	pispiUUIDAlias  = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	pispiPhoneAlias = regexp.MustCompile(`^\+?[0-9]{8,15}$`)
)

// normalizePISPIAlias trims and validates a payer's PI-SPI alias: a SHID (UUID,
// lower-cased) or a phone-number alias. Account numbers are refused — PI-SPI
// addresses payers by alias only. Which alias types payers may use is to be
// confirmed on the sandbox (PI-SPI proposal §13.1).
func normalizePISPIAlias(raw string) (string, bool) {
	a := strings.TrimSpace(raw)
	if lower := strings.ToLower(a); pispiUUIDAlias.MatchString(lower) {
		return lower, true
	}
	compact := strings.NewReplacer(" ", "", "-", "", ".", "").Replace(a)
	if pispiPhoneAlias.MatchString(compact) {
		return compact, true
	}
	return "", false
}

// SetLeaseRenterContactReader wires the lease → renter lookup used to pay ahead
// (no open invoice proves the lease is the renter's). Nil disables paying ahead.
func (h *PaymentHandler) SetLeaseRenterContactReader(r services.LeaseRenterContactReader) {
	h.leaseContacts = r
}

// buildAdvancePayment builds a payment toward a lease with nothing due. Allowed
// only when the agency accepts overpayment and the renter names an amount; the
// lease must be the renter's. Settlement records it as renter credit.
func (h *PaymentHandler) buildAdvancePayment(c *gin.Context, req dto.InitiateMyPaymentRequest, renterID, tenantID, leaseID sharedDomain.ID) (services.InitiatePaymentRequest, bool) {
	_, allowOverpay := h.renterPaymentPolicy(c.Request.Context(), tenantID)
	if !allowOverpay || h.leaseContacts == nil {
		presentation.SendErrorResponseWithCode(c, http.StatusConflict, "LEASE_NOTHING_DUE", "This lease has no outstanding balance", nil)
		return services.InitiatePaymentRequest{}, false
	}
	if req.Amount < 1 {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "ADVANCE_AMOUNT_REQUIRED", "Enter the amount to pay ahead", nil)
		return services.InitiatePaymentRequest{}, false
	}
	contact, err := h.leaseContacts.LeaseRenterContact(c.Request.Context(), tenantID, leaseID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to load lease", err)
		return services.InitiatePaymentRequest{}, false
	}
	if contact == nil || contact.RenterID != renterID {
		presentation.SendErrorResponse(c, http.StatusNotFound, "Lease not found", nil)
		return services.InitiatePaymentRequest{}, false
	}
	return services.InitiatePaymentRequest{
		Amount:        sharedDomain.Money{Amount: req.Amount, Currency: contact.Currency},
		Description:   "Advance payment toward lease account",
		PaymentMethod: domain.PaymentMethod(req.Provider),
		Provider:      req.Provider,
		PaymentType:   domain.PaymentTypeRent,
		Payer: domain.PayerInfo{
			Name: strings.TrimSpace(contact.FirstName + " " + contact.LastName), Email: contact.Email,
			Phone: req.Phone, Alias: req.PayerAlias,
		},
		ContractID: &leaseID,
		PropertyID: contact.PropertyID,
		Metadata: map[string]interface{}{
			"initiated_via": "renter_self_service_account", "renter_id": renterID.String(),
			"lease_id": leaseID.String(), "advance": true,
		},
	}, true
}
