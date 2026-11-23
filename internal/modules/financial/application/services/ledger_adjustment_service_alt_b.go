package services

// Wave 5 Alt-B implementation for LedgerAdjustmentService.Post (P4.17).
// Phase B (Bundle 5b-5b-ii): the unit-of-work now runs on pgx
// (database.RunInTenantTx over s.pilotPool) instead of GORM.

import (
	"context"
	"fmt"
	"sort"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"

)

// postAltB is the Alt-B path for LedgerAdjustmentService.Post (P4.17).
//
// Instead of writing ledger entries directly, it:
//  1. Creates a Transaction with category manual_adjustment.
//  2. Stamps DebitAccount = adj.TargetAccountType and CreditAccount = adj.CounterpartyAccountType
//     (or the mirror when target entry type is credit) so the projector can derive the
//     correct account types verbatim.
//  3. Calls ProjectInlineOnTx synchronously within the same pgx transaction.
//  4. Persists the balance updates and marks the adjustment posted — same as the legacy path.
//
// Phase B: the whole unit-of-work runs on pgx (database.RunInTenantTx over
// s.pilotPool) — CreateTransactionOnTx + ProjectInlineOnTx + row-locked account
// balance writes via the pgx writer ports + outbox.SaveEventOnTx. The projector's
// resolveAccountIDs resolves ONLY rent_collection / owner_period_payout, so for
// manual_adjustment ProjectInlineOnTx inserts placeholder-id legs and skips
// balance updates — postAltB is the SOLE balance authority for BOTH the target
// and counterparty accounts.
//
// Lock ordering (KCRA lesson): under GORM the two account updates took no row
// locks, so target-then-counterparty method order was harmless. Under pgx each
// balance write is a SELECT ... FOR UPDATE (GetByIDForUpdateOnTx), so two
// concurrent adjustments touching the same pair in opposite roles would deadlock
// if each locked in method order. postAltB therefore collects {target,
// counterparty} as a 2-element set and locks/updates them in the SAME global
// order the projector's persistAccountBalancesOnTx uses: account_type ascending
// (agency < owner < renter < vendor), then account_id ascending. Balances are
// independent per account, so sorted vs method order yields identical final
// values — this is purely deadlock-safety.
//
// The projector's deriveManualAdjustment requires non-empty DebitAccount and
// CreditAccount; they are stamped on the Transaction (transient gorm:"-" fields)
// before ProjectInlineOnTx is called.
func (s *LedgerAdjustmentService) postAltB(
	ctx context.Context,
	adj *domain.LedgerAdjustment,
	tenantID, actorID sharedDomain.ID,
) (*domain.LedgerAdjustment, error) {
	now := time.Now().UTC()

	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		// Derive the correct DebitAccount/CreditAccount strings for deriveManualAdjustment.
		// The adjustment's EntryType describes the TARGET account's perspective:
		//   - target debit  → target is debited, counterparty is credited
		//   - target credit → target is credited, counterparty is debited
		var debitAccType, creditAccType string
		targetType := string(domain.AccountType(adj.TargetAccountType))
		counterType := string(domain.AccountType(*adj.CounterpartyAccountType))

		if adj.EntryType == domain.LedgerEntryTypeDebit {
			debitAccType = targetType
			creditAccType = counterType
		} else {
			debitAccType = counterType
			creditAccType = targetType
		}

		txReq := CreateTransactionRequest{
			TransactionType: "ledger_adjustment",
			Category:        domain.CategoryManualAdjustment,
			Description:     adj.Description,
			Amount:          adj.Amount,
			ClientID:        actorID,
			ClientName:      actorID.String(),
			AgentID:         actorID,
			AgentName:       actorID.String(),
			PropertyID:      tenantID,
			PropertyTitle:   "ledger_adjustment",
			SourceType:      "ledger_adjustment",
			SourceID:        &adj.ID,
		}

		createdTx, txErr := s.transactionService.CreateTransactionCtx(txCtx, txReq, tenantID, actorID)
		if txErr != nil {
			return fmt.Errorf("failed to create adjustment transaction: %w", txErr)
		}

		// Stamp transient account hints so deriveManualAdjustment can produce the correct shape.
		createdTx.DebitAccount = debitAccType
		createdTx.CreditAccount = creditAccType

		if projErr := s.ledgerProjector.ProjectInlineCtx(txCtx, createdTx); projErr != nil {
			return fmt.Errorf("failed to project adjustment transaction to ledger: %w", projErr)
		}

		// Persist balance updates for the target and counterparty accounts —
		// postAltB is the sole balance authority. Collect the two legs and apply
		// them in the global lock order (account_type asc, then account_id asc) to
		// avoid a deadlock between two concurrent adjustments that touch the same
		// pair in opposite target/counterparty roles.
		counterEntryType := mirrorEntryType(adj.EntryType)
		legs := []adjustmentBalanceLeg{
			{
				accountID:   adj.TargetAccountID,
				accountType: domain.AccountType(adj.TargetAccountType),
				entryType:   adj.EntryType,
			},
			{
				accountID:   *adj.CounterpartyAccountID,
				accountType: domain.AccountType(*adj.CounterpartyAccountType),
				entryType:   counterEntryType,
			},
		}
		sort.Slice(legs, func(i, j int) bool {
			if legs[i].accountType != legs[j].accountType {
				return string(legs[i].accountType) < string(legs[j].accountType)
			}
			return legs[i].accountID.String() < legs[j].accountID.String()
		})
		for _, leg := range legs {
			if applyErr := s.applyAdjustmentDelta(txCtx, leg.accountType, leg.accountID, leg.entryType, adj.Amount, tenantID); applyErr != nil {
				return applyErr
			}
		}

		// Mark the adjustment posted.
		if markErr := adj.MarkPosted(createdTx.ID, actorID); markErr != nil {
			return fmt.Errorf("failed to mark adjustment posted: %w", markErr)
		}
		adj.UpdatedBy = actorID
		adj.UpdatedAt = now

		if updateErr := s.adjWriter.UpdateCtx(txCtx, adj); updateErr != nil {
			return fmt.Errorf("failed to persist posted adjustment: %w", updateErr)
		}

		for _, event := range adj.GetEvents() {
			if saveErr := s.outboxStore.SaveEventCtx(txCtx, event); saveErr != nil {
				return fmt.Errorf("failed to save adjustment event to outbox: %w", saveErr)
			}
		}
		adj.ClearEvents()
		return nil
	})
	if err != nil {
		return nil, err
	}

	s.logger.Info("Ledger adjustment posted (Alt-B)",
		sharedDomain.Field{Key: "adjustment_id", Value: adj.ID},
	)
	return adj, nil
}

// adjustmentBalanceLeg is one account whose balance postAltB must update: the
// target or the counterparty, each carrying the entry type that determines the
// balance delta direction.
type adjustmentBalanceLeg struct {
	accountID   sharedDomain.ID
	accountType domain.AccountType
	entryType   domain.LedgerEntryType
}

// applyAdjustmentDeltaOnTx row-locks one account, applies the SAME balance delta
// the GORM buildEntryForAccount updater would (computeSignedAmountAndBalance:
// credit/charge → Add, debit/payment/refund/write_off → Subtract), and writes it
// back on the caller's pgx tx. The delta is byte-identical to the GORM path:
//   - renter/owner/agency use acc.UpdateBalance(newBalance) (matching
//     buildRenterEntry/buildOwnerEntry/buildAgencyEntry);
//   - vendor sets acc.Balance = newBalance directly and reads by account-id then
//     falls back to vendor-id (matching buildVendorEntry).
//
// Note: buildRenterEntry (the GORM path this replicates) does NOT call
// CheckArrearsStatus, so neither does this path — calling it would diverge from
// parity by emitting spurious arrears status transitions/events on threshold
// crossings.
func (s *LedgerAdjustmentService) applyAdjustmentDelta(
	ctx context.Context,
	accountType domain.AccountType,
	accountID sharedDomain.ID,
	entryType domain.LedgerEntryType,
	amount sharedDomain.Money,
	tenantID sharedDomain.ID,
) error {
	switch accountType {
	case domain.AccountTypeRenter:
		if s.renterAcct == nil {
			return sharedDomain.NewDomainError("pgx_writer_missing", "renter account pgx writer not wired")
		}
		acc, err := s.renterAcct.GetByIDForUpdate(ctx, accountID, tenantID)
		if err != nil {
			return fmt.Errorf("renter account not found: %w", err)
		}
		_, newBalance, err := computeSignedAmountAndBalance(acc.Balance, entryType, amount)
		if err != nil {
			return err
		}
		acc.UpdateBalance(newBalance)
		if err := s.renterAcct.UpdateCtx(ctx, acc); err != nil {
			return fmt.Errorf("failed to update renter account balance: %w", err)
		}
		return nil

	case domain.AccountTypeOwner:
		if s.ownerAcct == nil {
			return sharedDomain.NewDomainError("pgx_writer_missing", "owner account pgx writer not wired")
		}
		acc, err := s.ownerAcct.GetByIDForUpdate(ctx, accountID, tenantID)
		if err != nil {
			return fmt.Errorf("owner account not found: %w", err)
		}
		_, newBalance, err := computeSignedAmountAndBalance(acc.Balance, entryType, amount)
		if err != nil {
			return err
		}
		acc.UpdateBalance(newBalance)
		if err := s.ownerAcct.UpdateCtx(ctx, acc); err != nil {
			return fmt.Errorf("failed to update owner account balance: %w", err)
		}
		return nil

	case domain.AccountTypeAgency:
		if s.agencyAcct == nil {
			return sharedDomain.NewDomainError("pgx_writer_missing", "agency account pgx writer not wired")
		}
		acc, err := s.agencyAcct.GetByIDForUpdate(ctx, accountID, tenantID)
		if err != nil {
			return fmt.Errorf("agency account not found: %w", err)
		}
		_, newBalance, err := computeSignedAmountAndBalance(acc.Balance, entryType, amount)
		if err != nil {
			return err
		}
		acc.UpdateBalance(newBalance)
		if err := s.agencyAcct.UpdateCtx(ctx, acc); err != nil {
			return fmt.Errorf("failed to update agency account balance: %w", err)
		}
		return nil

	case domain.AccountTypeVendor:
		if s.vendorAcct == nil {
			return sharedDomain.NewDomainError("pgx_writer_missing", "vendor account pgx writer not wired")
		}
		// Mirror buildVendorEntry: try account-id first, fall back to vendor-id.
		acc, err := s.vendorAcct.GetByIDForUpdate(ctx, accountID, tenantID)
		if err != nil {
			acc2, err2 := s.vendorAcct.GetByVendorIDForUpdate(ctx, accountID, tenantID)
			if err2 != nil {
				return fmt.Errorf("vendor account not found (by account_id or vendor_id): %w", err)
			}
			acc = acc2
		}
		_, newBalance, err := computeSignedAmountAndBalance(acc.Balance, entryType, amount)
		if err != nil {
			return err
		}
		// buildVendorEntry sets acc.Balance directly (not via UpdateBalance).
		acc.Balance = newBalance
		if err := s.vendorAcct.UpdateCtx(ctx, acc); err != nil {
			return fmt.Errorf("failed to update vendor account balance: %w", err)
		}
		return nil

	default:
		return sharedDomain.NewDomainError(
			"unsupported_account_type",
			fmt.Sprintf("unsupported account type: %s", accountType),
		)
	}
}
