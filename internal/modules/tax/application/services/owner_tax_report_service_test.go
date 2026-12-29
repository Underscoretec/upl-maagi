package services

import (
	"archive/zip"
	"bytes"
	"context"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

type fakeReportRepo struct {
	records   map[string]interfaces.OwnerTaxReportRecord
	owners    []interfaces.ReportOwner
	setAsides []interfaces.ReportSetAside
	numbers   map[sharedDomain.ID]string
	years     []int
}

func (f *fakeReportRepo) SetAsidesByMonth(context.Context, sharedDomain.ID, sharedDomain.ID, int) ([]interfaces.ReportSetAside, error) {
	return f.setAsides, nil
}
func (f *fakeReportRepo) OwnersWithTaxFiles(_ context.Context, _ sharedDomain.ID, _ int, keys []string) ([]interfaces.ReportOwner, error) {
	out := []interfaces.ReportOwner{}
	for _, o := range f.owners {
		for _, r := range f.records {
			for _, k := range keys {
				if r.OwnerID == o.OwnerID && r.PeriodKey == k {
					o.Reported = true
				}
			}
		}
		out = append(out, o)
	}
	return out, nil
}
func (f *fakeReportRepo) Claim(_ context.Context, r interfaces.OwnerTaxReportRecord) (bool, error) {
	if f.records == nil {
		f.records = map[string]interfaces.OwnerTaxReportRecord{}
	}
	key := r.OwnerID.String() + "|" + r.PeriodKey
	if _, ok := f.records[key]; ok {
		return false, nil
	}
	f.records[key] = r
	return true, nil
}
func (f *fakeReportRepo) SetDocument(_ context.Context, _, id sharedDomain.ID, doc *sharedDomain.ID, sentAt *time.Time, sentTo string) error {
	for k, r := range f.records {
		if r.ID == id {
			r.DocumentID, r.SentAt, r.SentTo = doc, sentAt, sentTo
			f.records[k] = r
		}
	}
	return nil
}
func (f *fakeReportRepo) Release(_ context.Context, _, id sharedDomain.ID) error {
	for k, r := range f.records {
		if r.ID == id && r.DocumentID == nil {
			delete(f.records, k)
		}
	}
	return nil
}
func (f *fakeReportRepo) Get(_ context.Context, _, id sharedDomain.ID) (*interfaces.OwnerTaxReportRecord, error) {
	for _, r := range f.records {
		if r.ID == id {
			cp := r
			return &cp, nil
		}
	}
	return nil, nil
}
func (f *fakeReportRepo) List(_ context.Context, _, ownerID sharedDomain.ID) ([]interfaces.OwnerTaxReportRecord, error) {
	var out []interfaces.OwnerTaxReportRecord
	for _, r := range f.records {
		if r.OwnerID == ownerID {
			out = append(out, r)
		}
	}
	return out, nil
}
func (f *fakeReportRepo) ReceiptNumbers(context.Context, sharedDomain.ID, []sharedDomain.ID) (map[sharedDomain.ID]string, error) {
	return f.numbers, nil
}

func (f *fakeReportRepo) LatestTaxFileYear(_ context.Context, _ sharedDomain.ID, _ *sharedDomain.ID, maxYear int) (int, error) {
	best := 0
	for _, y := range f.years {
		if y <= maxYear && y > best {
			best = y
		}
	}
	return best, nil
}

type fakeRegister struct{ rows []RegisterRowResponse }

func (f fakeRegister) Register(_ context.Context, _ sharedDomain.ID, _ string, q RegisterQuery) (*RegisterResponse, error) {
	out := &RegisterResponse{FiscalYear: q.FiscalYear}
	for _, r := range f.rows {
		if q.OwnerID == nil || r.Owner.ID == *q.OwnerID {
			out.Rows = append(out.Rows, r)
		}
	}
	return out, nil
}

type fakeReportFiles struct{ files []OwnerTaxFileResponse }

func (f fakeReportFiles) ListFiles(context.Context, sharedDomain.ID, sharedDomain.ID, *int) ([]OwnerTaxFileResponse, error) {
	return f.files, nil
}

type fakeRenderer struct{ printed []OwnerTaxReportRender }

func (r *fakeRenderer) RenderTaxReport(_ context.Context, req OwnerTaxReportRender) (*GenerateOwnerStatementResponse, error) {
	r.printed = append(r.printed, req)
	return &GenerateOwnerStatementResponse{DocumentID: sharedDomain.NewID(), Status: "ready", PDFDownloadURL: "https://files.example.test/report.pdf"}, nil
}
func (r *fakeRenderer) TaxReportPDFURL(context.Context, sharedDomain.ID, sharedDomain.ID) (string, error) {
	return "https://files.example.test/report.pdf", nil
}

type fakeReportNotifier struct{ sent []OwnerTaxReportNotice }

func (n *fakeReportNotifier) NotifyTaxReport(_ context.Context, r OwnerTaxReportNotice) (string, error) {
	n.sent = append(n.sent, r)
	return "owner@example.test", nil
}

type fakeAgency struct{}

func (fakeAgency) AgencyNameAndLanguage(context.Context, sharedDomain.ID) (string, string, error) {
	return "Agence Plateau", "fr", nil
}

func reportFixture(now time.Time) (*OwnerTaxReportService, *fakeReportRepo, *fakeRenderer, *fakeReportNotifier, sharedDomain.ID, sharedDomain.ID) {
	owner, company := sharedDomain.NewID(), sharedDomain.NewID()
	dossier, receipt := sharedDomain.NewID(), sharedDomain.NewID()
	prev := int64(280_000)
	due := time.Date(2026, 6, 30, 0, 0, 0, 0, time.UTC)
	rows := []RegisterRowResponse{
		{DossierID: dossier, Owner: RegisterOwner{ID: owner, Name: "Owner A", Salutation: "mrs", Code: "OWN-A"}, TaxpayerType: "individual", AssetLabel: "Villa",
			Properties: []DossierPropertyResponse{{Title: "Villa A"}}, Currency: "XOF", Assessed: 300_000, NoticeCount: 1,
			Paid: RegisterPaid{Total: 150_000, FromReserve: 150_000, CreditsWithholding: 10_000}, Remaining: 140_000, ReserveAvailable: 40_000,
			NextDueDate: &due, NextDueAmount: 75_000, Reasons: []string{DelayReserveShort}, OwnerNote: "Relance faite."},
		{DossierID: sharedDomain.NewID(), Owner: RegisterOwner{ID: owner, Name: "Owner A", Code: "OWN-A"}, TaxpayerType: "individual",
			AssetLabel: "Land", Currency: "XOF", NoticeCount: 0, PreviousAssessed: &prev, ReserveAvailable: 40_000},
		{DossierID: sharedDomain.NewID(), Owner: RegisterOwner{ID: company, Name: "SCI B"}, TaxpayerType: "legal_entity", Currency: "XOF", Assessed: 1_000},
	}
	files := []OwnerTaxFileResponse{{ID: dossier, Payments: []OwnerTaxPaymentResponse{
		{Date: time.Date(2026, 3, 15, 0, 0, 0, 0, time.UTC), Amount: 150_000, Source: OwnerTaxSourceAgency, ReceiptID: &receipt}}}}
	repo := &fakeReportRepo{numbers: map[sharedDomain.ID]string{receipt: "Q-778"},
		owners: []interfaces.ReportOwner{{OwnerID: owner}, {OwnerID: company, LegalEntity: true}},
		setAsides: []interfaces.ReportSetAside{{Month: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), Amount: 25_000, Currency: "XOF"},
			{Month: time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC), Amount: 15_000, Shortfall: 10_000, Currency: "XOF"}}}
	renderer, notifier := &fakeRenderer{}, &fakeReportNotifier{}
	svc := NewOwnerTaxReportService(repo, fakeRegister{rows: rows}, fakeReportFiles{files: files}, nil,
		func(context.Context, sharedDomain.ID) string { return "CI" }, fakeAgency{}).WithRenderer(renderer).WithNotifier(notifier, nil)
	svc.now = func() time.Time { return now }
	return svc, repo, renderer, notifier, owner, company
}

func TestOwnerTaxReport_BuildFromTheRecords(t *testing.T) {
	svc, _, _, _, owner, _ := reportFixture(time.Date(2026, 4, 2, 6, 0, 0, 0, time.UTC))
	r, err := svc.Build(context.Background(), sharedDomain.NewID(), owner, 2026)
	require.NoError(t, err)
	require.Len(t, r.Files, 2, "the owner's tax files only")
	assert.Equal(t, "Owner A", r.OwnerName)
	assert.Equal(t, OwnerTaxReportQuarterly, r.Schedule)
	assert.Equal(t, int64(580_000), r.Totals.Assessed, "the land counts last year's amount as its estimate")
	assert.True(t, r.Files[1].Estimated)
	assert.Equal(t, int64(10_000), r.Totals.Credits)
	assert.Equal(t, int64(40_000), r.ReserveAvailable, "the owner's reserve once")
	assert.Equal(t, int64(40_000), r.SetAsideTotal)
	require.Len(t, r.Files[0].Payments, 1)
	assert.Equal(t, "Q-778", r.Files[0].Payments[0].ReceiptNumber)
	require.Len(t, r.NextDue, 1)

	assert.Equal(t, "mrs", r.OwnerSalutation)
	data := ReportTemplateData(r, "Agence Plateau", "fr")
	assert.Equal(t, "Mme Owner A", data["owner_name"], "the owner with their title, as on every document")
	assert.Equal(t, "Mrs Owner A", ReportTemplateData(r, "Agence Plateau", "en")["owner_name"])
	files := data["files"].([]map[string]interface{})
	assert.Equal(t, []string{"L'argent mis de côté ne couvre pas encore l'échéance."}, files[0]["reasons"])
	assert.Equal(t, "Payé par l'agence", files[0]["payments"].([]map[string]interface{})[0]["source"])
	assert.Equal(t, "février 2026", data["set_asides"].([]map[string]interface{})[1]["month"])
}

func TestReportPeriodDue(t *testing.T) {
	d := func(y, m, day int) time.Time { return time.Date(y, time.Month(m), day, 6, 0, 0, 0, time.UTC) }
	cases := []struct {
		day      time.Time
		schedule string
		key      string
		year     int
	}{
		{d(2026, 3, 31), OwnerTaxReportQuarterly, "", 0}, // the quarter's last day is not over
		{d(2026, 4, 1), OwnerTaxReportQuarterly, "2026-Q1", 2026},
		{d(2026, 4, 7), OwnerTaxReportQuarterly, "2026-Q1", 2026},
		{d(2026, 4, 8), OwnerTaxReportQuarterly, "", 0},
		{d(2026, 4, 1), OwnerTaxReportHalfYearly, "", 0},
		{d(2026, 12, 31), OwnerTaxReportQuarterly, "", 0}, // 2026 closes the day after
		{d(2027, 1, 1), OwnerTaxReportQuarterly, "2026-Q4", 2026},
		{d(2027, 1, 7), OwnerTaxReportHalfYearly, "2026-H2", 2026},
		{d(2027, 1, 8), OwnerTaxReportHalfYearly, "", 0},
		{d(2026, 7, 2), OwnerTaxReportHalfYearly, "2026-H1", 2026},
		{d(2027, 1, 3), OwnerTaxReportQuarterly, "2026-Q4", 2026},
		{d(2027, 1, 3), OwnerTaxReportHalfYearly, "2026-H2", 2026},
		{d(2026, 5, 15), OwnerTaxReportQuarterly, "", 0},
	}
	for _, c := range cases {
		key, year := ReportPeriodDue(c.day, c.schedule)
		assert.Equal(t, c.key, key, "%s %s", c.day.Format("2006-01-02"), c.schedule)
		assert.Equal(t, c.year, year)
	}
}

func TestOwnerTaxReport_ScheduleSendsOncePerPeriod(t *testing.T) {
	ctx := context.Background()
	tenant := sharedDomain.NewID()
	// 2 April: the first quarter's report goes to individuals, not to legal entities.
	svc, repo, renderer, notifier, owner, _ := reportFixture(time.Date(2026, 4, 2, 6, 0, 0, 0, time.UTC))
	require.NoError(t, svc.RunSchedule(ctx, tenant))
	require.Len(t, notifier.sent, 1)
	assert.Equal(t, owner, notifier.sent[0].OwnerID)
	assert.Equal(t, "Agence Plateau", renderer.printed[0].Data["agency_name"])
	require.NoError(t, svc.RunSchedule(ctx, tenant))
	assert.Len(t, notifier.sent, 1, "once per period")
	rec := repo.records[owner.String()+"|2026-Q1"]
	require.NotNil(t, rec.SentAt)
	assert.Equal(t, "owner@example.test", rec.SentTo)

	// 2 July: the second quarter to individuals and the first half-year to legal entities.
	svc.now = func() time.Time { return time.Date(2026, 7, 2, 6, 0, 0, 0, time.UTC) }
	require.NoError(t, svc.RunSchedule(ctx, tenant))
	assert.Len(t, notifier.sent, 3)

	// On demand: printed every time, sent only when asked.
	res, err := svc.Generate(ctx, tenant, GenerateReportRequest{OwnerID: owner, FiscalYear: 2026}, sharedDomain.NewID())
	require.NoError(t, err)
	assert.Nil(t, res.SentAt)
	assert.Equal(t, "https://files.example.test/report.pdf", res.PDFURL)
	assert.Len(t, notifier.sent, 3)
	res, err = svc.Generate(ctx, tenant, GenerateReportRequest{OwnerID: owner, FiscalYear: 2026, Send: true}, sharedDomain.NewID())
	require.NoError(t, err)
	assert.NotNil(t, res.SentAt)
	_, err = svc.Generate(ctx, tenant, GenerateReportRequest{OwnerID: sharedDomain.NewID(), FiscalYear: 2026}, sharedDomain.NewID())
	assert.ErrorContains(t, err, domain.ErrCodeReportNoTaxFile)
	url, err := svc.PDFURL(ctx, tenant, owner, res.ID)
	require.NoError(t, err)
	assert.NotEmpty(t, url)
	_, err = svc.PDFURL(ctx, tenant, sharedDomain.NewID(), res.ID)
	assert.ErrorContains(t, err, domain.ErrCodeReportNotFound, "another owner's report")
}

type fakeFileReader struct{}

func (fakeFileReader) ReadFile(_ context.Context, id sharedDomain.ID) (OwnerTaxAttachment, error) {
	return OwnerTaxAttachment{Filename: "scan.pdf", ContentType: "application/pdf", Content: []byte("%PDF " + id.String())}, nil
}

func TestTaxDocumentService_DocumentPack(t *testing.T) {
	ctx := context.Background()
	svc, repo, _, _ := ownerTestService(time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC))
	tenant := sharedDomain.NewID()
	f := repo.facts
	repo.files = map[string]sharedDomain.ID{"statement:" + f.Statements[0].ID.String(): sharedDomain.NewID()}

	_, err := svc.DocumentPack(ctx, tenant, f.ProfileID, DocumentPackRequest{FromYear: 2026, Kinds: []string{"certificate"}})
	assert.ErrorContains(t, err, domain.ErrCodeDocumentPackEmpty)

	svc.WithFileReader(fakeFileReader{})
	pack, err := svc.DocumentPack(ctx, tenant, f.ProfileID, DocumentPackRequest{Language: "en"})
	require.NoError(t, err)
	assert.Equal(t, 1, pack.Files)
	assert.Equal(t, "property-tax-documents-2025-2026.zip", pack.Filename)
	zr, err := zip.NewReader(bytes.NewReader(pack.Content), int64(len(pack.Content)))
	require.NoError(t, err)
	names := map[string]string{}
	for _, zf := range zr.File {
		rc, err := zf.Open()
		require.NoError(t, err)
		b, _ := io.ReadAll(rc)
		rc.Close()
		names[zf.Name] = string(b)
	}
	assert.Contains(t, names, "2026/account-statement.pdf")
	contents := names["contents.txt"]
	assert.Contains(t, contents, "1 files in this pack")
	assert.Contains(t, contents, "Account statement 2025 — missing")
	assert.Contains(t, contents, "held without a file", "the 2026 notice has no file")
	assert.True(t, strings.Contains(contents, "Account statement 2026 — 2026/account-statement.pdf"))

	_, err = svc.MyDocumentPack(ctx, tenant, sharedDomain.NewID(), f.ProfileID, DocumentPackRequest{})
	assert.ErrorContains(t, err, domain.ErrCodeDocumentsTaxpayerUnknown, "another owner")
}

func TestOwnerTaxReport_DefaultYearIsTheLatestWithTaxFiles(t *testing.T) {
	ctx := context.Background()
	svc, repo, _, _, owner, _ := reportFixture(time.Date(2027, 1, 10, 8, 0, 0, 0, time.UTC))
	tenant := sharedDomain.NewID()
	y, err := svc.DefaultYear(ctx, tenant, &owner)
	require.NoError(t, err)
	assert.Equal(t, 2027, y, "no tax file at all: this year")
	repo.years = []int{2025, 2026}
	y, err = svc.DefaultYear(ctx, tenant, &owner)
	require.NoError(t, err)
	assert.Equal(t, 2026, y, "January 2027 before the 2027 tax files: still 2026")
	repo.years = append(repo.years, 2027, 2028)
	y, err = svc.DefaultYear(ctx, tenant, &owner)
	require.NoError(t, err)
	assert.Equal(t, 2027, y, "once 2027 is opened; never a future year")
}
