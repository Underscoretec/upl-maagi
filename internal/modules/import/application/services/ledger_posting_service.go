package services

import (
	"context"
	"fmt"
	"time"

	engagementDomain "maagi/internal/modules/engagement/domain"
	financialServices "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	ownerDomain "maagi/internal/modules/owner/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
	i18n "maagi/internal/shared/i18n"
)

// TenantLanguageResolver resolves the primary language of a tenant so that
// ledger entry descriptions can be localised at posting time.
// Returns "fr" on any error (the agency's operational language).
type TenantLanguageResolver interface {
	GetPrimaryLanguage(ctx context.Context, tenantID domain.ID) string
}

// resolveLang returns the tenant's primary language or "fr" when the resolver
// is nil or returns an empty string.
func resolveLang(ctx context.Context, r TenantLanguageResolver, tenantID domain.ID) string {
	if r == nil {
		return "fr"
	}
	lang := r.GetPrimaryLanguage(ctx, tenantID)
	if lang == "" {
		return "fr"
	}
	return lang
}

// CommissionLookupService is the interface for the per-statement commission-rate
// lookup that will be populated in Phase P6. In P1 the only implementation is a
// stub that always returns (nil, nil).
type CommissionLookupService interface {
	// GetRateAt returns the historical commission rate for the given owner on the
	// given date, or nil if no per-statement rate is available.
	GetRateAt(ctx context.Context, ownerID domain.ID, asOf time.Time, tenantID domain.ID) (*float64, error)
}

// noopCommissionLookup is the P1 stub — wired live in P6.
type noopCommissionLookup struct{}

func (n *noopCommissionLookup) GetRateAt(_ context.Context, _ domain.ID, _ time.Time, _ domain.ID) (*float64, error) {
	return nil, nil
}

// ImportTransactionCreator is a narrow interface over TransactionService used
// by LedgerPostingService's Alt-B path (P4.18). Matches the CreateTransactionInTx
// signature so the import facade can create Transactions without a projector
// (async mode — the LedgerProjector event handler materialises ledger entries
// after the row commits via the outbox/NATS path).
type ImportTransactionCreator interface {
	CreateTransaction(ctx context.Context, req financialServices.CreateTransactionRequest, tenantID, createdBy domain.ID) (*financialDomain.Transaction, error)
}

// LedgerPostingService handles Phase B operations: selective posting of imported
// records to the financial ledger after agency review.
type LedgerPostingService struct {
	paymentRepo        rentalDomain.RentPaymentRepository
	expenseService     financialServices.ExpenseServiceInterface // nil-safe; added for expense posting
	ledgerService      *financialServices.LedgerService
	renterAccountSvc   *financialServices.RenterAccountService
	ownerAccountSvc    *financialServices.OwnerAccountService
	engagementRepo     engagementDomain.EngagementRepository // nil-safe; for commission-rate step 3
	ownerRepo          ownerDomain.OwnerRepository           // nil-safe; for commission-rate step 4
	commissionLookup   CommissionLookupService               // P6 stub in P1
	tenantLangResolver TenantLanguageResolver                // nil-safe; defaults to "fr"
	logger             domain.Logger

	// Alt-B pipeline (P4.18). PostToLedger routes through
	// ImportTransactionCreator.CreateTransaction (async — no ProjectInline; the
	// LedgerProjector event handler materialises ledger entries via the outbox).
	// This is the only path — the posting loop fails loud when it is nil.
	transactionCreator ImportTransactionCreator // nil-safe

	// commissionResolver, when wired, is consulted FIRST (step 0) in the import's
	// commission chain: an authored commission_rules row (percentage) overrides the
	// owner/engagement defaults. Strangler-safe — nil, or no rule for the chain,
	// keeps the existing 5-step chain. See commission-resolution.md §14.
	commissionResolver *financialServices.CommissionResolver // nil-safe
}

// NewLedgerPostingService creates a new ledger posting service.
func NewLedgerPostingService(
	paymentRepo rentalDomain.RentPaymentRepository,
	ledgerService *financialServices.LedgerService,
	renterAccountSvc *financialServices.RenterAccountService,
	ownerAccountSvc *financialServices.OwnerAccountService,
	logger domain.Logger,
) *LedgerPostingService {
	return &LedgerPostingService{
		paymentRepo:      paymentRepo,
		ledgerService:    ledgerService,
		renterAccountSvc: renterAccountSvc,
		ownerAccountSvc:  ownerAccountSvc,
		commissionLookup: &noopCommissionLookup{},
		logger:           logger,
	}
}

// WithAltBPipeline wires the ImportTransactionCreator into LedgerPostingService
// (P4.18). PostToLedger calls CreateTransaction with per-row idempotency keys;
// the LedgerProjector event handler materialises ledger entries asynchronously
// via the outbox/NATS path — no ProjectInline is called here (bulk import has no
// read-after-write requirement).
//
// It is a no-op when s or creator is nil.
func (s *LedgerPostingService) WithAltBPipeline(creator ImportTransactionCreator) {
	if s == nil || creator == nil {
		return
	}
	s.transactionCreator = creator
}

// SetExpenseService wires the optional expense service used to post imported
// expense accruals to the ledger. Call this from the bootstrap layer after
// construction to avoid circular import ordering issues.
func (s *LedgerPostingService) SetExpenseService(svc financialServices.ExpenseServiceInterface) {
	s.expenseService = svc
}

// SetCommissionResolver wires the optional commission resolver consulted first in
// the import's commission chain (step 0). nil-safe — unset keeps the 5-step chain.
func (s *LedgerPostingService) SetCommissionResolver(r *financialServices.CommissionResolver) {
	s.commissionResolver = r
}

// SetEngagementRepo wires the optional engagement repository used to resolve
// per-mandate commission rates (chain step 3). Injected after construction to
// avoid circular import ordering.
func (s *LedgerPostingService) SetEngagementRepo(repo engagementDomain.EngagementRepository) {
	s.engagementRepo = repo
}

// SetOwnerRepo wires the optional owner repository used to resolve the owner's
// default commission configuration (chain step 4). Injected after construction.
func (s *LedgerPostingService) SetOwnerRepo(repo ownerDomain.OwnerRepository) {
	s.ownerRepo = repo
}

// SetCommissionLookup replaces the default stub with a live CommissionLookupService.
// Called in P6 when historical disbursement data is available.
func (s *LedgerPostingService) SetCommissionLookup(svc CommissionLookupService) {
	s.commissionLookup = svc
}

// SetTenantLanguageResolver wires the optional tenant language resolver used to
// produce localised ledger descriptions. Call from the bootstrap layer after
// construction. Falls back to "fr" when not wired.
func (s *LedgerPostingService) SetTenantLanguageResolver(r TenantLanguageResolver) {
	s.tenantLangResolver = r
}

// InstallmentSpec describes one CSV row's worth of payment data for inline
// per-installment posting (Bug B Phase 2). The processor builds it from the
// CSV record and passes it to PostInstallment after saving / summing the
// rent_payments row. Each call yields exactly one financial.transactions row
// idempotency-keyed off the CSV row's identity, so a re-import is safe.
type InstallmentSpec struct {
	// Amount of this single installment (NOT the cumulative paid).
	Amount domain.Money
	// PaidDate is when this installment was actually paid. Drives
	// transaction_date / occurred_at on the resulting ledger entries.
	PaidDate time.Time
	// PaymentMethod for this installment (cash, wave, bank_transfer, …).
	PaymentMethod string
	// TransactionReference is the CSV's transaction_reference column (the
	// legacy id_recouvrement for KCRA). When non-empty it drives the
	// per-installment idempotency key. When empty, falls back to
	// InstallmentIndex.
	TransactionReference string
	// InstallmentIndex is the 1-based ordinal of this installment within
	// the (lease, due_date) group. Used as a fallback idempotency-key salt
	// when TransactionReference is empty.
	InstallmentIndex int
	// IsFirstInstallment is true when this is the FIRST CSV row for the
	// parent rent_payment in this import. First installment fires the
	// full 4-leg projection (charge + payment + owner credit + agency
	// commission); subsequent installments fire 3 legs only (no charge)
	// so the renter isn't re-charged the full period on every installment.
	IsFirstInstallment bool
}

// PostInstallment posts ONE installment's worth of a legacy rent payment to
// the ledger. Used by the import processor for Bug B Phase 2 — per-CSV-row
// auditability. Each call produces a single financial.transactions row with
// the installment's actual amount, date, and method, idempotency-keyed off
// the CSV row's transaction_reference (or installment index when absent).
//
// Subsequent installments (IsFirstInstallment=false) pass rent_legs=
// "payment_only" so the projector emits 3 legs (payment + owner credit +
// agency commission) without re-charging the renter for the full period.
//
// The caller is responsible for marking the rent_payment's ledger_status
// after this returns (typically "posted" on success).
func (s *LedgerPostingService) PostInstallment(
	ctx context.Context,
	payment *rentalDomain.RentPayment,
	spec InstallmentSpec,
	importJobID string,
	tenantID, userID domain.ID,
) error {
	if payment == nil {
		return fmt.Errorf("PostInstallment: payment must not be nil")
	}
	if s.renterAccountSvc == nil || s.ownerAccountSvc == nil {
		return fmt.Errorf("PostInstallment: renter and owner account services must be wired")
	}
	if s.transactionCreator == nil {
		return fmt.Errorf("PostInstallment: ImportTransactionCreator not wired (call WithAltBPipeline)")
	}

	renterResp, err := s.renterAccountSvc.GetRenterAccountByLease(ctx, payment.LeaseID, tenantID)
	if err != nil {
		return fmt.Errorf("PostInstallment: lookup renter account for lease %s: %w", payment.LeaseID.String(), err)
	}
	ownerResp, err := s.ownerAccountSvc.GetAccountByOwner(ctx, renterResp.Account.OwnerID, tenantID)
	if err != nil {
		return fmt.Errorf("PostInstallment: lookup owner account for owner %s: %w", renterResp.Account.OwnerID.String(), err)
	}

	// Commission resolution — same 5-step chain as PostToLedger so legacy
	// and inline paths produce identical commission amounts.
	commissionRate := s.resolveCommissionRate(ctx, payment, renterResp.Account, ownerResp.Account, tenantID, &PostToLedgerResult{})

	lang := resolveLang(ctx, s.tenantLangResolver, tenantID)
	rateStr := fmt.Sprintf("%.1f", commissionRate)
	descRenterCharge := i18n.T(lang, "LedgerHistoricalRentCharge", map[string]interface{}{"JobID": importJobID})
	descRenterPayment := i18n.T(lang, "LedgerHistoricalRentPayment", map[string]interface{}{"JobID": importJobID})
	descOwnerCredit := i18n.T(lang, "LedgerNetOfCommission", map[string]interface{}{
		"Description": descRenterPayment, "Rate": rateStr,
	})
	descAgencyCredit := i18n.T(lang, "LedgerCommissionOnRent", map[string]interface{}{"Rate": rateStr})

	rentLegs := ""
	if !spec.IsFirstInstallment {
		rentLegs = "payment_only"
	}

	// Per-installment idempotency key — collision-free across installments
	// of the same rent_payment, deterministic across re-imports.
	installmentKey := spec.TransactionReference
	if installmentKey == "" {
		installmentKey = fmt.Sprintf("i%d", spec.InstallmentIndex)
	}
	idxKey := fmt.Sprintf("import:%s:%s:%s", importJobID, payment.ID.String(), installmentKey)

	propertyID := renterResp.Account.PropertyID
	chargeAmount := payment.GetTotalAmountDue()
	paidDate := spec.PaidDate
	sourceID := payment.ID

	meta := map[string]interface{}{
		"renter_account_id":   renterResp.Account.GetID().String(),
		"owner_account_id":    ownerResp.Account.GetID().String(),
		"rent_charge_amount":  chargeAmount.Amount,
		"desc_renter_charge":  descRenterCharge,
		"desc_renter_payment": descRenterPayment,
		"desc_owner_credit":   descOwnerCredit,
		"desc_agency_credit":  descAgencyCredit,
		// UI-facing context — projector copies these onto each ledger entry
		// via extractEntryMetadata (so the per-installment row shows its
		// actual paid amount, method, and period in account-detail views).
		"amount_due":  payment.AmountDue.Amount,
		"amount_paid": spec.Amount.Amount,
	}
	if spec.PaymentMethod != "" {
		meta["payment_method"] = spec.PaymentMethod
	}
	if rentLegs != "" {
		meta["rent_legs"] = rentLegs
	}

	txReq := financialServices.CreateTransactionRequest{
		TransactionType: "rent_payment",
		Category:        financialDomain.CategoryRentCollection,
		Description:     descRenterPayment,
		Amount:          spec.Amount,
		CommissionRate:  commissionRate,
		ClientID:        renterResp.Account.GetID(),
		ClientName:      renterResp.Account.GetID().String(),
		AgentID:         userID,
		AgentName:       userID.String(),
		PropertyID:      propertyID,
		PropertyTitle:   "rent_collection_import",
		TransactionDate: &paidDate,
		EffectiveDate:   &paidDate,
		SourceType:      "rent_payment",
		SourceID:        &sourceID,
		IdempotencyKey:  idxKey,
		Metadata:        meta,
	}
	if _, err := s.transactionCreator.CreateTransaction(ctx, txReq, tenantID, userID); err != nil {
		return fmt.Errorf("PostInstallment: create transaction (key=%s): %w", idxKey, err)
	}
	return nil
}

// PostToLedgerRequest represents a request to post imported records to the ledger.
type PostToLedgerRequest struct {
	PaymentIDs []string `json:"payment_ids"` // Specific payment IDs to post (empty = post all pending)
	PostAll    bool     `json:"post_all"`    // If true, post all pending records for this job
}

// PostToLedgerResult represents the result of a ledger posting operation.
type PostToLedgerResult struct {
	TotalRequested     int      `json:"total_requested"`
	Posted             int      `json:"posted"`
	Failed             int      `json:"failed"`
	Skipped            int      `json:"skipped"` // Already posted
	Errors             []string `json:"errors,omitempty"`
	ReconciliationWarn []string `json:"reconciliation_warnings,omitempty"`

	// P1 additions — additive fields; existing consumers ignore unknown keys.
	ChargesPosted            int      `json:"charges_posted"`
	FellBackToZeroCommission int      `json:"fell_back_to_zero_commission"`
	FixedFeeOwners           int      `json:"fixed_fee_owners"`
	ZeroCommissionSampleIDs  []string `json:"zero_commission_sample_ids,omitempty"` // sample payment IDs that fell back

	// P6c additions — statement-driven vs downstream-fallback counters.
	StatementDrivenCommission int `json:"statement_driven_commission"` // chain step 1 returned a rate
	FallbackToOwnerDefault    int `json:"fallback_to_owner_default"`   // step 1 missed but steps 2–4 resolved
}

// resolveCommissionRate walks the 5-step commission resolution chain and returns
// the first non-zero percentage rate found. It also updates the result counters
// for the two fallback categories (fixed-fee owner vs. genuine zero/unknown rate).
//
// Chain order (import path only — live flow is unchanged):
//  1. CommissionLookupService.GetRateAt — P6 stub returns nil in P1
//  2. ownerAccount.CommissionRate > 0
//  3. engagement.CommissionRate (loaded from EngagementRepo via renterAccount.EngagementID)
//  4. owner.DefaultCommissionValue where DefaultCommissionType == "percentage"
//  5. Last resort: 0.0 — increments FellBackToZeroCommission
//
// Fixed-fee detection: if step 4 finds DefaultCommissionType == "fixed", the helper
// short-circuits, returns 0.0, and increments FixedFeeOwners instead.
func (s *LedgerPostingService) resolveCommissionRate(
	ctx context.Context,
	payment *rentalDomain.RentPayment,
	renterAccount *financialDomain.RenterAccount,
	ownerAccount *financialDomain.OwnerAccount,
	tenantID domain.ID,
	result *PostToLedgerResult,
) float64 {
	ownerID := ownerAccount.OwnerID

	// Step 0 (§14): an authored commission_rules row resolved over the lease +
	// property + engagement chain takes precedence over every default below. The
	// amount is computed via CommissionRule.Compute (percentage / fixed / tiered)
	// and expressed as the effective rate for THIS payment so the rate-based
	// double-entry posts the right commission regardless of calc type:
	//   rate% = Compute(recovered, rentDue) / recovered × 100
	// (percentage yields RateBP/100 unchanged; fixed/tiered now post correctly
	// instead of the old 0%). Strangler-safe: no resolver or no matching rule falls
	// through to the existing chain unchanged.
	if s.commissionResolver != nil {
		propertyID := renterAccount.PropertyID
		chain := financialDomain.CommissionScopeChain{
			LeaseID:      &payment.LeaseID,
			PropertyID:   &propertyID,
			EngagementID: renterAccount.EngagementID,
		}
		if rule, rerr := s.commissionResolver.Resolve(ctx, tenantID, chain, financialDomain.CommissionKindManagement, payment.DueDate); rerr != nil {
			s.logger.Warn("Commission rule resolve failed — falling through to the default chain",
				domain.Field{Key: "payment_id", Value: payment.ID},
				domain.Field{Key: "error", Value: rerr.Error()},
			)
		} else if rule != nil {
			recovered := payment.AmountPaid.Amount
			rentDue := payment.AmountDue.Amount
			if rentDue <= 0 {
				rentDue = recovered // fallback: treat the payment as one full period
			}
			if recovered > 0 {
				amt := rule.Compute(recovered, rentDue)
				result.StatementDrivenCommission++
				return float64(amt) / float64(recovered) * 100.0
			}
			return 0.0
		}
	}

	// Step 1: CommissionLookupService (P6 stub — always nil in P1; real service wired in P6c).
	if s.commissionLookup != nil {
		rate, err := s.commissionLookup.GetRateAt(ctx, ownerID, payment.DueDate, tenantID)
		if err != nil {
			s.logger.Warn("CommissionLookupService.GetRateAt error — falling through",
				domain.Field{Key: "payment_id", Value: payment.ID},
				domain.Field{Key: "owner_id", Value: ownerID},
				domain.Field{Key: "error", Value: err.Error()},
			)
		} else if rate != nil && *rate > 0 {
			result.StatementDrivenCommission++
			return *rate
		}
	}

	// Steps 2–4: downstream chain. Track whether any of them resolves a rate so we
	// can increment FallbackToOwnerDefault once before returning.

	// Step 2: OwnerAccount.CommissionRate.
	if ownerAccount.CommissionRate > 0 {
		result.FallbackToOwnerDefault++
		return ownerAccount.CommissionRate
	}

	// Step 3: Engagement.CommissionRate (denormalized EngagementID on renter account).
	if s.engagementRepo != nil && renterAccount.EngagementID != nil {
		eng, err := s.engagementRepo.FindByID(ctx, *renterAccount.EngagementID, tenantID)
		if err != nil {
			s.logger.Warn("Failed to load engagement for commission resolution — falling through",
				domain.Field{Key: "engagement_id", Value: renterAccount.EngagementID},
				domain.Field{Key: "payment_id", Value: payment.ID},
				domain.Field{Key: "error", Value: err.Error()},
			)
		} else if eng != nil && eng.CommissionRate != nil && *eng.CommissionRate > 0 {
			result.FallbackToOwnerDefault++
			return *eng.CommissionRate
		}
	}

	// Step 4: Owner.DefaultCommissionValue (requires owner repo).
	if s.ownerRepo != nil {
		owner, err := s.ownerRepo.GetByID(ctx, tenantID, ownerID)
		if err != nil {
			s.logger.Warn("Failed to load owner for commission resolution — falling through",
				domain.Field{Key: "owner_id", Value: ownerID},
				domain.Field{Key: "payment_id", Value: payment.ID},
				domain.Field{Key: "error", Value: err.Error()},
			)
		} else if owner != nil {
			if owner.DefaultCommissionType == "fixed" {
				// Fixed-fee owner: percentage posting is not supported in P1.
				s.logger.Warn("Fixed-fee owner — percentage posting not supported, posting at 0%",
					domain.Field{Key: "owner_id", Value: ownerID},
					domain.Field{Key: "payment_id", Value: payment.ID},
				)
				result.FixedFeeOwners++
				return 0.0
			}
			if owner.DefaultCommissionType == "percentage" && owner.DefaultCommissionValue > 0 {
				result.FallbackToOwnerDefault++
				return owner.DefaultCommissionValue
			}
		}
	}

	// Step 5: Last resort — log warning and increment counter.
	s.logger.Warn("Commission rate could not be resolved — falling back to 0%",
		domain.Field{Key: "owner_id", Value: ownerID},
		domain.Field{Key: "payment_id", Value: payment.ID},
		domain.Field{Key: "owner_account_id", Value: ownerAccount.GetID()},
	)
	result.FellBackToZeroCommission++
	// Collect a sample of payment IDs (up to 10) for the import-job report.
	if len(result.ZeroCommissionSampleIDs) < 10 {
		result.ZeroCommissionSampleIDs = append(result.ZeroCommissionSampleIDs, payment.ID.String())
	}
	return 0.0
}

// PostToLedger posts selected imported rent payments and owner-bearer expenses
// to the financial ledger.
//
// Payments are matched by import job ID. Expenses are matched by source_type='import'
// and bearer_type='owner' that have not yet been accrued (accrual_transaction_id IS NULL),
// irrespective of the specific import job — this is an intentional simplification: the
// expense domain has no foreign key to the import job, so all un-posted owner-bearer
// import expenses are processed together. After posting, a reconciliation check logs
// a warning for any owner account whose ledger balance does not match its stored balance.
func (s *LedgerPostingService) PostToLedger(ctx context.Context, importJobID string, req PostToLedgerRequest, tenantID, userID domain.ID) (*PostToLedgerResult, error) {
	result := &PostToLedgerResult{}

	// ---- Phase A: rent payments ----
	payments, err := s.getPaymentsForPosting(ctx, importJobID, req, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get payments for posting: %w", err)
	}

	result.TotalRequested = len(payments)

	for _, payment := range payments {
		// In tenant-wide drain mode (importJobID == "") the per-row idempotency
		// key and audit logs use the payment's own ImportJobID so the resulting
		// transaction key matches what the auto-post for the original job
		// would have produced. Falls back to the function parameter for the
		// normal per-job flow. ImportJobID is *string on RentPayment, so a
		// simple deref is enough — no .String() call.
		effectiveJobID := importJobID
		if effectiveJobID == "" && payment.ImportJobID != nil {
			effectiveJobID = *payment.ImportJobID
		}

		// Skip already posted or skipped payments.
		if payment.LedgerStatus == "posted" || payment.LedgerStatus == "skipped" {
			result.Skipped++
			continue
		}

		// ---- P2 Task 2.1: opening-balance branch ----
		// Opening-balance rows have Status="overdue" and would normally be skipped
		// by the Status guard below. We intercept them here — before that guard —
		// and post a one-shot renter debit equal to the carry-forward amount.
		// Per opening-balance-semantics.md §5:
		//   - Post a debit on the renter account (balance reflects pre-MAAGI net position).
		//   - Do NOT mirror on the owner account (owner P&L starts fresh at go-live).
		//   - Idempotency: the outer "posted/skipped" guard already covers re-runs.
		if payment.PaymentType == rentalDomain.PaymentTypeOpeningBalance {
			if err := s.postOpeningBalance(ctx, payment, effectiveJobID, tenantID, userID, result); err != nil {
				errMsg := fmt.Sprintf("payment %s: failed to post opening balance: %v", payment.ID.String(), err)
				result.Errors = append(result.Errors, errMsg)
				result.Failed++
			}
			// Whether success or failure, continue to the next payment — the opening
			// balance is a one-shot entry and must not fall through to normal posting.
			continue
		}

		// Eligible statuses: any state where real money was received.
		// Includes Overpaid — the excess shows up as credit on the renter
		// account at the ledger layer (see RecordPayment domain logic). Prior
		// to this fix, 648 KCRA overpaid payments (~366M XOF) were silently
		// excluded from financial.transactions and invisible on the dashboard.
		if payment.Status != rentalDomain.PaymentStatusPaid &&
			payment.Status != rentalDomain.PaymentStatusPartial &&
			payment.Status != rentalDomain.PaymentStatusOverpaid {
			result.Skipped++
			continue
		}

		// Look up renter account by lease.
		if s.renterAccountSvc == nil {
			errMsg := fmt.Sprintf("payment %s: renter account service not configured", payment.ID.String())
			result.Errors = append(result.Errors, errMsg)
			result.Failed++
			continue
		}
		renterAccountResp, err := s.renterAccountSvc.GetRenterAccountByLease(ctx, payment.LeaseID, tenantID)
		if err != nil {
			errMsg := fmt.Sprintf("payment %s: failed to find renter account for lease %s: %v", payment.ID.String(), payment.LeaseID.String(), err)
			result.Errors = append(result.Errors, errMsg)
			result.Failed++
			continue
		}

		if renterAccountResp == nil || renterAccountResp.Account == nil {
			errMsg := fmt.Sprintf("payment %s: renter account lookup returned nil for lease %s", payment.ID.String(), payment.LeaseID.String())
			result.Errors = append(result.Errors, errMsg)
			result.Failed++
			continue
		}

		// Resolve owner account from RenterAccount.OwnerID. The renter account
		// is created with denormalised OwnerID/PropertyID at lease onboarding,
		// so a follow-up DB hop is unnecessary.
		ownerAccountResp, err := s.ownerAccountSvc.GetAccountByOwner(ctx, renterAccountResp.Account.OwnerID, tenantID)
		if err != nil {
			errMsg := fmt.Sprintf("payment %s: failed to find owner account for owner %s: %v", payment.ID.String(), renterAccountResp.Account.OwnerID.String(), err)
			result.Errors = append(result.Errors, errMsg)
			result.Failed++
			continue
		}
		if ownerAccountResp == nil || ownerAccountResp.Account == nil {
			errMsg := fmt.Sprintf("payment %s: owner account lookup returned nil for owner %s", payment.ID.String(), renterAccountResp.Account.OwnerID.String())
			result.Errors = append(result.Errors, errMsg)
			result.Failed++
			continue
		}

		// Resolve commission rate via 5-step fallback chain (task 1.2).
		commissionRate := s.resolveCommissionRate(ctx, payment, renterAccountResp.Account, ownerAccountResp.Account, tenantID, result)

		// Resolve tenant language once per payment (cheap — resolver is nil-safe).
		lang := resolveLang(ctx, s.tenantLangResolver, tenantID)

		// ---- Renter charge leg ----
		// No separate PostChargeToRenter call: the rent_collection transaction
		// created below routes through the LedgerProjector, which derives the
		// renter charge leg natively (Gap C/D — see the Metadata rent_charge_amount
		// hint below). A direct PostChargeToRenter here would default Category
		// "rent" to manual_adjustment without account hints, producing an orphan
		// Transaction row with zero ledger output.

		// ---- Existing double-entry (payment credit) ----
		paidDate := payment.DueDate
		if payment.PaidDate != nil {
			paidDate = *payment.PaidDate
		}

		doubleEntryReq := financialServices.PostRentPaymentDoubleEntryRequest{
			RenterAccountID: renterAccountResp.Account.GetID(),
			OwnerAccountID:  ownerAccountResp.Account.GetID(),
			PaymentAmount:   payment.AmountPaid,
			CommissionRate:  commissionRate,
			OccurredAt:      paidDate,
			Description: i18n.T(lang, "LedgerHistoricalRentPayment", map[string]interface{}{
				"JobID": effectiveJobID,
			}),
		}

		sourceID := payment.ID
		doubleEntryReq.SourceType = "rent_payment"
		doubleEntryReq.SourceID = &sourceID

		propertyID := renterAccountResp.Account.PropertyID
		doubleEntryReq.PropertyID = &propertyID

		// P4.18 — route through TransactionService with a per-row idempotency key
		// (the only path). Async mode: no ProjectInline — the LedgerProjector
		// materialises entries via the outbox. Fail loud if the creator is unwired
		// so an import can never silently skip posting.
		if s.transactionCreator == nil {
			errMsg := fmt.Sprintf("payment %s: import ledger pipeline not wired (transaction creator is nil)", payment.ID.String())
			result.Errors = append(result.Errors, errMsg)
			result.Failed++
			continue
		}
		{
			idxKey := fmt.Sprintf("import:%s:%s", effectiveJobID, payment.ID.String())
			// Gap D: pass the full obligation (total due) as a projector hint
			// so deriveRentCollection's renter charge leg uses the correct
			// amount. Without this, partial / overpaid payments would net to
			// zero on the renter's balance instead of recording the arrears
			// or credit. doubleEntryReq.PaymentAmount is what was actually
			// paid (Amount on the transaction); the charge amount is the
			// total due returned by payment.GetTotalAmountDue().
			chargeAmountMeta := payment.GetTotalAmountDue()
			// Gap F: pre-localise one description per leg so the projector
			// produces the same per-entry text the legacy LedgerService.PostXxx
			// methods used to write. Avoids the previous mixed-language output
			// where the projector concatenated an English prefix onto a French
			// import description.
			rateStr := fmt.Sprintf("%.1f", commissionRate)
			descRenterCharge := i18n.T(lang, "LedgerHistoricalRentCharge", map[string]interface{}{
				"JobID": effectiveJobID,
			})
			descRenterPayment := i18n.T(lang, "LedgerHistoricalRentPayment", map[string]interface{}{
				"JobID": effectiveJobID,
			})
			descOwnerCredit := i18n.T(lang, "LedgerNetOfCommission", map[string]interface{}{
				"Description": descRenterPayment,
				"Rate":        rateStr,
			})
			descAgencyCredit := i18n.T(lang, "LedgerCommissionOnRent", map[string]interface{}{
				"Rate": rateStr,
			})
			txReq := financialServices.CreateTransactionRequest{
				TransactionType: "rent_payment",
				Category:        financialDomain.CategoryRentCollection,
				Description:     doubleEntryReq.Description,
				Amount:          doubleEntryReq.PaymentAmount,
				CommissionRate:  doubleEntryReq.CommissionRate,
				ClientID:        doubleEntryReq.RenterAccountID,
				ClientName:      doubleEntryReq.RenterAccountID.String(),
				AgentID:         userID,
				AgentName:       userID.String(),
				PropertyID:      *doubleEntryReq.PropertyID,
				PropertyTitle:   "rent_collection_import",
				// Historical paid date drives ledger.occurred_at; without this
				// every imported entry is dated "now" instead of the CSV date.
				TransactionDate: &paidDate,
				EffectiveDate:   &paidDate,
				SourceType:      "import_job",
				SourceID:        doubleEntryReq.SourceID,
				IdempotencyKey:  idxKey,
				Metadata: func() map[string]interface{} {
					m := map[string]interface{}{
						"rent_charge_amount":  chargeAmountMeta.Amount,
						"desc_renter_charge":  descRenterCharge,
						"desc_renter_payment": descRenterPayment,
						"desc_owner_credit":   descOwnerCredit,
						"desc_agency_credit":  descAgencyCredit,
						// Real account IDs threaded to the projector so it can
						// stamp them on ledger entries (replacing the placeholder
						// = transaction.ID that newEntry sets). Without these,
						// every entry's account_id is the synthetic transaction.ID
						// and balance updates fail with "account not found".
						"renter_account_id": renterAccountResp.Account.GetID().String(),
						"owner_account_id":  ownerAccountResp.Account.GetID().String(),
						// UI-facing context — projector copies these onto each
						// ledger entry via extractEntryMetadata.
						"amount_due":  payment.AmountDue.Amount,
						"amount_paid": payment.AmountPaid.Amount,
					}
					if payment.PaymentMethod != nil && *payment.PaymentMethod != "" {
						m["payment_method"] = *payment.PaymentMethod
					}
					return m
				}(),
			}
			_, txErr := s.transactionCreator.CreateTransaction(ctx, txReq, tenantID, userID)
			if txErr != nil {
				errMsg := fmt.Sprintf("payment %s: event-driven-ledger failed to create import transaction: %v", payment.ID.String(), txErr)
				result.Errors = append(result.Errors, errMsg)
				result.Failed++
				continue
			}
		}

		// Update ledger status to posted.
		payment.LedgerStatus = "posted"
		if err := s.paymentRepo.Update(ctx, payment); err != nil {
			errMsg := fmt.Sprintf("payment %s: posted to ledger but failed to update status: %v", payment.ID.String(), err)
			result.Errors = append(result.Errors, errMsg)
			result.Failed++
			continue
		}

		result.Posted++
	}

	// ---- Phase B: owner-bearer import expenses ----
	if s.expenseService != nil {
		expPosted, expFailed, expSkipped, expErrors := s.postImportExpensesToLedger(ctx, tenantID, userID)
		result.TotalRequested += expPosted + expFailed + expSkipped
		result.Posted += expPosted
		result.Failed += expFailed
		result.Skipped += expSkipped
		result.Errors = append(result.Errors, expErrors...)
	}

	// ---- Phase C: reconciliation check (informational, non-blocking) ----
	result.ReconciliationWarn = s.runOwnerBalanceReconciliation(ctx, tenantID)

	return result, nil
}

// PendingDrainTenantLister is the narrow surface RunPendingDrainOnce needs
// to enumerate the tenants it should sweep. Implemented by the tenant
// repository (FindAll) — defined here so we don't take a hard dependency on
// the tenant module from the import module.
type PendingDrainTenantLister interface {
	ListTenantIDsForDrain(ctx context.Context) ([]domain.ID, error)
}

// RunPendingDrainOnce sweeps every tenant once, draining pending payments via
// PostPendingForTenant. Called on a ticker by the scheduled drain loop wired
// in cmd/api/bootstrap/modules/import.go. Errors on individual tenants are
// logged and don't stop the loop — one bad tenant must not block the rest.
func (s *LedgerPostingService) RunPendingDrainOnce(ctx context.Context, lister PendingDrainTenantLister, systemUserID domain.ID, logger domain.Logger) {
	tenantIDs, err := lister.ListTenantIDsForDrain(ctx)
	if err != nil {
		logger.Error("Pending-drain tick: failed to list tenants",
			domain.Field{Key: "error", Value: err.Error()})
		return
	}

	for _, tenantID := range tenantIDs {
		result, err := s.PostPendingForTenant(ctx, tenantID, systemUserID)
		if err != nil {
			logger.Error("Pending-drain tick: tenant drain failed",
				domain.Field{Key: "tenant_id", Value: tenantID.String()},
				domain.Field{Key: "error", Value: err.Error()})
			continue
		}
		if result.Posted > 0 || result.Failed > 0 {
			logger.Info("Pending-drain tick: tenant processed",
				domain.Field{Key: "tenant_id", Value: tenantID.String()},
				domain.Field{Key: "posted", Value: result.Posted},
				domain.Field{Key: "failed", Value: result.Failed},
				domain.Field{Key: "skipped", Value: result.Skipped})
		}
	}
}

// PostPendingForTenant sweeps every rent_payment for the tenant whose
// ledger_status is 'pending' and runs the standard posting pipeline against
// each. Designed as an admin / emergency-drain tool for orphans left behind
// by failed posts or idempotent re-imports — see the proposal in
// docs/proposals/architecture/ledger/event-driven-ledger-followups.md (Follow-Up #1).
//
// Idempotency: each payment's transaction is keyed by the payment's own
// ImportJobID (carried on the rent_payment row), so re-running this drain
// after a partial success is safe — already-posted payments get skipped via
// the LedgerStatus guard, and any payment that reaches CreateTransaction a
// second time hits the unique index on (tenant_id, idempotency_key).
//
// The userID argument identifies the operator who triggered the drain — it
// flows into the transaction.created_by column on every transaction this
// sweep produces, so audit log queries like "who reposted KCRA's January
// arrears?" remain answerable.
func (s *LedgerPostingService) PostPendingForTenant(ctx context.Context, tenantID, userID domain.ID) (*PostToLedgerResult, error) {
	// Empty importJobID triggers the drain branch in getPaymentsForPosting.
	// The per-payment loop uses each row's own ImportJobID for the idempotency
	// key and audit logs (see the effectiveJobID variable in PostToLedger).
	return s.PostToLedger(ctx, "", PostToLedgerRequest{PostAll: true}, tenantID, userID)
}

// postOpeningBalance posts a one-shot debit to the renter account for an
// opening-balance payment row. The renter's MAAGI balance is set to the
// carry-forward position from the legacy system.
//
// Semantics per opening-balance-semantics.md §5:
//   - Debit the renter account only (owner P&L starts fresh at go-live).
//   - Category "opening_balance" / SourceType "rent_payment".
//   - OccurredAt = payment.DueDate (typically the go-live date).
//   - On success, set payment.LedgerStatus = "posted" and persist.
//   - On failure, return the error without modifying payment (caller increments Failed).
//
// The description is localised via i18n.T(lang, "LedgerOpeningBalance") where
// lang is resolved from the tenant's primary language (P3).
func (s *LedgerPostingService) postOpeningBalance(
	ctx context.Context,
	payment *rentalDomain.RentPayment,
	importJobID string,
	tenantID, userID domain.ID,
	result *PostToLedgerResult,
) error {
	if s.renterAccountSvc == nil {
		return fmt.Errorf("renter account service not configured (payment %s)", payment.ID.String())
	}

	// Resolve renter account via lease. Required for the debit.
	renterAccountResp, err := s.renterAccountSvc.GetRenterAccountByLease(ctx, payment.LeaseID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to find renter account for lease %s: %w", payment.LeaseID.String(), err)
	}
	if renterAccountResp == nil || renterAccountResp.Account == nil {
		return fmt.Errorf("renter account lookup returned nil for lease %s", payment.LeaseID.String())
	}

	openingAmount := payment.GetTotalAmountDue()
	if openingAmount.Amount <= 0 {
		// Zero opening balance: mark as posted (idempotent) without writing an entry.
		payment.LedgerStatus = "posted"
		if updateErr := s.paymentRepo.Update(ctx, payment); updateErr != nil {
			return fmt.Errorf("failed to mark zero-amount opening balance as posted: %w", updateErr)
		}
		result.Posted++
		return nil
	}

	sourceID := payment.ID
	propertyID := renterAccountResp.Account.PropertyID

	// Resolve language once — resolver is nil-safe, falls back to "fr".
	lang := resolveLang(ctx, s.tenantLangResolver, tenantID)

	chargeReq := financialServices.PostChargeToRenterRequest{
		AccountID:   renterAccountResp.Account.GetID(),
		Amount:      openingAmount,
		Category:    "opening_balance",
		Description: i18n.T(lang, "LedgerOpeningBalance", nil),
		OccurredAt:  payment.DueDate,
		SourceType:  "rent_payment",
		SourceID:    &sourceID,
		PropertyID:  &propertyID,
	}

	_, chargeErr := s.ledgerService.PostChargeToRenter(ctx, chargeReq, tenantID, userID)
	if chargeErr != nil {
		return fmt.Errorf("PostChargeToRenter failed: %w", chargeErr)
	}

	// Mark as posted so re-runs skip this row (idempotency).
	payment.LedgerStatus = "posted"
	if updateErr := s.paymentRepo.Update(ctx, payment); updateErr != nil {
		// The ledger entry was written successfully; we just failed to stamp the status.
		// Log it as a warning rather than a hard error so the caller doesn't double-count.
		s.logger.Warn("Opening balance posted but failed to update LedgerStatus",
			domain.Field{Key: "payment_id", Value: payment.ID},
			domain.Field{Key: "error", Value: updateErr.Error()},
		)
		// Return the update error so the caller counts it as a failure and the
		// operator knows to investigate — but the ledger entry IS written.
		return fmt.Errorf("posted to ledger but failed to update status: %w", updateErr)
	}

	result.Posted++
	result.ChargesPosted++

	s.logger.Info("Opening balance posted to renter account",
		domain.Field{Key: "payment_id", Value: payment.ID},
		domain.Field{Key: "lease_id", Value: payment.LeaseID},
		domain.Field{Key: "amount", Value: openingAmount.Amount},
		domain.Field{Key: "currency", Value: openingAmount.Currency},
		domain.Field{Key: "import_job_id", Value: importJobID},
	)

	return nil
}

// postImportExpensesToLedger finds all import-sourced owner-bearer expenses that
// have not yet been accrued to the ledger (accrual_transaction_id IS NULL) and
// calls PostExpenseAccrual for each one. Returns counts and any per-expense errors.
func (s *LedgerPostingService) postImportExpensesToLedger(
	ctx context.Context,
	tenantID, userID domain.ID,
) (posted, failed, skipped int, errors []string) {
	// Fetch all import-sourced expenses (source_type='import').
	// We use a large page size because import batches are typically small (<10k).
	// A future optimisation could add an index on (source_type, accrual_transaction_id)
	// and page through in smaller batches.
	sourceType := financialDomain.ExpenseSourceImport
	bearerType := financialDomain.ExpenseBearerOwner
	filter := financialDomain.ExpenseFilter{
		SourceType: &sourceType,
		BearerType: &bearerType,
	}

	expenses, _, err := s.expenseService.List(ctx, tenantID, filter, 1, 10000)
	if err != nil {
		errors = append(errors, fmt.Sprintf("failed to list import expenses for ledger posting: %v", err))
		return
	}

	for _, expense := range expenses {
		// Skip expenses that are already linked to an accrual transaction —
		// PostExpenseAccrual is idempotent but we avoid unnecessary round-trips.
		if expense.AccrualTransactionID != nil {
			skipped++
			continue
		}

		// Only post approved or paid expenses — draft/pending/rejected have no
		// accrual entry yet by design.
		if expense.Status != financialDomain.ExpenseStatusApproved &&
			expense.Status != financialDomain.ExpenseStatusPaid {
			skipped++
			continue
		}

		// Owner-bearer requires a resolved BearerID.
		if expense.BearerID == nil {
			errors = append(errors, fmt.Sprintf(
				"expense %s: skipped — bearer_type=owner but bearer_id is nil (owner was not resolved at import time)",
				expense.ID.String(),
			))
			skipped++
			continue
		}

		accrualReq := financialServices.PostExpenseAccrualRequest{
			ExpenseID:   expense.ID,
			BearerType:  expense.BearerType,
			BearerID:    expense.BearerID,
			VendorID:    expense.VendorID,
			PropertyID:  expense.PropertyID,
			Amount:      expense.TotalAmount,
			Category:    string(expense.Category),
			Description: expense.Description,
			OccurredAt:  expense.IncurredDate,
		}

		_, postErr := s.ledgerService.PostExpenseAccrual(ctx, accrualReq, tenantID, userID)
		if postErr != nil {
			errors = append(errors, fmt.Sprintf(
				"expense %s: failed to post accrual: %v", expense.ID.String(), postErr,
			))
			failed++
			continue
		}

		posted++

		s.logger.Info("Import expense accrual posted to ledger",
			domain.Field{Key: "expense_id", Value: expense.ID},
			domain.Field{Key: "amount", Value: expense.TotalAmount.Amount},
			domain.Field{Key: "bearer_id", Value: expense.BearerID},
		)
	}

	return
}

// runOwnerBalanceReconciliation computes, for each owner account, the expected
// balance from the ledger and compares it to the stored balance. Any discrepancy
// is logged as a warning and returned in the result slice. This is informational
// only — it does not block or roll back the posting operation.
func (s *LedgerPostingService) runOwnerBalanceReconciliation(ctx context.Context, tenantID domain.ID) []string {
	if s.ownerAccountSvc == nil {
		return nil
	}

	var warnings []string

	resp, err := s.ownerAccountSvc.ListAllAccounts(ctx, tenantID, 1000, 0)
	if err != nil {
		s.logger.Warn("Reconciliation: failed to list owner accounts",
			domain.Field{Key: "error", Value: err.Error()},
		)
		return nil
	}

	for _, account := range resp.Accounts {
		if account == nil {
			continue
		}

		// Get the latest ledger entry to determine the authoritative balance.
		latestEntry, entryErr := s.ledgerService.GetLatestEntryForAccount(ctx, account.GetID(), tenantID)
		if entryErr != nil {
			// No ledger entries yet for this account — skip silently.
			continue
		}
		if latestEntry == nil {
			continue
		}

		storedBalance := account.Balance
		ledgerBalance := latestEntry.Balance

		// Compare minor units directly (same currency assumed for simplicity).
		if storedBalance.Amount != ledgerBalance.Amount || storedBalance.Currency != ledgerBalance.Currency {
			msg := fmt.Sprintf(
				"RECONCILIATION WARNING: owner account %s (owner %s) stored balance %d %s does not match latest ledger entry balance %d %s",
				account.GetID().String(),
				account.OwnerID.String(),
				storedBalance.Amount,
				storedBalance.Currency,
				ledgerBalance.Amount,
				ledgerBalance.Currency,
			)
			s.logger.Warn(msg)
			warnings = append(warnings, msg)
		}
	}

	return warnings
}

// SkipLedgerRequest represents a request to skip ledger posting for specific records.
type SkipLedgerRequest struct {
	PaymentIDs []string `json:"payment_ids"` // Specific payment IDs to skip
	Reason     string   `json:"reason"`      // Optional reason for skipping
}

// SkipLedger marks selected imported records as skipped (will never be posted to ledger).
func (s *LedgerPostingService) SkipLedger(ctx context.Context, importJobID string, req SkipLedgerRequest, tenantID domain.ID) (*PostToLedgerResult, error) {
	result := &PostToLedgerResult{}

	payments, err := s.getPaymentsByIDs(ctx, req.PaymentIDs, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get payments: %w", err)
	}

	result.TotalRequested = len(payments)

	for _, payment := range payments {
		if payment.LedgerStatus == "posted" {
			result.Skipped++
			continue
		}

		if payment.LedgerStatus == "skipped" {
			result.Skipped++
			continue
		}

		payment.LedgerStatus = "skipped"
		if req.Reason != "" && payment.PaymentNotes != nil {
			notes := *payment.PaymentNotes + " | Ledger skip: " + req.Reason
			payment.PaymentNotes = &notes
		} else if req.Reason != "" {
			payment.PaymentNotes = &req.Reason
		}

		if err := s.paymentRepo.Update(ctx, payment); err != nil {
			errMsg := fmt.Sprintf("payment %s: failed to update status: %v", payment.ID.String(), err)
			result.Errors = append(result.Errors, errMsg)
			result.Failed++
			continue
		}

		result.Posted++ // "Posted" here means "successfully processed"
	}

	return result, nil
}

// LedgerStatusSummary represents the ledger status counts for an import job.
type LedgerStatusSummary struct {
	Total   int `json:"total"`
	Posted  int `json:"posted"`
	Pending int `json:"pending"`
	Skipped int `json:"skipped"`
}

// GetLedgerStatus returns the ledger status summary for all records in an import job.
func (s *LedgerPostingService) GetLedgerStatus(ctx context.Context, importJobID string, tenantID domain.ID) (*LedgerStatusSummary, error) {
	// Get all payments for this import job
	payments, err := s.getPaymentsByImportJob(ctx, importJobID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get payments for job: %w", err)
	}

	summary := &LedgerStatusSummary{
		Total: len(payments),
	}

	for _, payment := range payments {
		switch payment.LedgerStatus {
		case "posted":
			summary.Posted++
		case "pending":
			summary.Pending++
		case "skipped":
			summary.Skipped++
		default:
			summary.Pending++ // Treat unknown as pending
		}
	}

	return summary, nil
}

// Helper methods

func (s *LedgerPostingService) getPaymentsForPosting(ctx context.Context, importJobID string, req PostToLedgerRequest, tenantID domain.ID) ([]*rentalDomain.RentPayment, error) {
	// Tenant-wide drain mode: empty importJobID means "every pending payment
	// for this tenant, regardless of which import job created it". Used by
	// PostPendingForTenant to recover orphaned payments left behind by
	// idempotent re-imports or earlier failed posts.
	if importJobID == "" {
		return s.getPendingPaymentsByTenant(ctx, tenantID)
	}
	if req.PostAll || len(req.PaymentIDs) == 0 {
		return s.getPaymentsByImportJob(ctx, importJobID, tenantID)
	}
	return s.getPaymentsByIDs(ctx, req.PaymentIDs, tenantID)
}

func (s *LedgerPostingService) getPaymentsByImportJob(ctx context.Context, importJobID string, tenantID domain.ID) ([]*rentalDomain.RentPayment, error) {
	// SQL-level WHERE — previous implementation used List(..., 10000) and an
	// in-memory filter, which silently dropped payments past the cap. KCRA's
	// 16k-row CSV exposed it: ~8.8k paid payments stuck at ledger_status=
	// 'pending', invisible in financial.transactions / dashboard KPI.
	return s.paymentRepo.FindByImportJobID(ctx, importJobID, tenantID)
}

// getPendingPaymentsByTenant returns every payment for the tenant whose
// ledger_status is 'pending'. The per-payment loop in PostToLedger further
// filters by Status (paid/partial/overpaid) before posting.
func (s *LedgerPostingService) getPendingPaymentsByTenant(ctx context.Context, tenantID domain.ID) ([]*rentalDomain.RentPayment, error) {
	return s.paymentRepo.FindByLedgerStatus(ctx, "pending", tenantID)
}

func (s *LedgerPostingService) getPaymentsByIDs(ctx context.Context, paymentIDs []string, tenantID domain.ID) ([]*rentalDomain.RentPayment, error) {
	var payments []*rentalDomain.RentPayment
	for _, idStr := range paymentIDs {
		id, err := domain.ParseID(idStr)
		if err != nil {
			continue
		}
		payment, err := s.paymentRepo.GetByIDWithTenant(ctx, id, tenantID)
		if err != nil {
			continue
		}
		payments = append(payments, payment)
	}
	return payments, nil
}
