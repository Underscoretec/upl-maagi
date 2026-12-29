package services

import (
	"context"
	"fmt"
	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ─── Payments ─────────────────────────────────────────────────────────────────

// RecordPayment records one payment against a signed disbursement and posts
// its ledger transaction, atomically. A payout can be paid in several
// payments; the disbursement is marked deposited when they add up to its
// amount.
func (s *DisbursementService) RecordPayment(
	ctx context.Context,
	id sharedDomain.ID,
	in domain.PaymentInput,
	tenantID, userID sharedDomain.ID,
) (*domain.Disbursement, *domain.DisbursementPayment, error) {
	if s.paymentRepo == nil {
		return nil, nil, sharedDomain.NewDomainError("disbursement_payments_unavailable",
			"disbursement payments cannot be recorded right now")
	}
	if s.channelValidator == nil {
		return nil, nil, sharedDomain.NewDomainError("channel_validation_unavailable",
			"payment channels cannot be checked right now")
	}
	if !s.channelValidator(ctx, tenantID, in.Channel) {
		return nil, nil, sharedDomain.NewDomainError("invalid_channel",
			"payment channel is not one of the agency's payment methods")
	}

	var (
		result  *domain.Disbursement
		payment *domain.DisbursementPayment
	)
	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		d, err := s.disbursementPgx.GetByIDForUpdate(txCtx, id, tenantID)
		if err != nil {
			return err
		}
		// A vendor payment pays its bills in full, in one go.
		if bills, billsErr := s.openBills(txCtx, tenantID, d.ID); billsErr != nil {
			return billsErr
		} else if len(bills) > 0 {
			return sharedDomain.NewDomainError("disbursement_pays_bills_in_full", "a payment of bills is sent in one go")
		}
		if open, taxErr := s.hasOpenTaxAllocations(txCtx, d, tenantID); taxErr != nil || open {
			if taxErr != nil {
				return taxErr
			}
			return ErrDisbursementPaysTaxInFull
		}
		existing, err := s.paymentRepo.ListByDisbursement(txCtx, d.ID, tenantID)
		if err != nil {
			return err
		}
		p, err := s.recordPaymentInTx(ctx, txCtx, d, in, domain.SumPayments(existing), tenantID, userID)
		if err != nil {
			return err
		}
		if err := s.disbursementPgx.Update(txCtx, d); err != nil {
			return fmt.Errorf("failed to persist disbursement payment state: %w", err)
		}
		if err := s.saveEvents(txCtx, d); err != nil {
			return err
		}
		result, payment = d, p
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	return result, payment, nil
}

// ListPayments returns a disbursement's payments, oldest first.
func (s *DisbursementService) ListPayments(ctx context.Context, id, tenantID sharedDomain.ID) ([]*domain.DisbursementPayment, error) {
	if s.paymentRepo == nil {
		return nil, sharedDomain.NewDomainError("disbursement_payments_unavailable",
			"disbursement payments cannot be read right now")
	}
	return s.paymentRepo.ListByDisbursement(ctx, id, tenantID)
}

// recordPaymentInTx validates the payment against what is still owed, posts its
// ledger transaction (keyed on the payment, so a retry posts once) and stores
// it. The caller persists the disbursement.
func (s *DisbursementService) recordPaymentInTx(
	ctx, txCtx context.Context,
	d *domain.Disbursement,
	in domain.PaymentInput,
	paidSoFar int64,
	tenantID, userID sharedDomain.ID,
) (*domain.DisbursementPayment, error) {
	if err := s.checkPayoutHold(ctx, d, tenantID); err != nil {
		return nil, err
	}
	p, err := d.NewPayment(in, paidSoFar, userID)
	if err != nil {
		return nil, err
	}
	key := fmt.Sprintf("disbursement:%s:%s:payment:%s", tenantID.String(), d.ID.String(), p.ID.String())
	meta := map[string]interface{}{
		"disbursement_payment_id": p.ID.String(),
		"payment_channel":         p.Channel,
		"recipient_type":          string(p.RecipientType),
	}
	if p.ChannelDetail != "" {
		meta["payment_channel_detail"] = p.ChannelDetail
	}
	if p.RecipientName != "" {
		meta["recipient_name"] = p.RecipientName
	}
	txID, err := s.postDisbursementLedger(ctx, txCtx, d, p.Amount, key, meta, tenantID, userID)
	if err != nil {
		return nil, err
	}
	p.TransactionID = txID
	if d.LedgerTransactionID == nil {
		d.LedgerTransactionID = txID
	}
	if err := s.paymentRepo.Create(txCtx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *DisbursementService) hasPayments(ctx context.Context, id, tenantID sharedDomain.ID) (bool, error) {
	if s.paymentRepo == nil {
		return false, nil
	}
	ps, err := s.paymentRepo.ListByDisbursement(ctx, id, tenantID)
	if err != nil {
		return false, err
	}
	return len(ps) > 0, nil
}
