package processors

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialServices "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/shared/domain"
)

// ---- fakes ----

type fakeInvoiceWriter struct {
	lastSpec financialServices.LegacyInvoiceSpec
	lastOpts financialServices.UpsertOptions
	result   financialServices.UpsertResult
	err      error
	calls    int
}

func (f *fakeInvoiceWriter) UpsertLegacyInvoice(_ context.Context, spec financialServices.LegacyInvoiceSpec, opts financialServices.UpsertOptions) (financialServices.UpsertResult, error) {
	f.calls++
	f.lastSpec = spec
	f.lastOpts = opts
	return f.result, f.err
}

type fakeClientResolver struct {
	client ResolvedInvoiceClient
	err    error
}

func (f fakeClientResolver) ResolveInvoiceClient(_ context.Context, _ domain.ID, _, _ string) (ResolvedInvoiceClient, error) {
	return f.client, f.err
}

func resolvedClient() ResolvedInvoiceClient {
	lease := domain.NewID()
	return ResolvedInvoiceClient{ClientID: domain.NewID(), ClientName: "Renter", ClientEmail: "r@x.io", LeaseID: &lease}
}

func createdResult(number string) financialServices.UpsertResult {
	return financialServices.UpsertResult{Invoice: &financialDomain.Invoice{
		AggregateRoot: domain.NewAggregateRoot(domain.NewID(), domain.NewID(), domain.NewID()),
		InvoiceNumber: number, ExternalID: "FAC-2026-0002",
	}}
}

func validRow() map[string]string {
	return map[string]string{
		"legacy_invoice_id": "FAC-2026-0002",
		"renter_code":       "RNT-1",
		"currency":          "XOF",
		"issue_date":        "2025-02-15",
		"total_amount":      "200000",
		"billing_role":      "recurring",
	}
}

// ---- ValidateRecord ----

func TestInvoiceProcessor_ValidateRecord(t *testing.T) {
	p := NewInvoiceImportProcessor(&fakeInvoiceWriter{}, fakeClientResolver{})
	ctx := context.Background()

	assert.Empty(t, p.ValidateRecord(ctx, validRow()), "a valid row has no errors")

	cases := []struct {
		name   string
		mutate func(map[string]string)
		col    string
	}{
		{"missing legacy id", func(r map[string]string) { delete(r, "legacy_invoice_id") }, "legacy_invoice_id"},
		{"missing lease+renter", func(r map[string]string) { delete(r, "renter_code") }, "lease_id"},
		{"missing currency", func(r map[string]string) { delete(r, "currency") }, "currency"},
		{"missing issue_date", func(r map[string]string) { delete(r, "issue_date") }, "issue_date"},
		{"bad issue_date", func(r map[string]string) { r["issue_date"] = "nope" }, "issue_date"},
		{"no total or lines", func(r map[string]string) { delete(r, "total_amount") }, "total_amount"},
		{"bad total", func(r map[string]string) { r["total_amount"] = "abc" }, "total_amount"},
		{"bad line_items json", func(r map[string]string) { delete(r, "total_amount"); r["line_items"] = "{not-json" }, "line_items"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := validRow()
			tc.mutate(r)
			errs := p.ValidateRecord(ctx, r)
			require.NotEmpty(t, errs)
			found := false
			for _, e := range errs {
				if e.Column == tc.col {
					found = true
				}
			}
			assert.True(t, found, "expected a validation error on %s, got %+v", tc.col, errs)
		})
	}
}

// ---- ProcessRecord ----

func TestInvoiceProcessor_Process_CreatesViaWriter(t *testing.T) {
	writer := &fakeInvoiceWriter{result: createdResult("INV-R-2026-0001")}
	client := resolvedClient()
	p := NewInvoiceImportProcessor(writer, fakeClientResolver{client: client})

	res, err := p.ProcessRecord(context.Background(), validRow(), domain.NewID(), domain.NewID(), importDomain.ProcessOptions{})
	require.NoError(t, err)
	require.True(t, res.Success)
	assert.Equal(t, importDomain.ImportActionCreated, res.Action)
	require.NotNil(t, res.EntityID)
	// The spec handed to the writer is correct.
	assert.Equal(t, 1, writer.calls)
	assert.Equal(t, "FAC-2026-0002", writer.lastSpec.LegacyID)
	assert.Equal(t, client.ClientID, writer.lastSpec.ClientID)
	assert.Equal(t, financialDomain.BillingRoleRecurring, writer.lastSpec.BillingRole)
	require.NotNil(t, writer.lastSpec.TotalAmount)
	assert.Equal(t, int64(200000), writer.lastSpec.TotalAmount.Amount)
	assert.Equal(t, financialServices.LegacyIDRegenerate, writer.lastOpts.IDMode, "default id mode")
}

func TestInvoiceProcessor_Process_ValidationBlocks(t *testing.T) {
	writer := &fakeInvoiceWriter{}
	p := NewInvoiceImportProcessor(writer, fakeClientResolver{client: resolvedClient()})
	bad := validRow()
	delete(bad, "legacy_invoice_id")

	res, err := p.ProcessRecord(context.Background(), bad, domain.NewID(), domain.NewID(), importDomain.ProcessOptions{})
	require.NoError(t, err)
	assert.False(t, res.Success)
	assert.NotEmpty(t, res.ValidationErrors)
	assert.Equal(t, 0, writer.calls, "invalid rows never reach the writer")
}

func TestInvoiceProcessor_Process_ValidateOnly(t *testing.T) {
	writer := &fakeInvoiceWriter{}
	p := NewInvoiceImportProcessor(writer, fakeClientResolver{client: resolvedClient()})
	res, err := p.ProcessRecord(context.Background(), validRow(), domain.NewID(), domain.NewID(), importDomain.ProcessOptions{ValidateOnly: true})
	require.NoError(t, err)
	assert.True(t, res.Success)
	assert.Equal(t, importDomain.ImportActionSkipped, res.Action)
	assert.Equal(t, 0, writer.calls)
}

func TestInvoiceProcessor_Process_DryRun(t *testing.T) {
	writer := &fakeInvoiceWriter{}
	p := NewInvoiceImportProcessor(writer, fakeClientResolver{client: resolvedClient()})
	res, err := p.ProcessRecord(context.Background(), validRow(), domain.NewID(), domain.NewID(), importDomain.ProcessOptions{DryRun: true})
	require.NoError(t, err)
	assert.True(t, res.Success)
	assert.Equal(t, importDomain.ImportActionCreated, res.Action)
	assert.Equal(t, "FAC-2026-0002", res.WouldCreate["legacy_id"])
	assert.Equal(t, 0, writer.calls, "dry-run must not write")
}

func TestInvoiceProcessor_Process_ResolverFailure(t *testing.T) {
	writer := &fakeInvoiceWriter{}
	p := NewInvoiceImportProcessor(writer, fakeClientResolver{err: errors.New("renter not found")})
	res, err := p.ProcessRecord(context.Background(), validRow(), domain.NewID(), domain.NewID(), importDomain.ProcessOptions{})
	require.NoError(t, err)
	assert.False(t, res.Success)
	require.NotEmpty(t, res.ProcessingErrors)
	assert.Equal(t, importDomain.ProcessingErrorNotFound, res.ProcessingErrors[0].Code)
	assert.Equal(t, 0, writer.calls)
}

func TestInvoiceProcessor_Process_WriterError(t *testing.T) {
	writer := &fakeInvoiceWriter{err: errors.New("collision")}
	p := NewInvoiceImportProcessor(writer, fakeClientResolver{client: resolvedClient()})
	res, err := p.ProcessRecord(context.Background(), validRow(), domain.NewID(), domain.NewID(), importDomain.ProcessOptions{})
	require.NoError(t, err)
	assert.False(t, res.Success)
	assert.NotEmpty(t, res.ProcessingErrors)
}

// A (lease, role, period) uniqueness violation means the invoice was already
// imported for that period — a benign duplicate, not a failure. The processor
// must report it as an idempotent skip so it doesn't inflate the failure count.
func TestInvoiceProcessor_Process_DuplicateLeasePeriodSkips(t *testing.T) {
	writer := &fakeInvoiceWriter{err: fmt.Errorf("failed to import invoice: persist imported invoice: failed to create invoice: pq: duplicate key value violates unique constraint %q", "uq_invoice_lease_role_period")}
	p := NewInvoiceImportProcessor(writer, fakeClientResolver{client: resolvedClient()})
	res, err := p.ProcessRecord(context.Background(), validRow(), domain.NewID(), domain.NewID(), importDomain.ProcessOptions{})
	require.NoError(t, err)
	assert.True(t, res.Success, "a duplicate is a skip, not a failure")
	assert.Equal(t, importDomain.ImportActionSkipped, res.Action)
	assert.Empty(t, res.ProcessingErrors, "no error recorded for a benign duplicate")
}

func TestInvoiceProcessor_Process_AlreadyPresentSkips(t *testing.T) {
	r := createdResult("INV-1")
	r.AlreadyPresent = true
	p := NewInvoiceImportProcessor(&fakeInvoiceWriter{result: r}, fakeClientResolver{client: resolvedClient()})
	res, err := p.ProcessRecord(context.Background(), validRow(), domain.NewID(), domain.NewID(), importDomain.ProcessOptions{})
	require.NoError(t, err)
	assert.True(t, res.Success)
	assert.Equal(t, importDomain.ImportActionSkipped, res.Action)
}

func TestInvoiceProcessor_Process_CollisionSkipNilInvoice(t *testing.T) {
	// writer returns no invoice (collision policy = skip)
	p := NewInvoiceImportProcessor(&fakeInvoiceWriter{result: financialServices.UpsertResult{}}, fakeClientResolver{client: resolvedClient()})
	res, err := p.ProcessRecord(context.Background(), validRow(), domain.NewID(), domain.NewID(), importDomain.ProcessOptions{})
	require.NoError(t, err)
	assert.True(t, res.Success)
	assert.Equal(t, importDomain.ImportActionSkipped, res.Action)
}

func TestInvoiceProcessor_Process_LineItems(t *testing.T) {
	writer := &fakeInvoiceWriter{result: createdResult("INV-1")}
	p := NewInvoiceImportProcessor(writer, fakeClientResolver{client: resolvedClient()})
	row := validRow()
	delete(row, "total_amount")
	row["line_items"] = `[{"kind":"prepaid_rent","label":"Avance","quantity":2,"unit_price":200000},{"kind":"deposit","label":"Caution","amount":400000}]`

	res, err := p.ProcessRecord(context.Background(), row, domain.NewID(), domain.NewID(), importDomain.ProcessOptions{})
	require.NoError(t, err)
	require.True(t, res.Success)
	require.Len(t, writer.lastSpec.Lines, 2)
	assert.Equal(t, financialDomain.LineKindPrepaidRent, writer.lastSpec.Lines[0].Kind)
	assert.Equal(t, float64(2), writer.lastSpec.Lines[0].Quantity)
	assert.Equal(t, int64(200000), writer.lastSpec.Lines[0].UnitPrice.Amount)
	assert.Equal(t, int64(400000), writer.lastSpec.Lines[1].UnitPrice.Amount) // amount → single-qty unit price
	assert.Nil(t, writer.lastSpec.TotalAmount)
}

// ---- PreProcess reads job options ----

func TestInvoiceProcessor_PreProcess_ReadsOptions(t *testing.T) {
	writer := &fakeInvoiceWriter{result: createdResult("FAC-2026-0002")}
	p := NewInvoiceImportProcessor(writer, fakeClientResolver{client: resolvedClient()})

	job := &importDomain.ImportJob{Options: domain.JSONMap{
		"legacy_invoice_id_mode": "preserve",
		"on_number_collision":    "suffix",
	}}
	require.NoError(t, p.PreProcess(context.Background(), job))
	assert.Equal(t, financialServices.LegacyIDPreserve, p.idMode)
	assert.Equal(t, financialServices.CollisionSuffix, p.onCollision)

	// The options flow through to the writer.
	_, err := p.ProcessRecord(context.Background(), validRow(), domain.NewID(), domain.NewID(), importDomain.ProcessOptions{})
	require.NoError(t, err)
	assert.Equal(t, financialServices.LegacyIDPreserve, writer.lastOpts.IDMode)
	assert.Equal(t, financialServices.CollisionSuffix, writer.lastOpts.OnCollision)
}

func TestInvoiceProcessor_Metadata(t *testing.T) {
	p := NewInvoiceImportProcessor(&fakeInvoiceWriter{}, fakeClientResolver{})
	assert.Equal(t, importDomain.EntityTypeInvoices, p.GetEntityType())
	assert.True(t, p.SupportsOperation(importDomain.OperationCreate))
	assert.False(t, p.SupportsOperation(importDomain.OperationDelete))
	tpl := p.GetTemplate()
	require.NotNil(t, tpl)
	assert.Equal(t, importDomain.EntityTypeInvoices, tpl.EntityType)
	assert.NotEmpty(t, tpl.Fields)
}

type fakeChargePoster struct {
	calls     int
	lastInvID domain.ID
	err       error
}

func (f *fakeChargePoster) PostChargeForInvoice(_ context.Context, invoice *financialDomain.Invoice, _, _ domain.ID) error {
	f.calls++
	if invoice != nil {
		f.lastInvID = invoice.ID
	}
	return f.err
}

// A newly-created invoice posts its renter-AR charge synchronously (in-process),
// not via the async invoice.created handler.
func TestInvoiceProcessor_PostsChargeSynchronouslyOnCreate(t *testing.T) {
	writer := &fakeInvoiceWriter{result: createdResult("FAC-1")}
	cp := &fakeChargePoster{}
	p := NewInvoiceImportProcessor(writer, fakeClientResolver{client: resolvedClient()}).WithChargePoster(cp)

	res, err := p.ProcessRecord(context.Background(), validRow(), domain.NewID(), domain.NewID(), importDomain.ProcessOptions{})
	require.NoError(t, err)
	require.True(t, res.Success)
	assert.Equal(t, importDomain.ImportActionCreated, res.Action)
	assert.Equal(t, 1, cp.calls, "charge posted synchronously on create")
	assert.Equal(t, writer.result.Invoice.ID, cp.lastInvID)
}

// An already-present (idempotent-skip) invoice does NOT re-post a charge.
func TestInvoiceProcessor_NoChargeOnAlreadyPresent(t *testing.T) {
	r := createdResult("FAC-1")
	r.AlreadyPresent = true
	writer := &fakeInvoiceWriter{result: r}
	cp := &fakeChargePoster{}
	p := NewInvoiceImportProcessor(writer, fakeClientResolver{client: resolvedClient()}).WithChargePoster(cp)

	res, err := p.ProcessRecord(context.Background(), validRow(), domain.NewID(), domain.NewID(), importDomain.ProcessOptions{})
	require.NoError(t, err)
	assert.Equal(t, importDomain.ImportActionSkipped, res.Action)
	assert.Equal(t, 0, cp.calls, "no charge re-post for an already-present invoice")
}
