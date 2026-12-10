package services

import (
	"testing"

	"github.com/stretchr/testify/require"

	importDomain "maagi/internal/modules/import/domain"
)

// A renter_payments job is imported by the invoice-native processor.
func TestImportRegistry_RenterPaymentsAliasesToInvoiceNative(t *testing.T) {
	r := NewImportProcessorRegistry()
	require.NoError(t, r.Register(NewMockImportProcessor(importDomain.EntityTypeRenterPaymentsInvoice)))

	require.True(t, r.HasProcessor(importDomain.EntityTypeRenterPayments))
	p, err := r.GetProcessor(importDomain.EntityTypeRenterPayments)
	require.NoError(t, err)
	require.Equal(t, importDomain.EntityTypeRenterPaymentsInvoice, p.GetEntityType())
}
