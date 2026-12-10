package services

import (
	"context"
	"fmt"
	"sort"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// PostExpenseAccrualRequest carries the data needed to post expense accrual entries.
type PostExpenseAccrualRequest struct {
	ExpenseID   sharedDomain.ID          // for SourceID + idempotency
	BearerType  domain.ExpenseBearerType // owner | renter | agency | passthrough
	BearerID    *sharedDomain.ID         // nil for agency bearer
	VendorID    *sharedDomain.ID         // optional; nil for agency-internal expenses
	PropertyID  *sharedDomain.ID         // optional
	Amount      sharedDomain.Money       // total_amount of the expense
	Category    string                   // expense category for the ledger entry label
	Description string                   // human-readable
	OccurredAt  time.Time                // incurred_date
}

// PostExpensePaymentRequest carries the data needed to record the cash-out event.
type PostExpensePaymentRequest struct {
	ExpenseID            sharedDomain.ID // for SourceID + idempotency
	AccrualTransactionID sharedDomain.ID // from the prior PostExpenseAccrual
	BearerType           domain.ExpenseBearerType
	VendorID             *sharedDomain.ID
	Amount               sharedDomain.Money
	Description          string
	OccurredAt           time.Time // the paid_at timestamp
}

// PostExpenseVoidRequest carries the data needed to reverse an expense transaction.
type PostExpenseVoidRequest struct {
	ExpenseID            sharedDomain.ID  // for SourceID + idempotency
	AccrualTransactionID sharedDomain.ID  // original accrual
	PaymentTransactionID *sharedDomain.ID // nil if never paid
	Reason               string           // recorded as the void entry's description
	OccurredAt           time.Time
}

// ExpenseLedgerResult is returned by all three expense posting methods.
type ExpenseLedgerResult struct {
	TransactionID sharedDomain.ID
	Entries       []*domain.LedgerEntry
}

// PostExpenseAccrual posts a balanced ledger transaction recognising an approved expense.
//
// Routes through the Alt-B pgx pipeline (postExpenseAccrualAltB); fails loud if the
// pipeline is not wired.
func (s *LedgerService) PostExpenseAccrual(
	ctx context.Context,
	req PostExpenseAccrualRequest,
	tenantID, postedBy sharedDomain.ID,
) (*ExpenseLedgerResult, error) {
	if s.transactionService == nil || s.ledgerProjector == nil {
		return nil, sharedDomain.NewDomainError("ledger_pipeline_unwired",
			"Alt-B ledger pipeline is not wired (transaction service or projector is nil)")
	}
	return s.postExpenseAccrualAltB(ctx, req, tenantID, postedBy)
}

// PostExpensePayment posts the cash-out balanced transaction when an approved expense is paid.
//
// Routes through the Alt-B pgx pipeline (postExpensePaymentAltB); fails loud if the
// pipeline is not wired.
func (s *LedgerService) PostExpensePayment(
	ctx context.Context,
	req PostExpensePaymentRequest,
	tenantID, postedBy sharedDomain.ID,
) (*ExpenseLedgerResult, error) {
	if s.transactionService == nil || s.ledgerProjector == nil {
		return nil, sharedDomain.NewDomainError("ledger_pipeline_unwired",
			"Alt-B ledger pipeline is not wired (transaction service or projector is nil)")
	}
	return s.postExpensePaymentAltB(ctx, req, tenantID, postedBy)
}

// postExpensePaymentLegacy is the original PostExpensePayment body.
//
// Represents the "vendor payable cleared, agency cash reduces" moment:
//   - Leg A: VendorAccount debit → amount.Negate() (payable decreases)
//   - Leg B: AgencyAccount debit → amount (positive so SUM = -X + X = 0)
//
// When VendorID is nil, only a single-leg agency payment is posted.
//
// Idempotency: returns "expense_payment_already_posted" if already recorded.
func (s *LedgerService) postExpensePaymentLegacy(
	ctx context.Context,
	req PostExpensePaymentRequest,
	tenantID, postedBy sharedDomain.ID,
) (*ExpenseLedgerResult, error) {
	s.logger.Info("Posting expense payment",
		sharedDomain.Field{Key: "expense_id", Value: req.ExpenseID},
		sharedDomain.Field{Key: "amount", Value: req.Amount},
	)

	// Idempotency check before any state mutation.
	exists, err := s.ledgerRepo.ExistsBySource(ctx, "expense_payment", req.ExpenseID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to check expense payment idempotency: %w", err)
	}
	if exists {
		return nil, sharedDomain.NewDomainError(
			"expense_payment_already_posted",
			"This expense payment has already been posted to the ledger",
		)
	}

	var result ExpenseLedgerResult

	err = s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		txID := sharedDomain.NewID()
		result.TransactionID = txID

		agencyAcc, err := s.agencyAcctPgx.GetOrCreateCtx(txCtx, tenantID, postedBy, req.Amount.Currency)
		if err != nil {
			return fmt.Errorf("failed to get agency account for expense payment: %w", err)
		}
		if agencyAcc.IsClosed() {
			return sharedDomain.NewDomainError("agency_account_closed", "Cannot post to a closed agency account")
		}

		// Agency cash outflow: balance decreases.
		agencyNewBalance, err := agencyAcc.Balance.Subtract(req.Amount)
		if err != nil {
			return fmt.Errorf("failed to calculate agency new balance: %w", err)
		}

		var entries []*domain.LedgerEntry

		if req.VendorID != nil {
			// Leg A — vendor debit: payable cleared (negative amount).
			vendorAcc, err := s.vendorAccountRepo.GetByVendorID(txCtx, *req.VendorID, tenantID)
			if err != nil {
				return fmt.Errorf("failed to get vendor account for payment: %w", err)
			}
			if err := vendorAcc.Debit(req.Amount); err != nil {
				return fmt.Errorf("failed to debit vendor account: %w", err)
			}

			vendorEntry, err := domain.NewLedgerEntry(
				vendorAcc.GetID(),
				domain.AccountTypeVendor,
				domain.LedgerEntryTypeDebit,
				"expense_payment",
				req.Description,
				req.Amount.Negate(), // negative: vendor payable decreases
				vendorAcc.Balance,
				txID, tenantID, postedBy, req.OccurredAt,
			)
			if err != nil {
				return fmt.Errorf("failed to create vendor debit entry: %w", err)
			}
			vendorEntry.WithSource("expense_payment", req.ExpenseID)
			vendorEntry.WithCounterparty(agencyAcc.GetID(), domain.AccountTypeAgency)

			// Leg B — agency payment: cash outflow (positive so SUM = -X + X = 0).
			agencyEntry, err := domain.NewLedgerEntry(
				agencyAcc.GetID(),
				domain.AccountTypeAgency,
				domain.LedgerEntryTypePayment,
				"expense_payment",
				req.Description,
				req.Amount, // positive counterpart so SUM across legs = 0
				agencyNewBalance,
				txID, tenantID, postedBy, req.OccurredAt,
			)
			if err != nil {
				return fmt.Errorf("failed to create agency payment entry: %w", err)
			}
			agencyEntry.WithSource("expense_payment", req.ExpenseID)
			agencyEntry.WithCounterparty(vendorAcc.GetID(), domain.AccountTypeVendor)

			entries = []*domain.LedgerEntry{vendorEntry, agencyEntry}

			if err := s.ledgerPgx.PostEntriesCtx(txCtx, entries); err != nil {
				return fmt.Errorf("failed to post vendor/agency payment entries: %w", err)
			}
			if err := s.vendorAcctPgx.UpdateCtx(txCtx, vendorAcc); err != nil {
				return fmt.Errorf("failed to update vendor account: %w", err)
			}
			agencyAcc.UpdateBalance(agencyNewBalance)
			if err := s.agencyAcctPgx.UpdateCtx(txCtx, agencyAcc); err != nil {
				return fmt.Errorf("failed to update agency account: %w", err)
			}
			for _, event := range vendorAcc.GetEvents() {
				if err := s.outboxStore.SaveEventCtx(txCtx, event); err != nil {
					return fmt.Errorf("failed to save vendor event: %w", err)
				}
			}
			for _, event := range agencyAcc.GetEvents() {
				if err := s.outboxStore.SaveEventCtx(txCtx, event); err != nil {
					return fmt.Errorf("failed to save agency event: %w", err)
				}
			}
		} else {
			// No tracked vendor — single-leg agency cash outflow.
			agencyEntry, err := domain.NewLedgerEntry(
				agencyAcc.GetID(),
				domain.AccountTypeAgency,
				domain.LedgerEntryTypePayment,
				"expense_payment",
				req.Description,
				req.Amount.Negate(), // negative: cash leaves agency
				agencyNewBalance,
				txID, tenantID, postedBy, req.OccurredAt,
			)
			if err != nil {
				return fmt.Errorf("failed to create single-leg agency payment entry: %w", err)
			}
			agencyEntry.WithSource("expense_payment", req.ExpenseID)
			// Trust cash leaves here, as it does on the vendor path's agency leg.
			cashBucket := domain.AgencyBucketCash
			agencyEntry.AgencyBucket = &cashBucket

			entries = []*domain.LedgerEntry{agencyEntry}

			if err := s.ledgerPgx.PostEntriesCtx(txCtx, entries); err != nil {
				return fmt.Errorf("failed to post single-leg agency payment entry: %w", err)
			}
			agencyAcc.UpdateBalance(agencyNewBalance)
			if err := s.agencyAcctPgx.UpdateCtx(txCtx, agencyAcc); err != nil {
				return fmt.Errorf("failed to update agency account: %w", err)
			}
			for _, event := range agencyAcc.GetEvents() {
				if err := s.outboxStore.SaveEventCtx(txCtx, event); err != nil {
					return fmt.Errorf("failed to save agency event: %w", err)
				}
			}
		}

		result.Entries = entries
		return nil
	})

	if err != nil {
		return nil, err
	}

	s.logger.Info("Expense payment posted",
		sharedDomain.Field{Key: "transaction_id", Value: result.TransactionID},
	)

	return &result, nil
}

// PostExpenseVoid reverses an expense by posting mirror entries for the original
// accrual (and payment if present) with all amounts negated and entry types flipped.
//
// Runs postExpenseVoidLegacy, which is itself on the pgx pipeline (Phase B).
func (s *LedgerService) PostExpenseVoid(
	ctx context.Context,
	req PostExpenseVoidRequest,
	tenantID, postedBy sharedDomain.ID,
) (*ExpenseLedgerResult, error) {
	return s.postExpenseVoidLegacy(ctx, req, tenantID, postedBy)
}

// postExpenseVoidLegacy is the PostExpenseVoid body — flipped to pgx in Phase B
// (Bundle 5b-5b-iii). It was the LAST live GORM write in the financial module.
//
// This is append-only: existing entries are never deleted or modified.
//
// Idempotency: returns "expense_void_already_posted" if already recorded.
//
// Phase B: the whole unit-of-work runs on pilotPool via database.RunInTenantTx
// (pgx) instead of GORM. The pre-existing accrual (+ payment) legs are read
// on-tx via ledgerPgx.GetEntriesByTransactionIDOnTx (they were committed by an
// earlier request, so the read observes the same rows the GORM tx-read did); the
// mirror legs are batch-inserted with ledgerPgx.PostEntriesOnTx; and each
// affected account's balance is reversed on the caller's tx via the account pgx
// writer ports (GetByIDForUpdateOnTx + UpdateOnTx). Byte-parity with the GORM
// body is preserved exactly: same mirror legs (mirrorEntriesForVoid's
// amount/sign/type/source/counterparty logic is untouched) and the same final
// account balances / arrears state.
//
// DEADLOCK SAFETY (multi-account): a void reverses several legs touching several
// accounts. Under GORM the per-account Update took no row lock, so entry-order
// application was harmless. Under pgx each balance write is a SELECT ... FOR
// UPDATE, so two concurrent voids touching the same accounts in opposite entry
// orders would deadlock if each locked in entry order. applyReverseBalancesOnTx
// therefore acquires ALL row locks in the SAME global order the projector +
// adjustment postAltB use — account_type ascending (agency < owner < renter <
// vendor), then account_id ascending — before applying any delta. The
// per-mirror-leg running Balance is still computed in the original entry order
// (an in-memory running total per account), so the stamped balances remain
// byte-identical to the GORM path even when one account is reversed by more than
// one leg (e.g. a vendor touched by both the accrual and the payment).
func (s *LedgerService) postExpenseVoidLegacy(
	ctx context.Context,
	req PostExpenseVoidRequest,
	tenantID, postedBy sharedDomain.ID,
) (*ExpenseLedgerResult, error) {
	s.logger.Info("Posting expense void",
		sharedDomain.Field{Key: "expense_id", Value: req.ExpenseID},
		sharedDomain.Field{Key: "accrual_transaction_id", Value: req.AccrualTransactionID},
	)

	// Idempotency check before any state mutation. Pre-tx read, unchanged by the
	// pgx flip.
	exists, err := s.ledgerRepo.ExistsBySource(ctx, "expense_void", req.ExpenseID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to check expense void idempotency: %w", err)
	}
	if exists {
		return nil, sharedDomain.NewDomainError(
			"expense_void_already_posted",
			"This expense has already been voided in the ledger",
		)
	}

	var result ExpenseLedgerResult

	err = s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		txID := sharedDomain.NewID()
		result.TransactionID = txID

		// Fetch original accrual entries (committed by the accrual posting).
		accrualEntries, err := s.ledgerPgx.GetEntriesByTransactionID(txCtx, req.AccrualTransactionID, tenantID)
		if err != nil {
			return fmt.Errorf("failed to fetch accrual entries for void: %w", err)
		}
		if len(accrualEntries) == 0 {
			return sharedDomain.NewDomainError(
				"accrual_transaction_not_found",
				"No ledger entries found for the specified accrual transaction",
			)
		}

		// Gather all originals to reverse, accrual-first then payment (the same
		// order the GORM body appended them), so both the reversed-balance
		// running totals and the mirror-leg output order are byte-identical.
		originals := make([]*domain.LedgerEntry, 0, len(accrualEntries))
		originals = append(originals, accrualEntries...)

		if req.PaymentTransactionID != nil {
			paymentEntries, err := s.ledgerPgx.GetEntriesByTransactionID(txCtx, *req.PaymentTransactionID, tenantID)
			if err != nil {
				return fmt.Errorf("failed to fetch payment entries for void: %w", err)
			}
			originals = append(originals, paymentEntries...)
		}

		// Reverse the balance on every affected account (row-locked, sorted lock
		// order) and capture the per-original running balance for the mirror legs.
		newBalances, err := s.applyReverseBalances(txCtx, originals, tenantID, postedBy)
		if err != nil {
			return err
		}

		// Build the mirror (negated) legs — leg-building logic is unchanged from
		// the GORM path; only the balances are now precomputed on-tx above.
		allEntriesToPost, err := s.mirrorEntriesForVoid(originals, newBalances, txID, req.ExpenseID, req.Reason, tenantID, postedBy, req.OccurredAt)
		if err != nil {
			return fmt.Errorf("failed to mirror void entries: %w", err)
		}

		if err := s.ledgerPgx.PostEntriesCtx(txCtx, allEntriesToPost); err != nil {
			return fmt.Errorf("failed to post void entries: %w", err)
		}

		result.Entries = allEntriesToPost
		return nil
	})

	if err != nil {
		return nil, err
	}

	s.logger.Info("Expense void posted",
		sharedDomain.Field{Key: "transaction_id", Value: result.TransactionID},
		sharedDomain.Field{Key: "entries", Value: len(result.Entries)},
	)

	return &result, nil
}

// mirrorEntriesForVoid constructs reversed (mirror) ledger entries from originals.
// balances is index-aligned to originals — balances[i] is the running account
// balance after reversing originals[i], precomputed by applyReverseBalancesOnTx.
//
// For each original entry:
//   - amount is negated
//   - entry type is flipped: debit↔credit, charge↔payment (refund for refund/write_off)
//   - a new LedgerEntry is created under the void transactionID
//
// The leg-building logic (amounts/signs/Negate/source/counterparty/property) is
// byte-identical to the pre-pgx-flip path; only the balance application moved to
// the on-tx path (applyReverseBalancesOnTx), so the running balance is passed in
// rather than computed here.
func (s *LedgerService) mirrorEntriesForVoid(
	originals []*domain.LedgerEntry,
	balances []sharedDomain.Money,
	voidTxID sharedDomain.ID,
	expenseID sharedDomain.ID,
	reason string,
	tenantID sharedDomain.ID,
	postedBy sharedDomain.ID,
	occurredAt time.Time,
) ([]*domain.LedgerEntry, error) {
	mirrors := make([]*domain.LedgerEntry, 0, len(originals))

	for i, orig := range originals {
		mirroredAmount := orig.Amount.Negate()
		mirroredEntryType := flipEntryType(orig.EntryType)
		newBalance := balances[i]

		mirror, err := domain.NewLedgerEntry(
			orig.AccountID,
			orig.AccountType,
			mirroredEntryType,
			orig.Category,
			reason,
			mirroredAmount,
			newBalance,
			voidTxID,
			tenantID,
			postedBy,
			occurredAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to create mirror entry: %w", err)
		}
		mirror.WithSource("expense_void", expenseID)
		if orig.CounterpartyAccountID != nil && orig.CounterpartyAccountType != nil {
			mirror.WithCounterparty(*orig.CounterpartyAccountID, *orig.CounterpartyAccountType)
		}
		if orig.PropertyID != nil {
			mirror.WithProperty(*orig.PropertyID)
		}

		mirrors = append(mirrors, mirror)
	}

	return mirrors, nil
}

// voidReverseAccount holds one affected account's locked aggregate for the void
// reversal: an in-memory running balance (seeded from the locked row) plus a
// persist closure that writes the final balance back on the caller's pgx tx.
type voidReverseAccount struct {
	running sharedDomain.Money
	persist func(final sharedDomain.Money) error
}

// applyReverseBalancesOnTx reverses the balance on every account touched by the
// void, on the caller's pgx tx, and returns the per-original running balance
// (index-aligned to originals) for the mirror legs.
//
// It is the pgx, deadlock-safe replacement for the old per-entry
// applyReverseBalance: instead of loading+updating each account in entry order
// (which under FOR-UPDATE locks would deadlock two concurrent voids touching the
// same accounts in opposite orders), it
//  1. row-locks every DISTINCT affected account ONCE, in the global sorted lock
//     order (account_type asc: agency < owner < renter < vendor, then
//     account_id asc) — the same order the projector's persistAccountBalances
//     and LedgerAdjustment postAltB use;
//  2. applies the reversals in the ORIGINAL entry order against an in-memory
//     running balance per account (so a leg's stamped balance is byte-identical
//     to the GORM path, which re-read the same-tx-updated balance each time);
//  3. persists each account's final balance once (renter also re-checks arrears,
//     matching the GORM path; vendor sets Balance directly, matching the GORM
//     path's acc.Balance = newBalance).
//
// The balance math is the void's: newBalance = currentBalance.Add(orig.Amount.
// Negate()) for every account type (undoing the original leg), unchanged from
// the GORM path.
func (s *LedgerService) applyReverseBalances(
	ctx context.Context,
	originals []*domain.LedgerEntry,
	tenantID, postedBy sharedDomain.ID,
) ([]sharedDomain.Money, error) {
	type acctKey struct {
		t  domain.AccountType
		id sharedDomain.ID
	}

	// Collect distinct affected accounts (first-seen order for determinism) and,
	// for agency, the currency its GetOrCreate needs (the void's GORM path used
	// orig.Amount.Currency).
	var keys []acctKey
	seen := make(map[acctKey]bool)
	currency := make(map[acctKey]string)
	for _, o := range originals {
		k := acctKey{t: o.AccountType, id: o.AccountID}
		if !seen[k] {
			seen[k] = true
			keys = append(keys, k)
			currency[k] = o.Amount.Currency
		}
	}

	// Sort into the global lock order: account_type asc, then account_id asc.
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].t != keys[j].t {
			return string(keys[i].t) < string(keys[j].t)
		}
		return keys[i].id.String() < keys[j].id.String()
	})

	// Row-lock every distinct account in sorted order, seeding its running total.
	accounts := make(map[acctKey]*voidReverseAccount, len(keys))
	for _, k := range keys {
		state, err := s.lockVoidAccount(ctx, k.t, k.id, currency[k], tenantID, postedBy)
		if err != nil {
			return nil, err
		}
		accounts[k] = state
	}

	// Apply reversals in original entry order against the in-memory running
	// balances, capturing each leg's post-reversal balance.
	newBalances := make([]sharedDomain.Money, len(originals))
	for i, o := range originals {
		state := accounts[acctKey{t: o.AccountType, id: o.AccountID}]
		nb, err := state.running.Add(o.Amount.Negate())
		if err != nil {
			return nil, fmt.Errorf("failed to compute reverse balance for account %s: %w", o.AccountID, err)
		}
		state.running = nb
		newBalances[i] = nb
	}

	// Persist each account's final balance once (already row-locked in this tx).
	for _, k := range keys {
		state := accounts[k]
		if err := state.persist(state.running); err != nil {
			return nil, err
		}
	}

	return newBalances, nil
}

// lockVoidAccount row-locks one account for the void reversal and returns its
// running-balance seed + a persist closure. The load/persist mirror the old
// per-type applyReverseBalance exactly (owner/renter/agency via UpdateBalance;
// renter re-checks arrears on persist; agency GetOrCreate-then-lock like the GORM
// path; vendor sets Balance directly). A nil writer fails closed.
func (s *LedgerService) lockVoidAccount(
	ctx context.Context,
	accountType domain.AccountType,
	accountID sharedDomain.ID,
	currency string,
	tenantID, postedBy sharedDomain.ID,
) (*voidReverseAccount, error) {
	switch accountType {
	case domain.AccountTypeOwner:
		if s.ownerAcctPgx == nil {
			return nil, sharedDomain.NewDomainError("pgx_writer_missing", "owner account pgx writer not wired")
		}
		acc, err := s.ownerAcctPgx.GetByIDForUpdate(ctx, accountID, tenantID)
		if err != nil {
			return nil, fmt.Errorf("failed to load owner account for void: %w", err)
		}
		return &voidReverseAccount{
			running: acc.Balance,
			persist: func(final sharedDomain.Money) error {
				acc.UpdateBalance(final)
				if err := s.ownerAcctPgx.UpdateCtx(ctx, acc); err != nil {
					return fmt.Errorf("failed to update owner account in void: %w", err)
				}
				return nil
			},
		}, nil

	case domain.AccountTypeRenter:
		if s.renterAcctPgx == nil {
			return nil, sharedDomain.NewDomainError("pgx_writer_missing", "renter account pgx writer not wired")
		}
		acc, err := s.renterAcctPgx.GetByIDForUpdate(ctx, accountID, tenantID)
		if err != nil {
			return nil, fmt.Errorf("failed to load renter account for void: %w", err)
		}
		return &voidReverseAccount{
			running: acc.Balance,
			persist: func(final sharedDomain.Money) error {
				acc.UpdateBalance(final)
				if err := acc.CheckArrearsStatus(); err != nil {
					return fmt.Errorf("failed to check renter arrears in void: %w", err)
				}
				if err := s.renterAcctPgx.UpdateCtx(ctx, acc); err != nil {
					return fmt.Errorf("failed to update renter account in void: %w", err)
				}
				return nil
			},
		}, nil

	case domain.AccountTypeAgency:
		if s.agencyAcctPgx == nil {
			return nil, sharedDomain.NewDomainError("pgx_writer_missing", "agency account pgx writer not wired")
		}
		// GORM parity: the void loads the agency account via GetOrCreate (by
		// tenant + currency), not by the leg's account_id. GetOrCreateOnTx
		// ensures the row exists, then GetByIDForUpdateOnTx takes the FOR UPDATE
		// lock. Agency sorts first in the lock order, so the GetOrCreate insert
		// (should it ever fire) cannot invert the global order.
		ensured, err := s.agencyAcctPgx.GetOrCreateCtx(ctx, tenantID, postedBy, currency)
		if err != nil {
			return nil, fmt.Errorf("failed to load agency account for void: %w", err)
		}
		acc, err := s.agencyAcctPgx.GetByIDForUpdate(ctx, ensured.GetID(), tenantID)
		if err != nil {
			return nil, fmt.Errorf("failed to lock agency account for void: %w", err)
		}
		return &voidReverseAccount{
			running: acc.Balance,
			persist: func(final sharedDomain.Money) error {
				acc.UpdateBalance(final)
				if err := s.agencyAcctPgx.UpdateCtx(ctx, acc); err != nil {
					return fmt.Errorf("failed to update agency account in void: %w", err)
				}
				return nil
			},
		}, nil

	case domain.AccountTypeVendor:
		if s.vendorAcctPgx == nil {
			return nil, sharedDomain.NewDomainError("pgx_writer_missing", "vendor account pgx writer not wired")
		}
		acc, err := s.vendorAcctPgx.GetByIDForUpdate(ctx, accountID, tenantID)
		if err != nil {
			return nil, fmt.Errorf("failed to load vendor account for void: %w", err)
		}
		return &voidReverseAccount{
			running: acc.Balance,
			persist: func(final sharedDomain.Money) error {
				// GORM parity: buildVendorEntry/the void's vendor branch set
				// Balance directly (not via UpdateBalance). The legacy path also
				// called IncrementVersion(), but version is not a persisted column
				// (UpdateVendorAccount's SET omits it), so it is a no-op for the
				// row and dropped here — parity preserved.
				acc.Balance = final
				if err := s.vendorAcctPgx.UpdateCtx(ctx, acc); err != nil {
					return fmt.Errorf("failed to update vendor account in void: %w", err)
				}
				return nil
			},
		}, nil

	default:
		return nil, sharedDomain.NewDomainError(
			"unsupported_account_type_for_void",
			fmt.Sprintf("account type %q is not supported in void reversal", accountType),
		)
	}
}

// flipEntryType returns the logical inverse of an entry type for void reversal.
// debit↔credit, charge↔payment; refund and write_off stay as refund (best approximation).
func flipEntryType(t domain.LedgerEntryType) domain.LedgerEntryType {
	switch t {
	case domain.LedgerEntryTypeDebit:
		return domain.LedgerEntryTypeCredit
	case domain.LedgerEntryTypeCredit:
		return domain.LedgerEntryTypeDebit
	case domain.LedgerEntryTypeCharge:
		return domain.LedgerEntryTypePayment
	case domain.LedgerEntryTypePayment:
		return domain.LedgerEntryTypeCharge
	default:
		// refund, write_off — approximate with refund
		return domain.LedgerEntryTypeRefund
	}
}
