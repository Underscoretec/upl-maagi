package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

type stubLeaseInvoicePayments struct {
	rows   []*rentalDomain.RentPayment
	err    error
	called bool
}

func (s *stubLeaseInvoicePayments) PaymentsForLease(_ context.Context, _, _ domain.ID) ([]*rentalDomain.RentPayment, error) {
	s.called = true
	return s.rows, s.err
}

// A lease's payment rows are its invoices, mapped to payment rows.
func TestGetPaymentsByLease_SourcesFromInvoices(t *testing.T) {
	tenantID, userID, leaseID := domain.NewID(), domain.NewID(), domain.NewID()
	row, _ := rentalDomain.NewRentPayment(leaseID, domain.Money{Amount: 500000, Currency: "XOF"}, time.Now(), tenantID, userID)
	stub := &stubLeaseInvoicePayments{rows: []*rentalDomain.RentPayment{row}}
	svc := NewPaymentService(new(MockLeaseRepository)).WithInvoiceLeasePayments(stub)

	result, err := svc.GetPaymentsByLease(context.Background(), leaseID, tenantID)

	require.NoError(t, err)
	assert.Len(t, result.Payments, 1)
	assert.True(t, stub.called)
}

// An invoice read error is returned, never answered with an empty list.
func TestGetPaymentsByLease_ReaderError(t *testing.T) {
	stub := &stubLeaseInvoicePayments{err: errors.New("ledger unavailable")}
	svc := NewPaymentService(new(MockLeaseRepository)).WithInvoiceLeasePayments(stub)

	_, err := svc.GetPaymentsByLease(context.Background(), domain.NewID(), domain.NewID())
	require.Error(t, err)
}

// Without an invoice reader there is nothing to serve.
func TestGetPaymentsByLease_NoReader(t *testing.T) {
	_, err := NewPaymentService(new(MockLeaseRepository)).GetPaymentsByLease(context.Background(), domain.NewID(), domain.NewID())
	require.ErrorIs(t, err, ErrLeasePaymentsUnavailable)
}

func TestAuthorName_UserFirstThenRowName(t *testing.T) {
	user := domain.NewID()
	names := map[domain.ID]string{user: "Admin KCRA"}

	staff := &rentalDomain.RentPayment{RecordedByName: "ignored"}
	staff.CreatedBy = user
	assert.Equal(t, "Admin KCRA", authorName(names, staff), "a user who entered the payment wins")

	renter := &rentalDomain.RentPayment{RecordedByName: "Awa Koné"}
	assert.Equal(t, "Awa Koné", authorName(names, renter), "a renter who paid online is named from the row")

	assert.Empty(t, authorName(names, &rentalDomain.RentPayment{}), "no recorder shows a dash")
}
