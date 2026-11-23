package services

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
	i18n "maagi/internal/shared/i18n"
)

// PostRentPaymentDoubleEntryRequest contains the data needed to post a double-entry
// when a rent payment is received: one entry on the renter account (reduces debt)
// and one on the owner account (agency owes owner, minus commission).
type PostRentPaymentDoubleEntryRequest struct {
	RenterAccountID sharedDomain.ID    `json:"renter_account_id"`
	OwnerAccountID  sharedDomain.ID    `json:"owner_account_id"`
	PaymentAmount   sharedDomain.Money `json:"payment_amount"`
	// ChargeAmount is the full rent obligation for the period (rent + late fees).
	// When non-zero, stamped on the transaction's metadata as `rent_charge_amount`
	// so the projector's deriveRentCollection produces a charge leg distinct
	// from the payment leg (preserves arrears tracking for partial payments).
	// When zero, projector falls back to using PaymentAmount as the charge
	// (correct for fully-paid rows, loses arrears for partials).
	ChargeAmount sharedDomain.Money `json:"charge_amount,omitempty"`
	// RentLegs controls which legs the projector emits for this transaction.
	// Empty / "full" → 4 legs (charge + payment + owner credit + agency
	// commission). "payment_only" → 3 legs (no charge), used for subsequent
	// installments of the same (lease, due_date) so the renter isn't
	// re-charged the full period on every payment.
	RentLegs       string  `json:"rent_legs,omitempty"`
	CommissionRate float64 `json:"commission_rate"`
	// CommissionAmountOverride, when set, is the commission leg amount to post —
	// the caller resolved it through the commission resolver (% or fixed, incl.
	// per-unit/per-lease overrides), so the ledger uses it verbatim instead of the
	// CommissionRate × PaymentAmount computation. nil → legacy rate computation.
	// CommissionRate is still carried for the i18n description text either way.
	CommissionAmountOverride *sharedDomain.Money `json:"commission_amount_override,omitempty"`
	PropertyID               *sharedDomain.ID    `json:"property_id,omitempty"`
	EngagementID             *sharedDomain.ID    `json:"engagement_id,omitempty"`
	SourceType               string              `json:"source_type,omitempty"`
	SourceID                 *sharedDomain.ID    `json:"source_id,omitempty"`
	OccurredAt               time.Time           `json:"occurred_at"`
	Description              string              `json:"description,omitempty"`
}

// DoubleEntryResult contains the entries created by a double/triple-entry posting.
type DoubleEntryResult struct {
	RenterEntry *domain.LedgerEntry `json:"renter_entry"`
	OwnerEntry  *domain.LedgerEntry `json:"owner_entry"`
	AgencyEntry *domain.LedgerEntry `json:"agency_entry,omitempty"`
}

// CreateAndProjectInline creates a transaction and projects its ledger legs
// SYNCHRONOUSLY within one tenant transaction (CreateTransactionCtx +
// ProjectInlineCtx), so the paired legs and account balances land immediately
// instead of being deferred to the async LedgerProjector consuming
// transaction.created.
//
// This is the robust path for BULK IMPORTS. The async bus (financial-events) uses
// interest retention: an event published while its consumer is momentarily down —
// the norm during a multi-thousand-row historical import that pressures the DB into
// restarts — is dropped and never delivered. The owner-disbursement import hit
// exactly this: 430 owner_period_payout transactions were created but produced zero
// ledger legs because the projector never saw their events, leaving trust cash
// overstated. Projecting inline removes the dependency on the bus entirely.
//
// Idempotent and double-post-safe: CreateTransactionCtx short-circuits on a
// duplicate req.IdempotencyKey, and insertEntriesOnTx guards on
// LedgerEntriesExistForTransactionOnTx — so if the async projector is ever revived
// and redelivers the same transaction.created, it finds the legs already present
// and no-ops rather than double-posting.
//
// Projector-authoritative categories (owner_period_payout →
// resolveOwnerPeriodPayoutAccounts) resolve the owner + agency accounts and stamp
// the cash bucket here, so the owner-payable reduction AND the agency trust-cash-out
// both post.
func (s *LedgerService) CreateAndProjectInline(ctx context.Context, req CreateTransactionRequest, tenantID, postedBy sharedDomain.ID) (*domain.Transaction, error) {
	if s.tx == nil || s.transactionService == nil || s.ledgerProjector == nil {
		return nil, fmt.Errorf("LedgerService.CreateAndProjectInline: not fully wired (tx/transactionService/ledgerProjector); call WithTxManager + WithAltBPipeline first")
	}
	var created *domain.Transaction
	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		var e error
		created, e = s.transactionService.CreateTransactionCtx(txCtx, req, tenantID, postedBy)
		if e != nil {
			return fmt.Errorf("create transaction: %w", e)
		}
		if projErr := s.ledgerProjector.ProjectInlineCtx(txCtx, created); projErr != nil {
			return fmt.Errorf("project transaction to ledger: %w", projErr)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}

// PostRentPaymentDoubleEntry posts a double-entry when a rent payment is received:
// 1. Payment entry on renter account (negative amount — reduces what renter owes)
// 2. Credit entry on owner account (positive — rent minus commission — what agency owes owner)
// Both entries share the same TransactionID and reference each other via CounterpartyAccountID.
func (s *LedgerService) PostRentPaymentDoubleEntry(ctx context.Context, req PostRentPaymentDoubleEntryRequest, tenantID, postedBy sharedDomain.ID) (*DoubleEntryResult, error) {
	s.logger.Info("Posting rent payment double-entry",
		sharedDomain.Field{Key: "renter_account_id", Value: req.RenterAccountID},
		sharedDomain.Field{Key: "owner_account_id", Value: req.OwnerAccountID},
		sharedDomain.Field{Key: "payment_amount", Value: req.PaymentAmount},
		sharedDomain.Field{Key: "commission_rate", Value: req.CommissionRate},
	)

	if s.transactionService == nil || s.ledgerProjector == nil {
		return nil, sharedDomain.NewDomainError("ledger_pipeline_unwired",
			"Alt-B ledger pipeline is not wired (transaction service or projector is nil)")
	}
	return s.postRentPaymentDoubleEntryAltB(ctx, req, tenantID, postedBy)
}

// postRentPaymentDoubleEntryAltB is the P4.7 Alt-B path for PostRentPaymentDoubleEntry.
// Creates ONE Transaction row that encodes the full rent-collection event (amount +
// commissionAmount + commissionRate). The LedgerProjector's deriveRentCollection
// produces the 3-leg shape synchronously via ProjectInlineOnTx within the same DB tx.
//
// Phase B: the unit-of-work now runs on pilotPool via database.RunInTenantTx
// (pgx) instead of GORM — CreateTransactionOnTx + ProjectInlineOnTx + the
// renter/owner-account pgx writer ports + outbox.SaveEventOnTx. This is a
// DOUBLE-WRITE method and the GORM byte-parity is preserved EXACTLY: the
// projector resolves renter + owner + agency (resolveRentCollectionAccounts
// reads renter_account_id/owner_account_id from Metadata, agency from
// GetByTenantID), locks all three FOR UPDATE in the global sorted order and
// writes all three balances; the caller here is then the SOLE authority for the
// RENTER and OWNER balances — it computes them from the PRE-projector in-memory
// snapshot and its UpdateOnTx OVERWRITES the projector's renter/owner writes,
// exactly as the GORM body did. The AGENCY balance is left as the projector
// wrote it (the caller does NOT touch agency).
//
// Deadlock safety: the ONLY FOR-UPDATE locks are the projector's (sorted). The
// two pre-reads below are deliberately NON-LOCKING and the caller's UpdateOnTx
// calls run on the renter/owner rows the projector already locked (same tx → no
// new lock). We must NOT pre-lock renter/owner here (GetByIDForUpdateOnTx):
// locking them before the projector locks agency would invert the global order
// and risk a cross-tx deadlock with agency-first operations.
func (s *LedgerService) postRentPaymentDoubleEntryAltB(ctx context.Context, req PostRentPaymentDoubleEntryRequest, tenantID, postedBy sharedDomain.ID) (*DoubleEntryResult, error) {
	var result DoubleEntryResult

	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		// Pre-reads NON-LOCKING to capture the PRE-projector renter + owner
		// balances + validate open (mirrors legacy guard). Run before any tx
		// write, so they observe the same committed balances the GORM
		// non-locking tx-reads observed. Do NOT row-lock here (see the
		// deadlock-safety note above).
		renterAccount, err := s.renterAccountRepo.GetByID(txCtx, req.RenterAccountID, tenantID)
		if err != nil {
			return fmt.Errorf("failed to get renter account: %w", err)
		}
		if renterAccount.IsClosed() {
			return sharedDomain.NewDomainError("renter_account_closed", "Cannot post to a closed renter account")
		}
		ownerAccount, err := s.ownerAccountRepo.GetByID(txCtx, req.OwnerAccountID, tenantID)
		if err != nil {
			return fmt.Errorf("failed to get owner account: %w", err)
		}
		if ownerAccount.IsClosed() {
			return sharedDomain.NewDomainError("owner_account_closed", "Cannot post to a closed owner account")
		}

		description := req.Description
		if description == "" {
			description = "Rent payment received"
		}

		// Commission: a resolver-supplied override (% or fixed, incl. overrides)
		// takes precedence; otherwise the legacy rate computation (mirrors the
		// legacy path) in integer arithmetic.
		commissionAmt := sharedDomain.NewMoneyFromMinorUnits(
			int64(float64(req.PaymentAmount.Amount)*req.CommissionRate/100),
			req.PaymentAmount.Currency,
		)
		if req.CommissionAmountOverride != nil {
			commissionAmt = *req.CommissionAmountOverride
		}

		propertyID := tenantID
		if req.PropertyID != nil {
			propertyID = *req.PropertyID
		}

		txReq := CreateTransactionRequest{
			TransactionType: "rent_payment",
			Category:        domain.CategoryRentCollection,
			Description:     description,
			Amount:          req.PaymentAmount,
			CommissionRate:  req.CommissionRate,
			ClientID:        req.RenterAccountID,
			ClientName:      req.RenterAccountID.String(),
			AgentID:         postedBy,
			AgentName:       postedBy.String(),
			PropertyID:      propertyID,
			PropertyTitle:   "rent_collection",
			SourceType:      req.SourceType,
			SourceID:        req.SourceID,
		}

		createdTx, txErr := s.transactionService.CreateTransactionCtx(txCtx, txReq, tenantID, postedBy)
		if txErr != nil {
			return fmt.Errorf("failed to create rent-collection transaction: %w", txErr)
		}

		// Stamp the CommissionAmount on the Transaction so buildPayloadFromTransaction
		// carries it into the event (and the projector computes the correct split).
		createdTx.CommissionAmount = commissionAmt

		// Stamp metadata for the projector: renter/owner account IDs (so
		// resolveRentCollectionAccounts can replace synthetic IDs with the real
		// ones), optional rent_charge_amount (so the charge leg reflects
		// the full obligation for partial payments — without it the charge
		// leg falls back to the payment amount and arrears disappear), and
		// optional rent_legs (subsequent installments pass "payment_only" so
		// the charge leg fires once per (lease, due_date), not once per
		// installment — see deriveRentCollection).
		meta := map[string]interface{}{
			"renter_account_id": req.RenterAccountID.String(),
			"owner_account_id":  req.OwnerAccountID.String(),
		}
		if req.ChargeAmount.Amount > 0 {
			meta["rent_charge_amount"] = req.ChargeAmount.Amount
		}
		if req.RentLegs != "" {
			meta["rent_legs"] = req.RentLegs
		}
		if metaBytes, mErr := json.Marshal(meta); mErr == nil {
			createdTx.Metadata = metaBytes
		}

		// Sync projection: derives 3 ledger entries from this Transaction,
		// acquires all FOR-UPDATE locks (sorted) and writes renter/owner/agency
		// balances within this tx.
		if projErr := s.ledgerProjector.ProjectInlineCtx(txCtx, createdTx); projErr != nil {
			return fmt.Errorf("failed to project rent-collection transaction to ledger: %w", projErr)
		}

		// Caller is the renter-balance authority: compute renterNewBalance from
		// the captured PRE-projector in-memory balance (NOT a re-read — a re-read
		// would observe the post-projector value and break parity), then
		// UpdateOnTx OVERWRITES the projector's renter write on the already-locked
		// renter row (mirrors legacy step 8; the CheckArrearsStatus call is
		// preserved — the GORM path calls it here).
		renterNewBalance, err := renterAccount.Balance.Subtract(req.PaymentAmount)
		if err != nil {
			return fmt.Errorf("failed to calculate renter new balance: %w", err)
		}
		renterAccount.UpdateBalance(renterNewBalance)
		if err := renterAccount.CheckArrearsStatus(); err != nil {
			return fmt.Errorf("failed to check renter arrears status: %w", err)
		}
		if err := s.renterAcctPgx.UpdateCtx(txCtx, renterAccount); err != nil {
			return fmt.Errorf("failed to update renter account: %w", err)
		}

		// Caller is the owner-balance authority: owner receives payment minus
		// commission, computed from the captured PRE-projector in-memory balance.
		// UpdateOnTx OVERWRITES the projector's owner write on the already-locked
		// owner row.
		ownerCredit, err := req.PaymentAmount.Subtract(commissionAmt)
		if err != nil {
			return fmt.Errorf("failed to calculate owner credit: %w", err)
		}
		ownerNewBalance, err := ownerAccount.Balance.Add(ownerCredit)
		if err != nil {
			return fmt.Errorf("failed to calculate owner new balance: %w", err)
		}
		ownerAccount.UpdateBalance(ownerNewBalance)
		if err := s.ownerAcctPgx.UpdateCtx(txCtx, ownerAccount); err != nil {
			return fmt.Errorf("failed to update owner account: %w", err)
		}

		// Outbox events.
		for _, event := range renterAccount.GetEvents() {
			if err := s.outboxStore.SaveEventCtx(txCtx, event); err != nil {
				return fmt.Errorf("failed to save renter event to outbox: %w", err)
			}
		}
		for _, event := range ownerAccount.GetEvents() {
			if err := s.outboxStore.SaveEventCtx(txCtx, event); err != nil {
				return fmt.Errorf("failed to save owner event to outbox: %w", err)
			}
		}

		// Build synthetic DoubleEntryResult so callers can still read the return value.
		txID := createdTx.ID
		renterEntry, err := domain.NewLedgerEntry(
			req.RenterAccountID, domain.AccountTypeRenter, domain.LedgerEntryTypePayment,
			string(domain.CategoryRentCollection), description,
			req.PaymentAmount.Negate(), renterNewBalance, txID, tenantID, postedBy, req.OccurredAt,
		)
		if err != nil {
			return fmt.Errorf("failed to build renter synthetic entry: %w", err)
		}
		ownerEntry, err := domain.NewLedgerEntry(
			req.OwnerAccountID, domain.AccountTypeOwner, domain.LedgerEntryTypeCredit,
			string(domain.CategoryRentCollection), description,
			ownerCredit, ownerNewBalance, txID, tenantID, postedBy, req.OccurredAt,
		)
		if err != nil {
			return fmt.Errorf("failed to build owner synthetic entry: %w", err)
		}
		result.RenterEntry = renterEntry
		result.OwnerEntry = ownerEntry
		return nil
	})
	if err != nil {
		return nil, err
	}

	s.logger.Info("Double-entry posted successfully (Alt-B)",
		sharedDomain.Field{Key: "transaction_id", Value: result.RenterEntry.TransactionID},
	)
	return &result, nil
}

// PostRentCollectionSplitRequest carries the owner-payable (rent portion minus
// commission) and agency-commission legs for a single rent collection event.
// Factored out of PostRentPaymentDoubleEntry (legs 5/6 of the legacy 4-leg) so
// BOTH the schedule-driven rent-collection runtime and the invoice-first
// cash-basis path (docs/proposals/agency/financial/invoice/
// 11-owner-agency-ledger-legs-decision.md, Option A) post byte-identical
// owner/agency accounting.
//
// OwnerSourceType/AgencySourceType may be the SAME value (legacy 4-leg: both
// legs share the renter leg's source key, e.g. "rent_payment"/paymentID) or
// DIFFERENT values (invoice-first: owner and agency need independently
// queryable/idempotent keys — "owner_rent_collection" / "agency_commission" —
// both keyed by the same SourceID, the payment-allocation id).
type PostRentCollectionSplitRequest struct {
	OwnerAccountID   sharedDomain.ID    `json:"owner_account_id"`
	OwnerAmount      sharedDomain.Money `json:"owner_amount"`
	CommissionAmount sharedDomain.Money `json:"commission_amount"`
	// CommissionRate is used ONLY for the i18n description text (e.g. "net of
	// 8.0% commission") — OwnerAmount/CommissionAmount are already computed by
	// the caller.
	CommissionRate        float64          `json:"commission_rate"`
	Description           string           `json:"description,omitempty"`
	OwnerSourceType       string           `json:"owner_source_type,omitempty"`
	AgencySourceType      string           `json:"agency_source_type,omitempty"`
	SourceID              *sharedDomain.ID `json:"source_id,omitempty"`
	OccurredAt            time.Time        `json:"occurred_at"`
	PropertyID            *sharedDomain.ID `json:"property_id,omitempty"`
	EngagementID          *sharedDomain.ID `json:"engagement_id,omitempty"`
	CounterpartyAccountID *sharedDomain.ID `json:"counterparty_account_id,omitempty"`
}

// RentCollectionSplitResult contains the entries created by
// PostRentCollectionSplit / applyRentCollectionSplit. AgencyEntry is nil when
// the commission amount is zero, or no (open) agency account is available.
type RentCollectionSplitResult struct {
	OwnerEntry  *domain.LedgerEntry `json:"owner_entry"`
	AgencyEntry *domain.LedgerEntry `json:"agency_entry,omitempty"`
}

// PostRentCollectionSplit posts the owner-payable + agency-commission legs for
// a rent collection in their OWN database transaction (a new TransactionID is
// minted for this pair of entries). Used by the invoice-first cash-basis path
// (InvoiceLedgerPoster), which posts these legs per settlement allocation,
// independently of the renter-AR leg it already posted for the same
// allocation. For the legacy schedule-driven path where all three legs must
// share ONE TransactionID and one DB transaction with the renter leg, see
// PostRentPaymentDoubleEntry (which calls the shared applyRentCollectionSplit
// helper directly, inside its own already-open transaction).
func (s *LedgerService) PostRentCollectionSplit(ctx context.Context, req PostRentCollectionSplitRequest, tenantID, postedBy sharedDomain.ID) (*RentCollectionSplitResult, error) {
	var result *RentCollectionSplitResult

	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		transactionID := sharedDomain.NewID()
		var splitErr error
		result, splitErr = s.applyRentCollectionSplit(txCtx, req, transactionID, tenantID, postedBy)
		return splitErr
	})
	// IF-14: the owner/agency legs for this allocation were already posted by
	// a concurrent or redelivered call — idempotent no-op, not a failure.
	if domain.IsDuplicateSourcePosting(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return result, nil
}

// PostAgencyCashInRequest describes a cash-IN movement into the agency trust-cash
// account (AgencyAccount kind=cash) — e.g. rent collected on a settlement allocation.
type PostAgencyCashInRequest struct {
	Amount      sharedDomain.Money
	Category    string
	Description string
	OccurredAt  time.Time
	SourceType  string
	SourceID    *sharedDomain.ID
	PropertyID  *sharedDomain.ID
	// Kind selects which agency account the credit lands on. Empty defaults to
	// cash (the trust-cash position). B-collect-2 (2b) also credits
	// deposit_liability (deposit portion) and commission_revenue (fee/penalty
	// revenue) through this same method.
	Kind domain.AgencyAccountKind
	// Bucket, when set, overrides BucketFromKind(Kind) for the posted leg. Used
	// for buckets that have no legacy AgencyAccountKind — currently renter_credit
	// (the on-ledger standing-credit liability, renter-credit-lifecycle.md). When
	// empty the bucket is derived from Kind as before.
	Bucket domain.AgencyBucket
}

// PostAgencyCashIn posts a single credit leg to the agency CASH account (the
// trust-cash position, AgencyAccount kind=cash) and updates its balance, in its
// own tenant tx.
//
// Model B Phase 1b: this is the counterpart to the owner-payout cash-OUT legs
// (which now hit the cash account) — it makes the cash account reflect collections
// (rent IN). The commission_revenue account is untouched (commission is posted
// separately by PostRentCollectionSplit).
//
// Idempotent by (source_type, source_id): a duplicate posting rolls back and is
// reported as a no-op. Degrades gracefully (no-op) when the pgx writer / GORM repo
// / ledger writer are unwired, or no cash account row exists for the tenant.
func (s *LedgerService) PostAgencyCashIn(ctx context.Context, req PostAgencyCashInRequest, tenantID, postedBy sharedDomain.ID) error {
	if s.agencyAcctPgx == nil || s.agencyAccountRepo == nil || s.ledgerPgx == nil {
		return nil
	}
	if req.Amount.Amount <= 0 {
		return nil
	}
	// M2: all agency legs post to the single canonical agency account; the kind
	// now only selects the bucket the leg is tagged with (BucketFromKind below),
	// not which row it hits. The FOR-UPDATE lock + balance mutation happen on the
	// tx below.
	kind := req.Kind
	if kind == "" {
		kind = domain.AgencyAccountKindCash
	}
	cashAcct, err := s.agencyAccountRepo.GetByTenantID(ctx, tenantID)
	if err != nil {
		s.logger.Info("Agency account not available, skipping agency credit leg",
			sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
			sharedDomain.Field{Key: "kind", Value: string(kind)},
			sharedDomain.Field{Key: "error", Value: err.Error()})
		return nil
	}
	cashID := cashAcct.GetID()

	err = s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		acct, lockErr := s.agencyAcctPgx.GetByIDForUpdate(txCtx, cashID, tenantID)
		if lockErr != nil {
			return fmt.Errorf("failed to lock agency cash account: %w", lockErr)
		}
		if acct.IsClosed() {
			return nil
		}
		newBalance, balErr := acct.Balance.Add(req.Amount)
		if balErr != nil {
			return fmt.Errorf("failed to compute agency cash balance: %w", balErr)
		}
		category := req.Category
		if category == "" {
			category = "trust_cash_in"
		}
		description := req.Description
		if description == "" {
			description = "Rent collected into trust cash"
		}
		entry, entryErr := domain.NewLedgerEntry(
			cashID, domain.AccountTypeAgency, domain.LedgerEntryTypeCredit,
			category, description, req.Amount, newBalance,
			sharedDomain.NewID(), tenantID, postedBy, req.OccurredAt,
		)
		if entryErr != nil {
			return fmt.Errorf("failed to build trust cash-in entry: %w", entryErr)
		}
		// M2: stamp the agency bucket mirroring the resolved kind
		// (cash / commission / deposit_liability). Behaviour-neutral.
		// An explicit req.Bucket overrides for buckets with no legacy kind
		// (renter_credit).
		bkt := domain.BucketFromKind(kind)
		if req.Bucket != "" {
			bkt = req.Bucket
		}
		entry.AgencyBucket = &bkt
		if req.SourceType != "" && req.SourceID != nil {
			entry.WithSource(req.SourceType, *req.SourceID)
		}
		if req.PropertyID != nil {
			entry.WithProperty(*req.PropertyID)
		}
		if postErr := s.ledgerPgx.PostEntriesCtx(txCtx, []*domain.LedgerEntry{entry}); postErr != nil {
			// Idempotent: a duplicate (source_type, source_id) rolls back the tx.
			if domain.IsDuplicateSourcePosting(postErr) {
				return postErr
			}
			return fmt.Errorf("failed to post trust cash-in entry: %w", postErr)
		}
		acct.UpdateBalance(newBalance)
		if updErr := s.agencyAcctPgx.UpdateCtx(txCtx, acct); updErr != nil {
			return fmt.Errorf("failed to update agency cash balance: %w", updErr)
		}
		for _, event := range acct.GetEvents() {
			if evErr := s.outboxStore.SaveEventCtx(txCtx, event); evErr != nil {
				return fmt.Errorf("failed to save agency cash event to outbox: %w", evErr)
			}
		}
		return nil
	})
	if domain.IsDuplicateSourcePosting(err) {
		return nil // already posted — idempotent no-op
	}
	return err
}

// applyRentCollectionSplit builds and posts the owner-credit (+ optional
// agency commission-credit) ledger entries for a rent collection, and
// persists the corresponding owner/agency account balance updates + outbox
// events. Must run inside an already-open WithinTenantTx closure (txCtx carries
// the tx) — it does not open its own transaction, so the caller controls
// atomicity with whatever else it posts in the same closure. The ctx-only ports
// (agencyAcctPgx / ownerAcctPgx / ledgerPgx / outboxStore) all enlist in that
// ambient tx.
//
// Balance maintenance (fixed defect): financial.owner_accounts.balance is now
// a LEDGER-DERIVED PROJECTION, not an incrementally-accumulated value. The
// owner-account row is read with a row lock via ownerAcctPgx.GetByIDForUpdate
// (enlists in txCtx via database.InTenantTx), and AFTER the owner leg is
// posted (s.ledgerPgx.PostEntriesCtx), the authoritative balance is
// RECOMPUTED as Σ(financial.ledger_entries WHERE account_type='owner' AND
// account_id=OwnerAccountID) via ledgerPgx.RecomputeOwnerBalanceFromLedger and
// THAT value is persisted — not ownerAccount.Balance.Add(req.OwnerAmount).
//
// This closes a confirmed defect: ownerAccountRepo.GetByID previously ran its
// read on a brand-NEW RunInTenantTx transaction regardless of txCtx, so when
// this method is called multiple times for the same owner within one ambient
// transaction (e.g. a bulk invoice-first rent-collection import, which holds
// one whole-job tx open across many PostRentCollectionSplit calls), each call
// read a balance that never reflected the prior call's not-yet-committed
// UpdateCtx write — every rent_income leg recomputed from ~0 and OVERWROTE
// rather than accumulated, so owner_accounts.balance ended up tracking only
// the LAST rent_income leg. The ledger-derived recompute makes the persisted
// balance correct independent of read isolation / call ordering.
func (s *LedgerService) applyRentCollectionSplit(
	txCtx context.Context,
	req PostRentCollectionSplitRequest,
	transactionID, tenantID, postedBy sharedDomain.ID,
) (*RentCollectionSplitResult, error) {
	ownerAccount, err := s.ownerAcctPgx.GetByIDForUpdate(txCtx, req.OwnerAccountID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get owner account: %w", err)
	}
	if ownerAccount.IsClosed() {
		return nil, sharedDomain.NewDomainError("owner_account_closed", "Cannot post to a closed owner account")
	}

	// ownerNewBalance is used ONLY for the per-leg `balance` column — a
	// historical, best-effort snapshot of the running total as computed at
	// post time. It is NOT what gets persisted to owner_accounts.balance; see
	// the ledger-derived recompute after PostEntriesCtx below.
	ownerNewBalance, err := ownerAccount.Balance.Add(req.OwnerAmount)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate owner new balance: %w", err)
	}

	lang := resolveLang(txCtx, s.tenantLangResolver, tenantID)
	description := req.Description
	if description == "" {
		description = "Rent payment received"
	}

	ownerEntry, err := domain.NewLedgerEntry(
		req.OwnerAccountID,
		domain.AccountTypeOwner,
		domain.LedgerEntryTypeCredit,
		"rent_income",
		i18n.T(lang, "LedgerNetOfCommission", map[string]interface{}{
			"Description": description,
			"Rate":        fmt.Sprintf("%.1f", req.CommissionRate),
		}),
		req.OwnerAmount,
		ownerNewBalance,
		transactionID,
		tenantID,
		postedBy,
		req.OccurredAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create owner entry: %w", err)
	}
	if req.CounterpartyAccountID != nil {
		ownerEntry.WithCounterparty(*req.CounterpartyAccountID, domain.AccountTypeRenter)
	}
	if req.PropertyID != nil {
		ownerEntry.WithProperty(*req.PropertyID)
	}
	if req.EngagementID != nil {
		ownerEntry.WithEngagement(*req.EngagementID)
	}
	if req.OwnerSourceType != "" && req.SourceID != nil {
		ownerEntry.WithSource(req.OwnerSourceType, *req.SourceID)
	}

	result := &RentCollectionSplitResult{OwnerEntry: ownerEntry}
	entries := []*domain.LedgerEntry{ownerEntry}

	if s.agencyAcctPgx != nil && req.CommissionAmount.Amount > 0 {
		agencyAccount, agencyErr := s.agencyAcctPgx.GetOrCreateCtx(txCtx, tenantID, postedBy, req.CommissionAmount.Currency)
		if agencyErr != nil {
			s.logger.Info("Agency account not available, skipping triple-entry",
				sharedDomain.Field{Key: "error", Value: agencyErr.Error()},
			)
		} else if !agencyAccount.IsClosed() {
			agencyNewBalance, balErr := agencyAccount.Balance.Add(req.CommissionAmount)
			if balErr != nil {
				return nil, fmt.Errorf("failed to calculate agency new balance: %w", balErr)
			}

			agencyEntry, entryErr := domain.NewLedgerEntry(
				agencyAccount.GetID(),
				domain.AccountTypeAgency,
				domain.LedgerEntryTypeCredit,
				"commission_income",
				i18n.T(lang, "LedgerCommissionOnRent", map[string]interface{}{
					"Rate": fmt.Sprintf("%.1f", req.CommissionRate),
				}),
				req.CommissionAmount,
				agencyNewBalance,
				transactionID,
				tenantID,
				postedBy,
				req.OccurredAt,
			)
			if entryErr != nil {
				return nil, fmt.Errorf("failed to create agency entry: %w", entryErr)
			}
			// M2: the rent commission leg belongs to the commission bucket.
			commissionBucket := domain.AgencyBucketCommission
			agencyEntry.AgencyBucket = &commissionBucket
			if req.CounterpartyAccountID != nil {
				agencyEntry.WithCounterparty(*req.CounterpartyAccountID, domain.AccountTypeRenter)
			}
			if req.PropertyID != nil {
				agencyEntry.WithProperty(*req.PropertyID)
			}
			if req.EngagementID != nil {
				agencyEntry.WithEngagement(*req.EngagementID)
			}
			if req.AgencySourceType != "" && req.SourceID != nil {
				agencyEntry.WithSource(req.AgencySourceType, *req.SourceID)
			}

			entries = append(entries, agencyEntry)
			result.AgencyEntry = agencyEntry

			agencyAccount.UpdateBalance(agencyNewBalance)
			if err := s.agencyAcctPgx.UpdateCtx(txCtx, agencyAccount); err != nil {
				return nil, fmt.Errorf("failed to update agency account: %w", err)
			}
			for _, event := range agencyAccount.GetEvents() {
				if err := s.outboxStore.SaveEventCtx(txCtx, event); err != nil {
					return nil, fmt.Errorf("failed to save agency event to outbox: %w", err)
				}
			}
		}
	}

	if err := s.ledgerPgx.PostEntriesCtx(txCtx, entries); err != nil {
		// IF-14: propagate domain.ErrDuplicateSourcePosting unwrapped. Only
		// PostRentCollectionSplit's OwnerSourceType/AgencySourceType values
		// ("owner_rent_collection"/"agency_commission", set exclusively by
		// InvoiceLedgerPoster) can trigger this; the legacy schedule-driven
		// caller (PostRentPaymentDoubleEntry) uses different source types and
		// never hits it. The caller rolls back the whole tx (including the
		// agency-account balance update above) and treats it as a no-op.
		if domain.IsDuplicateSourcePosting(err) {
			return nil, err
		}
		return nil, fmt.Errorf("failed to post entries: %w", err)
	}

	// Ledger-derived recompute: the owner leg is now posted (above), so the
	// sum below INCLUDES it. This is the authoritative balance — it replaces
	// the incremental ownerNewBalance (which only reflected this call's
	// in-memory view of the account and was the root cause of the
	// non-accumulating-balance defect described on applyRentCollectionSplit's
	// doc comment).
	recomputedBalance, err := s.ledgerPgx.RecomputeOwnerBalanceFromLedger(txCtx, req.OwnerAccountID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to recompute owner balance from ledger: %w", err)
	}
	ownerAccount.UpdateBalance(recomputedBalance)
	if err := s.ownerAcctPgx.UpdateCtx(txCtx, ownerAccount); err != nil {
		return nil, fmt.Errorf("failed to update owner account: %w", err)
	}
	for _, event := range ownerAccount.GetEvents() {
		if err := s.outboxStore.SaveEventCtx(txCtx, event); err != nil {
			return nil, fmt.Errorf("failed to save owner event to outbox: %w", err)
		}
	}

	return result, nil
}
