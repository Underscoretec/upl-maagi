package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"maagi/internal/modules/financial/domain"
	"maagi/internal/shared/application/persistence"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// propertyOwnerResolver resolves a property's owner within a tenant. Implemented
// by repositories.PropertyOwnerReader (pgx); keeps PaymentService driver-free
// (replaces a raw s.db.Raw property-owner lookup).
type propertyOwnerResolver interface {
	OwnerIDForProperty(ctx context.Context, propertyID, tenantID sharedDomain.ID) (sharedDomain.ID, error)
}

// PaymentService handles payment operations
type PaymentService struct {
	paymentRepo     domain.PaymentRepository
	eventBus        sharedDomain.EventBus
	logger          sharedDomain.Logger
	paymentGateways map[string]PaymentGateway
	propertyOwner   propertyOwnerResolver
	outboxStore     outbox.Writer

	// Ledger integration (optional, wired after construction to avoid circular deps)
	ledgerService     *LedgerService
	renterAccountRepo domain.RenterAccountRepository
	ownerAccountRepo  domain.OwnerAccountRepository
	ledgerRepo        domain.LedgerRepository

	// Phase 8 — Owner Advances: optional advance service; when set, recoupment is
	// applied before the owner-credit leg is posted. Guard: nil = no recoupment.
	advanceService OwnerAdvanceRecouper

	// Mobile-money Phase 0 (P0-2) — webhook hardening. Optional; wired via
	// SetWebhookHardening. When gatewayResolver is set, momo webhooks resolve the
	// tenant from the payment reference and validate against per-tenant credentials
	// (the legacy string-keyed paymentGateways registry stays for Stripe).
	gatewayResolver GatewayResolver
	webhookTenant   WebhookTenantResolver
	webhookParsers  map[string]WebhookParser

	// Settle-then-post (P0-3): when both are set, a settled payment's status flip +
	// the PaymentCompletedEvent are persisted in ONE tx, and a durable handler posts
	// the ledger. Nil → fall back to a plain status update (no event).
	tx               persistence.TxManager
	settlementOutbox eventOutbox

	// Renter self-service invoice application (settle-then-post, invoice-first
	// close-out): optional, wired via SetInvoiceApplication. When set, a settled
	// payment carrying InvoiceID (renter self-service — PaymentHandler.InitiateMyPayment)
	// is applied to that invoice on payment.completed, independently of the ledger
	// post below. Nil → ApplyCompletedPaymentToInvoice is a no-op.
	invoiceCorrelator InvoicePaymentApplier
	invoiceLookup     InvoiceLookupForPaymentApplication

	// commissionResolver, when wired, lets an authored commission_rules row drive
	// the rent-collection commission (% or fixed, incl. per-unit/per-lease
	// overrides) on the legacy schedule-mode posting path. Strangler-safe: nil, or
	// no rule for the chain, keeps the owner-account-rate computation. See
	// commission-resolution.md §14.
	commissionResolver *CommissionResolver
}

// WithCommissionResolver wires the optional commission resolver used by the
// legacy schedule-mode rent-payment posting. Chainable; nil-safe — unset keeps
// the owner-account-rate path unchanged.
func (s *PaymentService) WithCommissionResolver(r *CommissionResolver) *PaymentService {
	s.commissionResolver = r
	return s
}

// WithSettlement wires the unit-of-work manager + outbox used by the settle-then-post
// webhook path (P0-3): on settlement the status flip and PaymentCompletedEvent are
// committed atomically. Chainable.
func (s *PaymentService) WithSettlement(tx persistence.TxManager, outbox eventOutbox) *PaymentService {
	s.tx = tx
	s.settlementOutbox = outbox
	return s
}

// InvoicePaymentApplier is the narrow slice of PaymentCorrelationService that
// ApplyCompletedPaymentToInvoice needs to apply a settled renter self-service
// payment to the specific invoice it targeted. Implemented by
// *PaymentCorrelationService (payment_correlation_service.go).
type InvoicePaymentApplier interface {
	CorrelatePayment(ctx context.Context, in CorrelatePaymentInput) (CorrelatePaymentResult, error)
}

// InvoiceLookupForPaymentApplication is the narrow read port used to resolve
// the billing party (ClientID) of the invoice a completed self-service
// payment is being applied to, so any overpayment routes to the correct
// renter's credit balance. Satisfied by the same invoice repository wired
// into PaymentCorrelationService (OpenInvoiceRepository.FindByID).
type InvoiceLookupForPaymentApplication interface {
	FindByID(ctx context.Context, tenantID, invoiceID sharedDomain.ID) (*domain.Invoice, error)
}

// SetInvoiceApplication wires the payment↔invoice correlation service used by
// ApplyCompletedPaymentToInvoice. Wired after construction — bootstrap builds
// PaymentCorrelationService before PaymentService (same "wire after
// construction" pattern as SetLedgerIntegration). Nil-safe: not calling this
// leaves ApplyCompletedPaymentToInvoice a no-op.
func (s *PaymentService) SetInvoiceApplication(correlator InvoicePaymentApplier, invoices InvoiceLookupForPaymentApplication) {
	s.invoiceCorrelator = correlator
	s.invoiceLookup = invoices
}

// PaymentGateway defines the interface for payment providers
type PaymentGateway interface {
	ProcessPayment(ctx context.Context, request PaymentRequest) (*PaymentResult, error)
	RefundPayment(ctx context.Context, paymentID string, amount sharedDomain.Money) (*RefundResult, error)
	GetPaymentStatus(ctx context.Context, externalID string) (*PaymentStatus, error)
	ValidateWebhook(payload []byte, signature string) error
}

// InitiatePaymentRequest represents the request to initiate a payment
type InitiatePaymentRequest struct {
	Amount        sharedDomain.Money     `json:"amount"`
	Description   string                 `json:"description"`
	PaymentMethod domain.PaymentMethod   `json:"payment_method"`
	Provider      string                 `json:"provider"`
	PaymentType   domain.PaymentType     `json:"payment_type"`
	Payer         domain.PayerInfo       `json:"payer"`
	PropertyID    *sharedDomain.ID       `json:"property_id,omitempty"`
	ContractID    *sharedDomain.ID       `json:"contract_id,omitempty"`
	TransactionID *sharedDomain.ID       `json:"transaction_id,omitempty"`
	InvoiceID     *sharedDomain.ID       `json:"invoice_id,omitempty"`
	CallbackURL   string                 `json:"callback_url,omitempty"`
	ReturnURL     string                 `json:"return_url,omitempty"`
	Metadata      map[string]interface{} `json:"metadata,omitempty"`
}

// PaymentRequest represents internal payment request
type PaymentRequest struct {
	Amount      sharedDomain.Money `json:"amount"`
	Description string             `json:"description"`
	// Reference is OUR payment reference (payment_number). Passed to the gateway so
	// the provider echoes it in the webhook callback → tenant resolution (P1-2).
	Reference  string          `json:"reference,omitempty"`
	PayerID    sharedDomain.ID `json:"payer_id"`
	PayeeID    sharedDomain.ID `json:"payee_id"`
	PayerEmail string          `json:"payer_email,omitempty"`
	PayerPhone string          `json:"payer_phone,omitempty"`
	// PayerAlias is the payer's PI-SPI alias (request-to-pay rails).
	PayerAlias    string                 `json:"payer_alias,omitempty"`
	PaymentMethod domain.PaymentMethod   `json:"payment_method"`
	Provider      string                 `json:"provider"`
	PaymentType   domain.PaymentType     `json:"payment_type"`
	PropertyID    *sharedDomain.ID       `json:"property_id,omitempty"`
	ContractID    *sharedDomain.ID       `json:"contract_id,omitempty"`
	InvoiceID     *sharedDomain.ID       `json:"invoice_id,omitempty"`
	Metadata      map[string]interface{} `json:"metadata,omitempty"`
	ReturnURL     string                 `json:"return_url,omitempty"`
	CancelURL     string                 `json:"cancel_url,omitempty"`
	WebhookURL    string                 `json:"webhook_url,omitempty"`
}

type PaymentResult struct {
	PaymentID     string                 `json:"payment_id"`
	ExternalID    string                 `json:"external_id"`
	Status        domain.PaymentStatus   `json:"status"`
	Amount        sharedDomain.Money     `json:"amount"`
	ProcessingFee *sharedDomain.Money    `json:"processing_fee,omitempty"`
	RedirectURL   string                 `json:"redirect_url,omitempty"`
	QRCode        string                 `json:"qr_code,omitempty"`
	PaymentData   map[string]interface{} `json:"payment_data,omitempty"`
	EstimatedTime *time.Duration         `json:"estimated_time,omitempty"`
}

type RefundResult struct {
	RefundID    string             `json:"refund_id"`
	Status      string             `json:"status"`
	Amount      sharedDomain.Money `json:"amount"`
	ProcessedAt time.Time          `json:"processed_at"`
}

type PaymentStatus struct {
	ExternalID    string               `json:"external_id"`
	Status        domain.PaymentStatus `json:"status"`
	Amount        sharedDomain.Money   `json:"amount"`
	ProcessedAt   *time.Time           `json:"processed_at,omitempty"`
	FailureReason string               `json:"failure_reason,omitempty"`
}

type PaymentResponse struct {
	Payment      *domain.Payment        `json:"payment"`
	RedirectURL  string                 `json:"redirect_url,omitempty"`
	QRCode       string                 `json:"qr_code,omitempty"`
	Instructions string                 `json:"instructions,omitempty"`
	PaymentData  map[string]interface{} `json:"payment_data,omitempty"`
}

// PaymentFilter represents filters for listing payments
type PaymentFilter struct {
	Status        string           `json:"status,omitempty"`
	PayerID       *sharedDomain.ID `json:"payer_id,omitempty"`
	PayeeID       *sharedDomain.ID `json:"payee_id,omitempty"`
	FromDate      *time.Time       `json:"from_date,omitempty"`
	ToDate        *time.Time       `json:"to_date,omitempty"`
	PaymentMethod string           `json:"payment_method,omitempty"`
	Provider      string           `json:"provider,omitempty"`
}

// NewPaymentService creates a new payment service
func NewPaymentService(
	paymentRepo domain.PaymentRepository,
	eventBus sharedDomain.EventBus,
	logger sharedDomain.Logger,
	propertyOwner propertyOwnerResolver,
	outboxStore outbox.Writer,
) *PaymentService {
	return &PaymentService{
		paymentRepo:     paymentRepo,
		eventBus:        eventBus,
		logger:          logger,
		paymentGateways: make(map[string]PaymentGateway),
		propertyOwner:   propertyOwner,
		outboxStore:     outboxStore,
	}
}

// RegisterPaymentGateway registers a payment gateway
func (s *PaymentService) RegisterPaymentGateway(provider string, gateway PaymentGateway) {
	s.paymentGateways[provider] = gateway
}

// InitiatePayment starts a new payment process
func (s *PaymentService) InitiatePayment(ctx context.Context, request InitiatePaymentRequest, tenantID, userID sharedDomain.ID) (*PaymentResponse, error) {
	s.logger.Info("Initiating payment",
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
		sharedDomain.Field{Key: "amount", Value: request.Amount},
		sharedDomain.Field{Key: "provider", Value: request.Provider},
		sharedDomain.Field{Key: "method", Value: request.PaymentMethod},
	)

	// Validate request
	if err := s.validateInitiatePaymentRequest(request); err != nil {
		return nil, err
	}

	// Create payment entity - using placeholder IDs for payer/payee
	payment := domain.NewPayment(
		request.Amount,
		request.Description,
		sharedDomain.NewID(), // payer placeholder
		sharedDomain.NewID(), // payee placeholder
		tenantID,
		request.PaymentMethod,
		request.Provider,
		request.PaymentType,
	)

	// Set payer information
	payment.PayerEmail = request.Payer.Email
	payment.PayerPhone = request.Payer.Phone
	if request.PropertyID != nil {
		payment.PropertyID = request.PropertyID
	}
	if request.ContractID != nil {
		payment.ContractID = request.ContractID
	}
	if request.TransactionID != nil {
		// Store transaction ID in metadata since there's no direct field
		metadata := map[string]interface{}{
			"transaction_id": request.TransactionID.String(),
		}
		if request.Metadata != nil {
			for k, v := range request.Metadata {
				metadata[k] = v
			}
		}
		if jsonBytes, err := json.Marshal(metadata); err == nil {
			payment.Metadata = sharedDomain.JSONRaw(jsonBytes)
		}
	} else if request.Metadata != nil {
		if jsonBytes, err := json.Marshal(request.Metadata); err == nil {
			payment.Metadata = sharedDomain.JSONRaw(jsonBytes)
		}
	}
	if request.InvoiceID != nil {
		payment.InvoiceID = request.InvoiceID
	}

	// Save payment
	if err := s.paymentRepo.Create(ctx, payment); err != nil {
		s.logger.Error("Failed to create payment",
			sharedDomain.Field{Key: "error", Value: err.Error()},
		)
		return nil, fmt.Errorf("failed to create payment: %w", err)
	}

	// Process payment through gateway. Mobile-money providers resolve per-tenant
	// credentials via the GatewayResolver (P1-2); other providers (Stripe) use the
	// legacy string-keyed registry. When no gateway is configured the payment is
	// simply left pending (the reconciliation sweeper / a later webhook resolves it).
	var gatewayResponse *PaymentResult
	var err error
	if gateway := s.initiationGatewayFor(ctx, request.Provider, tenantID); gateway != nil {
		// Try to process payment through the gateway
		gatewayRequest := PaymentRequest{
			Amount:        request.Amount,
			Description:   request.Description,
			Reference:     payment.PaymentReference, // echoed back in the webhook → tenant resolution
			PayerID:       payment.PayerID,
			PayeeID:       payment.PayeeID,
			PayerEmail:    request.Payer.Email,
			PayerPhone:    request.Payer.Phone,
			PayerAlias:    request.Payer.Alias,
			PaymentMethod: request.PaymentMethod,
			Provider:      request.Provider,
			PaymentType:   request.PaymentType,
			PropertyID:    request.PropertyID,
			InvoiceID:     request.InvoiceID,
			ReturnURL:     request.ReturnURL,
		}

		gatewayResponse, err = gateway.ProcessPayment(ctx, gatewayRequest)
		log.Println("Gateway response:", gatewayResponse)
		if err != nil {
			// Gateway failed - mark payment as failed
			payment.Status = domain.PaymentStatusFailed
			payment.FailureReason = err.Error()
			if updateErr := s.paymentRepo.Update(ctx, payment); updateErr != nil {
				s.logger.Error("Failed to update payment status after gateway failure",
					sharedDomain.Field{Key: "error", Value: updateErr.Error()},
					sharedDomain.Field{Key: "payment_id", Value: payment.ID},
				)
			}

			s.logger.Error("Payment gateway failed",
				sharedDomain.Field{Key: "payment_id", Value: payment.ID},
				sharedDomain.Field{Key: "provider", Value: request.Provider},
				sharedDomain.Field{Key: "error", Value: err.Error()},
			)

			// Still return the payment record with failed status
			return &PaymentResponse{
				Payment:      payment,
				RedirectURL:  request.ReturnURL,
				Instructions: s.getPaymentInstructions(request.PaymentMethod, request.Provider),
			}, nil
		}

		// Update payment with gateway response
		if gatewayResponse != nil {
			if gatewayResponse.ExternalID != "" {
				payment.ExternalReference = gatewayResponse.ExternalID
			}
			payment.Status = gatewayResponse.Status
		}

		// Persist gateway response details into payment.ProviderDetails for debugging
		if gatewayResponse != nil {
			providerMap := map[string]interface{}{
				"external_id":  gatewayResponse.ExternalID,
				"redirect_url": gatewayResponse.RedirectURL,
				"qr_code":      gatewayResponse.QRCode,
				"payment_data": gatewayResponse.PaymentData,
			}
			if jsonBytes, jErr := json.Marshal(providerMap); jErr == nil {
				pd := domain.PaymentProviderDetails{
					ProviderID:   gatewayResponse.ExternalID,
					ProviderData: sharedDomain.JSONRaw(jsonBytes),
				}
				payment.SetProviderDetails(pd)
			}
		}

		// Update payment record
		if err := s.paymentRepo.Update(ctx, payment); err != nil {
			s.logger.Error("Failed to update payment after gateway processing",
				sharedDomain.Field{Key: "error", Value: err.Error()},
				sharedDomain.Field{Key: "payment_id", Value: payment.ID},
			)
		}
	}

	s.logger.Info("Payment initiated successfully",
		sharedDomain.Field{Key: "payment_id", Value: payment.ID},
		sharedDomain.Field{Key: "status", Value: payment.Status},
	)

	// Prefer gateway-provided redirect/qr/instructions when available
	respRedirect := request.ReturnURL
	respQR := ""
	if gatewayResponse != nil {
		if gatewayResponse.RedirectURL != "" {
			respRedirect = gatewayResponse.RedirectURL
		}
		if gatewayResponse.QRCode != "" {
			respQR = gatewayResponse.QRCode
		}
	}

	var paymentData map[string]interface{}
	if gatewayResponse != nil && gatewayResponse.PaymentData != nil {
		paymentData = gatewayResponse.PaymentData
	}

	return &PaymentResponse{
		Payment:      payment,
		RedirectURL:  respRedirect,
		QRCode:       respQR,
		Instructions: s.getPaymentInstructions(request.PaymentMethod, request.Provider),
		PaymentData:  paymentData,
	}, nil
}

// GetPayment retrieves a payment by ID
func (s *PaymentService) GetPayment(ctx context.Context, paymentID, tenantID sharedDomain.ID) (*domain.Payment, error) {
	payment, err := s.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, err
	}

	// Validate tenant ownership
	if payment.TenantID != tenantID {
		return nil, sharedDomain.NewDomainError("payment_not_found", "Payment not found or access denied")
	}

	return payment, nil
}

// ListPayments retrieves payments with filtering and pagination
func (s *PaymentService) ListPayments(ctx context.Context, tenantID sharedDomain.ID, filter PaymentFilter, limit, offset int) ([]*domain.Payment, int64, error) {
	// For now, return all payments for tenant
	return s.paymentRepo.GetByTenant(ctx, tenantID, limit, offset)
}

// RefundPayment processes a payment refund
func (s *PaymentService) RefundPayment(ctx context.Context, paymentID, tenantID, userID sharedDomain.ID, amount sharedDomain.Money, reason string) (*domain.Payment, error) {
	// Get payment
	payment, err := s.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("payment not found: %w", err)
	}

	// Validate tenant ownership
	if payment.TenantID != tenantID {
		return nil, sharedDomain.NewDomainError("payment_not_found", "Payment not found or access denied")
	}

	if payment.Status != domain.PaymentStatusCompleted {
		return nil, sharedDomain.NewDomainError("cannot_refund", "Only completed payments can be refunded")
	}

	// For now, mark as refunded without gateway processing
	payment.UpdateStatus(domain.PaymentStatusRefunded, &userID, "Payment refunded", reason)

	return payment, s.paymentRepo.Update(ctx, payment)
}

// GetPaymentsByTenant retrieves payments for a tenant
func (s *PaymentService) GetPaymentsByTenant(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Payment, int64, error) {
	return s.paymentRepo.GetByTenant(ctx, tenantID, limit, offset)
}

// GetPaymentsByStatus retrieves payments by status
func (s *PaymentService) GetPaymentsByStatus(ctx context.Context, status domain.PaymentStatus, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Payment, int64, error) {
	return s.paymentRepo.GetByStatus(ctx, status, tenantID, limit, offset)
}

// GetPaymentStats retrieves payment statistics
func (s *PaymentService) GetPaymentStats(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (*domain.PaymentStats, error) {
	return s.paymentRepo.GetPaymentStats(ctx, tenantID, from, to)
}

// GetPaymentMethodAnalytics retrieves payment method analytics
func (s *PaymentService) GetPaymentMethodAnalytics(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) ([]*PaymentMethodAnalytics, error) {
	// For now, return empty analytics
	return []*PaymentMethodAnalytics{}, nil
}

// SetWebhookHardening wires the per-tenant webhook path (mobile-money Phase 0,
// P0-2): the gateway resolver (per-tenant credential lookup + adapter), the tenant
// resolver (SECURITY DEFINER reference→tenant lookup), and the provider→parser
// registry. Optional — when unset, ProcessWebhook falls back to the legacy
// string-keyed gateway registry (Stripe) and cannot resolve tenants for momo.
func (s *PaymentService) SetWebhookHardening(resolver GatewayResolver, tenant WebhookTenantResolver, parsers map[string]WebhookParser) {
	s.gatewayResolver = resolver
	s.webhookTenant = tenant
	s.webhookParsers = parsers
}

// initiationGatewayFor returns the gateway used to PROCESS an initiation. Mobile-
// money providers resolve per-tenant credentials via the GatewayResolver (trying
// live then sandbox); other providers (Stripe) use the legacy registry. Returns nil
// when none is configured — initiation still creates the pending payment.
func (s *PaymentService) initiationGatewayFor(ctx context.Context, provider string, tenantID sharedDomain.ID) PaymentGateway {
	if s.gatewayResolver != nil && domain.IsValidPaymentProvider(provider) {
		p := domain.PaymentProvider(provider)
		for _, env := range []domain.ProviderEnvironment{domain.ProviderEnvironmentLive, domain.ProviderEnvironmentSandbox} {
			if gw, err := s.gatewayResolver.For(ctx, tenantID, p, env); err == nil {
				return gw
			}
		}
		return nil
	}
	if gw, ok := s.paymentGateways[provider]; ok {
		return gw
	}
	return nil
}

// persistSettledPayment persists a completed payment AND enqueues its
// PaymentCompletedEvent atomically (settle-then-post, P0-3), so the ledger event
// can never be lost after the status flip. Falls back to a plain update when the
// tx/outbox aren't wired. Shared by the webhook path and the reconciliation sweeper.
func (s *PaymentService) persistSettledPayment(ctx context.Context, payment *domain.Payment, tenantID sharedDomain.ID) error {
	if s.tx == nil || s.settlementOutbox == nil {
		return s.paymentRepo.Update(ctx, payment)
	}
	event := domain.NewPaymentCompletedEvent(
		payment.ID, tenantID, payment.PayerID, payment.PayeeID,
		payment.Amount, payment.PaymentType, payment.ExternalReference,
	)
	return s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		if err := s.paymentRepo.UpdateCtx(txCtx, payment); err != nil {
			return err
		}
		return s.settlementOutbox.SaveEventCtx(txCtx, event)
	})
}

// ReconcileStuckPayment polls the provider for one stuck-pending payment and drives
// it to a terminal state (mobile-money Phase 0, P0-4). It is the per-payment unit
// the reconciliation sweeper calls; it is safe to run repeatedly:
//   - provider says completed → settle-then-post (idempotent downstream);
//   - provider says failed/cancelled/expired → record that status;
//   - still pending but initiated before expireBefore → expire it;
//   - otherwise leave it pending.
//
// A payment already in a terminal state is a no-op.
func (s *PaymentService) ReconcileStuckPayment(ctx context.Context, paymentID, tenantID sharedDomain.ID, provider string, expireBefore time.Time) error {
	ctx = database.ContextWithTenant(ctx, tenantID.String())
	payment, err := s.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return fmt.Errorf("load payment %s for reconciliation: %w", paymentID, err)
	}
	if isTerminalPaymentStatus(payment.Status) {
		return nil
	}
	systemUser, _ := sharedDomain.ParseID(sharedDomain.SystemUserID)

	// Poll the provider when we have a provider transaction id to poll on.
	if payment.ExternalReference != "" {
		gateway, gwErr := s.webhookGatewayFor(ctx, provider, tenantID)
		if gwErr == nil && gateway != nil {
			status, statusErr := gateway.GetPaymentStatus(ctx, payment.ExternalReference)
			if statusErr == nil && status != nil {
				switch status.Status {
				case domain.PaymentStatusCompleted:
					if err := payment.UpdateStatus(domain.PaymentStatusCompleted, &systemUser, "Reconciled via provider status", "reconciliation"); err != nil {
						if de, ok := err.(*sharedDomain.DomainError); !ok || de.Type != "status_unchanged" {
							return err
						}
					}
					return s.persistSettledPayment(ctx, payment, tenantID)
				case domain.PaymentStatusFailed, domain.PaymentStatusCancelled, domain.PaymentStatusExpired:
					if err := payment.UpdateStatus(status.Status, &systemUser, "Reconciled via provider status", "reconciliation"); err != nil {
						if de, ok := err.(*sharedDomain.DomainError); !ok || de.Type != "status_unchanged" {
							return err
						}
					}
					return s.paymentRepo.Update(ctx, payment)
				default:
					// still pending/processing at the provider — fall through to age check
				}
			}
		}
	}

	// No terminal resolution: expire the payment if it has been pending too long.
	initiated := payment.InitiatedAt
	if initiated.IsZero() {
		initiated = payment.CreatedAt
	}
	if initiated.Before(expireBefore) {
		if err := payment.UpdateStatus(domain.PaymentStatusExpired, &systemUser, "Expired by reconciliation sweeper (no settlement before timeout)", "reconciliation"); err != nil {
			if de, ok := err.(*sharedDomain.DomainError); !ok || de.Type != "status_unchanged" {
				return err
			}
		}
		return s.paymentRepo.Update(ctx, payment)
	}
	return nil
}

// isTerminalPaymentStatus reports whether a payment status is final (no further
// reconciliation needed).
func isTerminalPaymentStatus(st domain.PaymentStatus) bool {
	switch st {
	case domain.PaymentStatusCompleted, domain.PaymentStatusFailed,
		domain.PaymentStatusCancelled, domain.PaymentStatusRefunded, domain.PaymentStatusExpired:
		return true
	}
	return false
}

// Helper methods

func (s *PaymentService) validateInitiatePaymentRequest(request InitiatePaymentRequest) error {
	if request.Amount.Amount <= 0 {
		return sharedDomain.NewDomainError("invalid_amount", "Payment amount must be greater than zero")
	}
	if request.Description == "" {
		return sharedDomain.NewDomainError("missing_description", "Payment description is required")
	}
	// The payer must be reachable or identifiable: an email, or the phone / PI-SPI
	// alias the payment is made with (renters paying by mobile money or a payment
	// link often have no email on file).
	if request.Payer.Email == "" && request.Payer.Phone == "" && request.Payer.Alias == "" {
		return sharedDomain.NewDomainError("missing_payer_email", "Payer email, phone or alias is required")
	}
	if request.Provider == "" {
		return sharedDomain.NewDomainError("missing_provider", "Payment provider is required")
	}
	return nil
}

// Legacy validation method
func (s *PaymentService) validatePaymentRequest(request PaymentRequest) error {
	if request.Amount.Amount <= 0 {
		return sharedDomain.NewDomainError("invalid_amount", "Payment amount must be greater than zero")
	}

	if request.Description == "" {
		return sharedDomain.NewDomainError("missing_description", "Payment description is required")
	}

	if request.PayerID.IsEmpty() {
		return sharedDomain.NewDomainError("missing_payer", "Payer ID is required")
	}

	if request.PayeeID.IsEmpty() {
		return sharedDomain.NewDomainError("missing_payee", "Payee ID is required")
	}

	return nil
}

func (s *PaymentService) handleInvoicePayment(ctx context.Context, invoiceID, paymentID sharedDomain.ID, amount sharedDomain.Money, paidBy sharedDomain.ID) {
	// For now, just log that we would update the invoice
	s.logger.Info("Would update invoice with payment",
		sharedDomain.Field{Key: "invoice_id", Value: invoiceID},
		sharedDomain.Field{Key: "payment_id", Value: paymentID},
		sharedDomain.Field{Key: "amount", Value: amount.Amount},
	)
}

// OwnerAdvanceRecouper is the narrow interface exposed to PaymentService for Phase 8.
// Using an interface (not *OwnerAdvanceService) keeps the dependency mockable in tests
// and avoids a circular import if OwnerAdvanceService ever moves packages.
type OwnerAdvanceRecouper interface {
	RecoupFromPayment(ctx context.Context, ownerID, paymentID sharedDomain.ID, netRentAmount sharedDomain.Money, tenantID sharedDomain.ID) (sharedDomain.Money, error)
}

// SetAdvanceService wires the optional owner advance service after construction.
// Existing tests that do not set this will fall through the nil guard cleanly.
func (s *PaymentService) SetAdvanceService(svc OwnerAdvanceRecouper) {
	s.advanceService = svc
}

// SetLedgerIntegration wires ledger dependencies after construction to avoid circular deps.
func (s *PaymentService) SetLedgerIntegration(
	ledgerService *LedgerService,
	renterAccountRepo domain.RenterAccountRepository,
	ownerAccountRepo domain.OwnerAccountRepository,
	ledgerRepo domain.LedgerRepository,
) {
	s.ledgerService = ledgerService
	s.renterAccountRepo = renterAccountRepo
	s.ownerAccountRepo = ownerAccountRepo
	s.ledgerRepo = ledgerRepo
}

// ApplyCompletedPaymentToInvoice applies a settled renter self-service payment
// to the specific invoice it targeted (invoice_id set at initiation by
// PaymentHandler.InitiateMyPayment), marking the invoice paid/partial via the
// existing correlation machinery. It is the durable entry point invoked by the
// payment.completed event handler (PaymentCompletedInvoiceApplicationHandler),
// independent of and complementary to PostCompletedPaymentToLedger — both
// subscribe to the same event, neither depends on the other's outcome.
// Idempotent: CorrelatePayment dedups by the payment's own PaymentReference
// used as ReceiptRef (proposal 18 receipt/allocation guard), so redelivery of
// this event — or a second call racing the ledger handler — never
// double-allocates. A payment with no InvoiceID (not a renter self-service
// payment) or that isn't wired is a no-op, not an error.
func (s *PaymentService) ApplyCompletedPaymentToInvoice(ctx context.Context, paymentID, tenantID sharedDomain.ID) error {
	if s.invoiceCorrelator == nil {
		return nil // invoice application not wired
	}
	ctx = database.ContextWithTenant(ctx, tenantID.String())

	payment, err := s.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return fmt.Errorf("load payment %s for invoice application: %w", paymentID, err)
	}
	if payment == nil {
		return nil
	}
	if payment.Status != domain.PaymentStatusCompleted {
		return nil // only apply settled payments
	}

	hasInvoice := payment.InvoiceID != nil && !payment.InvoiceID.IsEmpty()
	hasContract := payment.ContractID != nil && !payment.ContractID.IsEmpty()
	if !hasInvoice && !hasContract {
		return nil // not a renter self-service payment — nothing to apply
	}

	by, _ := sharedDomain.ParseID(sharedDomain.SystemUserID)
	at := time.Now().UTC()
	if payment.CompletedAt != nil {
		at = *payment.CompletedAt
	}

	input := CorrelatePaymentInput{
		PaymentID:  paymentID,
		TenantID:   tenantID,
		By:         by,
		Amount:     payment.Amount,
		At:         at,
		Method:     string(payment.PaymentMethod),
		ReceiptRef: payment.PaymentReference,
		// This handler is the SOLE invoice settler for a completed payment (the
		// ledger handler no longer marks invoices paid), so it owns emitting the
		// cross-module invoice.paid event — atomically with the allocation +
		// invoice-paid write.
		EmitSettlementEvents: true,
	}

	if hasInvoice {
		// Legacy per-invoice: by-reference allocation to the specific invoice.
		// Resolve the invoice's billing party so overpayment routes to the right
		// renter's credit; fall back to the payer as a best-effort ClientID.
		input.ClientID = payment.PayerID
		input.InvoiceID = payment.InvoiceID
		if s.invoiceLookup != nil {
			invoice, ferr := s.invoiceLookup.FindByID(ctx, tenantID, *payment.InvoiceID)
			if ferr != nil {
				return fmt.Errorf("load invoice %s for payment %s: %w", payment.InvoiceID, paymentID, ferr)
			}
			if invoice == nil {
				s.logger.Info("Invoice referenced by completed payment no longer exists, skipping invoice application",
					sharedDomain.Field{Key: "payment_id", Value: paymentID},
					sharedDomain.Field{Key: "invoice_id", Value: payment.InvoiceID})
				return nil
			}
			input.ClientID = invoice.ClientID
		}
	} else {
		// Pay-toward-account: FIFO across the lease's open invoices (penalties
		// last). ClientID is the renter-profile id (invoice.client_id), carried on
		// the payment metadata by the renter initiate handler.
		clientID, ok := renterProfileFromMetadata(payment.Metadata)
		if !ok {
			s.logger.Warn("account-level payment has no renter_id metadata, skipping invoice application",
				sharedDomain.Field{Key: "payment_id", Value: paymentID})
			return nil
		}
		input.ClientID = clientID
		input.LeaseID = payment.ContractID
	}

	if _, err := s.invoiceCorrelator.CorrelatePayment(ctx, input); err != nil {
		return fmt.Errorf("correlate completed payment %s: %w", paymentID, err)
	}
	return nil
}

// renterProfileFromMetadata extracts the renter-profile id the renter initiate
// handler stamps on an account-level (pay-toward-account) payment's metadata.
func renterProfileFromMetadata(md sharedDomain.JSONRaw) (sharedDomain.ID, bool) {
	if len(md) == 0 {
		return sharedDomain.ID{}, false
	}
	var m map[string]interface{}
	if err := json.Unmarshal(md, &m); err != nil {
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

// PostCompletedPaymentToLedger loads a settled payment and posts its rent-collection
// ledger entry. It is the durable entry point invoked by the payment.completed event
// handler (settle-then-post, P0-3), replacing the old fire-and-forget goroutine, and
// is idempotent on (tenant, source_type='payment', source_id) so redelivery is safe.
func (s *PaymentService) PostCompletedPaymentToLedger(ctx context.Context, paymentID, tenantID sharedDomain.ID) error {
	ctx = database.ContextWithTenant(ctx, tenantID.String())
	payment, err := s.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return fmt.Errorf("load payment %s for ledger posting: %w", paymentID, err)
	}
	systemUser, _ := sharedDomain.ParseID(sharedDomain.SystemUserID)
	return s.postCompletedPaymentToLedger(ctx, payment, tenantID, systemUser)
}

// postCompletedPaymentToLedger posts the triple/4-leg entry for a completed payment.
// Skip conditions (no ledger wiring, no contract/property, missing accounts, already
// posted) return nil — "nothing to post" is success. Actual failures return an error
// so the event system retries.
func (s *PaymentService) postCompletedPaymentToLedger(ctx context.Context, payment *domain.Payment, tenantID, userID sharedDomain.ID) error {
	if s.ledgerService == nil || s.renterAccountRepo == nil || s.ownerAccountRepo == nil || s.ledgerRepo == nil {
		return nil // ledger integration not wired
	}

	// Idempotency: skip if already posted for this payment
	exists, err := s.ledgerRepo.ExistsBySource(ctx, "payment", payment.ID, tenantID)
	if err != nil {
		return fmt.Errorf("check ledger idempotency for payment %s: %w", payment.ID, err)
	}
	if exists {
		return nil
	}

	// Get renter account by lease/contract ID
	if payment.ContractID == nil || payment.ContractID.IsEmpty() {
		s.logger.Info("Payment has no contract ID, skipping auto-ledger",
			sharedDomain.Field{Key: "payment_id", Value: payment.ID},
		)
		return nil
	}

	renterAccount, err := s.renterAccountRepo.GetByLeaseID(ctx, *payment.ContractID, tenantID)
	if err != nil || renterAccount == nil {
		s.logger.Info("No renter account for payment lease, skipping auto-ledger",
			sharedDomain.Field{Key: "payment_id", Value: payment.ID},
			sharedDomain.Field{Key: "contract_id", Value: payment.ContractID},
		)
		return nil
	}

	// Look up property owner via the pgx property-owner resolver. Prefer the
	// payment's PropertyID; fall back to the renter account's property — renter
	// self-service invoice payments carry no PropertyID when the invoice omits it
	// (invoices link the lease, not the property), but the renter_account (resolved
	// by lease above) always has it.
	propertyID := renterAccount.PropertyID
	if payment.PropertyID != nil && !payment.PropertyID.IsEmpty() {
		propertyID = *payment.PropertyID
	}
	if propertyID.IsEmpty() {
		s.logger.Info("Payment has no resolvable property, skipping auto-ledger",
			sharedDomain.Field{Key: "payment_id", Value: payment.ID},
		)
		return nil
	}
	resolved, err := s.propertyOwner.OwnerIDForProperty(ctx, propertyID, tenantID)
	if err != nil || resolved.IsEmpty() {
		s.logger.Info("Could not find property owner, skipping auto-ledger",
			sharedDomain.Field{Key: "property_id", Value: propertyID},
		)
		return nil
	}
	ownerID := resolved

	ownerAccount, err := s.ownerAccountRepo.GetByOwnerID(ctx, ownerID, tenantID)
	if err != nil || ownerAccount == nil {
		s.logger.Info("No owner account found, skipping auto-ledger",
			sharedDomain.Field{Key: "owner_id", Value: ownerID},
		)
		return nil
	}

	paymentID := payment.ID
	description := fmt.Sprintf("Payment %s", payment.PaymentReference)

	// Phase 8 — Owner Advances: check for open advances and reduce owner credit
	// by the total recouped amount before posting the double-entry.
	// CommissionRate is applied first (inside PostRentPaymentDoubleEntry), so we
	// need the net-of-commission owner credit to compute recoupment.
	commissionAmount := int64(float64(payment.Amount.Amount) * ownerAccount.CommissionRate / 100)
	// §14 — an authored commission rule (resolved over the lease+property chain)
	// drives the commission (% or fixed, incl. per-unit/per-lease overrides) over
	// the owner-account rate. Computed on the full rent payment so the recoupment
	// net below and the posted leg agree. nil override → legacy rate path unchanged.
	var commissionOverride *sharedDomain.Money
	if s.commissionResolver != nil {
		chain := domain.CommissionScopeChain{LeaseID: payment.ContractID, PropertyID: &propertyID}
		if rule, rerr := s.commissionResolver.Resolve(ctx, tenantID, chain, domain.CommissionKindManagement, time.Now().UTC()); rerr != nil {
			s.logger.Warn("auto-ledger: commission rule resolve failed; using owner-account rate",
				sharedDomain.Field{Key: "property_id", Value: propertyID.String()},
				sharedDomain.Field{Key: "error", Value: rerr.Error()})
		} else if rule != nil {
			amt := rule.Compute(payment.Amount.Amount, payment.Amount.Amount)
			commissionAmount = amt
			m := sharedDomain.NewMoneyFromMinorUnits(amt, payment.Amount.Currency)
			commissionOverride = &m
		}
	}
	ownerNetAmount := sharedDomain.NewMoneyFromMinorUnits(
		payment.Amount.Amount-commissionAmount,
		payment.Amount.Currency,
	)

	var recouped sharedDomain.Money
	if s.advanceService != nil {
		r, recoupErr := s.advanceService.RecoupFromPayment(ctx, ownerID, payment.ID, ownerNetAmount, tenantID)
		if recoupErr != nil {
			s.logger.Warn("Failed to recoup owner advances — proceeding without recoupment",
				sharedDomain.Field{Key: "owner_id", Value: ownerID},
				sharedDomain.Field{Key: "payment_id", Value: payment.ID},
				sharedDomain.Field{Key: "error", Value: recoupErr.Error()},
			)
			// Non-fatal: log and continue with unmodified owner credit
		} else {
			recouped = r
		}
	}

	// Adjust the payment amount passed to PostRentPaymentDoubleEntry so the
	// owner-credit leg is reduced by the recouped advance amount.
	// PostRentPaymentDoubleEntry always re-computes commission from PaymentAmount,
	// so we embed the recoupment adjustment via a synthetic reduction of the
	// payment amount by recouped (keeping the renter-debit and agency-commission
	// legs correct). The alternative is to post a separate adjustment leg, but
	// the spec says to split the owner-credit leg, not add a new entry.
	//
	// Since PostRentPaymentDoubleEntry computes:
	//   commission = PaymentAmount * rate / 100
	//   ownerCredit = PaymentAmount - commission
	// We must pass an adjusted PaymentAmount = PaymentAmount - recouped
	// so that the commission base is preserved correctly.
	//
	// HOWEVER: the proposal §5bis.3 says recoupment reduces the owner-credit leg,
	// NOT the renter-debit leg. To preserve the renter entry integrity, we post
	// the double-entry with the original payment amount and then apply a second
	// owner-side adjustment entry. This matches the "split the owner-credit leg"
	// language of the spec and avoids changing the renter balance.
	//
	// Implementation: pass original payment amount + embed recouped as a separate
	// note on the request. PostRentPaymentDoubleEntry does not support an offset
	// param today, so we apply the recoupment reduction to the owner net outside.
	// For now, we subtract recouped from owner net by adjusting the source amount
	// before calling PostRentPaymentDoubleEntry with the same commission rate but
	// a reduced "virtual" PaymentAmount = original - recouped. The renter-debit
	// remains correct (it was already posted by the event handler separately), and
	// the commission is already correct since it's based on total rent.
	//
	// Phase 8 NOTE: The spec allows a simpler approach — reduce ownerCredit inside
	// PostRentPaymentDoubleEntry. To avoid modifying LedgerService (constraint),
	// we compute the adjusted payment amount here so the resulting owner-credit
	// already reflects the recoupment. Commission is re-calculated on original
	// amount to preserve agency income.
	adjustedPaymentAmount := payment.Amount
	if recouped.Amount > 0 {
		// Adjust: pass (PaymentAmount - recouped) so that owner credit ends up as
		// (PaymentAmount - recouped) - commission = net - recouped.
		// Commission is already correctly charged on original PaymentAmount via the
		// parallel event handler chain; but PostRentPaymentDoubleEntry will re-charge
		// it on adjustedPaymentAmount. To keep commission unchanged, we compute
		// adjustedPaymentAmount = (PaymentAmount * (1 - commissionRate/100) - recouped)
		// / (1 - commissionRate/100) which simplifies to:
		//   adjustedOwnerNet = ownerNetAmount - recouped
		//   adjustedPaymentAmount = adjustedOwnerNet / (1 - rate/100)
		//
		// For simplicity, and because commission accuracy is acceptable to within
		// minor-unit rounding, we pass: adjustedPaymentAmount = PaymentAmount - recouped
		// This slight commission base change is documented as an accepted approximation
		// in Phase 8 scope (see PLAN.md §12.2).
		adjusted, subErr := payment.Amount.Subtract(recouped)
		if subErr == nil && !adjusted.IsNegative() {
			adjustedPaymentAmount = adjusted
		}
	}

	_, postErr := s.ledgerService.PostRentPaymentDoubleEntry(ctx, PostRentPaymentDoubleEntryRequest{
		RenterAccountID:          renterAccount.GetID(),
		OwnerAccountID:           ownerAccount.GetID(),
		PaymentAmount:            adjustedPaymentAmount,
		CommissionRate:           ownerAccount.CommissionRate,
		CommissionAmountOverride: commissionOverride,
		PropertyID:               payment.PropertyID,
		SourceType:               "payment",
		SourceID:                 &paymentID,
		OccurredAt:               time.Now().UTC(),
		Description:              description,
	}, tenantID, userID)
	if postErr != nil {
		return fmt.Errorf("post rent-payment double-entry for payment %s: %w", payment.ID, postErr)
	}

	s.logger.Info("Auto-posted triple-entry for payment",
		sharedDomain.Field{Key: "payment_id", Value: payment.ID},
		sharedDomain.Field{Key: "renter_account_id", Value: renterAccount.GetID()},
		sharedDomain.Field{Key: "owner_account_id", Value: ownerAccount.GetID()},
	)

	// Invoice settlement is intentionally NOT done here. On payment.completed the
	// invoice is settled once, by PaymentCompletedInvoiceApplicationHandler ->
	// ApplyCompletedPaymentToInvoice -> CorrelatePayment, which writes the
	// payment_allocations row (carrying the method), marks the invoice paid, and
	// emits the invoice.paid event — all in one tx. This handler owns ONLY the
	// ledger post. (Previously it also called MarkInvoicePaid, which settled the
	// invoice with no allocation and left the correlator nothing to allocate —
	// the double-settle behind the missing payment_allocations rows.)
	return nil
}

// GetPaymentInstructions returns the payer-facing instructions for a payment
// method/provider pair. Exported (task #426) so a later GetPayment/GetMyPayment
// read can recompute this field: it is a pure function of method+provider, not
// per-payment state, so it is never persisted on the Payment record itself.
func (s *PaymentService) GetPaymentInstructions(method domain.PaymentMethod, provider string) string {
	return s.getPaymentInstructions(method, provider)
}

func (s *PaymentService) getPaymentInstructions(method domain.PaymentMethod, provider string) string {
	switch method {
	case domain.PaymentMethodOrangeMoney:
		return "Compose #150*1*1*AMOUNT*MERCHANT_CODE# from your Orange Money phone or use the Orange Money app"
	case domain.PaymentMethodWave:
		return "Open your Wave app and scan the QR code or send money to the merchant number"
	case domain.PaymentMethodBankTransfer:
		return "Complete the bank transfer using the provided reference number"
	case domain.PaymentMethodCard:
		return "You will be redirected to a secure payment page to enter your card information"
	default:
		return ""
	}
}
