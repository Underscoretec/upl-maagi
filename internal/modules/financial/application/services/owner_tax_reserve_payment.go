package services

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// owner_tax_reserve_payment.go — property tax redesign P0.4a (docs/proposals/owner/tax/
// property-tax-management-redesign.md, "P0.4 design: paying the tax from the reserve"). Takes money out of an
// owner's tax reserve to pay the owner's property tax to the authority.
//
// A payment posts ONE owner leg, in the tax_reserve bucket, of category owner_tax_reserve_payment:
//
//	leg 0 (tax_reserve)   money leaves the reserve to the authority   (stored negative)
//
// The reserve and the owner's balance go down together; the owner's available funds (balance − reserve) do not
// move, because the money left them when it was set aside. The agency's cash leg is NOT posted here: it belongs
// to the disbursement that sends the money (category tax_payment, projected by the ledger projector), so one
// outgoing transfer can pay several owners while each owner leg draws only on that owner's reserve.
//
// No plan version is required: a payment is sourced on the caller's record (the tax payment allocation, P0.4b),
// and is idempotent on a ledger transaction id derived from that source. A payment is capped by what the
// owner's reserve holds (tax_reserve_insufficient, like a release).

// TaxReservePayment is one payment out of an owner's tax reserve.
type TaxReservePayment struct {
	TenantID sharedDomain.ID
	OwnerID  sharedDomain.ID
	PostedBy sharedDomain.ID
	// Amount is a positive amount in the owner account's currency.
	Amount sharedDomain.Money
	// SourceID is the caller's record the payment pays (the tax payment allocation). It sources the leg and
	// derives the ledger transaction id, so paying the same source again posts nothing.
	SourceID   sharedDomain.ID
	PropertyID *sharedDomain.ID
	// Label is the statement wording of the leg; empty gives the default English label.
	Label string
	// Metadata is copied onto the leg (for example disbursement_id, tax_file_id, instalment_id).
	Metadata   map[string]any
	OccurredAt time.Time // zero means now
}

// TaxReservePaymentLabel is the default label of a payment out of the reserve.
const TaxReservePaymentLabel = "Property tax paid from the tax reserve"

// TaxReservePaymentTransactionID is the ledger transaction id of a payment out of an owner's tax reserve, derived
// from the tenant and the caller's source.
func TaxReservePaymentTransactionID(tenantID, sourceID sharedDomain.ID) sharedDomain.ID {
	return sharedDomain.IDFromName(domain.CategoryOwnerTaxReservePayment + ":" + tenantID.String() + ":" + sourceID.String())
}

func (p TaxReservePayment) validate() error {
	switch {
	case p.TenantID.IsEmpty() || p.OwnerID.IsEmpty() || p.PostedBy.IsEmpty():
		return sharedDomain.NewDomainError("invalid_tax_reserve_payment", "tenant, owner and poster are required")
	case p.Amount.Amount <= 0 || p.Amount.Currency == "":
		return sharedDomain.NewDomainError("invalid_amount", "amount must be positive and carry a currency")
	case p.SourceID.IsEmpty():
		return sharedDomain.NewDomainError("invalid_tax_reserve_payment", "the source the payment pays is required")
	}
	return nil
}

// PayFromReserve takes money out of the owner's tax reserve to pay the owner's property tax. It runs in the
// tenant's transaction (joining the caller's when there is one) under the owner account lock, so two payments
// for one owner never overdraw the reserve, and moves the owner account's stored balance with the leg.
func (s *OwnerTaxReserveService) PayFromReserve(ctx context.Context, p TaxReservePayment) (*TaxReservePosting, error) {
	if err := p.validate(); err != nil {
		return nil, err
	}
	occurred := p.OccurredAt
	if occurred.IsZero() {
		occurred = s.now()
	}
	occurred = occurred.UTC()
	txID := TaxReservePaymentTransactionID(p.TenantID, p.SourceID)

	var out *TaxReservePosting
	err := s.tx.WithinTenantTx(ctx, p.TenantID.String(), func(ctx context.Context) error {
		acct, err := s.accounts.GetActiveByOwner(ctx, p.OwnerID, p.TenantID)
		if err != nil {
			return fmt.Errorf("owner account: %w", err)
		}
		if acct.Balance.Currency != "" && acct.Balance.Currency != p.Amount.Currency {
			return sharedDomain.NewDomainError("tax_reserve_currency_mismatch",
				fmt.Sprintf("owner account currency %q does not match amount currency %q", acct.Balance.Currency, p.Amount.Currency))
		}
		if s.locker != nil {
			// Serialize payments for one owner (and read the balance this payment moves).
			locked, err := s.locker.GetByIDForUpdate(ctx, acct.ID, p.TenantID)
			if err != nil {
				return fmt.Errorf("lock owner account: %w", err)
			}
			if locked != nil {
				acct = locked
			}
		}
		reserved, err := s.ledger.SumOwnerTaxReserved(ctx, acct.ID, p.TenantID)
		if err != nil {
			return err
		}
		if prior, err := s.ledger.GetEntriesByTransactionID(ctx, txID, p.TenantID); err != nil {
			return err
		} else if len(prior) > 0 {
			out = &TaxReservePosting{TransactionID: txID, Replayed: true, Reserved: reserved}
			return nil
		}
		if reserved.Amount < p.Amount.Amount {
			return ErrTaxReserveInsufficient
		}
		newBalance := sharedDomain.NewMoneyFromMinorUnits(acct.Balance.Amount-p.Amount.Amount, p.Amount.Currency)
		leg, err := buildTaxReservePaymentLeg(acct.ID, txID, p, newBalance, occurred)
		if err != nil {
			return err
		}
		if err := s.ledger.PostEntriesCtx(ctx, []*domain.LedgerEntry{leg}); err != nil {
			return fmt.Errorf("post tax reserve payment: %w", err)
		}
		// Unlike a set-aside (two legs netting to zero), a payment lowers the owner's balance: the stored balance
		// follows, in the same transaction, under the lock taken above.
		if s.locker != nil {
			acct.UpdateBalance(newBalance)
			if err := s.locker.UpdateCtx(ctx, acct); err != nil {
				return fmt.Errorf("update owner account balance: %w", err)
			}
		}
		out = &TaxReservePosting{
			TransactionID: txID,
			Reserved:      sharedDomain.NewMoneyFromMinorUnits(reserved.Amount-p.Amount.Amount, p.Amount.Currency),
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// buildTaxReservePaymentLeg builds the single owner leg of a payment out of the reserve.
func buildTaxReservePaymentLeg(accountID, txID sharedDomain.ID, p TaxReservePayment, balanceAfter sharedDomain.Money, occurred time.Time) (*domain.LedgerEntry, error) {
	label := strings.TrimSpace(p.Label)
	if label == "" {
		label = TaxReservePaymentLabel
	}
	meta := map[string]any{}
	for k, v := range p.Metadata {
		meta[k] = v
	}
	meta["purpose"] = string(domain.PurposePaidOnOwnerBehalf)
	meta["label"] = label
	raw, err := json.Marshal(meta)
	if err != nil {
		return nil, err
	}
	e, err := domain.NewLedgerEntry(accountID, domain.AccountTypeOwner, domain.LedgerEntryTypePayment,
		domain.CategoryOwnerTaxReservePayment, label,
		sharedDomain.NewMoneyFromMinorUnits(-p.Amount.Amount, p.Amount.Currency), balanceAfter,
		txID, p.TenantID, p.PostedBy, occurred)
	if err != nil {
		return nil, err
	}
	bucket := domain.OwnerBucketTaxReserve
	e.OwnerBucket = &bucket
	e.WithSource(domain.SourceTypeOwnerTaxReservePayment, p.SourceID).WithLegIndex(0).WithMetadata(sharedDomain.JSONRaw(raw))
	if p.PropertyID != nil {
		e.WithProperty(*p.PropertyID)
	}
	return e, nil
}

// LockOwnerReserve locks the owner's account row (in the caller's transaction) and returns the owner's tax reserve,
// read after the lock. A payment to the tax authority checks an owner's part against it at draft creation (P0.4b);
// the lock serialises two drafts for the same owner, and PayFromReserve takes the same lock when the payment is sent.
// An owner without an account holds no reserve.
func (s *OwnerTaxReserveService) LockOwnerReserve(ctx context.Context, tenantID, ownerID sharedDomain.ID) (sharedDomain.Money, error) {
	var out sharedDomain.Money
	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(ctx context.Context) error {
		acct, err := s.accounts.GetActiveByOwner(ctx, ownerID, tenantID)
		if sharedDomain.IsNotFoundError(err) || (err == nil && acct == nil) {
			return nil // no account: no reserve
		}
		if err != nil {
			return err
		}
		if s.locker != nil {
			if _, err := s.locker.GetByIDForUpdate(ctx, acct.ID, tenantID); err != nil {
				return fmt.Errorf("lock owner account: %w", err)
			}
		}
		reserved, err := s.ledger.SumOwnerTaxReserved(ctx, acct.ID, tenantID)
		if err != nil {
			return err
		}
		out = reserved
		return nil
	})
	return out, err
}

// ReservedForOwners reads several owners' tax reserves (an owner without an account holds none).
func (s *OwnerTaxReserveService) ReservedForOwners(ctx context.Context, tenantID sharedDomain.ID, ownerIDs []sharedDomain.ID) (map[sharedDomain.ID]int64, error) {
	out := make(map[sharedDomain.ID]int64, len(ownerIDs))
	for _, id := range ownerIDs {
		acct, err := s.accounts.GetActiveByOwner(ctx, id, tenantID)
		if sharedDomain.IsNotFoundError(err) || (err == nil && acct == nil) {
			continue
		}
		if err != nil {
			return nil, err
		}
		r, err := s.ledger.SumOwnerTaxReserved(ctx, acct.ID, tenantID)
		if err != nil {
			return nil, err
		}
		out[id] = r.Amount
	}
	return out, nil
}
