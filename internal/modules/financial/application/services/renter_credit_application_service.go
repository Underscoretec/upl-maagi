package services

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"time"

	"maagi/internal/modules/financial/domain"
	"maagi/internal/shared/application/persistence"
	sharedDomain "maagi/internal/shared/domain"
)

// renterCreditStore is the narrow credit port this service needs: read the
// standing balance and record a (signed) movement. Consuming credit writes a
// NEGATIVE movement so BalanceByClient nets add − consume. Satisfied by the
// financial RenterCreditRepository.
type renterCreditStore interface {
	// LockClientCredit serializes drawdowns of one renter's credit for the rest of
	// the caller's transaction.
	LockClientCredit(ctx context.Context, tenantID, clientID sharedDomain.ID) error
	BalanceByClient(ctx context.Context, tenantID, clientID sharedDomain.ID) (sharedDomain.Money, error)
	AddCredit(ctx context.Context, tenantID, clientID sharedDomain.ID, amount sharedDomain.Money, reason string, by sharedDomain.ID) error
}

// renterAccountByKeyReader resolves a renter account from an invoice (lease →
// contract → client fallback, mirroring InvoiceLedgerPoster.resolveRenterAccount)
// so the credit-application ledger legs carry the real renter account id.
// Satisfied by domain.RenterAccountRepository.
type renterAccountByKeyReader interface {
	GetByLeaseID(ctx context.Context, leaseID, tenantID sharedDomain.ID) (*domain.RenterAccount, error)
	GetByRenterID(ctx context.Context, renterID, tenantID sharedDomain.ID) (*domain.RenterAccount, error)
}

// creditAllocationWriter records a structured credit→invoice link (a
// payment_allocation with method="credit") so the invoice's "Payments applied"
// view can surface the settlement — the #494 "Credit carried forward" line.
// Satisfied by domain.PaymentAllocationRepository; nil-safe (when unwired the
// settlement still happens, just without the display row). Enlists in the
// ambient credit-application tx.
type creditAllocationWriter interface {
	Create(ctx context.Context, allocation *domain.PaymentAllocation) error
}

// CreditAllocationMethod is the payment_allocations.method value stamped on a
// credit-settled allocation — distinguishes it from a cash allocation so the UI
// labels it "Credit carried forward (overpayment)" / "Avoir reporté".
const CreditAllocationMethod = "credit"

// RenterCreditApplicationService draws down a renter's standing credit against
// their open invoices (renter-credit-lifecycle.md, the consume path). It is the
// deposit-application pattern with the renter_credit bucket in place of
// deposit_liability: for each FIFO-ordered open invoice it settles up to its
// outstanding from credit, posting ONE CategoryCreditApplication transaction
// (projector-authoritative → renter payment −A, agency renter_credit −A, owner
// +net, agency commission +comm; NO cash), recording the drawdown as a negative
// renter_credit_entries movement, and reducing the invoice's outstanding — all on
// one WithinTenantTx.
//
// Triggers (wired by the caller): primary = invoice issue (auto-apply available
// credit when a new invoice is issued); secondary = before settlement (draw down
// credit before allocating new cash). Both reuse ApplyAvailableCredit.
//
// Fail-closed + nil-safe: when any required dependency is unwired the service is
// a no-op (returns nil, nil) — the credit simply stays in renter_credit_entries,
// exactly as before this feature.
type RenterCreditApplicationService struct {
	credit             renterCreditStore
	openInvoices       OpenInvoiceRepository
	renterAccounts     renterAccountByKeyReader
	ownerReader        ownerAccountReader
	transactionService renterTransactionCreator
	ledgerProjector    renterLedgerProjector
	tx                 persistence.TxManager
	allocations        creditAllocationWriter
	logger             sharedDomain.Logger

	// enabled gates the whole service on a feature flag (wired to the same
	// invoice-first flag as the ledger poster, so credit application stays
	// dormant until invoice-first posting is on). nil → always enabled.
	enabled func() bool

	// commissionResolver, when wired, lets an authored commission_rules row drive
	// the credit-application commission (% or fixed, incl. overrides) instead of
	// the owner-account rate. Strangler-safe: nil, or no rule for the chain, keeps
	// the legacy rate path. See commission-resolution.md §14.
	commissionResolver *CommissionResolver
}

// WithCommissionResolver wires the optional commission resolver used by the
// credit-application commission. nil-safe — unset keeps the legacy owner-account-
// rate path. Returns the receiver for chaining.
func (s *RenterCreditApplicationService) WithCommissionResolver(r *CommissionResolver) *RenterCreditApplicationService {
	s.commissionResolver = r
	return s
}

// WithEnabledFlag gates ApplyAvailableCredit on a feature flag. When the flag is
// off the service is a no-op. Returns the receiver for chaining.
func (s *RenterCreditApplicationService) WithEnabledFlag(enabled func() bool) *RenterCreditApplicationService {
	s.enabled = enabled
	return s
}

// WithAllocationWriter wires the payment-allocation writer so each credit
// settlement also records a structured method="credit" allocation (the #494
// "Credit carried forward" display row). Nil-safe: when unwired the settlement
// still posts, just without the allocation row. Returns the receiver for chaining.
func (s *RenterCreditApplicationService) WithAllocationWriter(w creditAllocationWriter) *RenterCreditApplicationService {
	s.allocations = w
	return s
}

// NewRenterCreditApplicationService wires the service. All dependencies are
// required for the service to do anything; a nil in any of them makes
// ApplyAvailableCredit a safe no-op.
func NewRenterCreditApplicationService(
	credit renterCreditStore,
	openInvoices OpenInvoiceRepository,
	renterAccounts renterAccountByKeyReader,
	ownerReader ownerAccountReader,
	transactionService renterTransactionCreator,
	ledgerProjector renterLedgerProjector,
	tx persistence.TxManager,
	logger sharedDomain.Logger,
) *RenterCreditApplicationService {
	return &RenterCreditApplicationService{
		credit:             credit,
		openInvoices:       openInvoices,
		renterAccounts:     renterAccounts,
		ownerReader:        ownerReader,
		transactionService: transactionService,
		ledgerProjector:    ledgerProjector,
		tx:                 tx,
		logger:             logger,
	}
}

// ready reports whether every dependency needed to post a credit application is
// wired. When false ApplyAvailableCredit is a no-op.
func (s *RenterCreditApplicationService) ready() bool {
	if s == nil || s.credit == nil || s.openInvoices == nil ||
		s.renterAccounts == nil || s.transactionService == nil ||
		s.ledgerProjector == nil || s.tx == nil {
		return false
	}
	if s.enabled != nil && !s.enabled() {
		return false
	}
	return true
}

// ApplyAvailableCredit applies a renter's standing credit (if any) to ALL their
// open invoices, oldest-first / penalty-last (domain.AllocateFromCredit). This is
// the issue-time trigger ("overpayment carries to the next invoice"), so it is
// deliberately unscoped. See ApplyAvailableCreditScoped for the settlement-time
// variant. A zero balance, no open invoices, or an unwired dependency all yield
// (nil, nil). `at` backdates the ledger entries (the triggering event's time).
func (s *RenterCreditApplicationService) ApplyAvailableCredit(
	ctx context.Context,
	tenantID, clientID, by sharedDomain.ID,
	at time.Time,
) ([]domain.CreditApplication, error) {
	return s.apply(ctx, tenantID, clientID, by, at, func(txCtx context.Context) ([]*domain.Invoice, error) {
		return s.openInvoices.FindOpenByClient(txCtx, tenantID, clientID)
	})
}

// ApplyAvailableCreditScoped is the settlement-time variant: it draws credit down
// only against the invoices in the PAYMENT's scope so a targeted payment never
// drains credit across the renter's other invoices/leases —
//   - invoiceID set  → just that invoice (by-reference settlement),
//   - leaseID set     → the renter's open invoices on that lease,
//   - neither         → all the renter's open invoices (FIFO).
//
// Safe to call before the cash correlation's own transaction: it is re-entrant
// (it only ever applies the CURRENT balance to the CURRENT outstanding), so a
// receipt re-run cannot double-apply.
func (s *RenterCreditApplicationService) ApplyAvailableCreditScoped(
	ctx context.Context,
	tenantID, clientID, by sharedDomain.ID,
	at time.Time,
	invoiceID, leaseID *sharedDomain.ID,
) ([]domain.CreditApplication, error) {
	return s.apply(ctx, tenantID, clientID, by, at, func(txCtx context.Context) ([]*domain.Invoice, error) {
		switch {
		case invoiceID != nil && !invoiceID.IsEmpty():
			inv, err := s.openInvoices.FindByID(txCtx, tenantID, *invoiceID)
			if err != nil {
				return nil, err
			}
			if inv == nil {
				return nil, nil
			}
			return []*domain.Invoice{inv}, nil
		case leaseID != nil && !leaseID.IsEmpty():
			return s.openInvoices.FindOpenByClientAndLease(txCtx, tenantID, clientID, *leaseID)
		default:
			return s.openInvoices.FindOpenByClient(txCtx, tenantID, clientID)
		}
	})
}

// apply is the shared core: resolve the standing balance, resolve the open
// invoices via `resolveOpen`, allocate FIFO/penalty-last, and post each
// application — all on one WithinTenantTx.
func (s *RenterCreditApplicationService) apply(
	ctx context.Context,
	tenantID, clientID, by sharedDomain.ID,
	at time.Time,
	resolveOpen func(context.Context) ([]*domain.Invoice, error),
) ([]domain.CreditApplication, error) {
	if !s.ready() {
		return nil, nil
	}

	var applied []domain.CreditApplication
	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		// One drawdown per renter at a time: a concurrent one (issue-time auto-apply
		// vs a reconciliation drain) waits here, then sees the reduced balance.
		if err := s.credit.LockClientCredit(txCtx, tenantID, clientID); err != nil {
			return fmt.Errorf("lock renter credit: %w", err)
		}
		balance, err := s.credit.BalanceByClient(txCtx, tenantID, clientID)
		if err != nil {
			return fmt.Errorf("read credit balance: %w", err)
		}
		if balance.Amount <= 0 {
			return nil
		}

		open, err := resolveOpen(txCtx)
		if err != nil {
			return fmt.Errorf("resolve open invoices for credit application: %w", err)
		}
		apps, _ := domain.AllocateFromCredit(open, balance)
		if len(apps) == 0 {
			return nil
		}

		byID := make(map[sharedDomain.ID]*domain.Invoice, len(open))
		for _, inv := range open {
			byID[inv.GetID()] = inv
		}

		for _, app := range apps {
			inv := byID[app.InvoiceID]
			if inv == nil {
				continue
			}
			if err := s.postOneApplication(txCtx, tenantID, clientID, by, inv, app.Amount, at); err != nil {
				return err
			}
			applied = append(applied, app)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return applied, nil
}

// postOneApplication settles one invoice from credit: it resolves the renter +
// owner accounts and the commission on the applied amount's commissionable
// portion, posts the CategoryCreditApplication transaction (projector-
// authoritative), records the negative credit movement, and reduces the invoice
// outstanding — all on the caller's tx (txCtx).
func (s *RenterCreditApplicationService) postOneApplication(
	txCtx context.Context,
	tenantID, clientID, by sharedDomain.ID,
	inv *domain.Invoice,
	applied sharedDomain.Money,
	at time.Time,
) error {
	currency := applied.Currency

	// Date the settlement on the invoice's due date when that's in the past (a
	// catch-up drain of a historical period), else on the triggering event's time
	// (`at`). Keeps a backfilled period's paid/applied date aligned with the period
	// instead of showing "today". min(at, dueDate).
	applyAt := at
	if !inv.DueDate.IsZero() && inv.DueDate.Before(applyAt) {
		applyAt = inv.DueDate
	}

	renterAcct, ok := s.resolveRenterAccount(txCtx, inv, tenantID)
	if !ok {
		// Without a renter account we cannot stamp the renter AR leg → skip this
		// invoice (do NOT consume credit for an unresolvable account).
		if s.logger != nil {
			s.logger.Warn("credit application: renter account unresolved; skipping invoice",
				sharedDomain.Field{Key: "invoice_id", Value: inv.GetID().String()})
		}
		return nil
	}

	// Commission on the commissionable portion of the applied amount (rent lines
	// only). A credit applied to a fee/deposit line is NOT commissioned.
	var commissionMinor int64
	ownerAccountID := ""
	if s.ownerReader != nil {
		ownerAcct, ownerErr := s.ownerReader.GetByOwnerID(txCtx, renterAcct.OwnerID, tenantID)
		if ownerErr != nil || ownerAcct == nil {
			if s.logger != nil {
				s.logger.Warn("credit application: owner account unresolved; recognising no owner/commission legs",
					sharedDomain.Field{Key: "owner_id", Value: renterAcct.OwnerID.String()},
					sharedDomain.Field{Key: "invoice_id", Value: inv.GetID().String()})
			}
		} else {
			ownerAccountID = ownerAcct.GetID().String()
			if commissionable, has := inv.CommissionablePortion(applied, inv.PaidAmount); has && commissionable.Amount > 0 {
				// Commission is on the full rent, renter withholding included (RentCommissionBase).
				commissionable = inv.RentCommissionBase(commissionable)
				commissionMinor = int64(math.Round(float64(commissionable.Amount) * ownerAcct.CommissionRate / 100))
				// Authored commission rule (if any) wins over the owner-account rate —
				// brings per-unit/per-lease overrides and fixed amounts online (§14).
				// Fixed and tiered rules are prorated against the rent the invoice bills per month.
				// Legacy rate unchanged when no rule.
				if s.commissionResolver != nil {
					chain := domain.CommissionScopeChain{LeaseID: inv.LeaseID, PropertyID: inv.PropertyID}
					if rule, rerr := s.commissionResolver.Resolve(txCtx, tenantID, chain, domain.CommissionKindManagement, applyAt); rerr != nil {
						if s.logger != nil {
							s.logger.Warn("credit application: commission rule resolve failed; using legacy rate",
								sharedDomain.Field{Key: "invoice_id", Value: inv.GetID().String()},
								sharedDomain.Field{Key: "error", Value: rerr.Error()})
						}
					} else if rule != nil {
						commissionMinor = s.commissionResolver.CommissionForInvoice(txCtx, tenantID, rule, inv, commissionable.Amount)
					}
				}
			}
		}
	}
	if commissionMinor > applied.Amount {
		commissionMinor = applied.Amount
	}

	meta := map[string]interface{}{
		"renter_account_id": renterAcct.GetID().String(),
	}
	// Owner leg is present whenever net = A − commission > 0 (deriveCreditApplication).
	if ownerAccountID != "" && applied.Amount-commissionMinor > 0 {
		meta["owner_account_id"] = ownerAccountID
	}

	invoiceID := inv.GetID()
	propertyID := sharedDomain.ID{}
	if inv.PropertyID != nil {
		propertyID = *inv.PropertyID
	}
	txReq := CreateTransactionRequest{
		TransactionType: "renter_credit_application",
		Category:        domain.CategoryCreditApplication,
		Description:     fmt.Sprintf("Credit applied to invoice #%s", inv.InvoiceNumber),
		Amount:          applied,
		ClientID:        clientID,
		ClientName:      clientID.String(),
		AgentID:         by,
		AgentName:       by.String(),
		PropertyID:      propertyID,
		PropertyTitle:   "renter_credit_application",
		SourceType:      "renter_credit_application",
		SourceID:        &invoiceID,
	}
	backdateTransaction(&txReq, applyAt)
	createdTx, txErr := s.transactionService.CreateTransactionCtx(txCtx, txReq, tenantID, by)
	if txErr != nil {
		return fmt.Errorf("create credit application transaction: %w", txErr)
	}
	// CreateTransactionCtx builds a narrow aggregate (no Metadata; commission from
	// a rate only). Stamp the metadata + the pre-computed commission before
	// projection — the projector reads both off the transaction (mirror
	// RenterAccountService.processSettlementAltB).
	metaBytes, marshalErr := json.Marshal(meta)
	if marshalErr != nil {
		return fmt.Errorf("marshal credit application metadata: %w", marshalErr)
	}
	createdTx.Metadata = sharedDomain.JSONRaw(metaBytes)
	if commissionMinor > 0 {
		createdTx.CommissionAmount = sharedDomain.NewMoneyFromMinorUnits(commissionMinor, currency)
	}
	if projErr := s.ledgerProjector.ProjectInlineCtx(txCtx, createdTx); projErr != nil {
		return fmt.Errorf("project credit application transaction: %w", projErr)
	}

	// Record the drawdown as a NEGATIVE credit movement (BalanceByClient nets it).
	if err := s.credit.AddCredit(txCtx, tenantID, clientID, applied.Negate(),
		"credit applied to invoice", by); err != nil {
		return fmt.Errorf("record credit drawdown: %w", err)
	}

	// Reduce the invoice outstanding (settle the applied portion).
	if _, err := inv.ApplySettlement(applied, applyAt, by); err != nil {
		return fmt.Errorf("settle invoice %s from credit: %w", inv.GetID(), err)
	}
	if err := s.openInvoices.Save(txCtx, inv); err != nil {
		return fmt.Errorf("save invoice %s after credit application: %w", inv.GetID(), err)
	}

	// Record the structured credit→invoice link (#494): a method="credit"
	// payment_allocation so the invoice's "Payments applied" view surfaces the
	// settlement as a "Credit carried forward (overpayment)" line and keeps the
	// invariant invoice.paid == SUM(allocations) (ApplySettlement already moved
	// paid above). payment_id references the credit-application transaction (there
	// is no financial.payments row; the column has no FK) for traceability.
	// Nil-safe + best-effort within the same tx.
	if s.allocations != nil {
		alloc := &domain.PaymentAllocation{
			BaseEntity: sharedDomain.NewBaseEntity(sharedDomain.NewID(), tenantID, by),
			PaymentID:  createdTx.ID,
			InvoiceID:  invoiceID,
			Amount:     applied,
			AppliedAt:  applyAt,
			Method:     CreditAllocationMethod,
		}
		if err := s.allocations.Create(txCtx, alloc); err != nil {
			return fmt.Errorf("record credit allocation for invoice %s: %w", invoiceID, err)
		}
	}
	return nil
}

// resolveRenterAccount mirrors InvoiceLedgerPoster.resolveRenterAccount: lease →
// contract → client fallback.
func (s *RenterCreditApplicationService) resolveRenterAccount(ctx context.Context, inv *domain.Invoice, tenantID sharedDomain.ID) (*domain.RenterAccount, bool) {
	if inv.LeaseID != nil {
		if a, err := s.renterAccounts.GetByLeaseID(ctx, *inv.LeaseID, tenantID); err == nil && a != nil {
			return a, true
		}
	}
	if inv.ContractID != nil {
		if a, err := s.renterAccounts.GetByLeaseID(ctx, *inv.ContractID, tenantID); err == nil && a != nil {
			return a, true
		}
	}
	if !inv.ClientID.IsEmpty() {
		if a, err := s.renterAccounts.GetByRenterID(ctx, inv.ClientID, tenantID); err == nil && a != nil {
			return a, true
		}
	}
	return nil, false
}
