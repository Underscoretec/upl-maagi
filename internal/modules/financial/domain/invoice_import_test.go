package domain

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sharedDomain "maagi/internal/shared/domain"
)

func TestNewImportedInvoice(t *testing.T) {
	tenant := sharedDomain.NewID()
	client := sharedDomain.NewID()
	by := sharedDomain.NewID()
	lease := sharedDomain.NewID()
	issue := time.Date(2025, 1, 3, 0, 0, 0, 0, time.UTC)
	due := time.Date(2025, 1, 3, 0, 0, 0, 0, time.UTC)
	ps := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)

	inv := NewImportedInvoice(ImportedInvoiceInput{
		TenantID:      tenant,
		CreatedBy:     by,
		ClientID:      client,
		ClientName:    "Renter Name",
		InvoiceNumber: "FAC-2025-0001", // preserve mode: legacy id verbatim
		ExternalID:    "FAC-2025-0001",
		Type:          InvoiceTypeRental,
		BillingRole:   BillingRoleFirst,
		Currency:      "XOF",
		Country:       "CI",
		LeaseType:     "residential",
		LeaseID:       &lease,
		IssueDate:     issue,
		DueDate:       due,
		PeriodStart:   &ps,
		Notes:         "First invoice at move-in",
	})

	// Identity + historical fidelity.
	assert.Equal(t, InvoiceStatusDraft, inv.Status)
	assert.Equal(t, "FAC-2025-0001", inv.InvoiceNumber)
	assert.Equal(t, "FAC-2025-0001", inv.ExternalID)
	assert.Equal(t, issue, inv.IssueDate, "original issue date preserved, not time.Now()")
	assert.Equal(t, BillingRoleFirst, inv.BillingRole)
	require.NotNil(t, inv.LeaseID)
	assert.Equal(t, lease, *inv.LeaseID)
	assert.Equal(t, "CI", inv.Country)
	assert.Equal(t, tenant, inv.TenantID)

	// Metadata carries import provenance + legacy id.
	md := string(inv.Metadata)
	assert.Contains(t, md, "\"source\":\"import\"")
	assert.Contains(t, md, "FAC-2025-0001")

	// Amounts start at zero (items added next); paid state untouched.
	assert.Equal(t, int64(0), inv.TotalAmount.Amount)
	assert.Equal(t, int64(0), inv.PaidAmount.Amount)

	// Line items are added while draft, then the invoice is issued (sent).
	require.NoError(t, inv.AddComposedItem(ComposedLine{
		Code: "rent", Kind: LineKindRent, CalcKind: CalcKindFixed,
		Description: "Loyer", Quantity: 1, UnitPrice: sharedDomain.Money{Amount: 200000, Currency: "XOF"},
	}))
	assert.Equal(t, int64(200000), inv.TotalAmount.Amount)

	require.NoError(t, inv.Send(time.Now().UTC(), "", by))
	assert.Equal(t, InvoiceStatusSent, inv.Status, "imported invoice can be issued draft -> sent")
}

func TestNewImportedInvoice_FallbackNumber(t *testing.T) {
	inv := NewImportedInvoice(ImportedInvoiceInput{
		TenantID: sharedDomain.NewID(), CreatedBy: sharedDomain.NewID(), ClientID: sharedDomain.NewID(),
		ExternalID: "LEG-9", Currency: "XOF", IssueDate: time.Now().UTC(), DueDate: time.Now().UTC(),
	})
	// No InvoiceNumber supplied → safety-net generated number, never empty.
	assert.NotEmpty(t, inv.InvoiceNumber)
	assert.True(t, strings.HasPrefix(inv.InvoiceNumber, "INV"), "fallback uses the INV placeholder generator")
	assert.Equal(t, "LEG-9", inv.ExternalID)
}
