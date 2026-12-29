package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sharedDomain "maagi/internal/shared/domain"
)

func TestBuildRecurringInvoice_CarriesTheLeaseProperty(t *testing.T) {
	in := withholdingTestInput(nil)
	propertyID := sharedDomain.NewID()
	in.PropertyID = &propertyID

	inv, err := buildRecurringInvoice(in)
	require.NoError(t, err)
	require.NotNil(t, inv.PropertyID)
	assert.Equal(t, propertyID, *inv.PropertyID)

	in.PropertyID = nil
	inv, err = buildRecurringInvoice(in)
	require.NoError(t, err)
	assert.Nil(t, inv.PropertyID, "no property given, none set")
}

func TestBuildFirstInvoice_CarriesTheLeaseProperty(t *testing.T) {
	in := sampleFirstInvoiceInput()
	in.PropertyID = sharedDomain.NewID()

	inv, err := buildFirstInvoice(in)
	require.NoError(t, err)
	require.NotNil(t, inv.PropertyID)
	assert.Equal(t, in.PropertyID, *inv.PropertyID)
}

type fakeLeaseProperty struct{ property *sharedDomain.ID }

func (f fakeLeaseProperty) LeasePropertyID(context.Context, sharedDomain.ID, sharedDomain.ID) (*sharedDomain.ID, error) {
	return f.property, nil
}

func TestLegacyInvoiceImport_PropertyComesFromTheLeaseWhenTheSpecHasNone(t *testing.T) {
	leaseProperty, given := sharedDomain.NewID(), sharedDomain.NewID()
	svc := NewLegacyInvoiceImportService(newFakeLegacyStore()).WithLeaseProperty(fakeLeaseProperty{property: &leaseProperty})
	spec := legacySpec(100_000)
	leaseID := sharedDomain.NewID()
	spec.LeaseID = &leaseID

	got, err := svc.invoiceProperty(context.Background(), spec)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, leaseProperty, *got, "taken from the lease")

	spec.PropertyID = &given
	got, err = svc.invoiceProperty(context.Background(), spec)
	require.NoError(t, err)
	assert.Equal(t, given, *got, "a property given by the import wins")

	spec.PropertyID, spec.LeaseID = nil, nil
	got, err = svc.invoiceProperty(context.Background(), spec)
	require.NoError(t, err)
	assert.Nil(t, got, "no lease, no property")
}
