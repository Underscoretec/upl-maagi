package modules

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialServices "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
)

func advancePayment(status financialDomain.PaymentStatus) *financialDomain.Payment {
	p := &financialDomain.Payment{
		Amount:        sharedDomain.Money{Amount: 100000, Currency: "XOF"},
		PaymentMethod: financialDomain.PaymentMethod("check"),
		Status:        status,
		InitiatedAt:   time.Date(2026, 11, 29, 10, 0, 0, 0, time.UTC),
	}
	p.ID = sharedDomain.NewID()
	p.CreatedAt = p.InitiatedAt
	p.PayerID = sharedDomain.NewID()
	p.SetRecordedBy(sharedDomain.NewID())
	return p
}

func TestAdvanceToRentPayment_PendingChequeAwaitsClearance(t *testing.T) {
	leaseID := sharedDomain.NewID()
	p := advancePayment(financialDomain.PaymentStatusPending)

	row := advanceToRentPayment(p, leaseID)

	assert.Equal(t, "advance", row.Source)
	assert.Equal(t, leaseID, row.LeaseID)
	require.NotNil(t, row.PaymentID)
	assert.Equal(t, p.ID, *row.PaymentID, "clear/reverse target the advance payment")
	assert.Equal(t, rentalDomain.PaymentStatusPending, row.Status)
	assert.Equal(t, rentalDomain.ClearanceStatusPending, row.ClearanceStatus)
	assert.Equal(t, int64(100000), row.PendingAmount)
	assert.Equal(t, "check", row.PendingPaymentMethod)
	assert.Zero(t, row.AmountDue.Amount, "an advance bills nothing")
	assert.Zero(t, row.AmountPaid.Amount, "nothing is received until the cheque clears")
	assert.Nil(t, row.InvoiceID)
	assert.Equal(t, p.CreatedAt, row.CreatedAt)
	assert.Equal(t, p.CreatedBy, row.CreatedBy, "Recorded by is the user who entered the payment")
}

func TestAdvanceToRentPayment_NoRecorderWhenUnknown(t *testing.T) {
	imported := advancePayment(financialDomain.PaymentStatusCompleted)
	imported.MarkImported()
	assert.True(t, advanceToRentPayment(imported, sharedDomain.NewID()).CreatedBy.IsEmpty(),
		"an imported payment shows no recorder")

	legacy := advancePayment(financialDomain.PaymentStatusPending)
	legacy.CreatedBy = legacy.PayerID // recorded before the recorder was kept
	assert.True(t, advanceToRentPayment(legacy, sharedDomain.NewID()).CreatedBy.IsEmpty(),
		"a payment whose creator is the payer shows no recorder")
}

func TestLatestAllocationPayment_PicksTheMostRecent(t *testing.T) {
	older, newer := sharedDomain.NewID(), sharedDomain.NewID()
	at := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	id, ok := latestAllocationPayment([]financialDomain.PaymentAllocation{
		{PaymentID: newer, AppliedAt: at.AddDate(0, 0, 5)},
		{PaymentID: older, AppliedAt: at},
	})
	require.True(t, ok)
	assert.Equal(t, newer, id)

	_, ok = latestAllocationPayment(nil)
	assert.False(t, ok)
}

func TestAdvanceToRentPayment_CompletedShowsAmountReceived(t *testing.T) {
	p := advancePayment(financialDomain.PaymentStatusCompleted)
	done := p.InitiatedAt.Add(time.Hour)
	p.CompletedAt = &done

	row := advanceToRentPayment(p, sharedDomain.NewID())

	assert.Equal(t, rentalDomain.PaymentStatusPaid, row.Status)
	assert.Empty(t, row.ClearanceStatus)
	assert.Equal(t, int64(100000), row.AmountPaid.Amount)
	assert.Zero(t, row.AmountDue.Amount)
	require.NotNil(t, row.PaidDate)
	assert.Equal(t, done, *row.PaidDate)
	require.NotNil(t, row.PaymentMethod)
	assert.Equal(t, "check", *row.PaymentMethod)
}

type countingContacts struct {
	c     *financialServices.LeaseRenterContact
	calls int
}

func (f *countingContacts) LeaseRenterContact(context.Context, sharedDomain.ID, sharedDomain.ID) (*financialServices.LeaseRenterContact, error) {
	f.calls++
	return f.c, nil
}

func renterPaid(renterID sharedDomain.ID) *financialDomain.Payment {
	p := advancePayment(financialDomain.PaymentStatusCompleted)
	p.CreatedBy = p.PayerID // a renter payment's creator is the payer
	p.Metadata = sharedDomain.JSONRaw(`{"initiated_via":"renter_self_service_account","renter_id":"` + renterID.String() + `"}`)
	return p
}

func TestRecorderNames_RenterPaymentShowsTheRenter(t *testing.T) {
	renterID := sharedDomain.NewID()
	contacts := &countingContacts{c: &financialServices.LeaseRenterContact{RenterID: renterID, FirstName: "Awa", LastName: "Koné"}}
	rec := &recorderNames{contacts: contacts, tenantID: sharedDomain.NewID(), leaseID: sharedDomain.NewID()}

	a, b := &rentalDomain.RentPayment{}, &rentalDomain.RentPayment{}
	rec.set(context.Background(), a, renterPaid(renterID))
	rec.set(context.Background(), b, renterPaid(renterID))

	assert.Equal(t, "Awa Koné", a.RecordedByName)
	assert.True(t, a.CreatedBy.IsEmpty(), "the renter is named, not looked up as a user")
	assert.Equal(t, "Awa Koné", b.RecordedByName)
	assert.Equal(t, 1, contacts.calls, "the lease's renter is read once per lease")
}

func TestRecorderNames_OtherRenterOrStaff(t *testing.T) {
	contacts := &countingContacts{c: &financialServices.LeaseRenterContact{RenterID: sharedDomain.NewID(), FirstName: "Awa"}}
	rec := &recorderNames{contacts: contacts}

	other := &rentalDomain.RentPayment{}
	rec.set(context.Background(), other, renterPaid(sharedDomain.NewID()))
	assert.Empty(t, other.RecordedByName, "a payment by someone other than the lease's renter is not named after them")

	staff := advancePayment(financialDomain.PaymentStatusCompleted)
	row := &rentalDomain.RentPayment{}
	rec.set(context.Background(), row, staff)
	assert.Equal(t, staff.CreatedBy, row.CreatedBy, "staff entries show the user who entered them")
	assert.Empty(t, row.RecordedByName)
}
