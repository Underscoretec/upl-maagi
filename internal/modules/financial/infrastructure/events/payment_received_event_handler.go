package events

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	financialDomain "maagi/internal/modules/financial/domain"
	financialServices "maagi/internal/modules/financial/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/inbox"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PaymentReceivedEventHandler handles rental.payment.received events.
// When a rent payment is recorded, this handler:
//  1. Posts the full 4-leg rent-collection entry (renter charge / renter
//     payment / owner net credit / agency commission) via
//     LedgerService.PostRentPaymentDoubleEntry — the same API the legacy
//     importer uses, so operational and import paths produce identical
//     ledger shapes.
//  2. Creates a financial.payments row linked back to the rent_payment.
type PaymentReceivedEventHandler struct {
	ledgerService        *financialServices.LedgerService
	renterAccountService *financialServices.RenterAccountService
	ownerAccountService  *financialServices.OwnerAccountService
	paymentRepo          financialDomain.PaymentRepository
	logger               domain.Logger
	inboxStore           inbox.Store
	pilotPool            *pgxpool.Pool // RLS-subject pool for RunInTenantTx
}

// NewPaymentReceivedEventHandler creates a new payment received event handler.
func NewPaymentReceivedEventHandler(
	ledgerService *financialServices.LedgerService,
	renterAccountService *financialServices.RenterAccountService,
	ownerAccountService *financialServices.OwnerAccountService,
	logger domain.Logger,
	inboxStore inbox.Store,
	pilotPool *pgxpool.Pool,
) *PaymentReceivedEventHandler {
	return &PaymentReceivedEventHandler{
		ledgerService:        ledgerService,
		renterAccountService: renterAccountService,
		ownerAccountService:  ownerAccountService,
		logger:               logger,
		inboxStore:           inboxStore,
		pilotPool:            pilotPool,
	}
}

// WithPaymentRepository wires the financial PaymentRepository used to create
// financial.payments rows for newly processed rent payments.
func (h *PaymentReceivedEventHandler) WithPaymentRepository(repo financialDomain.PaymentRepository) *PaymentReceivedEventHandler {
	h.paymentRepo = repo
	return h
}

// paymentReceivedPayload is used to deserialize the payment received event payload.
type paymentReceivedPayload struct {
	PaymentID        domain.ID    `json:"payment_id"`
	LeaseID          domain.ID    `json:"lease_id"`
	TenantID         domain.ID    `json:"tenant_id"`
	ProcessedBy      domain.ID    `json:"processed_by"`
	AmountPaid       domain.Money `json:"amount_paid"`
	// AmountDue carries the full rent obligation for the period so the
	// projector's charge leg reflects arrears for partial payments. Optional —
	// older events without this field fall back to AmountPaid (charge =
	// payment, no arrears tracking).
	AmountDue domain.Money `json:"amount_due,omitempty"`
	// PriorAmountPaid is the rent_payment's cumulative amount_paid BEFORE
	// this call. When >0, this is a subsequent installment for the same
	// period and the handler suppresses the charge leg (already emitted by
	// the first installment) via rent_legs=payment_only on the transaction.
	PriorAmountPaid  domain.Money `json:"prior_amount_paid,omitempty"`
	PaymentMethod    string       `json:"payment_method"`
	TransactionID    string       `json:"transaction_id,omitempty"`
	PaidAt           time.Time    `json:"paid_at"`
	IsPartialPayment bool         `json:"is_partial_payment"`
	RemainingBalance domain.Money `json:"remaining_balance,omitempty"`
	// Cheque-specific fields (populated when payment_method == "check")
	ChequeBank   string `json:"cheque_bank,omitempty"`
	ChequeNumber string `json:"cheque_number,omitempty"`
	ChequeScanID string `json:"cheque_scan_id,omitempty"`
}

// Handle processes the rental.payment.received event.
func (h *PaymentReceivedEventHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
	messageID := event.GetEventID().String()
	handlerName := "PaymentReceivedEventHandler.Handle"

	payload, err := json.Marshal(event.GetPayload())
	if err != nil {
		return fmt.Errorf("failed to marshal event payload: %w", err)
	}

	return h.inboxStore.ProcessIdempotent(
		ctx,
		event.GetTenantID().String(),
		messageID,
		handlerName,
		event.GetEventType(),
		payload,
		func(ctx context.Context) error {
			if h.logger != nil {
				h.logger.Info("Processing payment received event",
					domain.Field{Key: "event_id", Value: event.GetEventID().String()},
					domain.Field{Key: payment_id_key, Value: event.GetAggregateID().String()},
					domain.Field{Key: "tenant_id", Value: event.GetTenantID().String()},
				)
			}

			// Deserialize the event payload
			data, err := h.extractPayload(event)
			if err != nil {
				if h.logger != nil {
					h.logger.Error("Failed to extract payment received payload",
						domain.Field{Key: "error", Value: err.Error()},
					)
				}
				return fmt.Errorf("failed to extract payment received payload: %w", err)
			}

			// Run DB operations within RLS context so that tenant isolation
			// policies allow the queries (event handlers run outside HTTP
			// middleware, so app.current_tenant_id is not set by default).
			return database.RunInTenantTx(ctx, h.pilotPool, data.TenantID.String(), database.RoleAppUser, func(rlsCtx context.Context, tx pgx.Tx) error {
				// Look up the renter account by lease.
				renterResp, err := h.renterAccountService.GetRenterAccountByLease(rlsCtx, data.LeaseID, data.TenantID)
				if err != nil {
					// If no renter account exists for this lease, log a warning and return nil.
					// The account may not have been created yet (e.g., for newly activated leases).
					if h.logger != nil {
						h.logger.Warn("No renter account found for lease, skipping ledger posting",
							domain.Field{Key: "lease_id", Value: data.LeaseID.String()},
							domain.Field{Key: "error", Value: err.Error()},
						)
					}
					return nil
				}
				renterAccount := renterResp.Account

				// IF-9 — per-lease ledger-feeder exclusivity: when this lease
				// is invoice-mode, InvoiceLedgerPoster (charge-on-issue +
				// payment-on-allocation) owns renter_accounts, not this
				// schedule-driven 4-leg projection. Skip as a clean no-op —
				// still record the financial.payments bridge row (audit/
				// reporting only, not a ledger posting) so the payment
				// remains visible even though the ledger leg is posted
				// elsewhere.
				if renterAccount.BillingMode == financialDomain.BillingModeInvoice {
					if h.logger != nil {
						h.logger.Info("Skipping schedule-driven 4-leg post — lease is invoice-mode, fed by the invoice ledger poster",
							domain.Field{Key: "lease_id", Value: data.LeaseID.String()},
							domain.Field{Key: "renter_account_id", Value: renterAccount.GetID().String()},
							domain.Field{Key: payment_id_key, Value: data.PaymentID.String()},
						)
					}
					h.createFinancialPaymentRecord(rlsCtx, tx, data)
					return nil
				}

				// Look up the owner account so we can post the full 4-leg
				// rent-collection (charge + payment + owner net + agency
				// commission) instead of the legacy 1-leg renter-only post.
				if h.ownerAccountService == nil {
					if h.logger != nil {
						h.logger.Error("OwnerAccountService not wired — cannot post rent-collection double-entry",
							domain.Field{Key: payment_id_key, Value: data.PaymentID.String()},
						)
					}
					return fmt.Errorf("ownerAccountService not configured on PaymentReceivedEventHandler")
				}
				ownerResp, err := h.ownerAccountService.GetAccountByOwner(rlsCtx, renterAccount.OwnerID, data.TenantID)
				if err != nil {
					if h.logger != nil {
						h.logger.Warn("No owner account found, skipping ledger posting",
							domain.Field{Key: "owner_id", Value: renterAccount.OwnerID.String()},
							domain.Field{Key: payment_id_key, Value: data.PaymentID.String()},
							domain.Field{Key: "error", Value: err.Error()},
						)
					}
					return nil
				}
				ownerAccount := ownerResp.Account

				// Commission rate — primary source is OwnerAccount.CommissionRate.
				// If 0, log a warning so operators can spot misconfigured owners
				// (the posting still proceeds; agency commission leg will be 0).
				commissionRate := ownerAccount.CommissionRate
				if commissionRate == 0 && h.logger != nil {
					h.logger.Warn("Owner account has 0% commission rate — agency commission leg will be empty",
						domain.Field{Key: "owner_account_id", Value: ownerAccount.GetID().String()},
						domain.Field{Key: payment_id_key, Value: data.PaymentID.String()},
					)
				}

				// Charge amount = full rent obligation for the period; only stamped
				// when the producing event carries it. Otherwise the projector
				// falls back to AmountPaid (charge == payment), correct for fully
				// paid rows but loses arrears for partial payments.
				chargeAmount := data.AmountDue
				if chargeAmount.Amount == 0 {
					chargeAmount = data.AmountPaid
				}

				description := "Rent payment received"
				if data.PaymentMethod != "" {
					description = fmt.Sprintf("Rent payment received (%s)", data.PaymentMethod)
				}

				// First vs subsequent installment for the same (lease, due_date).
				// First installment fires the full 4-leg projection (charge +
				// payment + owner credit + agency commission). Subsequent
				// installments fire 3 legs only (no charge) so the renter
				// isn't re-charged the full obligation on every payment —
				// without this, two operational installments on the same
				// period would show 2x the obligation in the renter ledger.
				rentLegs := ""
				if data.PriorAmountPaid.Amount > 0 {
					rentLegs = "payment_only"
				}

				paymentID := data.PaymentID
				propertyID := renterAccount.PropertyID
				req := financialServices.PostRentPaymentDoubleEntryRequest{
					RenterAccountID: renterAccount.GetID(),
					OwnerAccountID:  ownerAccount.GetID(),
					PaymentAmount:   data.AmountPaid,
					ChargeAmount:    chargeAmount,
					RentLegs:        rentLegs,
					CommissionRate:  commissionRate,
					PropertyID:      &propertyID,
					SourceType:      "rent_payment",
					SourceID:        &paymentID,
					OccurredAt:      data.PaidAt,
					Description:     description,
				}

				result, err := h.ledgerService.PostRentPaymentDoubleEntry(rlsCtx, req, data.TenantID, data.ProcessedBy)
				if err != nil {
					if h.logger != nil {
						h.logger.Error("Failed to post rent payment double-entry to ledger",
							domain.Field{Key: payment_id_key, Value: data.PaymentID.String()},
							domain.Field{Key: "renter_account_id", Value: renterAccount.GetID().String()},
							domain.Field{Key: "owner_account_id", Value: ownerAccount.GetID().String()},
							domain.Field{Key: "error", Value: err.Error()},
						)
					}
					return fmt.Errorf("failed to post rent payment to ledger: %w", err)
				}

				if h.logger != nil && result != nil && result.RenterEntry != nil {
					h.logger.Info("Rent payment posted to ledger (4-leg)",
						domain.Field{Key: "renter_entry_id", Value: result.RenterEntry.ID.String()},
						domain.Field{Key: "renter_account_id", Value: renterAccount.GetID().String()},
						domain.Field{Key: "owner_account_id", Value: ownerAccount.GetID().String()},
						domain.Field{Key: payment_id_key, Value: data.PaymentID.String()},
					)
				}

				// Create a financial.payments record and link it back to the rent_payment.
				// This is non-fatal — a failure here must not roll back the ledger posting.
				h.createFinancialPaymentRecord(rlsCtx, tx, data)

				return nil
			})
		},
	)
}

const payment_id_key = "payment_id"

// GetEventType returns the event type this handler processes.
func (h *PaymentReceivedEventHandler) GetEventType() string {
	return "rental.payment.received"
}

// GetHandlerName returns the handler name for consumer identification.
func (h *PaymentReceivedEventHandler) GetHandlerName() string {
	return "PaymentReceivedEventHandler"
}

// extractPayload converts a generic domain event to the typed payload.
func (h *PaymentReceivedEventHandler) extractPayload(event domain.DomainEvent) (*paymentReceivedPayload, error) {
	payloadBytes, err := json.Marshal(event.GetPayload())
	if err != nil {
		return nil, fmt.Errorf("failed to marshal event payload: %w", err)
	}

	var data paymentReceivedPayload
	if err := json.Unmarshal(payloadBytes, &data); err != nil {
		return nil, fmt.Errorf("failed to unmarshal payment received payload: %w", err)
	}

	return &data, nil
}

// createFinancialPaymentRecord creates a financial.payments row for a newly received rent payment
// and links it back via UPDATE rental.rent_payments SET payment_id = ?.
// Errors are logged as warnings but do not propagate — ledger posting takes priority.
func (h *PaymentReceivedEventHandler) createFinancialPaymentRecord(
	ctx context.Context,
	tx pgx.Tx,
	data *paymentReceivedPayload,
) {
	if h.paymentRepo == nil {
		// Repository not wired — skip silently (e.g. in unit tests that don't configure it).
		return
	}

	// Build a short, human-readable payment number from the rent_payment UUID prefix.
	paymentNumber := "PAY-" + data.PaymentID.String()[:8]

	// Map the string payment method to the financial domain enum.
	method := financialDomain.PaymentMethodCash
	switch strings.ToLower(data.PaymentMethod) {
	case "check", "cheque", "chèque":
		method = financialDomain.PaymentMethodCheck
	case "bank_transfer", "transfer", "virement":
		method = financialDomain.PaymentMethodBankTransfer
	case "orange_money", "orangemoney":
		method = financialDomain.PaymentMethodOrangeMoney
	case "wave":
		method = financialDomain.PaymentMethodWave
	case "card", "credit_card", "debit_card":
		method = financialDomain.PaymentMethodCard
	}

	// We need a PayerID and PayeeID for the Payment struct's non-null columns.
	// Use ProcessedBy as the payer (the person who recorded the payment) and
	// TenantID as a stand-in payee — the actual parties are on the rent_payment record.
	fp := financialDomain.Payment{
		AggregateRoot:    domain.NewAggregateRoot(domain.NewID(), data.TenantID, data.ProcessedBy),
		PaymentReference: paymentNumber,
		Amount:           data.AmountPaid,
		Currency:         data.AmountPaid.Currency,
		Description:      fmt.Sprintf("Rent payment %s", data.PaymentID.String()[:8]),
		PayerID:          data.ProcessedBy,
		PayeeID:          data.TenantID,
		PaymentMethod:    method,
		Provider:         "manual",
		Status:           financialDomain.PaymentStatusCompleted,
		PaymentType:      financialDomain.PaymentTypeRent,
		Category:         "rent_payment",
		ContractID:       &data.LeaseID,
		InitiatedAt:      data.PaidAt,
		StatusHistory:    domain.JSONRaw("[]"),
		Tags:             make([]string, 0),
		Metadata:         domain.JSONRaw("{}"),
		ComplianceChecks: domain.JSONRaw("[]"),
	}

	// Add cheque details when present.
	if data.ChequeBank != "" || data.ChequeNumber != "" {
		var scanID *string
		if data.ChequeScanID != "" {
			s := data.ChequeScanID
			scanID = &s
		}
		if err := fp.SetChequeDetails(data.ChequeBank, data.ChequeNumber, scanID); err != nil {
			if h.logger != nil {
				h.logger.Warn("Failed to encode cheque details for financial payment",
					domain.Field{Key: payment_id_key, Value: data.PaymentID.String()},
					domain.Field{Key: "error", Value: err.Error()},
				)
			}
		}
	}

	if err := h.paymentRepo.Create(ctx, &fp); err != nil {
		if h.logger != nil {
			h.logger.Warn("Failed to create financial payment record for rent payment",
				domain.Field{Key: payment_id_key, Value: data.PaymentID.String()},
				domain.Field{Key: "financial_payment_id", Value: fp.ID.String()},
				domain.Field{Key: "error", Value: err.Error()},
			)
		}
		return
	}

	// Link the new financial.payments row back to rental.rent_payments on the
	// same ambient tenant tx (so the INSERT above and this UPDATE commit together).
	// tx may be nil in unit tests; skip the link in that case.
	if tx != nil {
		if _, err := tx.Exec(ctx,
			"UPDATE rental.rent_payments SET payment_id = $1::uuid WHERE id = $2::uuid AND payment_id IS NULL",
			fp.ID.String(), data.PaymentID.String(),
		); err != nil {
			if h.logger != nil {
				h.logger.Warn("Failed to link financial payment back to rent_payment",
					domain.Field{Key: payment_id_key, Value: data.PaymentID.String()},
					domain.Field{Key: "financial_payment_id", Value: fp.ID.String()},
					domain.Field{Key: "error", Value: err.Error()},
				)
			}
			return
		}
	}

	if h.logger != nil {
		h.logger.Info("Financial payment record created and linked to rent_payment",
			domain.Field{Key: payment_id_key, Value: data.PaymentID.String()},
			domain.Field{Key: "financial_payment_id", Value: fp.ID.String()},
		)
	}
}

// RegisterPaymentReceivedEventHandlers registers all payment-received event handlers.
func RegisterPaymentReceivedEventHandlers(
	eventBus domain.EventBus,
	ledgerService *financialServices.LedgerService,
	renterAccountService *financialServices.RenterAccountService,
	ownerAccountService *financialServices.OwnerAccountService,
	logger domain.Logger,
	inboxStore inbox.Store,
	pilotPool *pgxpool.Pool,
) error {
	handler := NewPaymentReceivedEventHandler(ledgerService, renterAccountService, ownerAccountService, logger, inboxStore, pilotPool)

	if err := eventBus.Subscribe(handler.GetEventType(), handler); err != nil {
		return fmt.Errorf("failed to subscribe payment received event handler: %w", err)
	}

	if logger != nil {
		logger.Info("Payment received event handler registered",
			domain.Field{Key: "event_type", Value: handler.GetEventType()},
		)
	}

	return nil
}

// RegisterPaymentReceivedEventHandlersWithRepo is like RegisterPaymentReceivedEventHandlers
// but also wires the financial PaymentRepository for the event bridge.
func RegisterPaymentReceivedEventHandlersWithRepo(
	eventBus domain.EventBus,
	ledgerService *financialServices.LedgerService,
	renterAccountService *financialServices.RenterAccountService,
	ownerAccountService *financialServices.OwnerAccountService,
	paymentRepo financialDomain.PaymentRepository,
	logger domain.Logger,
	inboxStore inbox.Store,
	pilotPool *pgxpool.Pool,
) error {
	handler := NewPaymentReceivedEventHandler(ledgerService, renterAccountService, ownerAccountService, logger, inboxStore, pilotPool).
		WithPaymentRepository(paymentRepo)

	if err := eventBus.Subscribe(handler.GetEventType(), handler); err != nil {
		return fmt.Errorf("failed to subscribe payment received event handler: %w", err)
	}

	if logger != nil {
		logger.Info("Payment received event handler registered (with financial payment bridge)",
			domain.Field{Key: "event_type", Value: handler.GetEventType()},
		)
	}

	return nil
}
