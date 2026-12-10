//go:build integration

package integration_tests

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialSvc "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// A payout can be paid in several payments: each posts its own ledger
// transaction, and the disbursement is deposited when they add up.

func signedOwnerDisbursement(t *testing.T, svc *financialSvc.DisbursementService, amount int64) (*financialDomain.Disbursement, sharedDomain.ID, sharedDomain.ID) {
	t.Helper()
	ctx := context.Background()
	tenantID, ownerID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	d, err := svc.Create(ctx, financialSvc.CreateDisbursementRequest{
		PayeeType: "owner", PayeeID: ownerID,
		Amount: sharedDomain.Money{Amount: amount, Currency: "XOF"},
		Method: "bank_transfer", Notes: "split payout test",
	}, tenantID, actorID)
	require.NoError(t, err)
	t.Cleanup(func() { cleanupDisbursement(t, tenantID, d.ID) })
	d, err = svc.Transition(ctx, d.ID, financialSvc.ActionRequestSignature, financialSvc.TransitionPayload{}, tenantID, actorID)
	require.NoError(t, err)
	return d, tenantID, actorID
}

func payment(amount int64, channel string) financialDomain.PaymentInput {
	return financialDomain.PaymentInput{
		Amount: sharedDomain.Money{Amount: amount, Currency: "XOF"}, Channel: channel,
		PaidAt: time.Now().UTC().Add(-time.Hour), Reference: "REF-" + channel,
	}
}

func errCode(err error) string {
	var de *sharedDomain.DomainError
	if errors.As(err, &de) {
		return string(de.Type)
	}
	return ""
}

func TestDisbursementPayments_SplitAcrossChannels(t *testing.T) {
	ctx := context.Background()
	svc := buildDisbursementService(t)
	d, tenantID, actorID := signedOwnerDisbursement(t, svc, 540000)

	first := payment(300000, "orange_money")
	first.RecipientType = financialDomain.PaymentRecipientThirdParty
	first.RecipientName = "M. TEH Toh"
	d, p1, err := svc.RecordPayment(ctx, d.ID, first, tenantID, actorID)
	require.NoError(t, err)
	assert.Equal(t, financialDomain.DisbursementStatusPendingSignature, d.Status, "partly paid stays open")
	require.NotNil(t, p1.TransactionID)
	assert.Equal(t, int64(1), countTransactionsByDisbursementSource(t, tenantID, d.ID))

	d, p2, err := svc.RecordPayment(ctx, d.ID, payment(240000, "bank_transfer"), tenantID, actorID)
	require.NoError(t, err)
	assert.Equal(t, financialDomain.DisbursementStatusDeposited, d.Status, "fully paid is deposited")
	assert.Equal(t, "REF-bank_transfer", d.DepositReference)
	assert.Equal(t, *p1.TransactionID, *d.LedgerTransactionID, "the disbursement keeps its first transaction")
	assert.NotEqual(t, *p1.TransactionID, *p2.TransactionID)
	assert.Equal(t, int64(2), countTransactionsByDisbursementSource(t, tenantID, d.ID), "one ledger transaction per payment")
	assertTransactionCategory(t, tenantID, d.ID, financialDomain.CategoryOwnerPeriodPayout)

	ps, err := svc.ListPayments(ctx, d.ID, tenantID)
	require.NoError(t, err)
	require.Len(t, ps, 2)
	assert.Equal(t, int64(540000), financialDomain.SumPayments(ps))
	assert.Equal(t, financialDomain.PaymentRecipientThirdParty, ps[0].RecipientType)
	assert.Equal(t, "M. TEH Toh", ps[0].RecipientName)
	assert.Equal(t, financialDomain.PaymentRecipientOwner, ps[1].RecipientType, "defaults to the payee")

	_, _, err = svc.RecordPayment(ctx, d.ID, payment(1, "cash"), tenantID, actorID)
	assert.Equal(t, "disbursement_not_payable", errCode(err), "a deposited payout takes no more payments")
}

func TestDisbursementPayments_Refusals(t *testing.T) {
	ctx := context.Background()
	svc := buildDisbursementService(t)
	d, tenantID, actorID := signedOwnerDisbursement(t, svc, 100000)

	_, _, err := svc.RecordPayment(ctx, d.ID, payment(100001, "cash"), tenantID, actorID)
	assert.Equal(t, "payment_exceeds_remaining", errCode(err))
	_, _, err = svc.RecordPayment(ctx, d.ID, payment(1000, "carrier_pigeon"), tenantID, actorID)
	assert.Equal(t, "invalid_channel", errCode(err))
	assert.Equal(t, int64(0), countTransactionsByDisbursementSource(t, tenantID, d.ID), "refused payments post nothing")

	_, _, err = svc.RecordPayment(ctx, d.ID, payment(40000, "wave"), tenantID, actorID)
	require.NoError(t, err)
	_, err = svc.Transition(ctx, d.ID, financialSvc.ActionCancel, financialSvc.TransitionPayload{Reason: "changed mind"}, tenantID, actorID)
	assert.Equal(t, "disbursement_has_payments", errCode(err))
	_, err = svc.Transition(ctx, d.ID, financialSvc.ActionFail, financialSvc.TransitionPayload{Reason: "bank rejected"}, tenantID, actorID)
	assert.Equal(t, "disbursement_has_payments", errCode(err))
}

func TestDisbursementPayments_MarkDepositedPaysTheRest(t *testing.T) {
	ctx := context.Background()
	svc := buildDisbursementService(t)
	d, tenantID, actorID := signedOwnerDisbursement(t, svc, 450000)

	_, _, err := svc.RecordPayment(ctx, d.ID, payment(150000, "orange_money"), tenantID, actorID)
	require.NoError(t, err)

	d, err = svc.Transition(ctx, d.ID, financialSvc.ActionMarkDeposited,
		financialSvc.TransitionPayload{DepositReference: "VIR-77"}, tenantID, actorID)
	require.NoError(t, err)
	assert.Equal(t, financialDomain.DisbursementStatusDeposited, d.Status)

	ps, err := svc.ListPayments(ctx, d.ID, tenantID)
	require.NoError(t, err)
	require.Len(t, ps, 2)
	assert.Equal(t, int64(300000), ps[1].Amount.Amount, "mark_deposited pays what is left")
	assert.Equal(t, "bank_transfer", ps[1].Channel, "by the disbursement's method")
	assert.Equal(t, "VIR-77", ps[1].Reference)
	assert.Equal(t, int64(2), countTransactionsByDisbursementSource(t, tenantID, d.ID))
}

func TestDisbursementPayments_MarkDepositedInOneGoRecordsOnePayment(t *testing.T) {
	ctx := context.Background()
	svc := buildDisbursementService(t)
	d, tenantID, actorID := signedOwnerDisbursement(t, svc, 200000)

	d, err := svc.Transition(ctx, d.ID, financialSvc.ActionMarkDeposited,
		financialSvc.TransitionPayload{DepositReference: "VIR-1"}, tenantID, actorID)
	require.NoError(t, err)

	ps, err := svc.ListPayments(ctx, d.ID, tenantID)
	require.NoError(t, err)
	require.Len(t, ps, 1)
	assert.Equal(t, int64(200000), ps[0].Amount.Amount)
	assert.Equal(t, "bank_transfer", ps[0].Channel)
	assert.Equal(t, "VIR-1", ps[0].Reference)
	require.NotNil(t, ps[0].TransactionID)
	assert.Equal(t, *d.LedgerTransactionID, *ps[0].TransactionID, "the payment links the payout's single transaction")
	assert.Equal(t, int64(1), countTransactionsByDisbursementSource(t, tenantID, d.ID))
}
