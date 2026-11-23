package repositories

import (
	"maagi/internal/modules/financial/application/services"
)

// Compile-time guards: the repos satisfy the go-forward service ports. Catches
// signature drift without needing a database.
var _ services.FirstInvoiceStore = (*InvoiceRepository)(nil)       // Create + FirstInvoiceExists
var _ services.OpenInvoiceRepository = (*InvoiceRepository)(nil)   // FindOpenByClient + FindByID + Save
var _ services.LegacyInvoiceStore = (*InvoiceRepository)(nil)      // FindByExternalID + FindByNumber + Create
var _ services.RenterCreditPort = (*RenterCreditRepository)(nil)   // AddCredit
