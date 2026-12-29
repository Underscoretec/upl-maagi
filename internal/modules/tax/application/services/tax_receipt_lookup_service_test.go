package services

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// Every value is invented. The country's reading of the link and of the document is a fake: the real one is the
// country pack's, tested there.

type fakeLookup struct {
	parsed domain.ParsedReceipt
	err    error
}

func (fakeLookup) AllowedHost() string { return "dgi.test" }
func (fakeLookup) ParseLink(raw string) (domain.ReceiptLink, bool) {
	const p = "https://dgi.test/r/"
	if !strings.HasPrefix(raw, p) || len(raw) == len(p) {
		return domain.ReceiptLink{}, false
	}
	return domain.ReceiptLink{Number: strings.TrimPrefix(raw, p), Canonical: raw}, true
}
func (fakeLookup) OfficialDocumentURL(l domain.ReceiptLink) string { return l.Canonical + "/direct/1" }
func (f fakeLookup) ParseReceipt(string) (domain.ParsedReceipt, error) {
	return f.parsed, f.err
}

type fakeFetcher struct {
	pdf   []byte
	err   error
	calls int
	urls  []string
}

func (f *fakeFetcher) Fetch(_ context.Context, url, host string) ([]byte, error) {
	f.calls++
	f.urls = append(f.urls, url+"|"+host)
	return f.pdf, f.err
}

type fakeDocs struct {
	candidates []string
	text       string
}

func (f fakeDocs) QRCandidates([]byte) ([]string, error) { return f.candidates, nil }
func (f fakeDocs) PDFText([]byte) (string, error)        { return f.text, nil }

type fakeFileStore struct {
	stored []string
	id     sharedDomain.ID
}

func (f *fakeFileStore) Read(context.Context, sharedDomain.ID, sharedDomain.ID) ([]byte, error) {
	return []byte("photo"), nil
}
func (f *fakeFileStore) StorePDF(_ context.Context, _, _, _ sharedDomain.ID, name string, _ []byte) (sharedDomain.ID, error) {
	f.stored = append(f.stored, name)
	return f.id, nil
}

type fakeSettings struct{ on bool }

func (f *fakeSettings) Enabled(context.Context, sharedDomain.ID) bool { return f.on }

type fakeQueue struct{ jobs []sharedDomain.ID }

func (f *fakeQueue) EnqueueLookup(_ context.Context, _, id sharedDomain.ID) error {
	f.jobs = append(f.jobs, id)
	return nil
}

type fakeReceiptNotifier struct {
	statuses []string
	dossiers [][]sharedDomain.ID
}

func (f *fakeReceiptNotifier) ReceiptChanged(_ context.Context, _, _ sharedDomain.ID, status string, d []sharedDomain.ID) {
	f.statuses = append(f.statuses, status)
	f.dossiers = append(f.dossiers, d)
}

// lookupProfiles holds the taxpayer profiles with their account numbers.
type lookupProfiles struct{ numbers map[sharedDomain.ID]string }

func (l lookupProfiles) GetByID(_ context.Context, _, id sharedDomain.ID) (*domain.PropertyTaxAccount, error) {
	n, ok := l.numbers[id]
	if !ok {
		return nil, nil
	}
	p := &domain.PropertyTaxAccount{JurisdictionCode: "CI"}
	p.ID = id
	if n != "" {
		p.AccountNumberEncrypted = []byte("encrypted")
	}
	return p, nil
}

func (l lookupProfiles) DecryptAccountNumber(a *domain.PropertyTaxAccount) error {
	a.AccountNumber = l.numbers[a.ID]
	return nil
}

type lookupHarness struct {
	*receiptHarness
	lookup   *fakeLookup
	fetcher  *fakeFetcher
	files    *fakeFileStore
	settings *fakeSettings
	queue    *fakeQueue
	notifier *fakeReceiptNotifier
	svc      *ReceiptLookupService
	profile  sharedDomain.ID
	photo    sharedDomain.ID
	pdfFile  sharedDomain.ID
}

const lookupLink = "https://dgi.test/r/QUIT-INVENTED-1"

func newLookupHarness(t *testing.T) *lookupHarness {
	rh := newReceiptHarness(t)
	h := &lookupHarness{receiptHarness: rh, fetcher: &fakeFetcher{pdf: []byte("%PDF-1.4 invented")}, files: &fakeFileStore{id: sharedDomain.NewID()},
		settings: &fakeSettings{on: true}, queue: &fakeQueue{}, notifier: &fakeReceiptNotifier{}, profile: sharedDomain.NewID(), photo: sharedDomain.NewID()}
	h.pdfFile = h.files.id
	h.lookup = &fakeLookup{parsed: domain.ParsedReceipt{
		Number: "QUIT-INVENTED-1", Date: time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC), PostCode: "908", PayerID: "1234567X", PayerName: "KOFFI EXEMPLE AMANI",
		PaymentMode: "Espèces", Reference: "ESP-INVENTED", Amount: 150000,
		Rows: []domain.ParsedReceiptRow{
			{Tax: "IFON", Period: "2026", ArticleNumber: "2026000000011", Amount: 100000},
			{Tax: "IFON", Period: "2026", ArticleNumber: "2026000000022", Amount: 50000},
		}}}
	lookups := func(country string) (domain.ReceiptLookup, bool) {
		if country == "CI" {
			return h.lookup, true
		}
		return nil, false
	}
	country := func(context.Context, sharedDomain.ID) string { return "CI" }
	h.svc = NewReceiptLookupService(rh.repo, lookupProfiles{numbers: map[sharedDomain.ID]string{h.profile: "1234567 X"}}, passTx{}, rh.events, lookups, country,
		h.fetcher, fakeDocs{candidates: []string{"not a link", lookupLink}, text: "text"}, h.files, h.settings, h.queue).
		WithNotifier(h.notifier).WithCurrencies(ciCurrency)
	rh.receipts.WithReader(h.svc).WithLinkReader(h.svc)
	return h
}

// sentAllocation adds a sent allocation of the profile's tax file whose notice carries the article number.
func (h *lookupHarness) sentAllocation(article, post string, amount int64) sharedDomain.ID {
	id := h.allocation(h.owner, "sent", post, amount)
	a := h.repo.allocations[id]
	a.article = article
	a.profile = &h.profile
	return id
}

// upload records a receipt from its file alone, as the agency does with a photo of the receipt.
func (h *lookupHarness) upload() *ReceiptResponse {
	return h.mustCreate(CreateReceiptRequest{FileID: &h.photo})
}

func (h *lookupHarness) process(id sharedDomain.ID, attempt, max int) error {
	return h.svc.Process(context.Background(), h.mem.tenant, id, attempt, max)
}

func (h *lookupHarness) get(id sharedDomain.ID) *ReceiptResponse {
	res, err := h.receipts.Get(context.Background(), h.mem.tenant, id)
	require.NoError(h.t, err)
	return res
}

func TestReceiptLookup_QRLinkIsReadAtOnceAndTheLookupQueued(t *testing.T) {
	h := newLookupHarness(t)
	res := h.upload()
	assert.Equal(t, domain.ReceiptStatusReading, res.Status)
	assert.Equal(t, lookupLink, res.DgiLink)
	assert.Equal(t, "QUIT-INVENTED-1", res.Number, "the number is pre-filled from the link")
	assert.Equal(t, []sharedDomain.ID{res.ID}, h.queue.jobs)
	assert.Zero(t, h.fetcher.calls, "nothing is fetched while recording")
}

func TestReceiptLookup_NumberTypedMustBeTheLinks(t *testing.T) {
	h := newLookupHarness(t)
	_, err := h.create(CreateReceiptRequest{FileID: &h.photo, Number: "OTHER-1"})
	var fe *domain.FiscalError
	require.True(t, errors.As(err, &fe))
	assert.Equal(t, "tax.receipt.link_number_mismatch", fe.Code)

	res, err := h.create(CreateReceiptRequest{FileID: &h.photo, Number: "quit-invented-1"})
	require.NoError(t, err, "the same number in another case is the same number")
	assert.Equal(t, domain.ReceiptStatusReading, res.Status)
}

func TestReceiptLookup_OffMeansNoJob(t *testing.T) {
	h := newLookupHarness(t)
	h.settings.on = false
	res := h.upload()
	assert.Equal(t, domain.ReceiptStatusToComplete, res.Status)
	assert.Equal(t, lookupLink, res.DgiLink, "the link is kept for later")
	assert.Equal(t, "QUIT-INVENTED-1", res.Number)
	assert.Empty(t, h.queue.jobs)

}

func TestReceiptLookup_PaymentsTypedMeansNoLookup(t *testing.T) {
	h := newLookupHarness(t)
	a := h.sentAllocation("2026000000011", "", 100000)
	got := h.mustCreate(CreateReceiptRequest{FileID: &h.photo, Number: "QUIT-INVENTED-1", ReceiptDate: "2026-12-10", Amount: 100000, Payments: []ReceiptPaymentRequest{alloc(a)}})
	assert.Equal(t, domain.ReceiptStatusReceived, got.Status, "the agency matched the payments itself")
	assert.Equal(t, lookupLink, got.DgiLink)
	assert.Empty(t, h.queue.jobs)
}

func TestReceiptLookup_EveryRowMatchedMakesItVerifiedByTheDGI(t *testing.T) {
	h := newLookupHarness(t)
	a1 := h.sentAllocation("2026000000011", "", 100000)
	a2 := h.sentAllocation("2026000000022", "908", 50000)
	res := h.upload()

	require.NoError(t, h.process(res.ID, 1, 3))
	got := h.get(res.ID)
	assert.Equal(t, domain.ReceiptStatusVerified, got.Status)
	assert.Equal(t, domain.ReceiptVerifiedByDGI, got.VerifiedSource)
	assert.Nil(t, got.VerifiedBy)
	assert.Equal(t, "908", got.AccountingPost)
	assert.Equal(t, "KOFFI EXEMPLE AMANI", got.PayerName)
	assert.Equal(t, "Espèces", got.PaymentMode)
	assert.Equal(t, "ESP-INVENTED", got.PaymentReference)
	assert.Equal(t, int64(150000), got.Amount)
	assert.Equal(t, "XOF", got.Currency)
	require.NotNil(t, got.ReceiptDate)
	assert.Equal(t, "2026-12-10", *got.ReceiptDate)
	assert.Len(t, got.Lines, 2)
	assert.Equal(t, int64(0), got.Gap)
	assert.Empty(t, got.LookupError)
	assert.Empty(t, got.LookupIssues)
	require.NotNil(t, got.FileID)
	assert.Equal(t, h.pdfFile, *got.FileID, "the official PDF is the receipt's file")
	require.NotNil(t, got.PhotoFileID)
	assert.Equal(t, h.photo, *got.PhotoFileID, "the photo is kept")
	require.NotNil(t, got.TaxpayerProfileID)
	assert.Equal(t, h.profile, *got.TaxpayerProfileID)
	assert.Equal(t, []string{"receipt-QUIT-INVENTED-1.pdf"}, h.files.stored)
	assert.Equal(t, []string{"https://dgi.test/r/QUIT-INVENTED-1/direct/1|dgi.test"}, h.fetcher.urls)
	assert.Equal(t, domain.ReceiptVerified, h.repo.allocations[a1].receiptStatus)
	assert.Equal(t, domain.ReceiptVerified, h.repo.allocations[a2].receiptStatus)
	assert.Equal(t, []string{"tax.receipt.recorded", "tax.receipt.verified"}, h.events.types())
	assert.Equal(t, []string{domain.ReceiptStatusVerified}, h.notifier.statuses)
	assert.Len(t, h.notifier.dossiers[0], 2, "the tax files touched are announced")
}

func TestReceiptLookup_WhatDoesNotMatchIsListedAndNothingIsGuessed(t *testing.T) {
	cases := map[string]struct {
		setup  func(h *lookupHarness)
		status string
		lines  int
		issues []string
	}{
		"a row without a payment": {
			setup:  func(h *lookupHarness) { h.sentAllocation("2026000000011", "", 100000) },
			status: domain.ReceiptStatusReceived, lines: 1, issues: []string{"row_unmatched:2026000000022"},
		},
		"another amount": {
			setup: func(h *lookupHarness) {
				h.sentAllocation("2026000000011", "", 100000)
				h.sentAllocation("2026000000022", "", 40000)
			},
			status: domain.ReceiptStatusReceived, lines: 1, issues: []string{"amount_mismatch:2026000000022"},
		},
		"another post": {
			setup: func(h *lookupHarness) {
				h.sentAllocation("2026000000011", "", 100000)
				h.sentAllocation("2026000000022", "123", 50000)
			},
			status: domain.ReceiptStatusReceived, lines: 1, issues: []string{"post_mismatch:2026000000022"},
		},
		"another taxpayer's number": {
			setup: func(h *lookupHarness) {
				h.sentAllocation("2026000000011", "", 100000)
				h.sentAllocation("2026000000022", "", 50000)
				h.lookup.parsed.PayerID = "9999999Z"
			},
			status: domain.ReceiptStatusReceived, lines: 2, issues: []string{"ncc_mismatch"},
		},
		"no number on the receipt": {
			setup: func(h *lookupHarness) {
				h.sentAllocation("2026000000011", "", 100000)
				h.sentAllocation("2026000000022", "", 50000)
				h.lookup.parsed.PayerID = ""
			},
			status: domain.ReceiptStatusReceived, lines: 2, issues: []string{"ncc_missing"},
		},
		"nothing known": {
			setup:  func(h *lookupHarness) {},
			status: domain.ReceiptStatusToComplete, lines: 0, issues: []string{"row_unmatched:2026000000011", "row_unmatched:2026000000022"},
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			h := newLookupHarness(t)
			c.setup(h)
			res := h.upload()
			require.NoError(t, h.process(res.ID, 1, 3))
			got := h.get(res.ID)
			assert.Equal(t, c.status, got.Status)
			assert.Len(t, got.Lines, c.lines)
			assert.Equal(t, c.issues, got.LookupIssues)
			assert.Empty(t, got.VerifiedSource)
			assert.Equal(t, int64(150000), got.Amount, "the header is filled in anyway")
			assert.Equal(t, int64(150000)-got.LinesTotal, got.Gap, "the gap is shown")
			require.NotNil(t, got.FileID)
			assert.Equal(t, h.pdfFile, *got.FileID)
			if c.lines > 0 {
				assert.Equal(t, []string{"tax.receipt.recorded"}, h.events.types())
			} else {
				assert.Empty(t, h.events.events)
			}
			assert.Equal(t, []string{c.status}, h.notifier.statuses)
		})
	}
}

func TestReceiptLookup_APaymentAlreadyProvenIsNotTaken(t *testing.T) {
	h := newLookupHarness(t)
	a1 := h.sentAllocation("2026000000011", "", 100000)
	h.sentAllocation("2026000000022", "", 50000)
	other := sharedDomain.NewID()
	h.repo.allocations[a1].receiptID = &other
	res := h.upload()
	require.NoError(t, h.process(res.ID, 1, 3))
	got := h.get(res.ID)
	assert.Equal(t, domain.ReceiptStatusReceived, got.Status)
	assert.Equal(t, []string{"row_unmatched:2026000000011"}, got.LookupIssues)
}

func TestReceiptLookup_FailuresAreRetriedThenTheReceiptWaitsForTheAgency(t *testing.T) {
	h := newLookupHarness(t)
	res := h.upload()
	h.fetcher.err = &interfaces.ReceiptFetchError{Code: interfaces.LookupErrServer, Retry: true, Err: errors.New("status 500")}

	require.Error(t, h.process(res.ID, 1, 3), "the job tries again")
	got := h.get(res.ID)
	assert.Equal(t, domain.ReceiptStatusReading, got.Status)
	assert.Equal(t, []string{"server_error"}, got.LookupIssues)
	assert.Empty(t, h.notifier.statuses, "no news while it is still trying")

	require.Error(t, h.process(res.ID, 2, 3))
	require.NoError(t, h.process(res.ID, 3, 3), "the last attempt ends it")
	got = h.get(res.ID)
	assert.Equal(t, domain.ReceiptStatusToComplete, got.Status)
	assert.Equal(t, "server_error", got.LookupError)
	assert.Equal(t, []string{domain.ReceiptStatusToComplete}, h.notifier.statuses)
	assert.Equal(t, 3, h.fetcher.calls)
	assert.Equal(t, lookupLink, got.DgiLink, "the link stays")
	assert.Equal(t, "QUIT-INVENTED-1", got.Number)
	assert.Equal(t, h.photo, *got.FileID, "the photo stays the receipt's file")
}

func TestReceiptLookup_AFailureThatCannotPassEndsAtOnce(t *testing.T) {
	for _, code := range []string{interfaces.LookupErrNotPDF, interfaces.LookupErrTooLarge, interfaces.LookupErrRedirectRefused} {
		h := newLookupHarness(t)
		res := h.upload()
		h.fetcher.err = &interfaces.ReceiptFetchError{Code: code, Retry: false}
		require.NoError(t, h.process(res.ID, 1, 3), code)
		got := h.get(res.ID)
		assert.Equal(t, domain.ReceiptStatusToComplete, got.Status, code)
		assert.Equal(t, code, got.LookupError)
		assert.Equal(t, 1, h.fetcher.calls)
	}
}

func TestReceiptLookup_ADocumentItCannotReadIsNotGuessed(t *testing.T) {
	h := newLookupHarness(t)
	res := h.upload()
	h.lookup.err = domain.NewFiscalError(domain.ErrCodeReceiptUnreadable, "layout")
	require.NoError(t, h.process(res.ID, 1, 3))
	got := h.get(res.ID)
	assert.Equal(t, domain.ReceiptStatusToComplete, got.Status)
	assert.Equal(t, "unreadable", got.LookupError)
	assert.Empty(t, h.files.stored, "no file is stored for a document that was not read")

	// A document of another number than the link's is not this receipt's.
	h2 := newLookupHarness(t)
	res = h2.upload()
	h2.lookup.parsed.Number = "QUIT-OTHER-9"
	require.NoError(t, h2.process(res.ID, 1, 3))
	assert.Equal(t, "number_mismatch", h2.get(res.ID).LookupError)
}

func TestReceiptLookup_ReceiptEditedMeanwhileIsLeftAlone(t *testing.T) {
	h := newLookupHarness(t)
	res := h.upload()
	number := "TYPED-BY-AGENT"
	date, amount := "2026-12-10", int64(1)
	a := h.sentAllocation("2026000000011", "", 100000)
	_, err := h.update(res.ID, UpdateReceiptRequest{Number: &number, ReceiptDate: &date, Amount: &amount, Payments: &[]ReceiptPaymentRequest{alloc(a)}})
	require.NoError(t, err)

	require.NoError(t, h.process(res.ID, 1, 3))
	assert.Zero(t, h.fetcher.calls, "a receipt that is not reading is not fetched")
	assert.Equal(t, domain.ReceiptStatusReceived, h.get(res.ID).Status)
	require.NoError(t, h.svc.Process(context.Background(), h.mem.tenant, sharedDomain.NewID(), 1, 3), "a receipt removed meanwhile is nothing to do")
}

func TestReceiptLookup_ADuplicateNumberAtThePostEndsTheLookup(t *testing.T) {
	h := newLookupHarness(t)
	h.sentAllocation("2026000000011", "", 100000)
	h.sentAllocation("2026000000022", "", 50000)
	// A receipt of that number was typed earlier at the post the document names.
	typed := h.allocation(h.owner, "sent", "908", 70000)
	h.mustCreate(receipt("QUIT-INVENTED-1", "908", 70000, alloc(typed)))

	res := h.upload()
	require.NoError(t, h.process(res.ID, 1, 3))
	got := h.get(res.ID)
	assert.Equal(t, domain.ReceiptStatusToComplete, got.Status)
	assert.Equal(t, "duplicate_number", got.LookupError)
	assert.Empty(t, got.Lines)
}

func TestMaskReceiptLink(t *testing.T) {
	assert.Equal(t, "https://e.test/services/index/document-qrcode/id1/***/id2/Q1/id3/ab",
		MaskReceiptLink("https://e.test/services/index/document-qrcode/id1/SECRETTOKEN/id2/Q1/id3/ab"))
	assert.Equal(t, "(link)", MaskReceiptLink("garbage"))
}
