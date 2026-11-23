//go:build integration

package integration_tests

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialDomain "maagi/internal/modules/financial/domain"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// #6 — invoice-settlement lost-update regression.
//
// The async avis/PDF render is triggered by invoice.created: it loads the
// invoice (then unpaid) and, seconds later (after the Documents module + S3
// upload), writes the generated PDF path back onto the invoice. In production a
// settlement landed in that window — allocation + invoice settle (status=paid,
// outstanding=0) committed — and then the render finished and saved its STALE
// snapshot back via a full-aggregate Update, reverting the invoice to
// 'sent'/unpaid while stamping pdf_generated_at == updated_at. Net effect: the
// agency recorded a cash payment but the invoice stayed Overdue / 0 collected
// (the lease activated anyway).
//
// The fix: the render path persists ONLY the metadata column
// (InvoiceRepository.UpdateMetadata), so the settlement's state can never be
// clobbered by a stale snapshot. These two tests pin both halves: the targeted
// write preserves the settlement, and the full Save (the old path) does not.

// stalePDFSnapshotMeta is the metadata the render would stamp on completion.
const stalePDFSnapshotMeta = `{"pdf_path":"s3://maagi-documents/avis.pdf","pdf_generator":"documents_module"}`

// TestInvoicePDFInfo_MetadataOnly_PreservesSettlement is the regression guard:
// UpdateMetadata applied from a STALE (pre-settlement) snapshot records the PDF
// path WITHOUT reverting the settled status/outstanding.
func TestInvoicePDFInfo_MetadataOnly_PreservesSettlement(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, actorID)
	inv := seedIssuedInvoice(t, db, tenantID, clientID, leaseID, propertyID, actorID, 300_000, "XOF")

	repo := financialRepos.NewInvoiceRepository(sharedPilotPool)
	concrete := repo.(*financialRepos.InvoiceRepository)
	ctx := database.ContextWithTenant(context.Background(), tenantID.String())

	// The render loads the invoice NOW (unpaid) and holds this snapshot.
	stale, err := repo.GetByID(ctx, inv.ID)
	require.NoError(t, err)
	require.Equal(t, financialDomain.InvoiceStatusSent, stale.Status)

	// Meanwhile, a settlement settles the invoice fully (on a FRESH load).
	settleInvoiceFully(t, repo, ctx, inv.ID, actorID)

	// The render completes and records the PDF path from the STALE snapshot —
	// but via the metadata-only path.
	stale.Metadata = sharedDomain.JSONRaw(stalePDFSnapshotMeta)
	require.NoError(t, concrete.UpdateMetadata(ctx, stale.ID, tenantID, actorID, stale.Metadata))

	reloaded, err := repo.GetByID(ctx, inv.ID)
	require.NoError(t, err)
	assert.Equal(t, financialDomain.InvoiceStatusPaid, reloaded.Status,
		"settlement must survive the async PDF-info write (regression #6)")
	assert.Equal(t, int64(0), reloaded.OutstandingAmount.Amount,
		"outstanding must stay 0 after settlement")
	assert.Contains(t, string(reloaded.Metadata), "pdf_path",
		"PDF path must still be recorded")
}

// TestInvoiceFullUpdate_StaleSnapshot_ClobbersSettlement documents the bug the
// fix removes: a full-aggregate Save of a stale snapshot DOES revert the
// settlement. This is exactly what the render path used to do.
func TestInvoiceFullUpdate_StaleSnapshot_ClobbersSettlement(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, actorID)
	inv := seedIssuedInvoice(t, db, tenantID, clientID, leaseID, propertyID, actorID, 300_000, "XOF")

	repo := financialRepos.NewInvoiceRepository(sharedPilotPool)
	ctx := database.ContextWithTenant(context.Background(), tenantID.String())

	stale, err := repo.GetByID(ctx, inv.ID)
	require.NoError(t, err)

	settleInvoiceFully(t, repo, ctx, inv.ID, actorID)

	// Old render behaviour: full Save of the stale (unpaid) snapshot.
	stale.Metadata = sharedDomain.JSONRaw(stalePDFSnapshotMeta)
	require.NoError(t, repo.Update(ctx, stale))

	reloaded, err := repo.GetByID(ctx, inv.ID)
	require.NoError(t, err)
	assert.Equal(t, financialDomain.InvoiceStatusSent, reloaded.Status,
		"a full Save of a stale snapshot clobbers the settlement — the #6 bug the fix avoids")
	assert.Equal(t, int64(300_000), reloaded.OutstandingAmount.Amount)
}

// settleInvoiceFully loads the invoice fresh, applies a full settlement, and
// persists it — the settlement write that the render must not clobber.
func settleInvoiceFully(t *testing.T, repo financialDomain.InvoiceRepository, ctx context.Context, invoiceID, by sharedDomain.ID) {
	t.Helper()
	fresh, err := repo.GetByID(ctx, invoiceID)
	require.NoError(t, err)
	res, err := fresh.ApplySettlement(
		sharedDomain.NewMoneyFromMinorUnits(300_000, "XOF"), time.Now().UTC(), by)
	require.NoError(t, err)
	require.Equal(t, int64(300_000), res.Applied.Amount)
	require.Equal(t, financialDomain.InvoiceStatusPaid, fresh.Status)
	require.NoError(t, repo.Update(ctx, fresh))
}
