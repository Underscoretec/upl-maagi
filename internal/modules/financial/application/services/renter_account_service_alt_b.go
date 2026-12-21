package services

// Wave 5 Alt-B implementations for RenterAccountService (P4.10 / P4.11).
// These methods are kept in a separate file for clarity; they are methods on
// *RenterAccountService and use all the same dependencies as the legacy path.

import (
	"context"
	"encoding/json"
	"fmt"
	"math"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
	i18n "maagi/internal/shared/i18n"
)

// deductionTypeUnpaidRent mirrors rental domain's DeductionType value
// "unpaid_rent" by its wire string, so this service does not import the rental
// module's domain package (cross-module domain coupling is forbidden — see the
// architecture coupling guard). The settlement event already carries the
// deduction Type as a plain string, so a literal comparison is sufficient.
const deductionTypeUnpaidRent = "unpaid_rent"

// processSettlementAltB is the Alt-B path for ProcessSettlement — the move-out
// deposit application (deposit-application-final-settlement-statement.md §"Generic
// platform model", Increment 2). It APPLIES the held deposit against the renter's
// authoritative outstanding AR (renter_accounts.balance, which already includes
// arrears and any Increment-1 renter-bearer restoration) — it NEVER re-charges.
//
// Let D = req.SecurityDepositHeld, AR = account.Balance (clamped to ≥ 0 for the
// applied amount), A = min(D, AR). It posts ONE CategoryDepositApplication
// transaction whose legs the projector resolves and balances:
//
//	renter payment −A + agency deposit_liability −A        (deposit applied to AR)
//	owner +(R_settled − commission) + agency commission +commission
//	                                                       (arrears portion only)
//	agency deposit_liability −(D−AR) + agency_cash −(D−AR)  (net refund, if D > AR)
//
// Priority is arrears-first: R_settled = min(A, arrears), where arrears is the
// unpaid-rent portion of the statement (req.Deductions of type unpaid_rent). The
// non-arrears part of A (restoration) was already recognised at its own
// accrual/payment (Increment 1), so it gets no owner/commission leg here.
//
// Driver-free (pgx cluster): the unit-of-work runs on the TxManager
// (WithinTenantTx) — CreateTransactionCtx + ProjectInlineCtx + the renter-account
// ctx-only writer port + outbox.SaveEventCtx.
//
// Balance authority: deposit_application is PROJECTOR-authoritative
// (resolveDepositApplicationAccounts returns true), so the projector resolves and
// persists the renter/owner/agency balances. The service still writes the renter
// account ROW to the SAME absolute AR−A (plus the InitiateSettlement→
// CompleteSettlement status transition) — both writes converge on AR−A, so there
// is NO double-apply. (The service computes AR−A from its own pre-projector AR
// snapshot; the projector applies the −A delta off the locked DB row; both land
// on AR−A.)
func (s *RenterAccountService) processSettlementAltB(ctx context.Context, req ProcessSettlementRequest) (*RenterAccountResponse, error) {
	lang := i18n.ResolveLanguage("", s.resolveRenterLang(ctx, req.RenterID, req.TenantID), "")

	var account *domain.RenterAccount

	err := s.tx.WithinTenantTx(ctx, req.TenantID.String(), func(txCtx context.Context) error {
		var inErr error
		account, inErr = s.renterAccountRepo.GetByLeaseID(txCtx, req.LeaseID, req.TenantID)
		if inErr != nil {
			return fmt.Errorf("failed to get renter account for lease %s: %w", req.LeaseID, inErr)
		}
		if account.IsClosed() {
			return sharedDomain.NewDomainError("account_closed", "Cannot process settlement on a closed account")
		}

		settlementDueDate := req.TerminationDate.AddDate(0, 1, 0)
		if initErr := account.InitiateSettlement(settlementDueDate); initErr != nil {
			return fmt.Errorf("failed to initiate settlement: %w", initErr)
		}

		accountID := account.GetID()
		currency := account.Balance.Currency
		if currency == "" {
			currency = req.SecurityDepositHeld.Currency
		}

		// AR = authoritative outstanding. Clamp to ≥ 0 for the applied amount: a
		// standing renter CREDIT (negative balance) means nothing is outstanding to
		// apply the deposit against, so the whole deposit is refunded.
		arMinor := account.Balance.Amount
		effectiveAR := arMinor
		if effectiveAR < 0 {
			effectiveAR = 0
		}
		dMinor := req.SecurityDepositHeld.Amount

		// Per-tenant settlement policy governs the arrears-recognition split and
		// whether commission is taken on recovered arrears (defaults = AGIRE:
		// arrears-first priority, commission on arrears). Fail-open to the default.
		policy := s.resolveSettlementPolicy(txCtx, req.TenantID)

		// A = min(D, AR); refund = D − A; R_settled by the policy's priority.
		appliedMinor := minInt64(dMinor, effectiveAR)
		refundMinor := dMinor - appliedMinor
		arrearsMinor := s.sumUnpaidRentDeductions(req.Deductions)
		settledArrearsMinor := policy.SettledArrears(appliedMinor, arrearsMinor, effectiveAR)

		// Only post when there is a deposit to apply/return. With no deposit there
		// is nothing to move; the renter AR is left untouched (residual).
		if dMinor > 0 {
			// Resolve the owner commission rate + owner account id for the arrears
			// recognition. Fail-open on recognition (never on the balance): if the
			// owner account can't be resolved we post NO owner/commission legs
			// (arrears_settled omitted) — the renter payment + deposit_liability legs
			// still settle the AR.
			var commissionMinor int64
			ownerAccountID := ""
			var ownerBalanceMinor int64
			// Who holds the deposit: an owner-held deposit is returned from the
			// owner's balance, not released from the agency's deposit bucket.
			ownerHeld := s.depositHeldByOwner(txCtx, req)
			if (settledArrearsMinor > 0 || ownerHeld) && s.ownerReader != nil {
				ownerAcct, ownerErr := s.ownerReader.GetByOwnerID(txCtx, account.OwnerID, req.TenantID)
				if ownerErr != nil || ownerAcct == nil {
					if s.logger != nil {
						s.logger.Warn("deposit settlement: owner account unresolved; recognising no owner/commission legs",
							sharedDomain.Field{Key: "owner_id", Value: account.OwnerID.String()},
							sharedDomain.Field{Key: "account_id", Value: accountID.String()})
					}
				} else {
					ownerAccountID = ownerAcct.GetID().String()
					ownerBalanceMinor = ownerAcct.Balance.Amount
					// Commission on recovered arrears is a per-tenant policy (default
					// on = AGIRE). When off, the owner receives the full settled
					// arrears and no commission leg is posted.
					if policy.CommissionOnArrears && settledArrearsMinor > 0 {
						commissionMinor = int64(math.Round(float64(settledArrearsMinor) * ownerAcct.CommissionRate / 100))
						// Authored commission rule (if any) wins over the owner-account
						// rate — brings per-unit/per-lease overrides and fixed amounts
						// online (§14). Fixed and tiered rules are prorated against the
						// lease's monthly rent, so recovered arrears of two months earn
						// two months' fee. The legacy rate path is unchanged when no rule.
						if s.commissionResolver != nil {
							leaseID, propertyID := req.LeaseID, req.PropertyID
							chain := domain.CommissionScopeChain{LeaseID: &leaseID, PropertyID: &propertyID}
							if rule, rerr := s.commissionResolver.Resolve(txCtx, req.TenantID, chain, domain.CommissionKindManagement, req.TerminationDate); rerr != nil {
								if s.logger != nil {
									s.logger.Warn("deposit settlement: commission rule resolve failed; using legacy rate",
										sharedDomain.Field{Key: "lease_id", Value: req.LeaseID.String()},
										sharedDomain.Field{Key: "error", Value: rerr.Error()})
								}
							} else if rule != nil {
								commissionMinor = s.commissionResolver.Commission(txCtx, req.TenantID, rule, &leaseID, settledArrearsMinor)
							}
						}
					}
				}
			}
			// No owner account → no arrears recognition.
			recognisedArrears := settledArrearsMinor
			if ownerAccountID == "" {
				recognisedArrears = 0
				commissionMinor = 0
			}

			meta := map[string]interface{}{
				"renter_account_id": accountID.String(),
				"applied_amount":    appliedMinor,
				"refund_amount":     refundMinor,
			}
			if recognisedArrears > 0 {
				meta["owner_account_id"] = ownerAccountID
				meta["arrears_settled"] = recognisedArrears
			}
			nothingMoves := false
			if ownerHeld {
				if ownerAccountID == "" {
					return sharedDomain.NewDomainError("owner_account_required",
						"the deposit is held by the owner, but the owner's account could not be found")
				}
				// The agency pays the refund from the owner's available funds, if
				// any; the rest is owed to the renter by the owner directly.
				refundPaid := ownerHeldRefundPaid(refundMinor, ownerBalanceMinor, appliedMinor, recognisedArrears-commissionMinor)
				meta["deposit_custody"] = "held_by_owner"
				meta["owner_account_id"] = ownerAccountID
				meta["refund_amount"] = refundPaid
				meta["refund_owed_by_owner"] = refundMinor - refundPaid
				// Nothing owed and no owner funds to refund from: no money moves.
				nothingMoves = appliedMinor == 0 && refundPaid == 0
			}

			if !nothingMoves {
				desc := i18n.T(lang, "SecurityDepositApplied", nil)
				txReq := CreateTransactionRequest{
					TransactionType: "renter_deposit_application",
					Category:        domain.CategoryDepositApplication,
					Description:     desc,
					// Amount = D (the full deposit processed). The applied amount A is
					// carried in metadata so the A==0 full-refund case still posts a
					// valid >0-amount transaction (the transaction service rejects
					// amount ≤ 0). See deriveDepositApplication.
					Amount:        req.SecurityDepositHeld,
					ClientID:      req.RenterID,
					ClientName:    req.RenterID.String(),
					AgentID:       req.CalculatedBy,
					AgentName:     req.CalculatedBy.String(),
					PropertyID:    req.PropertyID,
					PropertyTitle: "renter_settlement",
					SourceType:    "renter_settlement",
					SourceID:      &accountID,
				}
				createdTx, txErr := s.transactionService.CreateTransactionCtx(txCtx, txReq, req.TenantID, req.CalculatedBy)
				if txErr != nil {
					return fmt.Errorf("failed to create deposit application transaction: %w", txErr)
				}
				// CreateTransactionCtx builds a narrow aggregate (no Metadata, and it
				// computes commission only from a rate). Stamp the metadata + the
				// pre-computed commission on the aggregate before projection — the
				// projector reads both from the transaction (buildPayloadFromTransaction).
				metaBytes, marshalErr := json.Marshal(meta)
				if marshalErr != nil {
					return fmt.Errorf("failed to marshal deposit application metadata: %w", marshalErr)
				}
				createdTx.Metadata = sharedDomain.JSONRaw(metaBytes)
				if commissionMinor > 0 {
					createdTx.CommissionAmount = sharedDomain.NewMoneyFromMinorUnits(commissionMinor, currency)
				}
				if projErr := s.ledgerProjector.ProjectInlineCtx(txCtx, createdTx); projErr != nil {
					return fmt.Errorf("failed to project deposit application transaction: %w", projErr)
				}
			}
		}

		// Renter account row: final balance = AR − A (absolute; converges with the
		// projector's −A delta — no double-apply) + the settlement status transition.
		newBalance := sharedDomain.NewMoneyFromMinorUnits(arMinor-appliedMinor, currency)
		account.UpdateBalance(newBalance)
		if completeErr := account.CompleteSettlement(); completeErr != nil {
			return fmt.Errorf("failed to complete settlement: %w", completeErr)
		}
		if updateErr := s.pgxWriter.UpdateCtx(txCtx, account); updateErr != nil {
			return fmt.Errorf("failed to update renter account: %w", updateErr)
		}
		for _, ev := range account.GetEvents() {
			if saveErr := s.outboxStore.SaveEventCtx(txCtx, ev); saveErr != nil {
				return fmt.Errorf("failed to save event to outbox: %w", saveErr)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.logger.Info("Settlement processed (Alt-B) successfully",
		sharedDomain.Field{Key: "account_id", Value: account.GetID()},
		sharedDomain.Field{Key: "final_status", Value: string(account.Status)},
	)
	return &RenterAccountResponse{Account: account}, nil
}

// sumUnpaidRentDeductions returns the minor-units total of the statement's
// unpaid-rent (arrears) deductions — the only kind the deposit application
// recognises for the owner/commission split. Other deduction kinds (restoration:
// utilities/repairs) were recognised at their own accrual/payment (Increment 1)
// and are covered here only by the renter-payment + deposit_liability legs.
func (s *RenterAccountService) sumUnpaidRentDeductions(deductions []SettlementDeductionItem) int64 {
	var total int64
	for _, d := range deductions {
		if d.Type == deductionTypeUnpaidRent {
			total += d.Amount.Amount
		}
	}
	return total
}

// minInt64 returns the smaller of two int64 values.
func minInt64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

// recordRefundAltB is the Alt-B path for RecordRefund (P4.11). Creates a Transaction
// with category renter_refund and projects it within the same transaction.
//
// Driver-free (pgx cluster): the unit-of-work runs on the TxManager
// (WithinTenantTx) instead of GORM — CreateTransactionCtx + ProjectInlineCtx +
// the renter-account ctx-only writer port (row-locked GetByIDForUpdate →
// UpdateCtx) + outbox.SaveEventCtx. renter_refund is not resolved by
// resolveAccountIDs (only rent_collection / owner_period_payout are), so the
// projector inserts placeholder-id legs and skips balance updates — the caller
// here is the SOLE balance authority. The awaiting-refund status precondition,
// the balance math, the zero-balance account close transition, and event order
// are all preserved exactly.
func (s *RenterAccountService) recordRefundAltB(ctx context.Context, accountID, tenantID sharedDomain.ID, amount sharedDomain.Money, refundReference string) (*RenterAccountResponse, error) {
	refundLang := i18n.ResolveLanguage("", s.resolveRenterLangFromAccount(ctx, accountID, tenantID), "")

	var account *domain.RenterAccount

	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		var getErr error
		account, getErr = s.pgxWriter.GetByIDForUpdate(txCtx, accountID, tenantID)
		if getErr != nil {
			return fmt.Errorf("failed to get renter account: %w", getErr)
		}
		if account.Status != domain.RenterAccountStatusAwaitingRefund {
			return sharedDomain.NewDomainError("invalid_status", fmt.Sprintf("Cannot record refund on account with status %s", account.Status))
		}

		desc := i18n.T(refundLang, "SecurityDepositRefund", nil)
		if refundReference != "" {
			desc = fmt.Sprintf("%s (ref: %s)", desc, refundReference)
		}

		txReq := CreateTransactionRequest{
			TransactionType: "renter_refund",
			Category:        domain.CategoryRenterRefund,
			Description:     desc,
			Amount:          amount,
			ClientID:        account.RenterID,
			ClientName:      account.RenterID.String(),
			AgentID:         sharedDomain.ID{},
			AgentName:       "system",
			PropertyID:      account.PropertyID,
			PropertyTitle:   "renter_refund",
			SourceType:      "renter_refund",
			SourceID:        &accountID,
		}
		createdTx, txErr := s.transactionService.CreateTransactionCtx(txCtx, txReq, tenantID, sharedDomain.ID{})
		if txErr != nil {
			return fmt.Errorf("failed to create refund transaction: %w", txErr)
		}
		if projErr := s.ledgerProjector.ProjectInlineCtx(txCtx, createdTx); projErr != nil {
			return fmt.Errorf("failed to project refund transaction: %w", projErr)
		}
		newBalance, balErr := account.Balance.Add(amount)
		if balErr != nil {
			return fmt.Errorf("failed to calculate new balance: %w", balErr)
		}
		account.UpdateBalance(newBalance)
		if account.Balance.IsZero() {
			if closeErr := account.Close(); closeErr != nil {
				return fmt.Errorf("failed to close account: %w", closeErr)
			}
		}
		if updateErr := s.pgxWriter.UpdateCtx(txCtx, account); updateErr != nil {
			return fmt.Errorf("failed to update renter account: %w", updateErr)
		}
		for _, ev := range account.GetEvents() {
			if saveErr := s.outboxStore.SaveEventCtx(txCtx, ev); saveErr != nil {
				return fmt.Errorf("failed to save event to outbox: %w", saveErr)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &RenterAccountResponse{Account: account}, nil
}

// depositHeldByOwner reports whether the lease's deposit is held by the owner.
// Unknown (no reader, read error) is agency-held, as before.
func (s *RenterAccountService) depositHeldByOwner(ctx context.Context, req ProcessSettlementRequest) bool {
	if s.depositCustody == nil {
		return false
	}
	custody, err := s.depositCustody.LeaseDepositCustody(ctx, req.LeaseID, req.TenantID)
	if err != nil {
		if s.logger != nil {
			s.logger.Warn("deposit settlement: could not read deposit custody; treating the deposit as held by the agency",
				sharedDomain.Field{Key: "lease_id", Value: req.LeaseID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()})
		}
		return false
	}
	return custody == "held_by_owner"
}

// ownerHeldRefundPaid is how much of the refund the agency pays the renter for an
// owner-held deposit: the owner's funds available after the settlement (balance
// − deposit applied + net arrears credited), never more than the refund, never
// below zero.
func ownerHeldRefundPaid(refund, ownerBalance, applied, netArrears int64) int64 {
	available := ownerBalance - applied + netArrears
	if available <= 0 || refund <= 0 {
		return 0
	}
	if available < refund {
		return available
	}
	return refund
}
