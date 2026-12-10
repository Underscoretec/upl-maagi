package documentgen

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"maagi/internal/modules/documents/application/services"
	sharedDomain "maagi/internal/shared/domain"
)

type fakeAgencyDetails struct{ d *services.AgencyDocumentDetails }

func (f fakeAgencyDetails) AgencyDocumentDetails(context.Context, sharedDomain.ID, string) (*services.AgencyDocumentDetails, error) {
	return f.d, nil
}

func TestRentalInvoiceAssembler_PaymentModesFollowCollectionAccounts(t *testing.T) {
	a := &RentalInvoiceAssembler{}
	tenantID := sharedDomain.NewID()
	assert.Equal(t, "", a.paymentModes(context.Background(), tenantID, "fr"), "no provider wired")

	d := &services.AgencyDocumentDetails{CollectionAccounts: []services.AgencyCollectionAccount{
		{Kind: "bank_transfer", Label: "BNI"},
		{Kind: "bank_transfer", Label: "Orabank"},
		{Kind: "mobile_money", Label: "Orange Money"},
	}}
	a.SetAgencyDetails(fakeAgencyDetails{d})
	assert.Equal(t, "Virement bancaire, Mobile Money", a.paymentModes(context.Background(), tenantID, "fr"))
	assert.Equal(t, "Bank transfer, Mobile Money", a.paymentModes(context.Background(), tenantID, "en"))

	d.HidePaymentDetails = true
	assert.Equal(t, "", a.paymentModes(context.Background(), tenantID, "fr"), "payment details switched off")
}
