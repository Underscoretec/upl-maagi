package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"

	sharedDomain "maagi/internal/shared/domain"
)

func TestPaidByRenter(t *testing.T) {
	renterID := sharedDomain.NewID()
	for _, via := range []string{"renter_self_service", "renter_self_service_account"} {
		p := &Payment{Metadata: sharedDomain.JSONRaw(`{"initiated_via":"` + via + `","renter_id":"` + renterID.String() + `"}`)}
		id, ok := p.PaidByRenter()
		assert.True(t, ok, via)
		assert.Equal(t, renterID, id)
	}
	_, ok := (&Payment{Metadata: sharedDomain.JSONRaw(`{"generate_receipt":true}`)}).PaidByRenter()
	assert.False(t, ok, "a payment entered by staff is not renter-paid")
	_, ok = (&Payment{}).PaidByRenter()
	assert.False(t, ok)
}

func TestRecordedBy(t *testing.T) {
	payer, staff := sharedDomain.NewID(), sharedDomain.NewID()

	p := &Payment{PayerID: payer}
	p.CreatedBy = payer
	_, ok := p.RecordedBy()
	assert.False(t, ok, "creator still the payer: recorded before the recorder was kept")

	p.SetRecordedBy(staff)
	by, ok := p.RecordedBy()
	assert.True(t, ok)
	assert.Equal(t, staff, by)

	p.MarkImported()
	assert.True(t, p.IsImported())
	_, ok = p.RecordedBy()
	assert.False(t, ok, "an imported payment shows no recorder")
}
