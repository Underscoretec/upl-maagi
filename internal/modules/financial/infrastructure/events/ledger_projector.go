package events

// LedgerProjector subscribes to "transaction.created" events and derives paired
// LedgerEntry rows per the transaction's FinancialMovementCategory.  The ledger is
// a read-model projection of Transactions — agencies read it; post-Phase-P5 lock-down
// code MUST NOT write it directly.
//
// Idempotency:
//   - Handler-level: inbox.ProcessIdempotent guarantees exactly-once execution per
//     (event_id, handler_name) pair even when the event bus re-delivers.
//   - DB-level: the unique partial index uq_ledger_entries_transaction_leg on
//     (transaction_id, leg_index) means that even if ProjectInline is called and the
//     async handler fires for the same transaction, the second insert silently no-ops.
//
// Category coverage (Phase P3 + P4 Wave 3):
//
//   Fully implemented (needed by P4.1-P4.7 and P4.8-P4.17):
//     - owner_period_payout         (P4.1 + P4.4)
//     - sales_commission            (P4.2)
//     - owner_advance_disbursement  (P4.3)
//     - rent_collection             (P4.6 + P4.7 — 3-leg entry)
//     - owner_advance_recoupment    (P4 Wave 3)
//     - agency_commission_earned    (P4 Wave 3)
//     - vendor_payment              (P4 Wave 3 — accrual / payment / void shapes)
//     - renter_refund               (P4 Wave 3)
//     - manual_adjustment           (P4 Wave 3 — explicit debit/credit required)
//     - tax_payment                 (property tax P0.4a — agency legs of a payment to the tax authority)
//
//   Silently skipped:
//     - unknown (legacy backfill default — no derivation possible)

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	financialDomain "maagi/internal/modules/financial/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/inbox"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// LedgerProjector is the P3 event handler.
type LedgerProjector struct {
	ledgerRepo financialDomain.LedgerRepository
	inboxStore inbox.Store
	logger     domain.Logger

	// Account repos — optional. When wired, the projector also updates each
	// affected account's balance (and the entry's running-balance field)
	// inside the same DB transaction as the ledger entry insert. Mirrors the
	// legacy LedgerService.PostXxx pattern. Required to restore parity with
	// the pre-Alt-B path — see docs/proposals/architecture/ledger/alt-b-legacy-parity.md
	// (Gap B). When nil, the projector skips balance updates and logs a warning.
	ownerAccountRepo  financialDomain.OwnerAccountRepository
	renterAccountRepo financialDomain.RenterAccountRepository
	agencyAccountRepo financialDomain.AgencyAccountRepository
	// vendorAccountRepo resolves vendor_id → vendor account for vendor_payment
	// leg resolution (Phase 3 #2). Nil-safe: when unwired, vendor_payment legs
	// with a vendor stay unresolved (no balance movement, as before).
	vendorAccountRepo financialDomain.VendorAccountRepository

	// Optional pgx tx-writer ports — the pgx-tx-native equivalents of the
	// account-write path used by ProjectInlineOnTx. When wired (via
	// WithPgxTxWriters, from bootstrap), ProjectInlineOnTx locks + updates each
	// affected account and inserts every ledger entry on the caller's single
	// pgx.Tx, so concurrent projector workers serialize on the same connection
	// (no cross-connection deadlock, no lost-update). When any is nil,
	// ProjectInlineOnTx degrades gracefully: it inserts entries with placeholder
	// account IDs and skips balance updates. See ledger_projector_pgx.go.
	ledgerTx     ledgerTxWriter
	ownerAcctTx  ownerAccountTxWriter
	renterAcctTx renterAccountTxWriter
	agencyAcctTx agencyAccountTxWriter
	vendorAcctTx vendorAccountTxWriter

	// pilotPool is the dedicated, RLS-fenced pgx pool the async Handle path uses
	// to open a tenant-scoped pgx transaction (via database.RunInTenantTx) and
	// run insertEntriesOnTx on it. When nil, Handle cannot run the pgx write
	// path — bootstrap fails loud rather than silently degrading, because the
	// async projector is the only writer for transaction.created and has no
	// GORM fallback once flipped. Wired via WithPilotPool.
	pilotPool *pgxpool.Pool
}

// NewLedgerProjector wires all dependencies.
func NewLedgerProjector(
	ledgerRepo financialDomain.LedgerRepository,
	inboxStore inbox.Store,
	logger domain.Logger,
) *LedgerProjector {
	return &LedgerProjector{
		ledgerRepo: ledgerRepo,
		inboxStore: inboxStore,
		logger:     logger,
	}
}

// WithAccountRepositories wires the account repositories used to update
// per-account balances after each projection. All three are required; the
// projector decides which to use based on each entry's AccountType.
//
// Call this in bootstrap after the financial module's account services are
// constructed. When this setter is not called, balance updates are skipped
// (with a warning) — the ledger entries still write, but
// owner_accounts.balance / renter_accounts.balance / agency_accounts.balance
// drift behind reality.
func (p *LedgerProjector) WithAccountRepositories(
	owner financialDomain.OwnerAccountRepository,
	renter financialDomain.RenterAccountRepository,
	agency financialDomain.AgencyAccountRepository,
) {
	p.ownerAccountRepo = owner
	p.renterAccountRepo = renter
	p.agencyAccountRepo = agency
}

// WithVendorAccountRepository wires the vendor read repo used to resolve
// vendor_payment legs to their vendor account (Phase 3 #2). Optional — nil-safe.
func (p *LedgerProjector) WithVendorAccountRepository(vendor financialDomain.VendorAccountRepository) *LedgerProjector {
	p.vendorAccountRepo = vendor
	return p
}

// GetEventType returns the NATS subject / outbox topic this handler subscribes to.
func (p *LedgerProjector) GetEventType() string { return "transaction.created" }

// GetHandlerName is a stable identifier used by InboxStore for deduplication.
func (p *LedgerProjector) GetHandlerName() string { return "LedgerProjector" }

// Handle processes a single transaction.created event.
// Pattern mirrors EngagementClosedFinancialHandler exactly:
//  1. Marshal payload for InboxStore.
//  2. Wrap in ProcessIdempotent for handler-level dedup.
//  3. Unmarshal the richer event struct inside the idempotent body.
//  4. Run inside RunInTenantTx (pgx) with the event's TenantID — SET LOCAL ROLE
//     + tx-local app.current_tenant_id/app.current_user_role GUCs, the same RLS
//     fence RunInBackgroundRLSContext established on the GORM path.
//  5. Derive entries via deriveLedgerEntries, insert via insertEntriesOnTx.
func (p *LedgerProjector) Handle(ctx context.Context, event domain.DomainEvent) error {
	messageID := event.GetEventID().String()
	handlerName := p.GetHandlerName()

	payload, err := json.Marshal(event.GetPayload())
	if err != nil {
		return fmt.Errorf("ledger_projector: failed to marshal event payload: %w", err)
	}

	return p.inboxStore.ProcessIdempotent(
		ctx,
		event.GetTenantID().String(),
		messageID,
		handlerName,
		event.GetEventType(),
		payload,
		func(ctx context.Context) error {
			var txEvent financialDomain.TransactionCreatedEvent
			if err := json.Unmarshal(payload, &txEvent); err != nil {
				return fmt.Errorf("ledger_projector: failed to unmarshal transaction.created payload: %w", err)
			}

			p.logger.Info("LedgerProjector processing transaction.created",
				domain.Field{Key: "transaction_id", Value: txEvent.TransactionID.String()},
				domain.Field{Key: "category", Value: string(txEvent.Category)},
				domain.Field{Key: "tenant_id", Value: txEvent.TenantID.String()},
			)

			tenantID := txEvent.TenantID

			return database.RunInTenantTx(ctx, p.pilotPool, tenantID.String(), "", func(txCtx context.Context, tx pgx.Tx) error {
				// P8 §4.7.1: enrich owner-bearer expense metadata with approval status
				// before deriving ledger entries so the status is captured at projection time.
				if txEvent.Metadata == nil {
					txEvent.Metadata = make(map[string]interface{})
				}
				p.enrichOwnerExpenseMetadata(txCtx, txEvent, txEvent.Metadata)
				entries := p.deriveLedgerEntries(txEvent)
				if len(entries) == 0 {
					// unknown category or manual_adjustment with missing fields — skip silently
					return nil
				}
				return p.insertEntriesOnTx(txCtx, tx, txEvent, entries)
			})
		},
	)
}

// resolveAccountIDs stamps real account IDs onto entries by reading
// category-specific metadata that the writer (typically the import path)
// attaches. Returns true when every account on every entry has been resolved
// to a real ID. Returns false (without erroring) for any case where
// resolution can't complete — unknown category, missing metadata keys,
// account repos not wired, etc. — so the projection still commits the
// entries with placeholder IDs and skips balance updates.
//
// Today only rent_collection is implemented; other categories return false
// and degrade gracefully. The pattern is easy to extend: each category
// reads whatever metadata the upstream writer can populate, plus does any
// per-tenant lookups (e.g. agency account).
func (p *LedgerProjector) resolveAccountIDs(ctx context.Context, t financialDomain.TransactionCreatedEvent, entries []*financialDomain.LedgerEntry) bool {
	if p.ownerAccountRepo == nil || p.renterAccountRepo == nil || p.agencyAccountRepo == nil {
		return false
	}
	switch t.Category {
	case financialDomain.CategoryRentCollection:
		return p.resolveRentCollectionAccounts(ctx, t, entries)
	case financialDomain.CategoryOwnerPeriodPayout,
		financialDomain.CategoryOwnerAdvanceDisburse,
		financialDomain.CategoryOwnerAdvanceRecoup,
		financialDomain.CategoryAgencyFee:
		// An agency fee has the same shape: an owner leg (t.ClientID = owner) and
		// an agency leg; its commission bucket is stamped in the derive.
		// All three share the same leg shape: an owner leg (resolved from
		// t.ClientID = owner id) + an agency cash leg routed to the canonical
		// account and stamped with the cash bucket. (Phase 3: owner advances were
		// previously unresolved → placeholder ids, no balance movement.)
		return p.resolveOwnerPeriodPayoutAccounts(ctx, t, entries)
	case financialDomain.CategoryReviewHold, financialDomain.CategoryReviewRelease, financialDomain.CategoryTaxPayment:
		// Agency-only legs: route them to the tenant's agency account (buckets
		// are already stamped in the derive). A tax payment's owner legs are
		// posted per allocation by the tax reserve service, not here.
		return p.resolveAgencyOnlyAccounts(ctx, t, entries)
	case financialDomain.CategoryRenterCharge, financialDomain.CategoryRenterPayment:
		return p.resolveRenterLegAccounts(t, entries)
	case financialDomain.CategoryManualAdjustment:
		return p.resolveManualAdjustmentAccounts(ctx, t, entries)
	case financialDomain.CategoryVendorPayment:
		return p.resolveVendorPaymentAccounts(ctx, t, entries)
	case financialDomain.CategoryDepositApplication, financialDomain.CategoryCreditApplication:
		// Same leg shape (renter / owner / agency from metadata + one-per-tenant
		// agency); only the agency bucket stamped in the derive differs
		// (deposit_liability vs renter_credit).
		return p.resolveDepositApplicationAccounts(ctx, t, entries)
	default:
		// Not yet implemented for this category — keep placeholder IDs,
		// skip balance updates. Same behaviour as before this fix.
		return false
	}
}

// resolveRenterLegAccounts stamps the real renter account id onto the single
// renter-AR audit entry (#1168). For renter_charge/renter_payment transactions
// t.ClientID IS the renter account id (set by PostChargeToRenter /
// PostPaymentToRenter). Returns false so the projector does NOT update the
// renter balance — the posting service is the sole balance authority for these
// legs (it already applied the delta in the same tx).
func (p *LedgerProjector) resolveRenterLegAccounts(t financialDomain.TransactionCreatedEvent, entries []*financialDomain.LedgerEntry) bool {
	for _, entry := range entries {
		if entry.AccountType == financialDomain.AccountTypeRenter {
			entry.AccountID = t.ClientID
		}
	}
	return false
}

// resolveManualAdjustmentAccounts stamps the real owner and agency account ids on
// a manual adjustment's legs (owner credits/debits such as an imported opening
// balance: t.ClientID is the owner id). Without it the legs kept the placeholder
// id, so the owner's ledger history missed them and the stored balance no longer
// matched the latest entry. Returns false: the posting service is the sole
// balance authority for these legs (it already applied the delta). A leg whose
// account can't be found keeps its placeholder, as before.
func (p *LedgerProjector) resolveManualAdjustmentAccounts(ctx context.Context, t financialDomain.TransactionCreatedEvent, entries []*financialDomain.LedgerEntry) bool {
	var ownerID, agencyID *domain.ID
	var ownerBalance domain.Money
	for _, e := range entries {
		if e.AccountID != t.TransactionID {
			continue // already a real account
		}
		switch e.AccountType {
		case financialDomain.AccountTypeOwner:
			if ownerID == nil && !t.ClientID.IsEmpty() {
				if oa, err := p.ownerAccountRepo.GetByOwnerID(ctx, t.ClientID, t.TenantID); err == nil && oa != nil {
					id := oa.GetID()
					ownerID = &id
					ownerBalance = oa.Balance
				}
			}
			if ownerID != nil {
				e.AccountID = *ownerID
				// The service applies the delta after projecting: the entry's
				// running balance is the balance it will leave the account at.
				ownerBalance = domain.NewMoneyFromMinorUnits(ownerBalance.Amount+balanceDelta(e), e.Amount.Currency)
				e.Balance = ownerBalance
			}
		case financialDomain.AccountTypeAgency:
			if agencyID == nil {
				if ag, err := p.agencyAccountRepo.GetByTenantID(ctx, t.TenantID); err == nil && ag != nil {
					id := ag.GetID()
					agencyID = &id
				}
			}
			if agencyID != nil {
				e.AccountID = *agencyID
			}
		}
	}
	return false
}

// resolveOwnerPeriodPayoutAccounts stamps real owner + agency account IDs on
// the disbursement entries. t.ClientID is the owner USER id (not the
// owner_account.id), so we look up the owner_account via GetByOwnerID.
// Agency is one-per-tenant via GetByTenantID. Without this resolution the
// async projector wrote entries with placeholder IDs (transaction.ID) which
// matched no account → balance updates skipped → owner_accounts.sum.balance
// stayed flat through disbursements (observed 2026-05-20 KCRA test).
func (p *LedgerProjector) resolveOwnerPeriodPayoutAccounts(ctx context.Context, t financialDomain.TransactionCreatedEvent, entries []*financialDomain.LedgerEntry) bool {
	owner, err := p.ownerAccountRepo.GetByOwnerID(ctx, t.ClientID, t.TenantID)
	if err != nil {
		p.logger.Warn("LedgerProjector: failed to resolve owner_account for disbursement payout",
			domain.Field{Key: "owner_user_id", Value: t.ClientID.String()},
			domain.Field{Key: "tenant_id", Value: t.TenantID.String()},
			domain.Field{Key: "error", Value: err.Error()})
		return false
	}
	// Model B M2: an owner payout is a CASH outflow — client money leaving the
	// trust — tracked in the cash BUCKET (stamped below), not a commission
	// movement. All agency legs resolve to the single canonical agency account
	// (GetByTenantID); the bucket, not the account row, now isolates cash from
	// the commission P&L.
	agency, err := p.agencyAccountRepo.GetByTenantID(ctx, t.TenantID)
	if err != nil {
		p.logger.Warn("LedgerProjector: failed to resolve agency account for disbursement payout",
			domain.Field{Key: "tenant_id", Value: t.TenantID.String()},
			domain.Field{Key: "error", Value: err.Error()})
		return false
	}
	ownerAccountID := owner.GetID()
	agencyAccountID := agency.GetID()

	for _, entry := range entries {
		switch entry.AccountType {
		case financialDomain.AccountTypeOwner:
			entry.AccountID = ownerAccountID
		case financialDomain.AccountTypeAgency:
			entry.AccountID = agencyAccountID
			// M2: an owner payout is a trust cash-out — stamp the cash bucket.
			// Advance legs are stamped in their derive (owner_advances /
			// commission / cash per leg), so keep a bucket already set.
			if entry.AgencyBucket == nil {
				stampAgencyBucket(entry, financialDomain.AgencyBucketCash)
			}
		}
	}
	return true
}

// resolveVendorPaymentAccounts resolves the legs of a vendor_payment transaction
// (Phase 3 #2) so the projector applies their balances — previously this category
// was unresolved (placeholder ids, no balance movement). The owner/vendor account
// ids come from the linked expense row (bearer_id / vendor_id, read by
// readExpenseBearerIDs, mirroring enrichOwnerExpenseMetadata); the agency leg
// routes to the single canonical account (its bucket is already stamped in the
// derive). Returns true only when every leg is resolved; otherwise false (a safe
// no-op, exactly as before this change) so an un-resolvable shape never errors:
//   - renter-bearer expenses are deferred (return false);
//   - a vendor leg with no wired vendor repo, or a missing owner/vendor account,
//     returns false.
func (p *LedgerProjector) resolveVendorPaymentAccounts(ctx context.Context, t financialDomain.TransactionCreatedEvent, entries []*financialDomain.LedgerEntry) bool {
	if p.ownerAccountRepo == nil || p.agencyAccountRepo == nil {
		return false
	}
	var needOwner, needVendor, needRenter, needAgency bool
	for _, e := range entries {
		switch e.AccountType {
		case financialDomain.AccountTypeOwner:
			needOwner = true
		case financialDomain.AccountTypeVendor:
			needVendor = true
		case financialDomain.AccountTypeRenter:
			needRenter = true
		case financialDomain.AccountTypeAgency:
			needAgency = true
		}
	}
	if needRenter && p.renterAccountRepo == nil {
		return false // renter read repo not wired
	}
	if needVendor && p.vendorAccountRepo == nil {
		return false // vendor read repo not wired
	}

	// Prefer the ids the expense writer stamped: on approval the bearer may be
	// resolved from the property before the expense row is saved, so reading the
	// row back would find no owner and silently skip the owner's balance.
	bearerID, vendorID := t.BearerID, t.VendorID
	if bearerID == nil || (needVendor && vendorID == nil) {
		readBearer, readVendor := p.readExpenseBearerIDs(ctx, t)
		if bearerID == nil {
			bearerID = readBearer
		}
		if vendorID == nil {
			vendorID = readVendor
		}
	}

	var ownerAccID, renterAccID, vendorAccID, agencyAccID domain.ID
	if needOwner {
		if bearerID == nil || bearerID.IsEmpty() {
			return false
		}
		oa, err := p.ownerAccountRepo.GetByOwnerID(ctx, *bearerID, t.TenantID)
		if err != nil {
			p.logger.Warn("LedgerProjector: vendor_payment owner account not resolvable; skipping balance update",
				domain.Field{Key: "bearer_id", Value: bearerID.String()},
				domain.Field{Key: "error", Value: err.Error()})
			return false
		}
		ownerAccID = oa.GetID()
	}
	if needRenter {
		// Renter-bearer expense (move-out utilities / repairs the agency fronts and
		// recoups — see deposit-application-final-settlement-statement.md): the
		// expense's bearer_id IS the renter id. A transaction is never both owner- and
		// renter-bearer, so bearerID is unambiguous.
		if bearerID == nil || bearerID.IsEmpty() {
			return false
		}
		ra, err := p.renterAccountRepo.GetByRenterID(ctx, *bearerID, t.TenantID)
		if err != nil {
			p.logger.Warn("LedgerProjector: vendor_payment renter account not resolvable; skipping balance update",
				domain.Field{Key: "bearer_id", Value: bearerID.String()},
				domain.Field{Key: "error", Value: err.Error()})
			return false
		}
		renterAccID = ra.GetID()
	}
	if needVendor {
		if vendorID == nil || vendorID.IsEmpty() {
			return false
		}
		va, err := p.vendorAccountRepo.GetByVendorID(ctx, *vendorID, t.TenantID)
		if err != nil {
			p.logger.Warn("LedgerProjector: vendor_payment vendor account not resolvable; skipping balance update",
				domain.Field{Key: "vendor_id", Value: vendorID.String()},
				domain.Field{Key: "error", Value: err.Error()})
			return false
		}
		vendorAccID = va.GetID()
	}
	if needAgency {
		ag, err := p.agencyAccountRepo.GetByTenantID(ctx, t.TenantID)
		if err != nil {
			return false
		}
		agencyAccID = ag.GetID()
	}

	for _, e := range entries {
		switch e.AccountType {
		case financialDomain.AccountTypeOwner:
			e.AccountID = ownerAccID
		case financialDomain.AccountTypeRenter:
			e.AccountID = renterAccID
		case financialDomain.AccountTypeVendor:
			e.AccountID = vendorAccID
		case financialDomain.AccountTypeAgency:
			e.AccountID = agencyAccID // bucket already stamped in the derive
		}
	}
	return true
}

// readExpenseBearerIDs reads the linked expense's bearer_id (owner/renter id) and
// vendor_id for a vendor_payment transaction (t.SourceID is the expense id, set by
// the expense service). Isolated, tenant-scoped read on its own connection —
// mirrors enrichOwnerExpenseMetadata. Returns (nil, nil) when unavailable.
func (p *LedgerProjector) readExpenseBearerIDs(ctx context.Context, t financialDomain.TransactionCreatedEvent) (*domain.ID, *domain.ID) {
	if t.SourceID == nil || t.SourceID.IsEmpty() || p.pilotPool == nil {
		return nil, nil
	}
	var bearerStr, vendorStr *string
	err := database.RunInTenantTx(ctx, p.pilotPool, t.TenantID.String(), database.RoleAppUser,
		func(c context.Context, tx pgx.Tx) error {
			return tx.QueryRow(c,
				`SELECT bearer_id::text, vendor_id::text FROM financial.expenses WHERE id = $1::uuid AND tenant_id = $2::uuid LIMIT 1`,
				t.SourceID.String(), t.TenantID.String(),
			).Scan(&bearerStr, &vendorStr)
		})
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			p.logger.Warn("LedgerProjector: failed to read expense bearer/vendor ids for vendor_payment",
				domain.Field{Key: "expense_id", Value: t.SourceID.String()},
				domain.Field{Key: "error", Value: err.Error()})
		}
		return nil, nil
	}
	return parseIDPtr(bearerStr), parseIDPtr(vendorStr)
}

// parseIDPtr parses a nullable id string to a *domain.ID (nil when NULL/invalid).
func parseIDPtr(s *string) *domain.ID {
	if s == nil || *s == "" {
		return nil
	}
	id, err := domain.ParseID(*s)
	if err != nil {
		return nil
	}
	return &id
}

// stampAgencyBucket sets the agency sub-account bucket (M2) on an agency leg;
// it is a no-op for non-agency legs, which never carry a bucket. The bucket
// mirrors the kind the leg already resolves to, so stamping it is
// behaviour-neutral until the rows are collapsed (M2.6).
func stampAgencyBucket(entry *financialDomain.LedgerEntry, bucket financialDomain.AgencyBucket) {
	if entry.AccountType != financialDomain.AccountTypeAgency {
		return
	}
	b := bucket
	entry.AgencyBucket = &b
}

// resolveDepositApplicationAccounts stamps renter / owner / agency account IDs on
// the deposit-application entries (Increment 2). Mirrors
// resolveRentCollectionAccounts: renter and owner come from Metadata
// (the settlement service knows both and writes owner_account_id as the owner
// ACCOUNT id, like the rent-collection import), agency is one-per-tenant
// (GetByTenantID). Only the legs actually present are required — a refund-only
// posting (A==0) has no renter/owner leg, so only the agency account must
// resolve. Returns true only when every present leg resolves to a real id;
// otherwise false (a safe no-op: entries commit with placeholder ids, no balance
// update) so an un-resolvable shape never errors.
//
// Returning true makes the projector the authority for the renter/owner/agency
// balances of this category: computeAndApplyBalancesOnTx applies renter payment
// −A, owner +net, and the bucketed agency deltas. The settlement service writes
// the renter account row to the SAME absolute AR−A (plus the settlement status
// transition), so there is no double-apply.
func (p *LedgerProjector) resolveDepositApplicationAccounts(ctx context.Context, t financialDomain.TransactionCreatedEvent, entries []*financialDomain.LedgerEntry) bool {
	if t.Metadata == nil {
		return false
	}
	var needRenter, needOwner, needAgency bool
	for _, e := range entries {
		switch e.AccountType {
		case financialDomain.AccountTypeRenter:
			needRenter = true
		case financialDomain.AccountTypeOwner:
			needOwner = true
		case financialDomain.AccountTypeAgency:
			needAgency = true
		}
	}

	var renterID, ownerID, agencyID domain.ID
	if needRenter {
		s, _ := t.Metadata["renter_account_id"].(string)
		id, err := domain.ParseID(s)
		if err != nil {
			p.logger.Warn("LedgerProjector: invalid/missing renter_account_id for deposit/credit application",
				domain.Field{Key: "value", Value: s})
			return false
		}
		renterID = id
	}
	if needOwner {
		s, _ := t.Metadata["owner_account_id"].(string)
		id, err := domain.ParseID(s)
		if err != nil {
			p.logger.Warn("LedgerProjector: invalid/missing owner_account_id for deposit/credit application",
				domain.Field{Key: "value", Value: s})
			return false
		}
		ownerID = id
	}
	if needAgency {
		agency, err := p.agencyAccountRepo.GetByTenantID(ctx, t.TenantID)
		if err != nil {
			p.logger.Warn("LedgerProjector: failed to resolve agency account for deposit/credit application",
				domain.Field{Key: "tenant_id", Value: t.TenantID.String()},
				domain.Field{Key: "error", Value: err.Error()})
			return false
		}
		agencyID = agency.GetID()
	}

	for _, entry := range entries {
		switch entry.AccountType {
		case financialDomain.AccountTypeRenter:
			entry.AccountID = renterID
		case financialDomain.AccountTypeOwner:
			entry.AccountID = ownerID
		case financialDomain.AccountTypeAgency:
			entry.AccountID = agencyID
			// Bucket already stamped in the derive (deposit_liability / commission /
			// cash); keep it.
		}
	}
	return true
}

// resolveRentCollectionAccounts stamps renter / owner / agency account IDs on
// the rent_collection entries. Renter and owner come from Metadata (the
// import knows both at the time of writing). Agency is one-per-tenant, so
// the projector looks it up directly.
func (p *LedgerProjector) resolveRentCollectionAccounts(ctx context.Context, t financialDomain.TransactionCreatedEvent, entries []*financialDomain.LedgerEntry) bool {
	if t.Metadata == nil {
		return false
	}
	renterIDStr, _ := t.Metadata["renter_account_id"].(string)
	ownerIDStr, _ := t.Metadata["owner_account_id"].(string)
	if renterIDStr == "" || ownerIDStr == "" {
		return false
	}
	renterID, err := domain.ParseID(renterIDStr)
	if err != nil {
		p.logger.Warn("LedgerProjector: invalid renter_account_id in metadata",
			domain.Field{Key: "value", Value: renterIDStr},
			domain.Field{Key: "error", Value: err.Error()})
		return false
	}
	ownerID, err := domain.ParseID(ownerIDStr)
	if err != nil {
		p.logger.Warn("LedgerProjector: invalid owner_account_id in metadata",
			domain.Field{Key: "value", Value: ownerIDStr},
			domain.Field{Key: "error", Value: err.Error()})
		return false
	}
	agency, err := p.agencyAccountRepo.GetByTenantID(ctx, t.TenantID)
	if err != nil {
		p.logger.Warn("LedgerProjector: failed to resolve agency account for tenant",
			domain.Field{Key: "tenant_id", Value: t.TenantID.String()},
			domain.Field{Key: "error", Value: err.Error()})
		return false
	}
	agencyID := agency.GetID()

	for _, entry := range entries {
		switch entry.AccountType {
		case financialDomain.AccountTypeRenter:
			entry.AccountID = renterID
		case financialDomain.AccountTypeOwner:
			entry.AccountID = ownerID
		case financialDomain.AccountTypeAgency:
			entry.AccountID = agencyID
			// M2: rent commission posts to the commission bucket of the single
			// agency account. Behaviour-neutral — mirrors the kind this leg
			// already resolves to (commission_revenue via GetByTenantID).
			stampAgencyBucket(entry, financialDomain.AgencyBucketCommission)
		}
	}
	return true
}

// balanceDelta returns the signed amount (in minor units of the entry's
// currency) that this entry contributes to its account's balance.
//
// Two paths:
//  1. Signed-amount entries (e.g. legacy-parity renter payment leg stored
//     as Amount.Negate()). The sign already encodes direction — just return
//     the value as-is. Detect via amt < 0.
//  2. Unsigned-amount entries (typical case). Derive the sign from
//     (account_type, entry_type) using the legacy convention:
//     - Renter (what renter owes agency):
//     charge / debit            → balance up
//     payment / credit / refund → balance down
//     - Owner (what agency owes owner):
//     credit                    → balance up
//     debit / payment           → balance down
//     - Agency (agency's own funds):
//     credit                    → balance up
//     debit                     → balance down
//     - Vendor (positive = agency owes vendor):
//     credit                    → balance up
//     debit / payment           → balance down
func balanceDelta(entry *financialDomain.LedgerEntry) int64 {
	amt := entry.Amount.Amount
	// Path 1: derive method already encoded direction in the sign.
	if amt < 0 {
		return amt
	}
	// Path 2: positive amount, sign is encoded in (account_type, entry_type).
	switch entry.AccountType {
	case financialDomain.AccountTypeRenter:
		switch entry.EntryType {
		case financialDomain.LedgerEntryTypeCharge, financialDomain.LedgerEntryTypeDebit:
			return +amt
		default: // payment, credit, refund — all reduce what the renter owes
			return -amt
		}
	case financialDomain.AccountTypeOwner:
		switch entry.EntryType {
		case financialDomain.LedgerEntryTypeCredit:
			return +amt
		default: // debit, payment — payout reduces what we owe the owner
			return -amt
		}
	case financialDomain.AccountTypeAgency:
		switch entry.EntryType {
		case financialDomain.LedgerEntryTypeCredit:
			return +amt
		default:
			return -amt
		}
	case financialDomain.AccountTypeVendor:
		// Vendor (positive = agency owes vendor): a liability accrual credits the
		// vendor (balance up); paying the vendor debits it (balance down).
		switch entry.EntryType {
		case financialDomain.LedgerEntryTypeCredit:
			return +amt
		default: // debit, payment
			return -amt
		}
	default:
		return 0
	}
}

// accountKey scopes a balance computation to one specific account row.
type accountKey struct {
	accountType financialDomain.AccountType
	accountID   string
}

// ---------------------------------------------------------------------------
// Derivation dispatch
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// Implemented categories (P3 scope: 4 categories required by P4.1-P4.7)
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// P4 Wave 3 — previously-stubbed categories, now fully implemented
// ---------------------------------------------------------------------------

// accountTypeFromString converts a free-form account name string (as stored in
// DebitAccount / CreditAccount by writers) into the canonical AccountType constant.
// Unknown values fall back to AccountTypeAgency so entries are never orphaned.
func accountTypeFromString(s string) financialDomain.AccountType {
	switch strings.ToLower(s) {
	case "renter", "renter_account":
		return financialDomain.AccountTypeRenter
	case "owner", "owner_account":
		return financialDomain.AccountTypeOwner
	case "vendor", "vendor_account":
		return financialDomain.AccountTypeVendor
	default:
		// agency_cash, agency_commission_revenue, or any unrecognised value
		return financialDomain.AccountTypeAgency
	}
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// ledgerSourceIdempotencyGuarded lists the source_type values covered by the
// partial unique index uq_ledger_entries_tenant_source_idempotent (IF-14,
// migration 20260809031929) on (tenant_id, source_type, source_id). Because that
// index omits leg_index, the multi-leg projector must NOT stamp these source
// types onto derived entries (the legs would collide). They are written WITH
// source by their dedicated single-source direct writers instead.
var ledgerSourceIdempotencyGuarded = map[string]bool{
	"invoice":               true,
	"payment_allocation":    true,
	"owner_rent_collection": true,
	"agency_commission":     true,
}

// newEntry is a convenience factory that stamps TransactionID and LegIndex.
func (p *LedgerProjector) newEntry(
	t financialDomain.TransactionCreatedEvent,
	legIdx int16,
	accountType financialDomain.AccountType,
	entryType financialDomain.LedgerEntryType,
	category string,
	description string,
	amount domain.Money,
	balance domain.Money,
	occurredAt time.Time,
) *financialDomain.LedgerEntry {
	// Use a zero account ID placeholder — in P4 sub-phases the caller will
	// resolve the real account ID before handing off to ProjectInline.
	// For the async handler path, the account ID is derived from the event's
	// account hints (DebitAccount/CreditAccount) when available.
	// For now we use a synthetic "group" ID = TransactionID so entries at least
	// share a consistent grouping key even before real account IDs are resolved.
	accountID := t.TransactionID // placeholder — P4 sub-phases will override

	entry, err := financialDomain.NewLedgerEntry(
		accountID,
		accountType,
		entryType,
		category,
		description,
		amount,
		balance,
		t.TransactionID, // TransactionID groups this projection set
		t.TenantID,
		t.CreatedBy,
		occurredAt,
	)
	if err != nil {
		// NewLedgerEntry only errors on empty required fields — if that happens
		// there is a programming error; panic with a clear message.
		panic(fmt.Sprintf("LedgerProjector.newEntry programming error: %v", err))
	}

	entry.WithLegIndex(legIdx)

	// Stamp source_type/source_id from the originating transaction so derived
	// ledger_entries carry their provenance (fixes the orphan-source_id invariant
	// WARN — see docs/proposals/architecture/ledger/orphan-source-id-remediation.md).
	// The event already carries these (buildPayloadFromTransaction copies them);
	// previously newEntry dropped them, orphaning every projected row.
	//
	// EXCEPTION: skip the source types guarded by the IF-14 partial unique index
	// uq_ledger_entries_tenant_source_idempotent (migration 20260809031929), which
	// is UNIQUE on (tenant_id, source_type, source_id) WITHOUT leg_index. A single
	// transaction projects multiple legs that share one source, so stamping these
	// would make the 2nd+ leg collide and fail to post. These four types are the
	// idempotency-guarded ones written WITH source by their dedicated direct writers
	// (legacy PostChargeToRenter/PostPaymentToRenter and PostRentCollectionSplit),
	// not by this multi-leg projector — the observed orphans are exclusively the
	// unguarded types (expense_accrual/rent_payment/sales_commission). Lifting this
	// exception requires making that index leg-aware first (out of scope — the
	// remediation proposal §"Out of scope").
	if t.SourceType != "" && t.SourceID != nil && !t.SourceID.IsEmpty() &&
		!ledgerSourceIdempotencyGuarded[t.SourceType] {
		entry.WithSource(t.SourceType, *t.SourceID)
	}

	if t.PropertyID != nil && !t.PropertyID.IsEmpty() {
		entry.WithProperty(*t.PropertyID)
	}

	if meta := extractEntryMetadata(t.Metadata); meta != nil {
		entry.WithMetadata(meta)
	}

	return entry
}

// entryMetadataWhitelist names the keys copied from event metadata onto each
// LedgerEntry's metadata column. Keep this list tight — the column is for
// UI-facing context, not internal projector hints (desc_*, *_account_id).
var entryMetadataWhitelist = []string{
	"payment_method",
	"period_start",
	"period_end",
	"amount_due",
	"amount_paid",
	// P8.4.7.1: approval status for owner-borne vendor_payment entries.
	// Populated by enrichOwnerExpenseMetadata when bearer_type=owner.
	"expense_approval_status",
}

// extractEntryMetadata returns a JSON blob containing only the whitelisted
// keys from src, or nil when none are present. Keeps the entry.metadata column
// small and predictable.
func extractEntryMetadata(src map[string]interface{}) domain.JSONRaw {
	if len(src) == 0 {
		return nil
	}
	out := make(map[string]interface{}, len(entryMetadataWhitelist))
	for _, k := range entryMetadataWhitelist {
		if v, ok := src[k]; ok && v != nil && v != "" {
			out[k] = v
		}
	}
	if len(out) == 0 {
		return nil
	}
	b, err := json.Marshal(out)
	if err != nil {
		return nil
	}
	return domain.JSONRaw(b)
}

// enrichOwnerExpenseMetadata fetches the approval state of the linked expense
// (when source_type = "expense_accrual" and bearer_type = "owner") and stamps
// "expense_approval_status" into the provided metadata map so it flows through
// extractEntryMetadata into the ledger entry's metadata column.
//
// Reads the new financial.expenses aggregate. Maps its status enum to the three
// labels the statement assembler (P8 §4.7.1) expects:
//   - "approved"  — status = 'approved'
//   - "rejected"  — status = 'rejected'
//   - "awaiting"  — every other pre-approval state (draft, pending_approval, paid, voided)
//
// The read runs on its OWN tenant-scoped tx (database.RunInTenantTx opens a fresh
// pool.Begin — never the caller's ambient tx), so a Postgres-side failure here
// cannot abort the surrounding write transaction. Bug #502: the previous
// implementation queried the legacy owner.owner_expenses table for a
// `rejection_note` column that only exists on financial.expenses; the 42703
// column-not-found error aborted the projector's tx and the next ledger insert
// failed with "current transaction is aborted, commands ignored". Running on a
// separate connection removes that footgun structurally.
//
// Non-fatal: on any DB error (or when the pilot pool is unwired) the method logs
// a warning and leaves the map unchanged. A missing expense row mirrors the
// legacy no-row behaviour (empty status → "awaiting"). Called only for
// owner-bearer expense_accrual entries (P8 §4.7.1).
func (p *LedgerProjector) enrichOwnerExpenseMetadata(
	ctx context.Context,
	t financialDomain.TransactionCreatedEvent,
	meta map[string]interface{},
) {
	if t.SourceType != "expense_accrual" || t.BearerType != "owner" {
		return
	}
	if t.SourceID == nil || t.SourceID.IsEmpty() {
		return
	}
	if p.pilotPool == nil {
		return
	}

	var status string
	// Isolated, tenant-scoped read (own connection) — see the Bug #502 note above.
	err := database.RunInTenantTx(ctx, p.pilotPool, t.TenantID.String(), database.RoleAppUser,
		func(c context.Context, tx pgx.Tx) error {
			return tx.QueryRow(c,
				`SELECT status FROM financial.expenses WHERE id = $1::uuid AND tenant_id = $2::uuid LIMIT 1`,
				t.SourceID.String(), t.TenantID.String(),
			).Scan(&status)
		})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		p.logger.Warn("P8: failed to look up expense approval status",
			domain.Field{Key: "expense_id", Value: t.SourceID.String()},
			domain.Field{Key: "error", Value: err.Error()},
		)
		return
	}
	// err == pgx.ErrNoRows → status stays "" → default "awaiting" (matches the
	// legacy GORM no-row behaviour).

	switch status {
	case "approved":
		meta["expense_approval_status"] = "approved"
	case "rejected":
		meta["expense_approval_status"] = "rejected"
	default:
		meta["expense_approval_status"] = "awaiting"
	}
}

// buildPayloadFromTransaction creates a TransactionCreatedEvent payload from a
// Transaction struct, mirroring NewTransactionCreatedEvent but without event bus
// emission.  Used by ProjectInline to produce the same payload shape as Handle.
func buildPayloadFromTransaction(tx *financialDomain.Transaction) financialDomain.TransactionCreatedEvent {
	event := financialDomain.TransactionCreatedEvent{
		TransactionID:    tx.ID,
		TenantID:         tx.TenantID,
		Category:         tx.Category,
		Amount:           tx.Amount,
		NetAmount:        tx.NetAmount,
		CommissionAmount: tx.CommissionAmount,
		CommissionRate:   tx.CommissionRate,
		PropertyID:       &tx.PropertyID,
		ContractID:       tx.ContractID,
		InvoiceID:        tx.InvoiceID,
		PaymentID:        tx.PaymentID,
		SourceType:       tx.SourceType,
		SourceID:         tx.SourceID,
		OccurredAt:       tx.TransactionDate,
		Description:      tx.Description,
		Reference:        tx.ExternalReference,
		CreatedBy:        tx.CreatedBy,
		ClientID:         tx.ClientID,
		// Transient hints for manual_adjustment category: propagated from the
		// writer that stamped them on the Transaction before calling ProjectInline.
		DebitAccount:  tx.DebitAccount,
		CreditAccount: tx.CreditAccount,
		// Transient routing hints for vendor_payment / expense_accrual.
		// Set by postExpenseAccrualAltB before ProjectInline is called.
		BearerType: tx.BearerType,
		HasVendor:  tx.HasVendor,
		BearerID:   tx.BearerID,
		VendorID:   tx.VendorID,
	}
	// Parity with NewTransactionCreatedEvent: surface JSONB metadata as a
	// map so derive methods (deriveRentCollection's charge leg) can read
	// upstream hints like "rent_charge_amount".
	if len(tx.Metadata) > 0 {
		var m map[string]interface{}
		if err := json.Unmarshal(tx.Metadata, &m); err == nil {
			event.Metadata = m
		}
	}
	return event
}

// eventOccurredAtOrNow returns the historical date the transaction actually
// happened on (t.OccurredAt — set by NewTransactionCreatedEvent to
// tx.TransactionDate). Falls back to time.Now().UTC() only when the event
// carries the zero time, which should never happen for real transactions but
// guards against malformed test events.
//
// Required by the derive methods so historical ledger entries (e.g. KCRA
// 2024-2026 rent payments imported in 2026) carry their original dates instead
// of the projection's wall-clock time. Without this, every imported entry
// shows up dated "today", breaking sort-by-date views and audit trails.
func eventOccurredAtOrNow(t financialDomain.TransactionCreatedEvent) time.Time {
	if t.OccurredAt.IsZero() {
		return time.Now().UTC()
	}
	return t.OccurredAt
}

// isUniqueConstraintViolation detects the PostgreSQL 23505 unique-violation error
// that arises when a duplicate (transaction_id, leg_index) pair is inserted.
// This is the expected outcome on idempotent re-delivery — it must not propagate.
func isUniqueConstraintViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "23505") ||
		strings.Contains(msg, "uq_ledger_entries_transaction_leg") ||
		strings.Contains(msg, "duplicate key value violates unique constraint")
}

// ptrInt16 dereferences an int16 pointer for logging, returning -1 when nil.
func ptrInt16(p *int16) int16 {
	if p == nil {
		return -1
	}
	return *p
}

// RegisterLedgerProjector wires the LedgerProjector into the event bus.
func RegisterLedgerProjector(
	eventBus domain.EventBus,
	ledgerRepo financialDomain.LedgerRepository,
	inboxStore inbox.Store,
	logger domain.Logger,
) error {
	handler := NewLedgerProjector(ledgerRepo, inboxStore, logger)
	if err := eventBus.Subscribe(handler.GetEventType(), handler); err != nil {
		return fmt.Errorf("failed to subscribe LedgerProjector: %w", err)
	}
	if logger != nil {
		logger.Info("LedgerProjector registered",
			domain.Field{Key: "event_type", Value: handler.GetEventType()},
		)
	}
	return nil
}

// resolveAgencyOnlyAccounts stamps the tenant's agency account on legs that
// only move money between agency buckets (review holds and releases).
func (p *LedgerProjector) resolveAgencyOnlyAccounts(ctx context.Context, t financialDomain.TransactionCreatedEvent, entries []*financialDomain.LedgerEntry) bool {
	agency, err := p.agencyAccountRepo.GetByTenantID(ctx, t.TenantID)
	if err != nil {
		p.logger.Warn("LedgerProjector: failed to resolve agency account for an agency-only transaction",
			domain.Field{Key: "tenant_id", Value: t.TenantID.String()},
			domain.Field{Key: "category", Value: string(t.Category)},
			domain.Field{Key: "error", Value: err.Error()})
		return false
	}
	id := agency.GetID()
	for _, e := range entries {
		if e.AccountType == financialDomain.AccountTypeAgency {
			e.AccountID = id
		}
	}
	return true
}
