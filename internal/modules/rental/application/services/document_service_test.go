package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	documentsServices "maagi/internal/modules/documents/application/services"
	documentsDomain "maagi/internal/modules/documents/domain"
	"maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
	i18n "maagi/internal/shared/i18n"
)

// Every lease document goes through the documents module: these tests check
// the request each route sends to it.

type fakeDocumentGenerator struct {
	reqs []documentsServices.GenerateDocumentRequest
	err  error
}

func (f *fakeDocumentGenerator) GenerateDocument(_ context.Context, req documentsServices.GenerateDocumentRequest) (*documentsServices.GenerateDocumentResponse, error) {
	f.reqs = append(f.reqs, req)
	if f.err != nil {
		return nil, f.err
	}
	return &documentsServices.GenerateDocumentResponse{
		Document: &documentsDomain.Document{ID: sharedDomain.NewID(), GeneratedAt: time.Now()},
		PDFPath:  "s3://documents/doc.pdf",
	}, nil
}

type fakeReceiptRenderer struct {
	docID     sharedDomain.ID
	paymentID sharedDomain.ID
	err       error
}

func (f *fakeReceiptRenderer) RenderPaymentReceipt(_ context.Context, _, paymentID sharedDomain.ID) (sharedDomain.ID, error) {
	f.paymentID = paymentID
	return f.docID, f.err
}

type documentFixture struct {
	ctx      context.Context
	tenantID sharedDomain.ID
	lease    *domain.Lease
	renter   *domain.RenterProfile
	leases   *MockLeaseRepository
	renters  *MockRenterProfileRepository
	docs     *fakeDocumentGenerator
	service  *DocumentService
}

func newDocumentFixture(t *testing.T) *documentFixture {
	t.Helper()
	i18n.Init()
	ctx := context.Background()
	tenantID, userID := sharedDomain.NewID(), sharedDomain.NewID()
	renterID := sharedDomain.NewID()
	lease, err := domain.NewLease(ctx, sharedDomain.NewID(), &renterID, tenantID, userID,
		sharedDomain.Money{Amount: 500000, Currency: "XOF"}, sharedDomain.Money{Amount: 1000000, Currency: "XOF"},
		time.Now().AddDate(0, 0, 7), time.Now().AddDate(1, 0, 7),
		&domain.LeaseTerms{PaymentFrequency: domain.PaymentFrequencyMonthly, PaymentDay: 1, MaxOccupants: 2, TerminationNoticeDays: 30},
		nil, nil)
	require.NoError(t, err)
	property, unit := "Résidence Les Palmiers", "A12"
	lease.PropertyName, lease.UnitNumber = &property, &unit
	renter, err := domain.NewRenterProfile(userID, "Awa", "Koné", "awa@example.com", "+2250701020304", tenantID, userID)
	require.NoError(t, err)

	f := &documentFixture{
		ctx: ctx, tenantID: tenantID, lease: lease, renter: renter,
		leases: new(MockLeaseRepository), renters: new(MockRenterProfileRepository), docs: &fakeDocumentGenerator{},
	}
	f.leases.On("GetByIDWithTenant", ctx, lease.ID, tenantID).Return(lease, nil)
	f.leases.On("Update", ctx, mock.AnythingOfType("*domain.Lease")).Return(nil).Maybe()
	f.renters.On("GetByIDWithTenant", ctx, renterID, tenantID).Return(renter, nil)
	logger := new(MockLogger)
	logger.On("Info", mock.Anything, mock.Anything).Maybe()
	logger.On("Error", mock.Anything, mock.Anything).Maybe()
	f.service = NewDocumentService(f.leases, f.renters, f.docs, logger)
	return f
}

func TestDocumentService_GenerateLeaseAgreement(t *testing.T) {
	f := newDocumentFixture(t)

	resp, err := f.service.GenerateLeaseAgreement(f.ctx, f.lease.ID, f.tenantID)

	require.NoError(t, err)
	require.Equal(t, "lease_agreement", resp.DocumentType)
	require.Len(t, f.docs.reqs, 1)
	require.Equal(t, documentsDomain.TypeLease, f.docs.reqs[0].DocumentType)
	require.Equal(t, "lease:"+f.lease.ID.String(), f.docs.reqs[0].RelatedEntity)
	require.Equal(t, "s3://documents/doc.pdf", *f.lease.SignedContractURL, "the lease records its agreement")
}

func TestDocumentService_GenerateTerminationNotice(t *testing.T) {
	f := newDocumentFixture(t)
	date := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)

	resp, err := f.service.GenerateTerminationNotice(f.ctx, f.lease.ID, f.tenantID, "Départ de l'occupant", date)

	require.NoError(t, err)
	require.Equal(t, "termination_notice", resp.DocumentType)
	req := f.docs.reqs[0]
	require.Equal(t, documentsDomain.TypeNotice, req.DocumentType)
	require.True(t, req.NewVersion, "each notice is a new document")
	require.Equal(t, "Awa Koné", req.Data["tenantName"], "real renter, no placeholder")
	require.Equal(t, "Résidence Les Palmiers - A12", req.Data["propertyAddress"])
	require.Equal(t, "Départ de l'occupant", req.Data["reason"])
	require.Equal(t, 30, req.Data["noticeDays"])
	require.Equal(t, date.Format(time.RFC3339), req.Data["terminationDate"])
}

func TestDocumentService_GenerateRenewalOffer(t *testing.T) {
	f := newDocumentFixture(t)
	newEnd := f.lease.EndDate.AddDate(1, 0, 0)

	resp, err := f.service.GenerateRenewalOffer(f.ctx, f.lease.ID, f.tenantID, nil, newEnd)

	require.NoError(t, err)
	require.Equal(t, "renewal_offer", resp.DocumentType)
	req := f.docs.reqs[0]
	require.Equal(t, documentsDomain.TypeLetter, req.DocumentType)
	data := req.Data
	require.Equal(t, "Awa Koné", data["recipient"].(map[string]interface{})["name"])
	require.NotEmpty(t, data["subject"])
	require.Contains(t, data["body"], "500")
}

func TestDocumentService_GenerateRentReceipt(t *testing.T) {
	f := newDocumentFixture(t)
	receipts := &fakeReceiptRenderer{docID: sharedDomain.NewID()}
	f.service.SetPaymentReceiptRenderer(receipts)
	paymentID := sharedDomain.NewID()

	resp, err := f.service.GenerateRentReceipt(f.ctx, paymentID, f.tenantID)

	require.NoError(t, err)
	require.Equal(t, paymentID, receipts.paymentID)
	require.Equal(t, receipts.docID.String(), resp.DocumentID)
	require.Equal(t, "/api/v1/documents/"+receipts.docID.String()+"/download", resp.URL)
	require.Empty(t, f.docs.reqs, "the receipt comes from the financial receipt path")
}

func TestDocumentService_Errors(t *testing.T) {
	t.Run("documents module error", func(t *testing.T) {
		f := newDocumentFixture(t)
		f.docs.err = errors.New("render failed")
		_, err := f.service.GenerateLeaseAgreement(f.ctx, f.lease.ID, f.tenantID)
		require.Error(t, err)
	})

	t.Run("no documents module", func(t *testing.T) {
		f := newDocumentFixture(t)
		svc := NewDocumentService(f.leases, f.renters, (*documentsServices.DocumentGenerationService)(nil), new(MockLogger))
		_, err := svc.GenerateTerminationNotice(f.ctx, f.lease.ID, f.tenantID, "", time.Now())
		require.ErrorIs(t, err, errDocumentsUnavailable)
		_, err = svc.GenerateRentReceipt(f.ctx, sharedDomain.NewID(), f.tenantID)
		require.ErrorIs(t, err, errDocumentsUnavailable)
	})

	t.Run("lease without renter", func(t *testing.T) {
		f := newDocumentFixture(t)
		f.lease.RenterID = nil
		_, err := f.service.GenerateRenewalOffer(f.ctx, f.lease.ID, f.tenantID, nil, time.Now())
		require.Error(t, err)
		require.Empty(t, f.docs.reqs)
	})
}
