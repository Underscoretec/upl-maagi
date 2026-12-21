package repositories

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5/pgtype"

	"maagi/internal/modules/financial/domain"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
)

// invoice_sqlc_reader.go holds the sqlc/pgx READ implementations for
// InvoiceRepository — kept separate from the GORM implementation in
// invoice_repository.go (and from the pgx WRITE path in invoice_pgx_writer.go)
// so the GORM path can be deleted as one file when the reads flag is retired
// (Track C — Phase 1). Each read runs through the generated querier bound to a
// database.RunInTenantTx (SET LOCAL ROLE + app.current_tenant_id), so RLS
// enforces the same tenant isolation the GORM path gets from
// TenantContextMiddleware. The queries carry no tenant_id predicate by design —
// RLS scopes them, even where the GORM path adds a redundant tenant_id filter
// on top (matching the transaction/commission sqlc readers' convention) — and
// the not-found semantics match the GORM path exactly for each method.
//
// Migrated (all are fixed-shape, single-row reads):
//   - GetByID / FindByID       — full aggregate (invoice + items)
//   - GetByNumber              — full aggregate (invoice + items)
//   - FindByExternalID         — full aggregate (invoice + items)
//   - GetByDocumentID          — full aggregate (invoice + items)
//   - FindByNumber             — invoice row only (the GORM body never preloads Items)
//   - FindRecurringInvoiceForLeasePeriod — invoice row only (never preloads Items)
//
// The aggregate reads reproduce GORM's Preload("Items") faithfully: a second
// query loads financial.invoice_items WHERE invoice_id = $1 with NO ORDER BY,
// exactly mirroring GORM's Preload (which never adds one either), so both
// paths get the same physical scan order for the same underlying rows.
//
// Also migrated (Phase 2 — aggregates wave, static-shape SUM/COUNT/GROUP-BY
// reads with fixed params, no dynamic WHERE): GetInvoiceStats,
// OutstandingByLease, ArrearsForLeaseBefore, LeaseInvoiceSummaryFiguresForLease,
// OwnerStatementFiguresForLease, InvoiceModeTenantTotalsForPeriod. Unlike the
// point reads above, these carry an explicit tenant_id predicate matching the
// GORM bodies verbatim (see invoice.sql's Phase-2 header comment) rather than
// relying solely on RLS, since several join across schemas (rental.leases,
// financial.payment_allocations).
//
// Deliberately NOT migrated, ever:
//   - GetOutstandingAmount — the GORM body aggregates `SUM(outstanding_amount)`
//     directly on the jsonb column (no ->>'amount' extraction), which always
//     errors in Postgres ("function sum(jsonb) does not exist") regardless of
//     row count — a pre-existing bug, not a faithfully-portable behaviour. It
//     has zero production callers (only mocks/the domain interface reference
//     it), so this is dead code rather than a portal-critical read; fixing the
//     underlying bug is out of scope for a faithful GORM→sqlc port and belongs
//     in its own change.
//
// Phase 3 (final deferred-reads wave — paginated lists + dynamic filters),
// added alongside the above: FindOpenByClient, ListRecurringInvoicePeriodStarts,
// LatestRecurringInvoicesForTenant, GetByTenant, GetByClient, GetByStatus,
// GetByDateRange, GetOverdueInvoices, GetByProperty, GetByLease,
// UpcomingDueInvoicesForLease, OverdueInvoicesForTenant,
// OpenInvoicesForLeaseBefore, RenterNextDueInvoice, AgencyInvoicePayments,
// RenterInvoicePayments, and GetRevenueByPeriod. The eight methods that
// preload Items for a *list* of invoices (FindOpenByClient, GetByTenant,
// GetByClient, GetByStatus, GetByDateRange, GetOverdueInvoices, GetByProperty,
// GetByLease) attach items with one GetInvoiceItemsByInvoiceID call per
// invoice in the page (attachInvoiceItemsOnTx) rather than a single
// WHERE invoice_id = ANY(...) query — there is no ANY()/array-param precedent
// elsewhere in this pilot, and the pagination limit already bounds the N+1 to
// a handful of round trips per page. AgencyInvoicePayments and
// RenterInvoicePayments each decompose their GORM `switch`-branch filters into
// independent sqlc.narg optional predicates that AND together (the
// renter_statement.sql ListRenterStatementsForTenant idiom), rather than
// branching in SQL — see their Go dispatch comments for the exact mapping.
// GetRevenueByPeriod's period switch (day/week/month) becomes three static
// queries (InvoiceRevenueByDay/Week/Month) dispatched in Go; its GORM body is
// dead code with a schema-qualifier bug and a Money-shaped-jsonb-scan bug (zero
// production callers — see its Go dispatch comment), so the sqlc version is a
// corrected, actually-working implementation rather than a bug-for-bug port.
//
// BulkUpdateStatus and BulkSend (writes, not reads) stay on GORM — out of
// scope for this migration.

// --- Phase 2 (aggregates wave): static-shape SUM/COUNT/GROUP-BY reads ---
//
// Unlike the point reads above, these queries carry an explicit tenant_id
// predicate (see invoice.sql's Phase-2 header comment) rather than relying
// solely on RLS, matching the GORM bodies verbatim. All take fixed params
// (tenantID/leaseID/from/to/asOf) — no dynamic WHERE — so a single
// RunInTenantTx per method (or one shared tx across a method's few
// sub-queries) is enough.

// --- Phase 3 (final deferred-reads wave): paginated lists + dynamic filters ---

// attachInvoiceItemsOnTx maps a page of raw invoice rows onto domain.Invoice
// and attaches each one's Items, mirroring GORM's Preload("Items") for a
// *list* of invoices. It loads items with one GetInvoiceItemsByInvoiceID call
// per invoice (not a single WHERE invoice_id = ANY(...) query — there is no
// array-param precedent elsewhere in this pilot, and the caller's pagination
// limit already bounds this to a handful of round trips per page), reusing
// the same query (and its "no ORDER BY, matches GORM's physical scan order"
// guarantee) the point-read aggregates already rely on.
func attachInvoiceItemsOnTx(ctx context.Context, q *financialdb.Queries, rows []financialdb.FinancialInvoice) ([]*domain.Invoice, error) {
	result := make([]*domain.Invoice, 0, len(rows))
	for _, row := range rows {
		inv := invoiceRowToDomain(row)
		items, err := q.GetInvoiceItemsByInvoiceID(ctx, row.ID)
		if err != nil {
			return nil, err
		}
		inv.Items = invoiceItemRowsToDomain(items)
		result = append(result, inv)
	}
	if len(result) > 0 {
		if err := fillInvoiceClientSalutations(ctx, q, result[0].TenantID, result...); err != nil {
			return nil, err
		}
	}
	return result, nil
}

// listRenterInvoicePaymentRowToDomain maps a ListRenterInvoicePayments row
// onto RenterInvoicePaymentRow, matching the GORM raw SQL's shape exactly
// (invoice_id/lease_id as text, amount/paid_amount/balance as numeric→float64).
func listRenterInvoicePaymentRowToDomain(row financialdb.ListRenterInvoicePaymentsRow) RenterInvoicePaymentRow {
	return RenterInvoicePaymentRow{
		InvoiceID:     row.InvoiceID,
		LeaseID:       row.LeaseID,
		PropertyName:  row.PropertyName,
		PeriodStart:   row.PeriodStart.Time,
		PeriodEnd:     row.PeriodEnd.Time,
		DueDate:       row.DueDate.Time,
		Amount:        numericToFloat(row.Amount),
		Currency:      row.Currency,
		PaidAmount:    numericToFloat(row.PaidAmount),
		Balance:       numericToFloat(row.Balance),
		Status:        row.Status,
		PaymentDate:   pgTimestamptzPtr(row.PaymentDate),
		PaymentMethod: nilIfEmptyStr(row.PaymentMethod),
	}
}

// nilIfEmptyStr converts an empty string (the COALESCE(..., ”) sentinel used
// by nullable-subquery text columns, e.g. ListRenterInvoicePayments.payment_method)
// to nil so callers can distinguish "no value yet" from a real empty string.
func nilIfEmptyStr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// renterNextDueInvoiceRowToDomain maps a RenterNextDueInvoice row onto
// RenterInvoicePaymentRow. PaymentDate has no source column on this query
// (the GORM raw SQL selects a literal `NULL::timestamptz AS payment_date`),
// so it stays nil, matching the GORM path.
func renterNextDueInvoiceRowToDomain(row financialdb.RenterNextDueInvoiceRow) RenterInvoicePaymentRow {
	return RenterInvoicePaymentRow{
		InvoiceID:    row.InvoiceID,
		LeaseID:      row.LeaseID,
		PropertyName: row.PropertyName,
		PeriodStart:  row.PeriodStart.Time,
		PeriodEnd:    row.PeriodEnd.Time,
		DueDate:      row.DueDate.Time,
		Amount:       numericToFloat(row.Amount),
		Currency:     row.Currency,
		PaidAmount:   numericToFloat(row.PaidAmount),
		Balance:      numericToFloat(row.Balance),
		Status:       row.Status,
		PaymentDate:  nil,
	}
}

// invoiceRowToDomain maps a generated sqlc invoice row onto the domain entity
// (without Items — callers that need the full aggregate attach them
// separately), producing the same shape the GORM path returns. Version is
// intentionally not mapped — the domain carries it via AggregateRoot with
// gorm:"-" (in-memory only), so the GORM read never populates it either.
// owner_id, customer_id, renter_id, late_fee_percentage, and the legacy plain
// numeric columns (subtotal/tax_amount/discount_amount/total_amount/
// paid_amount/balance_amount) have no matching domain.Invoice field, mirroring
// invoice_pgx_writer.go's CreateInvoice comment on the write side — GORM's
// column-name mapping never touches them on read either, so the mapper
// doesn't either.
func invoiceRowToDomain(row financialdb.FinancialInvoice) *domain.Invoice {
	inv := &domain.Invoice{
		InvoiceNumber: row.InvoiceNumber,
		ExternalID:    row.ExternalID.String, // NULL ⇒ "", matching the GORM read

		Type:        domain.InvoiceType(row.InvoiceType),
		Title:       row.Title.String,
		Description: row.Description.String,
		Currency:    row.Currency.String,

		SubtotalAmount:    row.SubtotalAmount,
		TaxAmount:         row.TaxAmountJson,
		DiscountAmount:    row.DiscountAmountJson,
		TotalAmount:       row.TotalAmountJson,
		PaidAmount:        row.PaidAmountJson,
		OutstandingAmount: row.OutstandingAmount,

		ClientID:    pgUUIDToID(row.ClientID),
		ClientName:  row.ClientName.String,
		ClientEmail: row.ClientEmail.String,
		ClientPhone: row.ClientPhone.String,
		ClientAddress: domain.InvoiceAddress{
			Street:     row.ClientStreet.String,
			City:       row.ClientCity.String,
			Region:     row.ClientRegion.String,
			PostalCode: row.ClientPostalCode.String,
			Country:    row.ClientCountry.String,
		},
		BillingAddress: domain.InvoiceAddress{
			Street:     row.BillingStreet.String,
			City:       row.BillingCity.String,
			Region:     row.BillingRegion.String,
			PostalCode: row.BillingPostalCode.String,
			Country:    row.BillingCountry.String,
		},

		Status:        domain.InvoiceStatus(row.Status.String),
		StatusHistory: sharedDomain.JSONRaw(row.StatusHistory),

		SentDate:      pgTimestamptzPtr(row.SentDate),
		PaidDate:      pgDateToTimePtr(row.PaidDate),
		CancelledDate: pgTimestamptzPtr(row.CancelledDate),

		PropertyID: pgUUIDToIDPtr(row.PropertyID),
		ContractID: pgUUIDToIDPtr(row.ContractID),
		ProjectID:  pgUUIDToIDPtr(row.ProjectID),

		LeaseID:     pgUUIDToIDPtr(row.LeaseID),
		BillingRole: domain.BillingRole(row.BillingRole.String),
		LeaseType:   row.LeaseType.String,
		PeriodStart: pgDateToTimePtr(row.PeriodStart),
		PeriodEnd:   pgDateToTimePtr(row.PeriodEnd),

		Country:         row.Country.String,
		AmountInWords:   row.AmountInWords.String,
		RuleSetSnapshot: sharedDomain.JSONRaw(row.RuleSetSnapshot),

		RecurringScheduleID: pgUUIDToIDPtr(row.RecurringScheduleID),
		ScheduleOccurrence:  pgInt4ToIntPtr(row.ScheduleOccurrence),

		Payments:       idSliceFromBytes(row.Payments),
		PaymentTerms:   row.PaymentTerms.String,
		PaymentMethods: stringSliceFromBytes(row.PaymentMethods),

		TaxRate:         numericToFloat(row.TaxRate),
		TaxType:         row.TaxType.String,
		TaxRegistration: row.TaxRegistration.String,

		Template: row.Template.String,
		Language: row.Language.String,
		Notes:    row.Notes.String,
		Terms:    row.Terms.String,

		RemindersSent:  pgInt4ToInt(row.RemindersSent),
		LastReminderAt: pgTimestamptzPtr(row.LastReminderAt),
		NextReminderAt: pgTimestamptzPtr(row.NextReminderAt),

		Tags:     stringSliceFromBytes(row.Tags),
		Metadata: sharedDomain.JSONRaw(row.Metadata),
	}
	inv.ID = pgUUIDToID(row.ID)
	inv.TenantID = pgUUIDToID(row.TenantID)
	inv.CreatedBy = pgUUIDToID(row.CreatedBy)
	inv.UpdatedBy = pgUUIDToID(row.UpdatedBy)
	if row.IssueDate.Valid {
		inv.IssueDate = row.IssueDate.Time
	}
	if row.DueDate.Valid {
		inv.DueDate = row.DueDate.Time
	}
	if row.CreatedAt.Valid {
		inv.CreatedAt = row.CreatedAt.Time
	}
	if row.UpdatedAt.Valid {
		inv.UpdatedAt = row.UpdatedAt.Time
	}
	return inv
}

// invoiceItemRowsToDomain maps a slice of generated sqlc invoice_item rows onto
// domain.InvoiceItem, preserving order (see the GetInvoiceItemsByInvoiceID
// query comment on why no ORDER BY is needed for parity with GORM's Preload).
func invoiceItemRowsToDomain(rows []financialdb.FinancialInvoiceItem) []domain.InvoiceItem {
	items := make([]domain.InvoiceItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, invoiceItemRowToDomain(row))
	}
	return items
}

// invoiceItemRowToDomain maps one generated sqlc invoice_item row onto
// domain.InvoiceItem, reproducing InvoiceItem.AfterFind (TaxRate ⇐
// TaxRateNumeric) since GORM hooks do not run on this path. discount_rate and
// the GENERATED columns (subtotal/tax_amount/discount_amount/total) have no
// matching domain field, mirroring invoice_pgx_writer.go's CreateInvoiceItem
// comment on the write side.
func invoiceItemRowToDomain(row financialdb.FinancialInvoiceItem) domain.InvoiceItem {
	taxRateNumeric := numericToFloat(row.TaxRate)
	item := domain.InvoiceItem{
		InvoiceID: pgUUIDToID(row.InvoiceID),

		Description: row.Description,
		Quantity:    numericToFloat(row.Quantity),

		ItemType:         row.ItemType.String,
		UnitPriceNumeric: numericToFloat(row.UnitPrice),
		TaxRateNumeric:   taxRateNumeric,

		UnitPrice:  row.UnitPriceJson,
		TotalPrice: row.TotalPrice,
		TaxAmount:  row.TaxAmountJson,

		TaxRate: taxRateNumeric, // AfterFind: TaxRate ⇐ TaxRateNumeric

		Category:    row.Category.String,
		ProductCode: row.ProductCode.String,

		Code:         row.Code.String,
		Kind:         domain.LineKind(row.Kind.String),
		DisplayOrder: int(row.DisplayOrder),

		CalcKind: domain.CalcKind(row.CalcKind.String),
		Base:     row.Base.String,
		RateBP:   int(row.RateBp),

		Taxable:            row.Taxable,
		CommissionEligible: row.CommissionEligible,
		Refundable:         row.Refundable,
		AppliesFirstPeriod: row.AppliesFirstPeriod,

		PropertyID: pgUUIDToIDPtr(row.PropertyID),
		ServiceID:  pgUUIDToIDPtr(row.ServiceID),
	}
	item.ID = pgUUIDToID(row.ID)
	item.TenantID = pgUUIDToID(row.TenantID)
	item.CreatedBy = pgUUIDToID(row.CreatedBy)
	item.UpdatedBy = pgUUIDToID(row.UpdatedBy)
	if row.CreatedAt.Valid {
		item.CreatedAt = row.CreatedAt.Time
	}
	if row.UpdatedAt.Valid {
		item.UpdatedAt = row.UpdatedAt.Time
	}
	return item
}

// pgInt4ToInt converts a nullable pgtype.Int4 to int (SQL NULL ⇒ 0), matching
// how GORM scans a nullable integer column into a non-pointer int domain
// field (e.g. Invoice.RemindersSent).
func pgInt4ToInt(i pgtype.Int4) int {
	if !i.Valid {
		return 0
	}
	return int(i.Int32)
}

// pgInt4ToIntPtr converts a nullable pgtype.Int4 to *int (SQL NULL ⇒ nil), the
// pointer twin of pgInt4ToInt (e.g. Invoice.ScheduleOccurrence).
func pgInt4ToIntPtr(i pgtype.Int4) *int {
	if !i.Valid {
		return nil
	}
	v := int(i.Int32)
	return &v
}

// idSliceFromBytes decodes a jsonb *array of UUID strings* column (generated
// as json.RawMessage, e.g. invoices.payments) into a []sharedDomain.ID,
// matching how GORM's serializer:json Scans the column into the domain's
// []sharedDomain.ID field (sharedDomain.ID implements json.Marshaler /
// Unmarshaler as a plain UUID string). A NULL/empty/`null` column yields a nil
// slice (the Go zero value), matching the GORM read when the serializer is
// never invoked on a NULL source. Malformed JSON is tolerated as nil rather
// than surfaced — the read must not fail on legacy data (mirrors
// stringSliceFromBytes in transaction_sqlc_reader.go).
func idSliceFromBytes(raw []byte) []sharedDomain.ID {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	var ids []sharedDomain.ID
	if err := json.Unmarshal(raw, &ids); err != nil {
		return nil
	}
	return ids
}
