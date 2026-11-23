package repositories

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// CreateInvoiceOnTx inserts an invoice and its line items on a pgx transaction —
// the pgx write path for the GORM-exit (Track C). It writes EXACTLY the columns
// the GORM model (db.Create) writes, so a pgx-created row is byte-identical to a
// GORM-created one (proven by the column-by-column parity test in
// internal/shared/integration_tests/sqlc_pilot). The caller supplies a tx from
// database.RunInTenantTx so the invoice, its numbering reservation, and the
// outbox event all commit atomically.
//
// It is a method on InvoiceRepository so the repo satisfies the
// financialServices.InvoicePgxWriter port injected into InvoiceService — the
// same shape as the renter-statement pilot (services depends on the port, never
// on this package, avoiding an import cycle).
func (r *InvoiceRepository) CreateInvoiceOnTx(ctx context.Context, tx pgx.Tx, invoice *domain.Invoice) error {
	q := financialsqlc.NewQuerier(tx)

	params, err := invoiceToCreateParams(invoice)
	if err != nil {
		return err
	}
	if err := q.CreateInvoice(ctx, params); err != nil {
		return fmt.Errorf("create invoice (pgx): %w", err)
	}

	for i := range invoice.Items {
		itemParams, err := invoiceItemToCreateParams(&invoice.Items[i], invoice.ID, invoice.TenantID)
		if err != nil {
			return err
		}
		if err := q.CreateInvoiceItem(ctx, itemParams); err != nil {
			return fmt.Errorf("create invoice item (pgx): %w", err)
		}
	}
	return nil
}

// RecurringInvoiceExistsOnTx is the pgx idempotency probe for the rolling-sweep
// write path: true if a billing_role='recurring' invoice already exists for the
// (lease, period_start) on the caller's tenant (RLS-scoped by the tx). Mirrors
// RecurringInvoiceExists on the GORM path.
func (r *InvoiceRepository) RecurringInvoiceExistsOnTx(ctx context.Context, tx pgx.Tx, leaseID sharedDomain.ID, periodStart time.Time) (bool, error) {
	return financialsqlc.NewQuerier(tx).RecurringInvoiceExistsForLeasePeriod(ctx, financialdb.RecurringInvoiceExistsForLeasePeriodParams{
		LeaseID:     idToPgUUID(leaseID),
		PeriodStart: pgDateFromTime(periodStart),
	})
}

// FirstInvoiceExistsOnTx is the pgx idempotency probe for the first-invoice
// (lease-activation) write path: true if a billing_role='first' invoice already
// exists for the (lease, period_start) on the caller's tenant. Mirrors
// FirstInvoiceExists on the GORM path.
func (r *InvoiceRepository) FirstInvoiceExistsOnTx(ctx context.Context, tx pgx.Tx, leaseID sharedDomain.ID, periodStart time.Time) (bool, error) {
	return financialsqlc.NewQuerier(tx).FirstInvoiceExistsForLeasePeriod(ctx, financialdb.FirstInvoiceExistsForLeasePeriodParams{
		LeaseID:     idToPgUUID(leaseID),
		PeriodStart: pgDateFromTime(periodStart),
	})
}

// OpeningBalanceExistsOnTx is the pgx idempotency probe for the opening-balance
// (carried-arrears seed) write path: true if a billing_role='opening_balance'
// invoice already exists for the lease on the caller's tenant (RLS-scoped by the
// tx). At most one per lease, so keyed on lease alone. Mirrors
// OpeningBalanceExists on the GORM path.
func (r *InvoiceRepository) OpeningBalanceExistsOnTx(ctx context.Context, tx pgx.Tx, leaseID sharedDomain.ID) (bool, error) {
	return financialsqlc.NewQuerier(tx).OpeningBalanceExistsForLease(ctx, idToPgUUID(leaseID))
}

// OpeningBalanceExists is the ctx-only idempotency probe for the opening-balance
// seed path (satisfies services.OpeningBalanceWriter). It enlists in the caller's
// unit-of-work when ctx already carries a transaction (e.g. inside a
// TxManager.WithinTenantTx), otherwise opens its own tenant-scoped tx — so the
// probe, number reservation, insert, and invoice.created emission all commit (or
// roll back) on ONE transaction.
func (r *InvoiceRepository) OpeningBalanceExists(ctx context.Context, tenantID, leaseID sharedDomain.ID) (bool, error) {
	var out bool
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			var e error
			out, e = r.OpeningBalanceExistsOnTx(ctx, tx, leaseID)
			return e
		})
	return out, err
}

// CreateInvoice is the ctx-only invoice insert (satisfies
// services.OpeningBalanceWriter). Like OpeningBalanceExists it enlists in the
// caller's WithinTenantTx transaction when present, else opens its own — so the
// seed's probe/number/insert/outbox stay atomic on one tx.
func (r *InvoiceRepository) CreateInvoice(ctx context.Context, invoice *domain.Invoice) error {
	return database.InTenantTx(ctx, r.pilotPool, invoice.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return r.CreateInvoiceOnTx(ctx, tx, invoice)
		})
}

// UpdateInvoice is the ctx-only invoice update (satisfies
// services.InvoicePgxWriter). Like CreateInvoice it enlists in the caller's
// WithinTenantTx transaction when present, else opens its own — so a status
// transition's update + outbox events stay atomic on one tx.
func (r *InvoiceRepository) UpdateInvoice(ctx context.Context, invoice *domain.Invoice) error {
	return database.InTenantTx(ctx, r.pilotPool, invoice.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return r.UpdateInvoiceOnTx(ctx, tx, invoice)
		})
}

// invoiceToCreateParams maps a domain.Invoice onto the generated INSERT params,
// mirroring GORM's column set exactly (see the query in queries/invoice.sql).
func invoiceToCreateParams(inv *domain.Invoice) (financialdb.CreateInvoiceParams, error) {
	taxRate, err := pgNumericFromFloat(inv.TaxRate)
	if err != nil {
		return financialdb.CreateInvoiceParams{}, fmt.Errorf("invoice tax_rate: %w", err)
	}
	payments, err := marshalJSONSlice(inv.Payments)
	if err != nil {
		return financialdb.CreateInvoiceParams{}, fmt.Errorf("invoice payments: %w", err)
	}
	paymentMethods, err := marshalJSONSlice(inv.PaymentMethods)
	if err != nil {
		return financialdb.CreateInvoiceParams{}, fmt.Errorf("invoice payment_methods: %w", err)
	}
	tags, err := marshalJSONSlice(inv.Tags)
	if err != nil {
		return financialdb.CreateInvoiceParams{}, fmt.Errorf("invoice tags: %w", err)
	}

	return financialdb.CreateInvoiceParams{
		ID:        idToPgUUID(inv.ID),
		TenantID:  idToPgUUID(inv.TenantID),
		CreatedAt: pgTimestamptzFromTime(inv.CreatedAt),
		UpdatedAt: pgTimestamptzFromTime(inv.UpdatedAt),
		CreatedBy: idToPgUUID(inv.CreatedBy),
		UpdatedBy: idToPgUUID(inv.UpdatedBy),

		InvoiceNumber: inv.InvoiceNumber,
		ExternalID:    pgText(inv.ExternalID),
		InvoiceType:   string(inv.Type),
		Title:         pgText(inv.Title),
		Description:   pgText(inv.Description),
		Currency:      pgText(inv.Currency),

		SubtotalAmount:     inv.SubtotalAmount,
		TaxAmountJson:      inv.TaxAmount,
		DiscountAmountJson: inv.DiscountAmount,
		TotalAmountJson:    inv.TotalAmount,
		PaidAmountJson:     inv.PaidAmount,
		OutstandingAmount:  inv.OutstandingAmount,

		ClientID:    idToPgUUID(inv.ClientID),
		ClientName:  pgText(inv.ClientName),
		ClientEmail: pgText(inv.ClientEmail),
		ClientPhone: pgText(inv.ClientPhone),

		ClientStreet:     pgText(inv.ClientAddress.Street),
		ClientCity:       pgText(inv.ClientAddress.City),
		ClientRegion:     pgText(inv.ClientAddress.Region),
		ClientPostalCode: pgText(inv.ClientAddress.PostalCode),
		ClientCountry:    pgText(inv.ClientAddress.Country),

		BillingStreet:     pgText(inv.BillingAddress.Street),
		BillingCity:       pgText(inv.BillingAddress.City),
		BillingRegion:     pgText(inv.BillingAddress.Region),
		BillingPostalCode: pgText(inv.BillingAddress.PostalCode),
		BillingCountry:    pgText(inv.BillingAddress.Country),

		Status:        pgText(string(inv.Status)),
		StatusHistory: json.RawMessage(inv.StatusHistory),

		IssueDate:     pgDateFromTime(inv.IssueDate),
		DueDate:       pgDateFromTime(inv.DueDate),
		SentDate:      pgTimestamptzFromPtr(inv.SentDate),
		PaidDate:      pgDateFromPtr(inv.PaidDate),
		CancelledDate: pgTimestamptzFromPtr(inv.CancelledDate),

		PropertyID: optionalPgUUID(inv.PropertyID),
		ContractID: optionalPgUUID(inv.ContractID),
		ProjectID:  optionalPgUUID(inv.ProjectID),

		LeaseID:     optionalPgUUID(inv.LeaseID),
		BillingRole: pgText(string(inv.BillingRole)),
		LeaseType:   pgText(inv.LeaseType),
		PeriodStart: pgDateFromPtr(inv.PeriodStart),
		PeriodEnd:   pgDateFromPtr(inv.PeriodEnd),

		Country:         pgText(inv.Country),
		AmountInWords:   pgText(inv.AmountInWords),
		RuleSetSnapshot: json.RawMessage(inv.RuleSetSnapshot),

		RecurringScheduleID: optionalPgUUID(inv.RecurringScheduleID),
		ScheduleOccurrence:  pgInt4FromPtr(inv.ScheduleOccurrence),

		Payments:       payments,
		PaymentTerms:   pgText(inv.PaymentTerms),
		PaymentMethods: paymentMethods,

		TaxRate:         taxRate,
		TaxType:         pgText(inv.TaxType),
		TaxRegistration: pgText(inv.TaxRegistration),

		Template: pgText(inv.Template),
		Language: pgText(inv.Language),
		Notes:    pgText(inv.Notes),
		Terms:    pgText(inv.Terms),

		RemindersSent:  pgInt4(inv.RemindersSent),
		LastReminderAt: pgTimestamptzFromPtr(inv.LastReminderAt),
		NextReminderAt: pgTimestamptzFromPtr(inv.NextReminderAt),

		Tags:     tags,
		Metadata: json.RawMessage(inv.Metadata),
	}, nil
}

// UpdateInvoiceOnTx persists changes to an existing invoice on a pgx
// transaction — mirrors InvoiceRepository.Update's GORM Save() exactly (every
// mutable column rewritten; see invoiceToUpdateParams). Stamps
// invoice.UpdatedAt = now() before mapping (mirroring GORM's autoUpdateTime tag,
// the only mechanism that stamped it on the GORM path) and mutates the
// caller's aggregate to match what was persisted, exactly as GORM's in-place
// struct mutation would. Line items are never touched here — none of the
// current Update call sites (status transitions, PDF-info metadata) mutate
// Items, matching GORM's plain Save(invoice) (no FullSaveAssociations), which
// never touched associations either.
func (r *InvoiceRepository) UpdateInvoiceOnTx(ctx context.Context, tx pgx.Tx, invoice *domain.Invoice) error {
	invoice.UpdatedAt = time.Now().UTC()
	q := financialsqlc.NewQuerier(tx)

	params, err := invoiceToUpdateParams(invoice)
	if err != nil {
		return err
	}
	rows, err := q.UpdateInvoice(ctx, params)
	if err != nil {
		return fmt.Errorf("update invoice (pgx): %w", err)
	}
	if rows == 0 {
		return sharedDomain.NewDomainError("invoice_not_found_or_stale", "invoice not found or has been modified by another operation")
	}
	return nil
}

// UpdateInvoiceMetadataOnTx performs a column-targeted metadata-only write (see
// the UpdateInvoiceMetadata query). Unlike UpdateInvoiceOnTx it touches ONLY the
// metadata column (+ updated_at/updated_by), so a caller holding a stale invoice
// snapshot — notably the async avis/PDF render, which loads the invoice on
// invoice.created and writes the PDF path back seconds later — records the PDF
// info WITHOUT clobbering a concurrent settlement's status/paid/outstanding.
func (r *InvoiceRepository) UpdateInvoiceMetadataOnTx(ctx context.Context, tx pgx.Tx, invoiceID, tenantID, updatedBy sharedDomain.ID, metadata sharedDomain.JSONRaw) error {
	rows, err := financialsqlc.NewQuerier(tx).UpdateInvoiceMetadata(ctx, financialdb.UpdateInvoiceMetadataParams{
		Metadata:  json.RawMessage(metadata),
		UpdatedAt: pgTimestamptzFromTime(time.Now().UTC()),
		UpdatedBy: idToPgUUID(updatedBy),
		ID:        idToPgUUID(invoiceID),
		TenantID:  idToPgUUID(tenantID),
	})
	if err != nil {
		return fmt.Errorf("update invoice metadata (pgx): %w", err)
	}
	if rows == 0 {
		return sharedDomain.NewDomainError("invoice_not_found", "invoice not found")
	}
	return nil
}

// DeleteInvoiceOnTx hard-deletes an invoice on a pgx transaction. Mirrors
// InvoiceRepository.Delete (domain.Invoice has no deleted_at column, so the
// GORM path was already a hard delete).
func (r *InvoiceRepository) DeleteInvoiceOnTx(ctx context.Context, tx pgx.Tx, tenantID, invoiceID sharedDomain.ID) error {
	rows, err := financialsqlc.NewQuerier(tx).DeleteInvoice(ctx, financialdb.DeleteInvoiceParams{
		ID:       idToPgUUID(invoiceID),
		TenantID: idToPgUUID(tenantID),
	})
	if err != nil {
		return fmt.Errorf("delete invoice (pgx): %w", err)
	}
	if rows == 0 {
		return sharedDomain.NewDomainError("invoice_not_found", "invoice not found")
	}
	return nil
}

// invoiceToUpdateParams maps a domain.Invoice onto UpdateInvoice's params —
// the same column set as invoiceToCreateParams, minus the immutable
// id/tenant_id/created_at/created_by (id/tenant_id are used for the WHERE).
func invoiceToUpdateParams(inv *domain.Invoice) (financialdb.UpdateInvoiceParams, error) {
	taxRate, err := pgNumericFromFloat(inv.TaxRate)
	if err != nil {
		return financialdb.UpdateInvoiceParams{}, fmt.Errorf("invoice tax_rate: %w", err)
	}
	payments, err := marshalJSONSlice(inv.Payments)
	if err != nil {
		return financialdb.UpdateInvoiceParams{}, fmt.Errorf("invoice payments: %w", err)
	}
	paymentMethods, err := marshalJSONSlice(inv.PaymentMethods)
	if err != nil {
		return financialdb.UpdateInvoiceParams{}, fmt.Errorf("invoice payment_methods: %w", err)
	}
	tags, err := marshalJSONSlice(inv.Tags)
	if err != nil {
		return financialdb.UpdateInvoiceParams{}, fmt.Errorf("invoice tags: %w", err)
	}

	return financialdb.UpdateInvoiceParams{
		ID:        idToPgUUID(inv.ID),
		TenantID:  idToPgUUID(inv.TenantID),
		UpdatedAt: pgTimestamptzFromTime(inv.UpdatedAt),
		UpdatedBy: idToPgUUID(inv.UpdatedBy),

		InvoiceNumber: inv.InvoiceNumber,
		ExternalID:    pgText(inv.ExternalID),
		InvoiceType:   string(inv.Type),
		Title:         pgText(inv.Title),
		Description:   pgText(inv.Description),
		Currency:      pgText(inv.Currency),

		SubtotalAmount:     inv.SubtotalAmount,
		TaxAmountJson:      inv.TaxAmount,
		DiscountAmountJson: inv.DiscountAmount,
		TotalAmountJson:    inv.TotalAmount,
		PaidAmountJson:     inv.PaidAmount,
		OutstandingAmount:  inv.OutstandingAmount,

		ClientID:    idToPgUUID(inv.ClientID),
		ClientName:  pgText(inv.ClientName),
		ClientEmail: pgText(inv.ClientEmail),
		ClientPhone: pgText(inv.ClientPhone),

		ClientStreet:     pgText(inv.ClientAddress.Street),
		ClientCity:       pgText(inv.ClientAddress.City),
		ClientRegion:     pgText(inv.ClientAddress.Region),
		ClientPostalCode: pgText(inv.ClientAddress.PostalCode),
		ClientCountry:    pgText(inv.ClientAddress.Country),

		BillingStreet:     pgText(inv.BillingAddress.Street),
		BillingCity:       pgText(inv.BillingAddress.City),
		BillingRegion:     pgText(inv.BillingAddress.Region),
		BillingPostalCode: pgText(inv.BillingAddress.PostalCode),
		BillingCountry:    pgText(inv.BillingAddress.Country),

		Status:        pgText(string(inv.Status)),
		StatusHistory: json.RawMessage(inv.StatusHistory),

		IssueDate:     pgDateFromTime(inv.IssueDate),
		DueDate:       pgDateFromTime(inv.DueDate),
		SentDate:      pgTimestamptzFromPtr(inv.SentDate),
		PaidDate:      pgDateFromPtr(inv.PaidDate),
		CancelledDate: pgTimestamptzFromPtr(inv.CancelledDate),

		PropertyID: optionalPgUUID(inv.PropertyID),
		ContractID: optionalPgUUID(inv.ContractID),
		ProjectID:  optionalPgUUID(inv.ProjectID),

		LeaseID:     optionalPgUUID(inv.LeaseID),
		BillingRole: pgText(string(inv.BillingRole)),
		LeaseType:   pgText(inv.LeaseType),
		PeriodStart: pgDateFromPtr(inv.PeriodStart),
		PeriodEnd:   pgDateFromPtr(inv.PeriodEnd),

		Country:         pgText(inv.Country),
		AmountInWords:   pgText(inv.AmountInWords),
		RuleSetSnapshot: json.RawMessage(inv.RuleSetSnapshot),

		RecurringScheduleID: optionalPgUUID(inv.RecurringScheduleID),
		ScheduleOccurrence:  pgInt4FromPtr(inv.ScheduleOccurrence),

		Payments:       payments,
		PaymentTerms:   pgText(inv.PaymentTerms),
		PaymentMethods: paymentMethods,

		TaxRate:         taxRate,
		TaxType:         pgText(inv.TaxType),
		TaxRegistration: pgText(inv.TaxRegistration),

		Template: pgText(inv.Template),
		Language: pgText(inv.Language),
		Notes:    pgText(inv.Notes),
		Terms:    pgText(inv.Terms),

		RemindersSent:  pgInt4(inv.RemindersSent),
		LastReminderAt: pgTimestamptzFromPtr(inv.LastReminderAt),
		NextReminderAt: pgTimestamptzFromPtr(inv.NextReminderAt),

		Tags:     tags,
		Metadata: json.RawMessage(inv.Metadata),
	}, nil
}

// invoiceItemToCreateParams maps one InvoiceItem. invoiceID/tenantID are passed
// so a caller can stamp them from the parent when the item carries zero values.
func invoiceItemToCreateParams(item *domain.InvoiceItem, invoiceID, tenantID sharedDomain.ID) (financialdb.CreateInvoiceItemParams, error) {
	quantity, err := pgNumericFromFloat(item.Quantity)
	if err != nil {
		return financialdb.CreateInvoiceItemParams{}, fmt.Errorf("item quantity: %w", err)
	}
	// Replicate InvoiceItem.BeforeCreate (invoice.go): GORM populates the numeric
	// columns from the Money field + the computed TaxRate on create, so the pgx
	// path must too (GORM hooks do not run here). unit_price ⇐ UnitPrice.Float64(),
	// tax_rate ⇐ TaxRate.
	unitPrice, err := pgNumericFromFloat(item.UnitPrice.Float64())
	if err != nil {
		return financialdb.CreateInvoiceItemParams{}, fmt.Errorf("item unit_price: %w", err)
	}
	taxRate, err := pgNumericFromFloat(item.TaxRate)
	if err != nil {
		return financialdb.CreateInvoiceItemParams{}, fmt.Errorf("item tax_rate: %w", err)
	}

	itemTenant := item.TenantID
	if itemTenant.IsEmpty() {
		itemTenant = tenantID
	}

	return financialdb.CreateInvoiceItemParams{
		ID:        idToPgUUID(item.ID),
		TenantID:  idToPgUUID(itemTenant),
		CreatedAt: pgTimestamptzFromTime(item.CreatedAt),
		UpdatedAt: pgTimestamptzFromTime(item.UpdatedAt),
		CreatedBy: idToPgUUID(item.CreatedBy),
		UpdatedBy: idToPgUUID(item.UpdatedBy),

		InvoiceID:   idToPgUUID(invoiceID),
		ItemType:    pgText(item.ItemType),
		Description: item.Description,
		Quantity:    quantity,

		UnitPrice: unitPrice,
		TaxRate:   taxRate,

		UnitPriceJson: item.UnitPrice,
		TotalPrice:    item.TotalPrice,
		TaxAmountJson: item.TaxAmount,

		Category:    pgText(item.Category),
		ProductCode: pgText(item.ProductCode),

		Code:         pgText(item.Code),
		Kind:         pgText(string(item.Kind)),
		DisplayOrder: int32(item.DisplayOrder),

		CalcKind: pgText(string(item.CalcKind)),
		Base:     pgText(item.Base),
		RateBp:   int32(item.RateBP),

		Taxable:            item.Taxable,
		CommissionEligible: item.CommissionEligible,
		Refundable:         item.Refundable,
		AppliesFirstPeriod: item.AppliesFirstPeriod,

		PropertyID: optionalPgUUID(item.PropertyID),
		ServiceID:  optionalPgUUID(item.ServiceID),
	}, nil
}

// --- pgtype helpers (extend the set in renter_statement_repository.go) ---

// pgText wraps a Go string as a non-NULL pgtype.Text. GORM writes the zero value
// "" (not NULL) for a non-pointer string column, so this is always Valid — the
// parity-faithful mapping for nullable text columns the domain always sets.
func pgText(s string) pgtype.Text { return pgtype.Text{String: s, Valid: true} }

// pgDateFromTime wraps a non-nullable time.Time as a valid pgtype.Date.
func pgDateFromTime(t time.Time) pgtype.Date { return pgtype.Date{Time: t, Valid: true} }

// pgDateFromPtr maps a nullable *time.Time to a pgtype.Date (nil ⇒ SQL NULL).
func pgDateFromPtr(t *time.Time) pgtype.Date {
	if t == nil {
		return pgtype.Date{}
	}
	return pgtype.Date{Time: *t, Valid: true}
}

// pgInt4 wraps a non-nullable int as a valid pgtype.Int4.
func pgInt4(i int) pgtype.Int4 { return pgtype.Int4{Int32: int32(i), Valid: true} }

// pgInt4FromPtr maps a nullable *int to a pgtype.Int4 (nil ⇒ SQL NULL).
func pgInt4FromPtr(i *int) pgtype.Int4 {
	if i == nil {
		return pgtype.Int4{}
	}
	return pgtype.Int4{Int32: int32(*i), Valid: true}
}

// pgNumericFromFloat converts a float64 to a pgtype.Numeric via its string form
// (the reliable path — pgtype has no direct float setter). The DB column's
// scale then rounds it, exactly as GORM's float→numeric write does.
func pgNumericFromFloat(f float64) (pgtype.Numeric, error) {
	var n pgtype.Numeric
	if err := n.Scan(strconv.FormatFloat(f, 'f', -1, 64)); err != nil {
		return pgtype.Numeric{}, err
	}
	return n, nil
}

// marshalJSONSlice marshals a serializer:json slice field (payments,
// payment_methods, tags) to json.RawMessage exactly as GORM's json serializer
// does (nil slice ⇒ "null", matching GORM).
func marshalJSONSlice(v any) (json.RawMessage, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return b, nil
}
