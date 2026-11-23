package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ---- fakes ----
//
// The legacy importer's persist path is pgx-only (Phase 0 — §5.5a) and its
// end-to-end behaviour (regenerate scheme numbering, idempotent AlreadyPresent,
// insert + outbox) is covered by the real-Postgres suite
// internal/shared/integration_tests/sqlc_pilot/legacy_invoice_import_pgx_test.go.
// These unit tests cover the DB-free logic: pre-dispatch validation, the
// preserve-mode number/collision resolution (resolveNumber), and composition
// (compose) — the helpers both the pgx write path and the importer share.

type fakeLegacyStore struct {
	byExternal map[string]*domain.Invoice
	byNumber   map[string]*domain.Invoice
	created    []*domain.Invoice
}

func newFakeLegacyStore() *fakeLegacyStore {
	return &fakeLegacyStore{byExternal: map[string]*domain.Invoice{}, byNumber: map[string]*domain.Invoice{}}
}
func (f *fakeLegacyStore) FindByExternalID(_ context.Context, _ sharedDomain.ID, ext string) (*domain.Invoice, error) {
	return f.byExternal[ext], nil
}
func (f *fakeLegacyStore) FindByNumber(_ context.Context, _ sharedDomain.ID, num string) (*domain.Invoice, error) {
	return f.byNumber[num], nil
}
func (f *fakeLegacyStore) Create(_ context.Context, inv *domain.Invoice) error {
	f.created = append(f.created, inv)
	f.byExternal[inv.ExternalID] = inv
	f.byNumber[inv.InvoiceNumber] = inv
	return nil
}

func legacySpec(total int64) LegacyInvoiceSpec {
	t0 := time.Date(2026, 4, 3, 0, 0, 0, 0, time.UTC)
	m := sharedDomain.NewMoneyFromMinorUnits(total, "XOF")
	return LegacyInvoiceSpec{
		TenantID: sharedDomain.NewID(), By: sharedDomain.NewID(), ClientID: sharedDomain.NewID(),
		ClientName: "Renter", LegacyID: "FAC-2026-0001", Currency: "XOF",
		BillingRole: domain.BillingRoleRecurring, IssueDate: t0, DueDate: t0, TotalAmount: &m,
	}
}

// importedFromSpec mirrors how the pgx write path builds the invoice before
// composing it, so the compose test exercises the exact production construction.
func importedFromSpec(spec LegacyInvoiceSpec, number string) *domain.Invoice {
	return domain.NewImportedInvoice(domain.ImportedInvoiceInput{
		TenantID: spec.TenantID, CreatedBy: spec.By, ClientID: spec.ClientID,
		ClientName: spec.ClientName, ClientEmail: spec.ClientEmail,
		InvoiceNumber: number, ExternalID: spec.LegacyID,
		Type: spec.Type, BillingRole: spec.BillingRole, Currency: spec.Currency,
		Country: spec.Country, LeaseType: spec.LeaseType, LeaseID: spec.LeaseID,
		IssueDate: spec.IssueDate, DueDate: spec.DueDate,
		PeriodStart: spec.PeriodStart, PeriodEnd: spec.PeriodEnd, Notes: spec.Notes,
	})
}

// ---- tests ----

// Validation runs before the pgx dispatch, so it's still unit-testable without a
// pool (the guard returns before upsertLegacyInvoicePgx is reached).
func TestUpsertLegacyInvoice_CompositionRequired(t *testing.T) {
	svc := NewLegacyInvoiceImportService(newFakeLegacyStore())
	spec := legacySpec(0)
	spec.TotalAmount = nil // neither lines nor total
	_, err := svc.UpsertLegacyInvoice(context.Background(), spec, UpsertOptions{IDMode: LegacyIDRegenerate})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "line items or a total")
}

func TestUpsertLegacyInvoice_LegacyIDRequired(t *testing.T) {
	svc := NewLegacyInvoiceImportService(newFakeLegacyStore())
	spec := legacySpec(200_000)
	spec.LegacyID = ""
	_, err := svc.UpsertLegacyInvoice(context.Background(), spec, UpsertOptions{IDMode: LegacyIDPreserve})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "legacy invoice id is required")
}

// resolveNumber is the preserve-mode number + collision resolver shared with the
// pgx write path (regenerate numbering is reserved in-tx via NextOnTx, not here).
func TestResolveNumber_Preserve_NoCollision(t *testing.T) {
	svc := NewLegacyInvoiceImportService(newFakeLegacyStore())
	num, err := svc.resolveNumber(context.Background(), legacySpec(150_000), UpsertOptions{IDMode: LegacyIDPreserve})
	require.NoError(t, err)
	assert.Equal(t, "FAC-2026-0001", num, "preserve keeps the legacy id verbatim")
}

func TestResolveNumber_Preserve_Collision(t *testing.T) {
	base := legacySpec(150_000)

	t.Run("error (default)", func(t *testing.T) {
		store := newFakeLegacyStore()
		store.byNumber[base.LegacyID] = &domain.Invoice{InvoiceNumber: base.LegacyID}
		svc := NewLegacyInvoiceImportService(store)
		_, err := svc.resolveNumber(context.Background(), base, UpsertOptions{IDMode: LegacyIDPreserve, OnCollision: CollisionError})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "already exists")
	})

	t.Run("suffix", func(t *testing.T) {
		store := newFakeLegacyStore()
		store.byNumber[base.LegacyID] = &domain.Invoice{InvoiceNumber: base.LegacyID}
		svc := NewLegacyInvoiceImportService(store)
		num, err := svc.resolveNumber(context.Background(), base, UpsertOptions{IDMode: LegacyIDPreserve, OnCollision: CollisionSuffix})
		require.NoError(t, err)
		assert.Equal(t, base.LegacyID+"-2", num)
	})

	t.Run("skip", func(t *testing.T) {
		store := newFakeLegacyStore()
		store.byNumber[base.LegacyID] = &domain.Invoice{InvoiceNumber: base.LegacyID}
		svc := NewLegacyInvoiceImportService(store)
		num, err := svc.resolveNumber(context.Background(), base, UpsertOptions{IDMode: LegacyIDPreserve, OnCollision: CollisionSkip})
		require.NoError(t, err)
		assert.Equal(t, "", num, "skip signals the caller to create nothing")
	})
}

// compose turns the spec's explicit lines into invoice items — shared by the
// pgx write path (build → compose → Send → persist).
func TestCompose_ExplicitLines(t *testing.T) {
	svc := NewLegacyInvoiceImportService(newFakeLegacyStore())
	spec := legacySpec(0)
	spec.TotalAmount = nil
	spec.Lines = []LegacyInvoiceLine{
		{Code: "prepaid_rent", Kind: domain.LineKindPrepaidRent, Description: "Avance", Quantity: 2, UnitPrice: xof(200_000)},
		{Code: "deposit", Kind: domain.LineKindDeposit, Description: "Caution", Quantity: 2, UnitPrice: xof(200_000)},
	}

	inv := importedFromSpec(spec, "INV-TEST-0001")
	require.NoError(t, svc.compose(inv, spec))
	require.NoError(t, inv.Send(spec.IssueDate, spec.ClientEmail, spec.By))

	assert.Len(t, inv.Items, 2)
	assert.Equal(t, int64(800_000), inv.TotalAmount.Amount)
	assert.Equal(t, domain.InvoiceStatusSent, inv.Status, "imported invoice is issued")
	assert.Equal(t, int64(0), inv.PaidAmount.Amount, "paid state only via settlement")
	// An unpaid imported invoice is fully outstanding = arrears-ready (IF-7).
	assert.Equal(t, int64(800_000), inv.OutstandingAmount.Amount)
}
