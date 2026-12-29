package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// portalRepoFake holds tax files and receipt files by owner, as the SQL scopes them.
type portalRepoFake struct {
	dossiers map[sharedDomain.ID][]sharedDomain.ID // by owner
	receipts map[sharedDomain.ID]map[sharedDomain.ID]*interfaces.OwnerReceiptFile
	years    []*int
}

func (r *portalRepoFake) ListOwnerDossierIDs(_ context.Context, _, ownerID sharedDomain.ID, fiscalYear *int) ([]sharedDomain.ID, error) {
	r.years = append(r.years, fiscalYear)
	return r.dossiers[ownerID], nil
}

func (r *portalRepoFake) VerifiedReceiptFile(_ context.Context, _, ownerID, receiptID sharedDomain.ID) (*interfaces.OwnerReceiptFile, error) {
	return r.receipts[ownerID][receiptID], nil
}

type portalDossiersFake struct {
	byID map[sharedDomain.ID]*DossierDetailResponse
}

func (d portalDossiersFake) GetDossier(_ context.Context, _, id sharedDomain.ID) (*DossierDetailResponse, error) {
	return d.byID[id], nil
}

type portalLinksFake struct {
	url string
	err error
	got sharedDomain.ID
}

func (l *portalLinksFake) FileURL(_ context.Context, id sharedDomain.ID, _ time.Duration) (string, error) {
	l.got = id
	return l.url, l.err
}

func money(v int64) sharedDomain.Money { return sharedDomain.Money{Amount: v, Currency: "XOF"} }

// aTaxFile is a tax file of one owner: 400 000 assessed over four instalments, one paid by the agency from the reserve
// (receipt verified), one by the owner (no receipt yet), a renter's withholding credit, and a statement's opening payment.
func aTaxFile(owner sharedDomain.ID, verifiedReceipt sharedDomain.ID) *DossierDetailResponse {
	d := &DossierDetailResponse{FiscalYear: 2026}
	d.ID = sharedDomain.NewID()
	d.Currency = "XOF"
	d.Taxpayer.OwnerID = owner
	d.Asset.Label = "Parcelle 12"
	d.Property = &DossierPropertyResponse{ID: sharedDomain.NewID(), Title: "Villa Cocody"}
	d.Totals = DossierTotalsResponse{Assessed: money(400_000), Outstanding: money(125_000)}
	sentAt := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	d.Payments = []TaxPaymentAllocationResponse{
		{ID: sharedDomain.NewID(), Status: "sent", Amount: 100_000, InstallmentNumber: 2, SentAt: &sentAt, ReceiptStatus: domain.ReceiptVerified, ReceiptID: &verifiedReceipt},
		{ID: sharedDomain.NewID(), Status: "planned", Amount: 999_999, InstallmentNumber: 3}, // a draft payment is not paid
		{ID: sharedDomain.NewID(), Status: "released", Amount: 888_888},
	}
	rcpt := sharedDomain.NewID()
	d.OutsidePayments = []OutsidePaymentResponse{
		{ID: sharedDomain.NewID(), Source: domain.PaymentSourceOwnerDirect, Amount: 50_000, InstallmentNumber: 1, PaymentDate: time.Date(2026, 11, 5, 0, 0, 0, 0, time.UTC),
			ReceiptStatus: domain.ReceiptReceived, ReceiptID: &rcpt, CountsAsPaid: true},
		{ID: sharedDomain.NewID(), Source: domain.PaymentSourceDgiStatement, Amount: 75_000, PaymentDate: time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC),
			ReceiptStatus: domain.ReceiptStatement, CountsAsPaid: true},
		{ID: sharedDomain.NewID(), Source: domain.PaymentSourceOwnerDirect, Amount: 11_111, CountsAsPaid: false}, // cancelled
	}
	d.Credits = []DossierCreditResponse{
		{ID: sharedDomain.NewID(), Source: domain.TaxCreditSourceRenterWithholding, Amount: money(50_000), CreatedAt: time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)},
		{ID: sharedDomain.NewID(), Source: domain.TaxCreditSourceRenterWithholding, Amount: money(77_777), Held: true}, // not applied
	}
	d.Obligations = []ObligationResponse{
		{Number: 1, Status: "paid", DueDate: time.Date(2026, 3, 15, 0, 0, 0, 0, time.UTC), Outstanding: money(0)},
		{Number: 3, Status: "overdue", DueDate: time.Date(2026, 9, 15, 0, 0, 0, 0, time.UTC), Outstanding: money(75_000)},
		{Number: 4, Status: "pending", DueDate: time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC), Outstanding: money(50_000)},
		{Number: 5, Status: "cancelled", DueDate: time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC), Outstanding: money(10_000)},
	}
	return d
}

func newPortalService(owner sharedDomain.ID, files ...*DossierDetailResponse) (*OwnerTaxPortalService, *portalRepoFake, *portalLinksFake) {
	repo := &portalRepoFake{dossiers: map[sharedDomain.ID][]sharedDomain.ID{}, receipts: map[sharedDomain.ID]map[sharedDomain.ID]*interfaces.OwnerReceiptFile{}}
	byID := map[sharedDomain.ID]*DossierDetailResponse{}
	for _, f := range files {
		byID[f.ID] = f
		repo.dossiers[f.Taxpayer.OwnerID] = append(repo.dossiers[f.Taxpayer.OwnerID], f.ID)
	}
	links := &portalLinksFake{url: "https://files.example.test/signed?x=1"}
	return NewOwnerTaxPortalService(repo, portalDossiersFake{byID: byID}, links), repo, links
}

func TestOwnerTaxPortal_FileShowsAssessedPaidBySourceRemainingAndNextDue(t *testing.T) {
	owner, receipt := sharedDomain.NewID(), sharedDomain.NewID()
	svc, _, _ := newPortalService(owner, aTaxFile(owner, receipt))

	files, err := svc.ListFiles(context.Background(), sharedDomain.NewID(), owner, nil)
	require.NoError(t, err)
	require.Len(t, files, 1)
	f := files[0]

	assert.Equal(t, 2026, f.FiscalYear)
	assert.Equal(t, "Villa Cocody", f.PropertyLabel)
	assert.Equal(t, "Parcelle 12", f.AssetLabel)
	assert.Equal(t, int64(400_000), f.Assessed)
	assert.Equal(t, OwnerTaxPaidResponse{FromReserve: 100_000, ByOwner: 50_000, RenterWithholding: 50_000, Statement: 75_000, Total: 275_000}, f.Paid,
		"sent payments, the owner's counted payments, applied credits and the statement; not drafts, cancelled payments or held credits")
	assert.Equal(t, int64(125_000), f.Remaining)
	require.NotNil(t, f.NextDue)
	assert.Equal(t, time.Date(2026, 9, 15, 0, 0, 0, 0, time.UTC), f.NextDue.DueDate, "the earliest instalment not paid (cancelled ones are not)")
	assert.Equal(t, int64(75_000), f.NextDue.Amount)
}

// Payments are listed newest first, each with its source; only a VERIFIED receipt is exposed by id.
func TestOwnerTaxPortal_PaymentsCarryReceiptIDOnlyWhenVerified(t *testing.T) {
	owner, verified := sharedDomain.NewID(), sharedDomain.NewID()
	svc, _, _ := newPortalService(owner, aTaxFile(owner, verified))

	files, err := svc.ListFiles(context.Background(), sharedDomain.NewID(), owner, nil)
	require.NoError(t, err)
	payments := files[0].Payments
	require.Len(t, payments, 4)

	assert.Equal(t, OwnerTaxSourceAgency, payments[0].Source, "newest first: the agency's of 10 December")
	assert.Equal(t, domain.ReceiptVerified, payments[0].ReceiptStatus)
	require.NotNil(t, payments[0].ReceiptID)
	assert.Equal(t, verified, *payments[0].ReceiptID)

	assert.Equal(t, OwnerTaxSourceOwner, payments[1].Source)
	assert.Equal(t, domain.ReceiptReceived, payments[1].ReceiptStatus)
	assert.Nil(t, payments[1].ReceiptID, "a receipt that is only received is not opened by the owner")

	assert.Equal(t, OwnerTaxSourceRenterWithholding, payments[2].Source)
	assert.Equal(t, OwnerTaxSourceStatement, payments[3].Source)
	for _, p := range payments[2:] {
		assert.Nil(t, p.ReceiptID)
	}
}

// Another owner's tax files are not visible, and the year filter reaches the query.
func TestOwnerTaxPortal_OtherOwnersFilesAreNotVisible(t *testing.T) {
	mine, theirs := sharedDomain.NewID(), sharedDomain.NewID()
	svc, repo, _ := newPortalService(mine, aTaxFile(mine, sharedDomain.NewID()), aTaxFile(theirs, sharedDomain.NewID()))

	year := 2026
	files, err := svc.ListFiles(context.Background(), sharedDomain.NewID(), mine, &year)
	require.NoError(t, err)
	require.Len(t, files, 1)
	require.NotNil(t, repo.years[0])
	assert.Equal(t, 2026, *repo.years[0])

	none, err := svc.ListFiles(context.Background(), sharedDomain.NewID(), sharedDomain.NewID(), nil)
	require.NoError(t, err)
	assert.Empty(t, none)
	assert.NotNil(t, none, "an owner with no tax file gets [] and not null")
}

// Even if the list named another owner's tax file, it is dropped.
func TestOwnerTaxPortal_FileOfAnotherTaxpayerIsDropped(t *testing.T) {
	mine, theirs := sharedDomain.NewID(), sharedDomain.NewID()
	foreign := aTaxFile(theirs, sharedDomain.NewID())
	svc, repo, _ := newPortalService(mine)
	svc.dossiers = portalDossiersFake{byID: map[sharedDomain.ID]*DossierDetailResponse{foreign.ID: foreign}}
	repo.dossiers[mine] = []sharedDomain.ID{foreign.ID}

	files, err := svc.ListFiles(context.Background(), sharedDomain.NewID(), mine, nil)
	require.NoError(t, err)
	assert.Empty(t, files)
}

// A file with nothing left has no next due date; a file with no payment lists [] payments.
func TestOwnerTaxPortal_SettledFileAndNoPayments(t *testing.T) {
	owner := sharedDomain.NewID()
	d := &DossierDetailResponse{FiscalYear: 2025}
	d.ID, d.Currency = sharedDomain.NewID(), "XOF"
	d.Taxpayer.OwnerID = owner
	d.Asset.Label = "Parcelle 7"
	d.Obligations = []ObligationResponse{{Number: 1, Status: "paid", Outstanding: money(0)}}
	svc, _, _ := newPortalService(owner, d)

	files, err := svc.ListFiles(context.Background(), sharedDomain.NewID(), owner, nil)
	require.NoError(t, err)
	require.Len(t, files, 1)
	assert.Nil(t, files[0].NextDue)
	assert.NotNil(t, files[0].Payments)
	assert.Empty(t, files[0].Payments)
	assert.Equal(t, "Parcelle 7", files[0].PropertyLabel, "without a property the asset's label")
}

// --- the receipt file -------------------------------------------------------------------------------------------

func TestOwnerTaxPortal_ReceiptFileOnlyForAVerifiedReceiptOfTheOwner(t *testing.T) {
	owner, other, receipt, file := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	svc, repo, links := newPortalService(owner)
	// The query (fake) answers only for a verified receipt covering the asking owner.
	repo.receipts[owner] = map[sharedDomain.ID]*interfaces.OwnerReceiptFile{receipt: {ReceiptID: receipt, FileID: file, Number: "Q-778"}}
	tenant := sharedDomain.NewID()

	res, err := svc.ReceiptFile(context.Background(), tenant, owner, receipt)
	require.NoError(t, err)
	assert.Equal(t, "https://files.example.test/signed?x=1", res.URL)
	assert.Equal(t, 3600, res.ExpiresIn)
	assert.Equal(t, "Q-778", res.Number)
	assert.Equal(t, file, links.got)

	// Another owner, an unknown receipt, or a receipt that is not verified (the query returns nothing): not found.
	for name, owner := range map[string]sharedDomain.ID{"another owner": other} {
		_, err := svc.ReceiptFile(context.Background(), tenant, owner, receipt)
		assertReceiptNotFound(t, err, name)
	}
	_, err = svc.ReceiptFile(context.Background(), tenant, owner, sharedDomain.NewID())
	assertReceiptNotFound(t, err, "unknown receipt")
}

func TestOwnerTaxPortal_ReceiptFileNotFoundWhenTheFileIsGone(t *testing.T) {
	owner, receipt, file := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	svc, repo, links := newPortalService(owner)
	repo.receipts[owner] = map[sharedDomain.ID]*interfaces.OwnerReceiptFile{receipt: {ReceiptID: receipt, FileID: file, Number: "Q-1"}}

	links.err = sharedDomain.NewNotFoundError("file", file.String())
	_, err := svc.ReceiptFile(context.Background(), sharedDomain.NewID(), owner, receipt)
	assertReceiptNotFound(t, err, "file removed")

	links.err = errors.New("storage down")
	_, err = svc.ReceiptFile(context.Background(), sharedDomain.NewID(), owner, receipt)
	require.Error(t, err)
	var fe *domain.FiscalError
	assert.False(t, errors.As(err, &fe), "a storage failure is not reported as a missing receipt")

	noFiles := NewOwnerTaxPortalService(repo, portalDossiersFake{}, nil)
	_, err = noFiles.ReceiptFile(context.Background(), sharedDomain.NewID(), owner, receipt)
	assertReceiptNotFound(t, err, "files module unavailable")
}

func assertReceiptNotFound(t *testing.T, err error, why string) {
	t.Helper()
	var fe *domain.FiscalError
	require.True(t, errors.As(err, &fe), why)
	assert.Equal(t, domain.ErrCodeReceiptNotFound, fe.Code, why)
}
