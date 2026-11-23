package domain

import (
	"errors"

	sharedDomain "maagi/internal/shared/domain"
)

// ErrDuplicateSourcePosting is returned by LedgerRepository.PostEntry /
// PostEntries and by the transaction-creation write path when a DB-level
// unique constraint on (tenant_id, source_type, source_id) rejects an insert
// because a charge/allocation for the same source was already posted.
//
// IF-14 (docs/BACKLOG.md): the invoice-first charge/allocation legs —
// InvoiceLedgerPoster.PostCharge, PostPaymentForAllocation, the owner+agency
// legs posted via LedgerService.PostRentCollectionSplit, and the legacy
// InvoiceService.autoPostChargeForInvoice — were idempotent only via a
// check-then-act ExistsBySource query, which is racy under concurrent calls
// and does not protect against at-least-once redelivery of invoice.created.
// A live smoke test observed two financial.transactions rows (38ms apart,
// same invoice, same amount) from exactly this gap.
//
// The partial unique indexes uq_transactions_tenant_source_idempotent
// (financial.transactions) and uq_ledger_entries_tenant_source_idempotent
// (financial.ledger_entries) — both scoped to
// source_type IN ('invoice', 'payment_allocation', 'owner_rent_collection',
// 'agency_commission') — are the actual race-proof guarantee; ExistsBySource
// remains as a cheap fast-path short-circuit only.
//
// Callers that observe this error MUST treat it as an idempotent no-op —
// skip any further balance mutation for the call and return success — never
// surface it as a user-facing failure.
var ErrDuplicateSourcePosting = sharedDomain.NewDomainError(
	"duplicate_source_posting",
	"a charge or allocation for this source was already posted",
)

// IsDuplicateSourcePosting reports whether err is (or wraps) ErrDuplicateSourcePosting.
func IsDuplicateSourcePosting(err error) bool {
	return errors.Is(err, ErrDuplicateSourcePosting)
}
