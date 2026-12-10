package domain

import (
	"testing"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

func signedDisbursement(t *testing.T, amount int64) *Disbursement {
	t.Helper()
	d, err := NewDisbursement(sharedDomain.NewID(), sharedDomain.NewID(), PayeeTypeOwner, sharedDomain.NewID(), nil,
		sharedDomain.Money{Amount: amount, Currency: "XOF"}, DisbursementMethodBankTransfer, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.RequestSignature(sharedDomain.NewID()); err != nil {
		t.Fatal(err)
	}
	return d
}

func TestNewPayment_PartialThenFull(t *testing.T) {
	d := signedDisbursement(t, 540000)
	by := sharedDomain.NewID()

	p1, err := d.NewPayment(PaymentInput{Amount: xof(300000), Channel: " orange_money ", ChannelDetail: "07 08 29 02 75"}, 0, by)
	if err != nil {
		t.Fatal(err)
	}
	if d.Status != DisbursementStatusPendingSignature {
		t.Errorf("partly paid must stay open, got %s", d.Status)
	}
	if p1.Channel != "orange_money" || p1.RecipientType != PaymentRecipientOwner || p1.PaidAt.IsZero() {
		t.Errorf("unexpected payment %+v", p1)
	}

	paidAt := time.Date(2026, 5, 20, 10, 0, 0, 0, time.UTC)
	if _, err := d.NewPayment(PaymentInput{Amount: xof(240000), Channel: "bank_transfer", PaidAt: paidAt, Reference: "VIR-9"}, 300000, by); err != nil {
		t.Fatal(err)
	}
	if d.Status != DisbursementStatusDeposited || d.DepositReference != "VIR-9" || !d.DepositedAt.Equal(paidAt) {
		t.Errorf("the completing payment deposits the payout: %s %q %v", d.Status, d.DepositReference, d.DepositedAt)
	}
}

func TestNewPayment_Refusals(t *testing.T) {
	cases := []struct {
		name      string
		in        PaymentInput
		paidSoFar int64
		code      string
	}{
		{"zero", PaymentInput{Amount: xof(0), Channel: "cash"}, 0, "invalid_payment_amount"},
		{"currency", PaymentInput{Amount: sharedDomain.Money{Amount: 10, Currency: "EUR"}, Channel: "cash"}, 0, "payment_currency_mismatch"},
		{"too much", PaymentInput{Amount: xof(60001), Channel: "cash"}, 40000, "payment_exceeds_remaining"},
		{"no channel", PaymentInput{Amount: xof(10), Channel: "  "}, 0, "payment_channel_required"},
		{"recipient", PaymentInput{Amount: xof(10), Channel: "cash", RecipientType: "notary"}, 0, "invalid_recipient_type"},
	}
	for _, c := range cases {
		d := signedDisbursement(t, 100000)
		_, err := d.NewPayment(c.in, c.paidSoFar, sharedDomain.NewID())
		de, ok := err.(*sharedDomain.DomainError)
		if !ok || string(de.Type) != c.code {
			t.Errorf("%s: got %v, want %s", c.name, err, c.code)
		}
	}

	draft, _ := NewDisbursement(sharedDomain.NewID(), sharedDomain.NewID(), PayeeTypeOwner, sharedDomain.NewID(), nil,
		xof(100), DisbursementMethodCash, nil, nil)
	if _, err := draft.NewPayment(PaymentInput{Amount: xof(100), Channel: "cash"}, 0, sharedDomain.NewID()); err == nil {
		t.Error("an unsigned draft must refuse payments")
	}
}

func TestFullPayment_ImportedPayout(t *testing.T) {
	date := time.Date(2026, 3, 9, 0, 0, 0, 0, time.UTC)
	d, err := NewImportedDisbursement(sharedDomain.NewID(), sharedDomain.NewID(), PayeeTypeOwner, sharedDomain.NewID(), nil,
		xof(640000), DisbursementMethodCash, date)
	if err != nil {
		t.Fatal(err)
	}
	txID := sharedDomain.NewID()
	d.LedgerTransactionID = &txID
	d.Reference = "IMP-1"

	p := d.FullPayment(d.CreatedBy)
	if p.Amount != d.Amount || p.Channel != "cash" || !p.PaidAt.Equal(date) || p.Reference != "IMP-1" || *p.TransactionID != txID {
		t.Errorf("unexpected full payment %+v", p)
	}
}
