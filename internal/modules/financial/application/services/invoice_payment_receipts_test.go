package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

type invoiceByID map[sharedDomain.ID]*domain.Invoice

func (m invoiceByID) FindByID(_ context.Context, _, id sharedDomain.ID) (*domain.Invoice, error) {
	return m[id], nil
}

type recordingReceiptIssuer struct{ issued []sharedDomain.ID }

func (r *recordingReceiptIssuer) IssueForPayment(_ context.Context, paymentID, _ sharedDomain.ID) error {
	r.issued = append(r.issued, paymentID)
	return nil
}

// fakePaymentClearer loads and saves the payments the fake creator recorded.
type fakePaymentClearer struct{ pc *fakePaymentCreator }

func (f fakePaymentClearer) GetByID(_ context.Context, id sharedDomain.ID) (*domain.Payment, error) {
	for _, p := range f.pc.created {
		if p.ID == id {
			return p, nil
		}
	}
	return nil, nil
}
func (fakePaymentClearer) Update(context.Context, *domain.Payment) error { return nil }

// A payment the agency records against an invoice issues its receipt, carries
// the invoice's lease and property (the receipt PDF is rendered from the lease)
// and keeps the "generate the receipt" choice.
func TestRecordInvoicePayment_IssuesTheReceipt(t *testing.T) {
	tenantID, clientID, by := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	inv := issuedInvoice(t, clientID, tenantID, by, 300_000)
	leaseID, propertyID := sharedDomain.NewID(), sharedDomain.NewID()
	inv.LeaseID, inv.PropertyID = &leaseID, &propertyID
	corr := NewPaymentCorrelationService(&fakeOpenInvoiceRepo{open: []*domain.Invoice{inv}}, &fakeAllocRepo{}, &fakeCreditPort{}, inlineTx{})
	pc := &fakePaymentCreator{}
	receipts := &recordingReceiptIssuer{}
	svc := NewInvoicePaymentService(pc, corr, inlineTx{}).WithReceipts(invoiceByID{inv.ID: inv}, receipts)

	res, err := svc.RecordInvoicePayment(context.Background(), RecordInvoicePaymentInput{
		TenantID: tenantID, ClientID: clientID, By: by, Amount: xof(300_000), Method: "cash",
		PaidAt: time.Now().UTC(), InvoiceID: &inv.ID, GenerateReceipt: true,
	})
	require.NoError(t, err)
	require.Len(t, pc.created, 1)
	p := pc.created[0]
	assert.Equal(t, &leaseID, p.ContractID)
	assert.Equal(t, &propertyID, p.PropertyID)
	assert.True(t, p.WantsReceiptDocument())
	assert.Equal(t, []sharedDomain.ID{res.PaymentID}, receipts.issued)
}

// A staged cheque issues its receipt when it clears, not before.
func TestInvoiceSettlement_ChequeIssuesTheReceiptWhenCleared(t *testing.T) {
	tenantID, clientID, by := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	inv := issuedInvoice(t, clientID, tenantID, by, 200_000)
	corr := NewPaymentCorrelationService(&fakeOpenInvoiceRepo{open: []*domain.Invoice{inv}}, &fakeAllocRepo{}, &fakeCreditPort{}, inlineTx{})
	pc := &fakePaymentCreator{}
	receipts := &recordingReceiptIssuer{}
	svc := NewInvoicePaymentService(pc, corr, inlineTx{}).
		WithClearanceGate(fakeClearanceGate{}, fakePaymentClearer{pc: pc}).
		WithReceipts(invoiceByID{inv.ID: inv}, receipts)

	staged, err := svc.RecordInvoicePayment(context.Background(), RecordInvoicePaymentInput{
		TenantID: tenantID, ClientID: clientID, By: by, Amount: xof(200_000), Method: "check",
		ReceiptRef: "CHQ-1", PaidAt: time.Now().UTC(), InvoiceID: &inv.ID, GenerateReceipt: true,
	})
	require.NoError(t, err)
	require.True(t, staged.PendingClearance)
	assert.Empty(t, receipts.issued, "no receipt for a cheque that has not cleared")

	_, err = svc.ClearInvoiceSettlement(context.Background(), staged.PaymentID, tenantID, by, "ref: BNK-1")
	require.NoError(t, err)
	assert.Equal(t, []sharedDomain.ID{staged.PaymentID}, receipts.issued)
}

// Historical payments from the migration importer never issue a receipt here.
func TestRecordInvoicePayment_ImportIssuesNoReceipt(t *testing.T) {
	tenantID, clientID, by := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	inv := issuedInvoice(t, clientID, tenantID, by, 100_000)
	corr := NewPaymentCorrelationService(&fakeOpenInvoiceRepo{open: []*domain.Invoice{inv}}, &fakeAllocRepo{}, &fakeCreditPort{}, inlineTx{})
	receipts := &recordingReceiptIssuer{}
	svc := NewInvoicePaymentService(&fakePaymentCreator{}, corr, inlineTx{}).WithReceipts(invoiceByID{inv.ID: inv}, receipts)

	_, err := svc.RecordInvoicePayment(context.Background(), RecordInvoicePaymentInput{
		TenantID: tenantID, ClientID: clientID, By: by, Amount: xof(100_000), Method: "cash",
		PaidAt: time.Now().UTC(), InvoiceID: &inv.ID, AlreadyCleared: true,
	})
	require.NoError(t, err)
	assert.Empty(t, receipts.issued)
}

// An advance (no invoice) carries the lease it was received for, and with no
// open invoice the whole amount becomes the renter's credit.
func TestRecordInvoicePayment_AdvanceWithoutInvoice(t *testing.T) {
	tenantID, clientID, by := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	credit := &fakeCreditPort{}
	corr := NewPaymentCorrelationService(&fakeOpenInvoiceRepo{}, &fakeAllocRepo{}, credit, inlineTx{})
	pc := &fakePaymentCreator{}
	receipts := &recordingReceiptIssuer{}
	svc := NewInvoicePaymentService(pc, corr, inlineTx{}).WithReceipts(invoiceByID{}, receipts)

	res, err := svc.RecordInvoicePayment(context.Background(), RecordInvoicePaymentInput{
		TenantID: tenantID, ClientID: clientID, By: by, Amount: xof(100_000), Method: "cash",
		PaidAt: time.Now().UTC(), LeaseID: &leaseID, GenerateReceipt: true,
	})
	require.NoError(t, err)
	require.Len(t, pc.created, 1)
	assert.Equal(t, &leaseID, pc.created[0].ContractID)
	assert.Equal(t, 1, credit.calls, "the advance becomes credit")
	assert.Equal(t, []sharedDomain.ID{res.PaymentID}, receipts.issued)
}

// A cheque recorded against an invoice keeps its bank and number on the payment.
func TestRecordInvoicePayment_KeepsChequeDetails(t *testing.T) {
	tenantID, clientID, by := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	inv := issuedInvoice(t, clientID, tenantID, by, 200_000)
	corr := NewPaymentCorrelationService(&fakeOpenInvoiceRepo{open: []*domain.Invoice{inv}}, &fakeAllocRepo{}, &fakeCreditPort{}, inlineTx{})
	pc := &fakePaymentCreator{}
	svc := NewInvoicePaymentService(pc, corr, inlineTx{})

	_, err := svc.RecordInvoicePayment(context.Background(), RecordInvoicePaymentInput{
		TenantID: tenantID, ClientID: clientID, By: by, Amount: xof(200_000), Method: "check",
		PaidAt: time.Now().UTC(), InvoiceID: &inv.ID, ChequeBank: "SGBCI", ChequeNumber: "0073141",
	})
	require.NoError(t, err)
	require.Len(t, pc.created, 1)
	cd := pc.created[0].GetChequeDetails()
	require.NotNil(t, cd)
	assert.Equal(t, "SGBCI", cd.Bank)
	assert.Equal(t, "0073141", cd.Number)
}
