package services

import (
	"context"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// An in-memory receipt repository for the P0.4d tests. It shares the tax files and the payments written outside the
// Payment Center with memTax and keeps Payment Center allocations of its own.

type memAllocation struct {
	id            sharedDomain.ID
	status        string
	post          string
	amount        int64
	dossier       sharedDomain.ID
	owner         sharedDomain.ID
	receiptID     *sharedDomain.ID
	receiptStatus string
	article       string           // the notice's article number; "ART-<dossier>" when empty
	profile       *sharedDomain.ID // the taxpayer profile of the tax file
}

type memReceipts struct {
	mem         *memTax
	receipts    map[sharedDomain.ID]*domain.Receipt
	allocations map[sharedDomain.ID]*memAllocation
}

func newMemReceipts(mem *memTax) *memReceipts {
	return &memReceipts{mem: mem, receipts: map[sharedDomain.ID]*domain.Receipt{}, allocations: map[sharedDomain.ID]*memAllocation{}}
}

func copyReceipt(r *domain.Receipt) *domain.Receipt {
	c := *r
	c.Lines = nil
	for _, l := range r.Lines {
		lc := *l
		c.Lines = append(c.Lines, &lc)
	}
	return &c
}

func (m *memReceipts) duplicate(r *domain.Receipt) bool {
	for id, o := range m.receipts {
		if id != r.ID && r.Number != "" && o.Number == r.Number && o.AccountingPost == r.AccountingPost {
			return true
		}
	}
	return false
}

func (m *memReceipts) Insert(_ context.Context, r *domain.Receipt) error {
	if m.duplicate(r) {
		return domain.NewFiscalError(domain.ErrCodeReceiptDuplicate, "duplicate")
	}
	m.receipts[r.ID] = copyReceipt(r)
	return nil
}

func (m *memReceipts) Get(_ context.Context, _, id sharedDomain.ID) (*domain.Receipt, error) {
	if r, ok := m.receipts[id]; ok {
		return copyReceipt(r), nil
	}
	return nil, nil
}

func (m *memReceipts) GetForUpdate(ctx context.Context, t, id sharedDomain.ID) (*domain.Receipt, error) {
	return m.Get(ctx, t, id)
}

func (m *memReceipts) GetByNumberForUpdate(_ context.Context, _ sharedDomain.ID, post, number string) (*domain.Receipt, error) {
	for _, r := range m.receipts {
		if r.AccountingPost == post && r.Number == number {
			return copyReceipt(r), nil
		}
	}
	return nil, nil
}

func (m *memReceipts) Save(_ context.Context, r *domain.Receipt) error {
	if m.duplicate(r) {
		return domain.NewFiscalError(domain.ErrCodeReceiptDuplicate, "duplicate")
	}
	m.receipts[r.ID] = copyReceipt(r)
	return nil
}

func (m *memReceipts) Delete(_ context.Context, _, id sharedDomain.ID) error {
	delete(m.receipts, id)
	return nil
}

func (m *memReceipts) List(_ context.Context, _ sharedDomain.ID, f interfaces.ReceiptFilter) ([]interfaces.ReceiptListItem, int64, error) {
	var out []interfaces.ReceiptListItem
	for _, r := range m.receipts {
		if f.Status != "" && r.Status != f.Status {
			continue
		}
		if f.FileMissing != nil && r.FileMissing() != *f.FileMissing {
			continue
		}
		if f.Search != "" && !strings.Contains(strings.ToLower(r.Number), strings.ToLower(f.Search)) {
			continue
		}
		out = append(out, interfaces.ReceiptListItem{Receipt: *r, LineCount: int64(len(r.Lines)), LinesTotal: r.LinesTotal()})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Number < out[j].Number })
	return out, int64(len(out)), nil
}

func (m *memReceipts) LockPayments(_ context.Context, _ sharedDomain.ID, allocationIDs, paymentIDs []sharedDomain.ID) ([]interfaces.ProvablePayment, error) {
	var out []interfaces.ProvablePayment
	for _, id := range allocationIDs {
		if a, ok := m.allocations[id]; ok {
			aid := a.id
			out = append(out, interfaces.ProvablePayment{AllocationID: &aid, Source: "payment_center", Counted: a.status == "sent", AccountingPost: a.post,
				Amount: a.amount, Currency: "XOF", DossierID: a.dossier, OwnerID: a.owner, ReceiptID: a.receiptID, ReceiptStatus: a.receiptStatus, ArticleNumber: "ART-" + shortID(a.dossier)})
		}
	}
	for _, p := range m.mem.payments {
		for _, id := range paymentIDs {
			if p.ID == id || (p.GroupID != nil && *p.GroupID == id) {
				pid := p.ID
				owner := m.mem.dossiers[p.DossierID].detail.Dossier.TaxpayerOwnerID
				out = append(out, interfaces.ProvablePayment{PaymentID: &pid, GroupID: p.GroupID, Source: p.Source, Counted: p.Status == string(domain.PaymentStatusCompleted),
					AccountingPost: p.AccountingPost, Amount: p.Amount, Currency: p.Currency, DossierID: p.DossierID, OwnerID: owner, ReceiptID: p.ReceiptID,
					ReceiptStatus: p.ReceiptStatus, ArticleNumber: "ART-" + shortID(p.DossierID)})
				break
			}
		}
	}
	return out, nil
}

func (m *memReceipts) LockUnprovenByArticle(_ context.Context, _ sharedDomain.ID, articles []string) ([]interfaces.ProvablePayment, error) {
	want := map[string]bool{}
	for _, a := range articles {
		want[a] = true
	}
	var out []interfaces.ProvablePayment
	for _, a := range m.allocations {
		article := a.article
		if article == "" {
			article = "ART-" + shortID(a.dossier)
		}
		if a.receiptID != nil || !want[article] {
			continue
		}
		aid := a.id
		out = append(out, interfaces.ProvablePayment{AllocationID: &aid, Source: "payment_center", Counted: a.status == "sent", AccountingPost: a.post,
			Amount: a.amount, Currency: "XOF", DossierID: a.dossier, OwnerID: a.owner, TaxpayerProfileID: a.profile, ArticleNumber: article})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].AllocationID.String() < out[j].AllocationID.String() })
	return out, nil
}

func (m *memReceipts) SetPaymentsReceipt(_ context.Context, _ sharedDomain.ID, receiptID *sharedDomain.ID, status string, allocationIDs, paymentIDs []sharedDomain.ID) error {
	for _, id := range allocationIDs {
		if a, ok := m.allocations[id]; ok {
			a.receiptID, a.receiptStatus = receiptID, status
		}
	}
	for _, p := range m.mem.payments {
		for _, id := range paymentIDs {
			if p.ID == id {
				p.ReceiptID, p.ReceiptStatus = receiptID, status
			}
		}
	}
	return nil
}

func (m *memReceipts) SetReceiptPaymentsStatus(_ context.Context, _, receiptID sharedDomain.ID, status string) error {
	for _, a := range m.allocations {
		if a.receiptID != nil && *a.receiptID == receiptID {
			a.receiptStatus = status
		}
	}
	for _, p := range m.mem.payments {
		if p.ReceiptID != nil && *p.ReceiptID == receiptID {
			p.ReceiptStatus = status
		}
	}
	return nil
}

func (m *memReceipts) LineScopes(_ context.Context, _, receiptID sharedDomain.ID) ([]domain.ReceiptLineScope, error) {
	r := m.receipts[receiptID]
	var out []domain.ReceiptLineScope
	if r == nil {
		return out, nil
	}
	for _, l := range r.Lines {
		sc := domain.ReceiptLineScope{AllocationID: l.AllocationID, PaymentID: l.PaymentID, ArticleNumber: l.ArticleNumber, Amount: l.Amount}
		if l.AllocationID != nil {
			a := m.allocations[*l.AllocationID]
			sc.DossierID, sc.OwnerID = a.dossier, a.owner
		} else {
			for _, p := range m.mem.payments {
				if p.ID == *l.PaymentID {
					sc.DossierID, sc.OwnerID = p.DossierID, m.mem.dossiers[p.DossierID].detail.Dossier.TaxpayerOwnerID
				}
			}
		}
		out = append(out, sc)
	}
	return out, nil
}

// Candidates returns the sent allocations no receipt holds, at the post asked (an unknown post fits any) and tax file.
func (m *memReceipts) Candidates(_ context.Context, _ sharedDomain.ID, f interfaces.ReceiptCandidateFilter) ([]interfaces.ReceiptCandidate, error) {
	out := []interfaces.ReceiptCandidate{}
	for _, a := range m.allocations {
		if a.status != "sent" || a.receiptID != nil {
			continue
		}
		if f.AccountingPost != "" && a.post != "" && a.post != f.AccountingPost {
			continue
		}
		if f.DossierID != nil && *f.DossierID != a.dossier {
			continue
		}
		out = append(out, interfaces.ReceiptCandidate{Kind: "allocation", ID: a.id, DossierID: a.dossier, OwnerID: a.owner, AccountingPost: a.post,
			Amount: a.amount, Currency: "XOF", PaidOn: time.Date(2026, 3, 2, 0, 0, 0, 0, time.UTC), ArticleNumber: a.article})
	}
	return out, nil
}

func (m *memReceipts) RemovePaymentLines(_ context.Context, _ sharedDomain.ID, paymentIDs []sharedDomain.ID) ([]sharedDomain.ID, error) {
	var out []sharedDomain.ID
	for id, r := range m.receipts {
		kept := r.Lines[:0]
		hit := false
		for _, l := range r.Lines {
			drop := false
			for _, pid := range paymentIDs {
				drop = drop || (l.PaymentID != nil && *l.PaymentID == pid)
			}
			hit = hit || drop
			if !drop {
				kept = append(kept, l)
			}
		}
		r.Lines = kept
		if hit {
			out = append(out, id)
		}
	}
	return out, nil
}

type receiptHarness struct {
	*stmtHarness
	repo     *memReceipts
	receipts *TaxReceiptService
}

func newReceiptHarness(t *testing.T) *receiptHarness {
	h := newStmtHarness(t)
	repo := newMemReceipts(h.mem)
	svc := NewTaxReceiptService(repo, nil, passTx{}, h.events).WithCurrencies(ciCurrency)
	h.payment.WithReceipts(svc)
	return &receiptHarness{stmtHarness: h, repo: repo, receipts: svc}
}

// allocation adds an allocation of a Payment Center payment (a disbursement's line) for an owner.
func (h *receiptHarness) allocation(owner sharedDomain.ID, status, post string, amount int64) sharedDomain.ID {
	dossier := h.mem.addDossier(owner, h.profile, h.asset, 2020+len(h.repo.allocations), "20260000000001", 400_000)
	a := &memAllocation{id: sharedDomain.NewID(), status: status, post: post, amount: amount, dossier: dossier, owner: owner, receiptStatus: domain.ReceiptMissing}
	h.repo.allocations[a.id] = a
	return a.id
}

func (h *receiptHarness) create(req CreateReceiptRequest) (*ReceiptResponse, error) {
	return h.receipts.Create(context.Background(), h.mem.tenant, "CI", req, h.user)
}

func (h *receiptHarness) mustCreate(req CreateReceiptRequest) *ReceiptResponse {
	res, err := h.create(req)
	require.NoError(h.t, err)
	return res
}

func (h *receiptHarness) update(id sharedDomain.ID, req UpdateReceiptRequest) (*ReceiptResponse, error) {
	return h.receipts.Update(context.Background(), h.mem.tenant, id, req, h.user)
}

func receipt(number, post string, amount int64, payments ...ReceiptPaymentRequest) CreateReceiptRequest {
	return CreateReceiptRequest{Number: number, ReceiptDate: "2026-12-10", AccountingPost: post, Amount: amount, Payments: payments}
}

func alloc(id sharedDomain.ID) ReceiptPaymentRequest { return ReceiptPaymentRequest{AllocationID: &id} }

func TestCreateReceipt_OneReceiptOverTwoOwnersAndTheGapIsShown(t *testing.T) {
	h := newReceiptHarness(t)
	otherOwner := sharedDomain.NewID()
	a1 := h.allocation(h.owner, "sent", "908", 100_000)
	a2 := h.allocation(otherOwner, "sent", "908", 150_000)

	res := h.mustCreate(receipt("Q-100", "908", 300_000, alloc(a1), alloc(a2)))

	assert.Equal(t, domain.ReceiptStatusReceived, res.Status)
	assert.Equal(t, int64(250_000), res.LinesTotal)
	assert.Equal(t, int64(50_000), res.Gap, "the receipt paid 50 000 MAAGI does not know: shown, not refused")
	assert.EqualValues(t, 2, res.LineCount)
	assert.True(t, res.FileMissing)
	assert.Equal(t, "XOF", res.Currency, "the payments' currency")
	for _, id := range []sharedDomain.ID{a1, a2} {
		assert.Equal(t, domain.ReceiptReceived, h.repo.allocations[id].receiptStatus)
		assert.Equal(t, res.ID, *h.repo.allocations[id].receiptID)
	}
	assert.Equal(t, []string{"tax.receipt.recorded"}, h.events.types())
	payload := h.events.events[0].GetPayload().(map[string]any)
	assert.ElementsMatch(t, []string{h.owner.String(), otherOwner.String()}, payload["owner_ids"])
	assert.Len(t, payload["dossier_ids"], 2)
	assert.Equal(t, "908", payload["accounting_post"])

	got, err := h.receipts.Get(context.Background(), h.mem.tenant, res.ID)
	require.NoError(t, err)
	require.Len(t, got.Lines, 2)
	assert.Equal(t, int64(100_000), got.Lines[0].Amount, "a line defaults to the payment's amount")
}

func TestCreateReceipt_Checks(t *testing.T) {
	h := newReceiptHarness(t)
	a1 := h.allocation(h.owner, "sent", "908", 100_000)
	h.mustCreate(receipt("Q-1", "908", 100_000, alloc(a1)))

	// The same number at the same post is refused; at another post it is another receipt.
	a2 := h.allocation(h.owner, "sent", "908", 50_000)
	_, err := h.create(receipt("Q-1", "908", 50_000, alloc(a2)))
	assert.Equal(t, domain.ErrCodeReceiptDuplicate, fiscalCode(t, err))
	a3 := h.allocation(h.owner, "sent", "909", 50_000)
	_, err = h.create(receipt("Q-1", "909", 50_000, alloc(a3)))
	require.NoError(t, err)

	// A payment proven twice: by another receipt, and twice in one receipt.
	_, err = h.create(receipt("Q-2", "908", 100_000, alloc(a1)))
	assert.Equal(t, domain.ErrCodeReceiptPaymentAlreadyProven, fiscalCode(t, err))
	_, err = h.create(receipt("Q-3", "908", 100_000, alloc(a2), alloc(a2)))
	assert.Equal(t, domain.ErrCodeReceiptPaymentAlreadyProven, fiscalCode(t, err))

	// Another accounting post, a payment not sent yet, a payment that does not exist.
	_, err = h.create(receipt("Q-4", "909", 50_000, alloc(a2)))
	assert.Equal(t, domain.ErrCodeReceiptOtherPost, fiscalCode(t, err))
	planned := h.allocation(h.owner, "planned", "908", 10_000)
	_, err = h.create(receipt("Q-5", "908", 10_000, alloc(planned)))
	assert.Equal(t, domain.ErrCodeReceiptPaymentNotFound, fiscalCode(t, err))
	_, err = h.create(receipt("Q-6", "908", 10_000, alloc(sharedDomain.NewID())))
	assert.Equal(t, domain.ErrCodeReceiptPaymentNotFound, fiscalCode(t, err))

	// Nothing the failed attempts did stays: a2 still has no receipt.
	assert.Nil(t, h.repo.allocations[a2].receiptID)
	assert.Equal(t, domain.ReceiptMissing, h.repo.allocations[a2].receiptStatus)

	// No number, no date, no payment and no file.
	_, err = h.create(receipt("", "908", 50_000, alloc(a2)))
	assert.Equal(t, domain.ErrCodeReceiptNumberRequired, fiscalCode(t, err))
	noDate := receipt("Q-7", "908", 50_000, alloc(a2))
	noDate.ReceiptDate = ""
	_, err = h.create(noDate)
	assert.Equal(t, domain.ErrCodeReceiptDateRequired, fiscalCode(t, err))
	_, err = h.create(receipt("Q-8", "908", 50_000))
	assert.Equal(t, domain.ErrCodeReceiptPaymentsRequired, fiscalCode(t, err))
}

func TestVerifyReceipt_NeedsItsFileAndMovesThePayments(t *testing.T) {
	h := newReceiptHarness(t)
	a1 := h.allocation(h.owner, "sent", "908", 100_000)
	res := h.mustCreate(receipt("Q-1", "908", 100_000, alloc(a1)))

	_, err := h.update(res.ID, UpdateReceiptRequest{Action: "verify"})
	assert.Equal(t, domain.ErrCodeReceiptFileRequired, fiscalCode(t, err), "a receipt without its file cannot be verified")
	_, err = h.update(res.ID, UpdateReceiptRequest{Action: "attach_file"})
	assert.Equal(t, domain.ErrCodeReceiptFileRequired, fiscalCode(t, err))

	file := sharedDomain.NewID()
	got, err := h.update(res.ID, UpdateReceiptRequest{Action: "attach_file", FileID: &file})
	require.NoError(t, err)
	assert.False(t, got.FileMissing)

	got, err = h.update(res.ID, UpdateReceiptRequest{Action: "verify"})
	require.NoError(t, err)
	assert.Equal(t, domain.ReceiptStatusVerified, got.Status)
	assert.Equal(t, domain.ReceiptVerifiedByAgent, got.VerifiedSource)
	assert.NotNil(t, got.VerifiedAt)
	assert.Equal(t, domain.ReceiptVerified, h.repo.allocations[a1].receiptStatus)
	assert.Equal(t, []string{"tax.receipt.recorded", "tax.receipt.verified"}, h.events.types())

	// Verifying again changes nothing and raises nothing.
	_, err = h.update(res.ID, UpdateReceiptRequest{Action: "verify"})
	require.NoError(t, err)
	assert.Len(t, h.events.events, 2)

	// A verified receipt cannot be changed, replaced or removed.
	number := "Q-9"
	_, err = h.update(res.ID, UpdateReceiptRequest{Number: &number})
	assert.Equal(t, domain.ErrCodeReceiptVerified, fiscalCode(t, err))
	other := sharedDomain.NewID()
	_, err = h.update(res.ID, UpdateReceiptRequest{Action: "attach_file", FileID: &other})
	assert.Equal(t, domain.ErrCodeReceiptVerified, fiscalCode(t, err))
	assert.Equal(t, domain.ErrCodeReceiptVerified, fiscalCode(t, h.receipts.Delete(context.Background(), h.mem.tenant, res.ID)))

	// A manager reopens it: it and its payments are received again.
	got, err = h.update(res.ID, UpdateReceiptRequest{Action: "unverify"})
	require.NoError(t, err)
	assert.Equal(t, domain.ReceiptStatusReceived, got.Status)
	assert.Empty(t, got.VerifiedSource)
	assert.Equal(t, domain.ReceiptReceived, h.repo.allocations[a1].receiptStatus)
	require.NoError(t, h.receipts.Delete(context.Background(), h.mem.tenant, res.ID))
}

func TestDeleteReceipt_PaymentsGoBackToMissing(t *testing.T) {
	h := newReceiptHarness(t)
	a1 := h.allocation(h.owner, "sent", "908", 100_000)
	res := h.mustCreate(receipt("Q-1", "908", 100_000, alloc(a1)))

	require.NoError(t, h.receipts.Delete(context.Background(), h.mem.tenant, res.ID))
	assert.Nil(t, h.repo.allocations[a1].receiptID)
	assert.Equal(t, domain.ReceiptMissing, h.repo.allocations[a1].receiptStatus)
	_, err := h.receipts.Get(context.Background(), h.mem.tenant, res.ID)
	assert.Equal(t, domain.ErrCodeReceiptNotFound, fiscalCode(t, err))
	// The payment can be proven by another receipt now.
	h.mustCreate(receipt("Q-2", "908", 100_000, alloc(a1)))
}

func TestUpdateReceipt_ReplacingTheLinesReleasesTheOldPayments(t *testing.T) {
	h := newReceiptHarness(t)
	a1 := h.allocation(h.owner, "sent", "908", 100_000)
	a2 := h.allocation(h.owner, "sent", "908", 60_000)
	res := h.mustCreate(receipt("Q-1", "908", 160_000, alloc(a1)))

	number, amount := "Q-1B", int64(60_000)
	got, err := h.update(res.ID, UpdateReceiptRequest{Number: &number, Amount: &amount, Payments: &[]ReceiptPaymentRequest{alloc(a2)}})
	require.NoError(t, err)
	assert.Equal(t, "Q-1B", got.Number)
	assert.EqualValues(t, 1, got.LineCount)
	assert.Equal(t, int64(0), got.Gap)
	assert.Nil(t, h.repo.allocations[a1].receiptID, "the old payment is released")
	assert.Equal(t, domain.ReceiptMissing, h.repo.allocations[a1].receiptStatus)
	assert.Equal(t, res.ID, *h.repo.allocations[a2].receiptID)
	assert.Len(t, h.events.events, 1, "an edit of a receipt that stays received raises nothing")

	// The edit keeps the checks: a payment proven by another receipt is refused, and nothing changes.
	h.mustCreate(receipt("Q-2", "908", 100_000, alloc(a1)))
	_, err = h.update(res.ID, UpdateReceiptRequest{Payments: &[]ReceiptPaymentRequest{alloc(a1)}})
	assert.Equal(t, domain.ErrCodeReceiptPaymentAlreadyProven, fiscalCode(t, err))
	// A payment the receipt already proves may stay.
	_, err = h.update(res.ID, UpdateReceiptRequest{Payments: &[]ReceiptPaymentRequest{{AllocationID: &a2, Amount: 55_000}}})
	require.NoError(t, err)
}

func TestCreateReceipt_FromItsFileAloneIsCompletedLater(t *testing.T) {
	h := newReceiptHarness(t)
	file := sharedDomain.NewID()
	res := h.mustCreate(CreateReceiptRequest{FileID: &file})
	assert.Equal(t, domain.ReceiptStatusToComplete, res.Status)
	assert.Empty(t, h.events.events, "nothing is recorded yet")

	a1 := h.allocation(h.owner, "sent", "908", 100_000)
	number, date, amount := "Q-1", "2026-12-10", int64(100_000)
	got, err := h.update(res.ID, UpdateReceiptRequest{Number: &number, ReceiptDate: &date, Amount: &amount, Payments: &[]ReceiptPaymentRequest{alloc(a1)}})
	require.NoError(t, err)
	assert.Equal(t, domain.ReceiptStatusReceived, got.Status)
	assert.Equal(t, []string{"tax.receipt.recorded"}, h.events.types(), "completing it records it")

	// The file is there: it can be verified at once.
	got, err = h.update(res.ID, UpdateReceiptRequest{Action: "verify"})
	require.NoError(t, err)
	assert.Equal(t, domain.ReceiptStatusVerified, got.Status)
}

type fakeReader struct {
	queued bool
	links  []string
}

func (f *fakeReader) Queue(_ context.Context, _, _ sharedDomain.ID, link string) (bool, error) {
	f.links = append(f.links, link)
	return f.queued, nil
}

func TestCreateReceipt_WithAReaderTheLinkIsReadInTheBackground(t *testing.T) {
	h := newReceiptHarness(t)
	file := sharedDomain.NewID()
	req := CreateReceiptRequest{FileID: &file, DgiLink: "https://example.test/r/1"}

	res := h.mustCreate(req)
	assert.Equal(t, domain.ReceiptStatusToComplete, res.Status, "no reader: the agent types it")

	reader := &fakeReader{queued: true}
	h.receipts.WithReader(reader)
	res = h.mustCreate(req)
	assert.Equal(t, domain.ReceiptStatusReading, res.Status)
	assert.Equal(t, []string{"https://example.test/r/1"}, reader.links)

	reader.queued = false
	res = h.mustCreate(req)
	assert.Equal(t, domain.ReceiptStatusToComplete, res.Status, "a lookup that was not queued falls back to typing")
}

func TestListReceipts_FiltersAndTotals(t *testing.T) {
	h := newReceiptHarness(t)
	a1 := h.allocation(h.owner, "sent", "908", 100_000)
	file := sharedDomain.NewID()
	withFile := receipt("Q-100", "908", 120_000, alloc(a1))
	withFile.FileID = &file
	h.mustCreate(withFile)
	h.mustCreate(CreateReceiptRequest{FileID: &file})

	missing := true
	items, total, err := h.receipts.List(context.Background(), h.mem.tenant, ReceiptListQuery{FileMissing: &missing})
	require.NoError(t, err)
	assert.Empty(t, items)
	assert.EqualValues(t, 0, total)

	items, total, err = h.receipts.List(context.Background(), h.mem.tenant, ReceiptListQuery{Status: domain.ReceiptStatusReceived, Search: "q-1"})
	require.NoError(t, err)
	require.Len(t, items, 1)
	assert.EqualValues(t, 1, total)
	assert.Equal(t, int64(20_000), items[0].Gap)
	assert.EqualValues(t, 1, items[0].LineCount)
	assert.Empty(t, items[0].Lines, "the list leaves the lines out")
	assert.NotNil(t, items[0].Lines, "and returns [], never null")
}

func TestOwnerPaymentWithAReceiptNumber_GetsItsReceiptAtOnce(t *testing.T) {
	h := newReceiptHarness(t)
	d := h.mem.addDossier(h.owner, h.profile, h.asset, 2026, "20260000000001", 400_000)

	req := ownerPayment(150_000)
	req.ReceiptNumber = "R-2026-77"
	req.AccountingPost = "908"
	res, err := h.payment.RecordOwnerPayment(context.Background(), h.mem.tenant, d, req, h.user)
	require.NoError(t, err)

	require.Len(t, h.repo.receipts, 1)
	var r *domain.Receipt
	for _, r = range h.repo.receipts {
	}
	assert.Equal(t, "R-2026-77", r.Number)
	assert.Equal(t, "908", r.AccountingPost)
	assert.Equal(t, domain.ReceiptStatusReceived, r.Status)
	assert.True(t, r.FileMissing(), "the file can follow")
	assert.Equal(t, int64(150_000), r.Amount)
	assert.Len(t, r.Lines, 2, "one line per instalment the payment paid")
	assert.Equal(t, int64(0), r.Gap())
	for _, p := range h.mem.payments {
		require.NotNil(t, p.ReceiptID)
		assert.Equal(t, r.ID, *p.ReceiptID)
		assert.Equal(t, domain.ReceiptReceived, p.ReceiptStatus)
	}
	assert.Equal(t, []string{"tax.receipt.recorded", "tax.payment.recorded"}, h.events.types())

	// The file is attached and the receipt verified: the payment can no longer be cancelled.
	file := sharedDomain.NewID()
	_, err = h.update(r.ID, UpdateReceiptRequest{Action: "attach_file", FileID: &file})
	require.NoError(t, err)
	_, err = h.update(r.ID, UpdateReceiptRequest{Action: "verify"})
	require.NoError(t, err)
	assert.Equal(t, domain.ErrCodePaymentNotCancellable, fiscalCode(t, h.payment.CancelPayment(context.Background(), h.mem.tenant, d, *res.PaymentID, h.user)))

	// Reopened, the payment can be cancelled; its line leaves the receipt, and an empty receipt without file goes.
	_, err = h.update(r.ID, UpdateReceiptRequest{Action: "unverify"})
	require.NoError(t, err)
	require.NoError(t, h.payment.CancelPayment(context.Background(), h.mem.tenant, d, *res.PaymentID, h.user))
	kept := h.repo.receipts[r.ID]
	require.NotNil(t, kept, "a receipt with its file is kept")
	assert.Empty(t, kept.Lines)
	assert.Equal(t, domain.ReceiptStatusToComplete, kept.Status)
}

func TestOwnerPaymentCancelled_EmptyReceiptWithoutFileIsRemoved(t *testing.T) {
	h := newReceiptHarness(t)
	d := h.mem.addDossier(h.owner, h.profile, h.asset, 2026, "20260000000001", 400_000)
	first := ownerPayment(100_000)
	first.ReceiptNumber, first.AccountingPost = "R-1", "908"
	res1, err := h.payment.RecordOwnerPayment(context.Background(), h.mem.tenant, d, first, h.user)
	require.NoError(t, err)
	second := ownerPayment(50_000)
	second.ReceiptNumber, second.AccountingPost = "R-1", "908"
	res2, err := h.payment.RecordOwnerPayment(context.Background(), h.mem.tenant, d, second, h.user)
	require.NoError(t, err)

	require.Len(t, h.repo.receipts, 1, "the same number at the same post is the same receipt")
	var r *domain.Receipt
	for _, r = range h.repo.receipts {
	}
	assert.Len(t, r.Lines, 2)
	assert.Equal(t, int64(150_000), r.Amount, "the amount covers the lines")

	require.NoError(t, h.payment.CancelPayment(context.Background(), h.mem.tenant, d, *res2.PaymentID, h.user))
	assert.Len(t, h.repo.receipts[r.ID].Lines, 1, "the receipt is kept, with one line less")
	require.NoError(t, h.payment.CancelPayment(context.Background(), h.mem.tenant, d, *res1.PaymentID, h.user))
	assert.Empty(t, h.repo.receipts, "left with nothing and no file, it goes")
}

func TestReceipt_ProvesAnOwnerPaymentByItsGroupAndAnAllocationTogether(t *testing.T) {
	h := newReceiptHarness(t)
	d := h.mem.addDossier(h.owner, h.profile, h.asset, 2026, "20260000000001", 400_000)
	res, err := h.payment.RecordOwnerPayment(context.Background(), h.mem.tenant, d, ownerPayment(150_000), h.user)
	require.NoError(t, err)
	a1 := h.allocation(h.owner, "sent", "", 40_000)

	got := h.mustCreate(receipt("Q-5", "908", 190_000, alloc(a1), ReceiptPaymentRequest{PaymentID: res.PaymentID}))
	assert.EqualValues(t, 3, got.LineCount, "the payment's two rows and the allocation")
	assert.Equal(t, int64(0), got.Gap)
	for _, p := range h.mem.payments {
		assert.Equal(t, got.ID, *p.ReceiptID)
	}
}

func TestReceiptCandidates_ListsTheUnprovenPaymentsAtThePost(t *testing.T) {
	h := newReceiptHarness(t)
	atPost := h.allocation(h.owner, "sent", "908", 100_000)
	h.allocation(h.owner, "sent", "909", 50_000)
	proven := h.allocation(h.owner, "sent", "908", 70_000)
	h.mustCreate(receipt("Q-1", "908", 70_000, alloc(proven)))

	items, err := h.receipts.Candidates(context.Background(), h.mem.tenant, ReceiptCandidateQuery{AccountingPost: "908"})
	require.NoError(t, err)
	require.Len(t, items, 1, "the other post's payment and the proven one are left out")
	assert.Equal(t, atPost, items[0].ID)
	assert.Equal(t, "allocation", items[0].Kind)
	assert.EqualValues(t, 100_000, items[0].Amount)
	assert.Equal(t, "2026-03-02", items[0].PaidOn)

	other := sharedDomain.NewID()
	items, err = h.receipts.Candidates(context.Background(), h.mem.tenant, ReceiptCandidateQuery{DossierID: &other})
	require.NoError(t, err)
	assert.NotNil(t, items, "returns [], never null")
	assert.Empty(t, items)
}
