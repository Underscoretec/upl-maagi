package services

import (
	"context"
	"sort"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// An in-memory tax module for the P0.4f tests: tax files with notices, instalments, payments and credits behave
// like the repositories do (an instalment's paid amount is recomputed from its completed payments and the amount
// the Payment Center already paid), so the services are tested on what they write.

type passTx struct{}

func (passTx) WithinTenantTx(ctx context.Context, _ string, fn func(context.Context) error) error {
	return fn(ctx)
}

type savedEvents struct{ events []sharedDomain.DomainEvent }

func (s *savedEvents) SaveEventCtx(_ context.Context, e sharedDomain.DomainEvent) error {
	s.events = append(s.events, e)
	return nil
}

func (s *savedEvents) types() []string {
	var out []string
	for _, e := range s.events {
		out = append(out, e.GetEventType())
	}
	return out
}

type memDossier struct {
	detail   interfaces.DossierDetail
	centerPd map[sharedDomain.ID]int64 // paid through the Payment Center, per instalment
}

type memTax struct {
	interfaces.DossierRepository
	statements  map[sharedDomain.ID]*domain.DgiAccountStatement
	dossiers    map[sharedDomain.ID]*memDossier
	years       map[int]*domain.FiscalYear
	payments    []*interfaces.TaxPaymentRecord
	credits     []domain.TaxCredit
	assetProps  map[sharedDomain.ID][]interfaces.DossierProperty
	assetRef    map[sharedDomain.ID]string // authority reference by asset
	ownerAssets map[sharedDomain.ID]sharedDomain.ID
	awaiting    int64
	obligations map[sharedDomain.ID]*interfaces.ObligationView
	// receiptNumbers are the receipt numbers MAAGI holds per tax file (P0.5d).
	receiptNumbers map[sharedDomain.ID]map[string]int64
	tenant         sharedDomain.ID
}

func newMemTax() *memTax {
	return &memTax{
		statements: map[sharedDomain.ID]*domain.DgiAccountStatement{}, dossiers: map[sharedDomain.ID]*memDossier{}, years: map[int]*domain.FiscalYear{},
		assetProps: map[sharedDomain.ID][]interfaces.DossierProperty{}, assetRef: map[sharedDomain.ID]string{},
		ownerAssets: map[sharedDomain.ID]sharedDomain.ID{}, obligations: map[sharedDomain.ID]*interfaces.ObligationView{}, tenant: sharedDomain.NewID(),
	}
}

// addAsset registers an asset of the owner with its cadastral reference and one property.
func (m *memTax) addAsset(owner sharedDomain.ID, ref string) sharedDomain.ID {
	id := sharedDomain.NewID()
	m.assetRef[id] = ref
	m.ownerAssets[id] = owner
	m.assetProps[id] = []interfaces.DossierProperty{{ID: sharedDomain.NewID(), Title: "Villa"}}
	return id
}

// addDossier creates the tax file of a year with a notice of the article number and four equal instalments due in
// that year (March, June, September, December).
func (m *memTax) addDossier(owner, profile, asset sharedDomain.ID, year int, article string, total int64) sharedDomain.ID {
	fy, ok := m.years[year]
	if !ok {
		fy = &domain.FiscalYear{ID: sharedDomain.NewID(), TenantID: m.tenant, CountryCode: "CI", Year: year, RuleSetID: "ci-2027", Status: domain.FiscalYearOpen}
		m.years[year] = fy
	}
	d, _ := domain.NewAnnualDossier(m.tenant, fy.ID, asset, owner, &profile, nil, "XOF", 0, domain.DossierOriginFiscalYearOpen, sharedDomain.NewID())
	detail := interfaces.DossierDetail{Dossier: *d, FiscalYear: year, CountryCode: "CI", RuleSetID: "ci-2027", FiscalYearStatus: "open", TaxpayerType: "individual",
		Taxpayer: interfaces.DossierParty{OwnerID: owner}, Properties: m.assetProps[asset], AssetAuthorityRef: m.assetRef[asset]}
	md := &memDossier{detail: detail, centerPd: map[sharedDomain.ID]int64{}}
	m.dossiers[d.ID] = md
	if total > 0 {
		a, _ := domain.NewNotice(domain.NoticeInput{TenantID: m.tenant, DossierID: d.ID, ProfileID: profile, NoticeNumber: "AV-" + article, ArticleNumber: article,
			IssueDate: time.Date(year, 2, 1, 0, 0, 0, 0, time.UTC), TotalOnly: true, Total: total, Currency: "XOF", Source: domain.AssessmentSourceManual, CreatedBy: sharedDomain.NewID()})
		md.detail.Assessments = append(md.detail.Assessments, a)
		for i, due := range []time.Month{3, 6, 9, 12} {
			o := &interfaces.ObligationView{ID: sharedDomain.NewID(), DossierID: d.ID, AssessmentID: &a.ID, Number: i + 1, Quarter: i + 1,
				DueDate: time.Date(year, due, 15, 0, 0, 0, 0, time.UTC), Status: "pending", Amount: total / 4, Currency: "XOF", Kind: domain.InstalmentKindInstalment,
				TaxableAssetID: asset, FiscalYear: year}
			m.obligations[o.ID] = o
			md.detail.Obligations = append(md.detail.Obligations, *o)
		}
	}
	return d.ID
}

// payThroughCenter marks an amount of an instalment as paid by the Payment Center.
func (m *memTax) payThroughCenter(dossier sharedDomain.ID, number int, amount int64) {
	md := m.dossiers[dossier]
	md.centerPd[md.detail.Obligations[number-1].ID] += amount
}

func (m *memTax) paidOf(inst sharedDomain.ID, md *memDossier) int64 {
	paid := md.centerPd[inst]
	for _, p := range m.payments {
		if p.InstallmentID != nil && *p.InstallmentID == inst && p.Status == string(domain.PaymentStatusCompleted) {
			paid += p.Amount
		}
	}
	return paid
}

// --- statementDossiers and the fiscal reads ---

func (m *memTax) GetFiscalYear(_ context.Context, _ sharedDomain.ID, _ string, year int) (*domain.FiscalYear, error) {
	return m.years[year], nil
}

func (m *memTax) SaveYearDossiers(_ context.Context, fy *domain.FiscalYear, isNew bool, ds []*domain.AnnualDossier) (int, error) {
	if isNew {
		m.years[fy.Year] = fy
	}
	for _, d := range ds {
		detail := interfaces.DossierDetail{Dossier: *d, FiscalYear: fy.Year, CountryCode: fy.CountryCode, RuleSetID: fy.RuleSetID, FiscalYearStatus: "open",
			TaxpayerType: "individual", Taxpayer: interfaces.DossierParty{OwnerID: d.TaxpayerOwnerID}, Properties: m.assetProps[d.TaxableAssetID],
			AssetAuthorityRef: m.assetRef[d.TaxableAssetID]}
		m.dossiers[d.ID] = &memDossier{detail: detail, centerPd: map[sharedDomain.ID]int64{}}
	}
	return len(ds), nil
}

func (m *memTax) GetDossier(_ context.Context, _, id sharedDomain.ID) (*interfaces.DossierDetail, error) {
	md, ok := m.dossiers[id]
	if !ok {
		return nil, nil
	}
	d := md.detail
	d.Obligations = make([]interfaces.ObligationView, 0, len(md.detail.Obligations))
	for _, o := range md.detail.Obligations {
		o.Paid = m.paidOf(o.ID, md)
		switch {
		case o.Status == "cancelled":
		case o.Paid >= o.Amount:
			o.Status = "paid"
		case o.Paid > 0:
			o.Status = "partial"
		}
		d.Obligations = append(d.Obligations, o)
	}
	d.Credits = nil
	for _, c := range m.credits {
		if c.OwnerID == d.Dossier.TaxpayerOwnerID && c.FiscalYear == d.FiscalYear {
			for _, p := range d.Properties {
				if p.ID == c.PropertyID {
					d.Credits = append(d.Credits, c)
				}
			}
		}
	}
	return &d, nil
}

func (m *memTax) RecordAssessment(_ context.Context, a *domain.Assessment, _ int, lines []domain.ObligationLine) error {
	md := m.dossiers[a.DossierID]
	md.detail.Assessments = append(md.detail.Assessments, a)
	for _, l := range lines {
		aid := a.ID
		o := interfaces.ObligationView{ID: sharedDomain.NewID(), DossierID: a.DossierID, AssessmentID: &aid, Number: l.Number, Quarter: l.Quarter, DueDate: l.DueDate,
			Status: "pending", Amount: l.Amount, Currency: a.Currency, Kind: domain.InstalmentKindInstalment, FiscalYear: md.detail.FiscalYear}
		md.detail.Obligations = append(md.detail.Obligations, o)
	}
	return nil
}

func (m *memTax) AddObligation(_ context.Context, n interfaces.NewObligation) error {
	md := m.dossiers[n.DossierID]
	md.detail.Obligations = append(md.detail.Obligations, interfaces.ObligationView{ID: n.ID, DossierID: n.DossierID, Number: n.Number, DueDate: n.DueDate,
		Status: "pending", Amount: n.Amount, Currency: n.Currency, Kind: n.Kind, Source: n.Source, FiscalYear: md.detail.FiscalYear})
	return nil
}

func (m *memTax) RescheduleAssessment(context.Context, sharedDomain.ID, sharedDomain.ID, string, int, []domain.ObligationLine, sharedDomain.ID) error {
	return nil
}
func (m *memTax) SetNoticeAccountingPost(_ context.Context, _, id sharedDomain.ID, post string, _ sharedDomain.ID) (bool, error) {
	for _, md := range m.dossiers {
		for _, a := range md.detail.Assessments {
			if a.ID == id {
				a.AccountingPost = post
				return true, nil
			}
		}
	}
	return false, nil
}

func (m *memTax) Create(_ context.Context, c *domain.TaxCredit) error {
	m.credits = append(m.credits, *c)
	return nil
}

// --- the statement repository ---

func (m *memTax) Insert(_ context.Context, records []*interfaces.TaxPaymentRecord) (int, error) {
	n := 0
	for _, r := range records {
		dup := false
		for _, p := range m.payments {
			dup = dup || p.ID == r.ID
		}
		if !dup {
			c := *r
			m.payments = append(m.payments, &c)
			n++
		}
	}
	return n, nil
}

type memStatements struct{ *memTax }

func (m memStatements) Insert(_ context.Context, s *domain.DgiAccountStatement) error {
	m.statements[s.ID] = s
	return nil
}
func (m memStatements) Get(_ context.Context, _, id sharedDomain.ID) (*domain.DgiAccountStatement, error) {
	return m.statements[id], nil
}
func (m memStatements) GetForUpdate(ctx context.Context, t, id sharedDomain.ID) (*domain.DgiAccountStatement, error) {
	return m.Get(ctx, t, id)
}
func (m memStatements) ReplaceDraft(context.Context, *domain.DgiAccountStatement) error { return nil }
func (m memStatements) SaveRecorded(context.Context, *domain.DgiAccountStatement) error { return nil }
func (m memStatements) SetFile(context.Context, *domain.DgiAccountStatement) error      { return nil }
func (m memStatements) SetRowResolution(context.Context, *domain.DgiStatementRow) error { return nil }
func (m memStatements) ReceiptNumbersOnDossier(_ context.Context, _, dossierID sharedDomain.ID) (map[string]int64, error) {
	return m.receiptNumbers[dossierID], nil
}
func (m memStatements) List(context.Context, sharedDomain.ID, interfaces.StatementFilter) ([]interfaces.StatementListItem, int64, error) {
	return nil, 0, nil
}
func (m memStatements) FindDossiersByArticle(_ context.Context, _ sharedDomain.ID, article string) ([]interfaces.DossierHit, error) {
	var out []interfaces.DossierHit
	for id, md := range m.dossiers {
		for _, a := range md.detail.Assessments {
			if a.ArticleNumber == article && a.Status != domain.AssessmentStatusCancelled {
				out = append(out, interfaces.DossierHit{DossierID: id, TaxpayerProfileID: md.detail.Dossier.TaxpayerProfileID, TaxpayerOwnerID: md.detail.Dossier.TaxpayerOwnerID,
					AssetID: md.detail.Dossier.TaxableAssetID, FiscalYear: md.detail.FiscalYear})
			}
		}
	}
	return out, nil
}
func (m memStatements) FindDossiersByYearAndCadastre(_ context.Context, _ sharedDomain.ID, _ string, year int, cadastral string) ([]interfaces.DossierHit, error) {
	var out []interfaces.DossierHit
	for id, md := range m.dossiers {
		if md.detail.FiscalYear == year && domain.NormalizeCadastralReference(m.assetRef[md.detail.Dossier.TaxableAssetID]) == cadastral {
			out = append(out, interfaces.DossierHit{DossierID: id, TaxpayerProfileID: md.detail.Dossier.TaxpayerProfileID, TaxpayerOwnerID: md.detail.Dossier.TaxpayerOwnerID,
				AssetID: md.detail.Dossier.TaxableAssetID, FiscalYear: year})
		}
	}
	return out, nil
}
func (m memStatements) FindAssetsByCadastre(_ context.Context, _, ownerID, _ sharedDomain.ID, cadastral string) ([]interfaces.AssetHit, error) {
	var out []interfaces.AssetHit
	for asset, ref := range m.assetRef {
		if domain.NormalizeCadastralReference(ref) == cadastral {
			own := m.ownerAssets[asset]
			out = append(out, interfaces.AssetHit{AssetID: asset, OwnerMatch: own == ownerID, OtherOwner: own != ownerID})
		}
	}
	return out, nil
}
func (m memStatements) SumWithholdingAwaiting(context.Context, sharedDomain.ID, sharedDomain.ID, int, sharedDomain.ID) (int64, error) {
	return m.awaiting, nil
}

// --- the payment record repository ---

func (m *memTax) ListForDossier(context.Context, sharedDomain.ID, sharedDomain.ID) ([]interfaces.TaxPaymentRecordView, error) {
	return nil, nil
}
func (m *memTax) ListGroup(_ context.Context, _, group sharedDomain.ID) ([]*interfaces.TaxPaymentRecord, error) {
	var out []*interfaces.TaxPaymentRecord
	for _, p := range m.payments {
		if p.GroupID != nil && *p.GroupID == group {
			out = append(out, p)
		}
	}
	return out, nil
}
func (m *memTax) Cancel(_ context.Context, _ sharedDomain.ID, ids []sharedDomain.ID, _ sharedDomain.ID) ([]sharedDomain.ID, error) {
	var inst []sharedDomain.ID
	for _, p := range m.payments {
		for _, id := range ids {
			if p.ID == id && p.Status != "cancelled" {
				p.Status = "cancelled"
				if p.InstallmentID != nil {
					inst = append(inst, *p.InstallmentID)
				}
			}
		}
	}
	return inst, nil
}
func (m *memTax) ListInProgress(_ context.Context, _, dossier sharedDomain.ID) ([]*interfaces.TaxPaymentRecord, error) {
	var out []*interfaces.TaxPaymentRecord
	for _, p := range m.payments {
		if p.DossierID == dossier && p.Source == domain.PaymentSourceDgiStatement && p.Status == string(domain.PaymentStatusInProgress) {
			out = append(out, p)
		}
	}
	return out, nil
}
func (m *memTax) RecomputeInstallments(context.Context, sharedDomain.ID, []sharedDomain.ID) error {
	return nil
}
func (m *memTax) ReplaceOpeningPayments(_ context.Context, _, dossier sharedDomain.ID, key string, amount int64) (int64, []sharedDomain.ID, error) {
	var opening []*interfaces.TaxPaymentRecord
	for _, p := range m.payments {
		if p.DossierID == dossier && p.Source == domain.PaymentSourceDgiStatement && p.InstallmentID != nil && p.Status != string(domain.PaymentStatusInProgress) {
			if _, done := p.ReplacedBy[key]; done {
				return 0, nil, nil
			}
			opening = append(opening, p)
		}
	}
	var replaced int64
	var touched []sharedDomain.ID
	for _, p := range opening {
		if amount <= 0 {
			break
		}
		if p.Status != string(domain.PaymentStatusCompleted) {
			continue
		}
		take := p.Amount
		if take > amount {
			take = amount
		}
		if p.ReplacedBy == nil {
			p.ReplacedBy = map[string]int64{}
		}
		p.ReplacedBy[key] = take
		if take == p.Amount {
			p.Status = "cancelled"
		} else {
			p.Amount -= take
		}
		amount -= take
		replaced += take
		touched = append(touched, *p.InstallmentID)
	}
	return replaced, touched, nil
}
func (m *memTax) ListPayableInstalments(_ context.Context, _, owner, asset sharedDomain.ID, _ string, maxYear int) ([]interfaces.PayableInstalment, error) {
	var out []interfaces.PayableInstalment
	for _, md := range m.dossiers {
		d, _ := m.GetDossier(context.Background(), m.tenant, md.detail.Dossier.ID)
		if d.Dossier.TaxpayerOwnerID != owner || d.Dossier.TaxableAssetID != asset || d.FiscalYear > maxYear {
			continue
		}
		for _, o := range d.Obligations {
			if o.Status != "paid" && o.Status != "cancelled" && o.Amount > o.Paid {
				out = append(out, interfaces.PayableInstalment{ID: o.ID, DossierID: o.DossierID, FiscalYear: d.FiscalYear, Number: o.Number, DueDate: o.DueDate, Room: o.Amount - o.Paid})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].FiscalYear != out[j].FiscalYear {
			return out[i].FiscalYear < out[j].FiscalYear
		}
		return out[i].DueDate.Before(out[j].DueDate)
	})
	return out, nil
}
func (m *memTax) ListDossiersForCredit(_ context.Context, _, owner, property sharedDomain.ID, year int) ([]sharedDomain.ID, error) {
	var out []sharedDomain.ID
	for id, md := range m.dossiers {
		if md.detail.Dossier.TaxpayerOwnerID == owner && md.detail.FiscalYear == year {
			for _, p := range md.detail.Properties {
				if p.ID == property {
					out = append(out, id)
				}
			}
		}
	}
	return out, nil
}

// memLocks locks instalments for the owner payment service.
type memLocks struct {
	interfaces.TaxPaymentAllocationRepository
	m *memTax
}

func (l memLocks) LockInstallmentsForAllocation(_ context.Context, _ sharedDomain.ID, ids []sharedDomain.ID) ([]interfaces.InstallmentForAllocation, error) {
	var out []interfaces.InstallmentForAllocation
	for _, id := range ids {
		for did, md := range l.m.dossiers {
			d, _ := l.m.GetDossier(context.Background(), l.m.tenant, did)
			for _, o := range d.Obligations {
				if o.ID == id {
					out = append(out, interfaces.InstallmentForAllocation{ID: o.ID, DossierID: did, Number: o.Number, DueDate: o.DueDate, Status: o.Status, Amount: o.Amount,
						Paid: o.Paid, Currency: o.Currency, OwnerID: d.Dossier.TaxpayerOwnerID, AssetID: d.Dossier.TaxableAssetID, FiscalYear: d.FiscalYear,
						AccountingPost: md.detail.ProfileAccountingPost})
				}
			}
		}
	}
	return out, nil
}

type memProfiles struct{ p *domain.PropertyTaxAccount }

func (m memProfiles) GetByID(context.Context, sharedDomain.ID, sharedDomain.ID) (*domain.PropertyTaxAccount, error) {
	return m.p, nil
}

// DecryptAccountNumber stands in for the field encryptor: the test stores the number as plain bytes.
func (m memProfiles) DecryptAccountNumber(a *domain.PropertyTaxAccount) error {
	a.AccountNumber = string(a.AccountNumberEncrypted)
	return nil
}

// --- the harness ---

type stmtHarness struct {
	t       *testing.T
	mem     *memTax
	events  *savedEvents
	svc     *DgiStatementService
	payment *TaxPaymentRecordService
	owner   sharedDomain.ID
	profile sharedDomain.ID
	user    sharedDomain.ID
	asset   sharedDomain.ID
}

func newStmtHarness(t *testing.T) *stmtHarness {
	mem := newMemTax()
	owner, profile := sharedDomain.NewID(), sharedDomain.NewID()
	p := &domain.PropertyTaxAccount{OwnerID: owner, JurisdictionCode: "CI", TaxpayerType: "individual"}
	p.ID = profile
	events := &savedEvents{}
	h := &stmtHarness{t: t, mem: mem, events: events, owner: owner, profile: profile, user: sharedDomain.NewID()}
	h.svc = NewDgiStatementService(memStatements{mem}, mem, mem, mem, memProfiles{p}, &fakeTaxpayerProfiles{}, dossierRuleSets(), passTx{}, events).WithCurrencies(ciCurrency)
	h.payment = NewTaxPaymentRecordService(mem, mem, memLocks{m: mem}, passTx{}, events)
	h.asset = mem.addAsset(owner, "TF 123")
	return h
}

func (h *stmtHarness) create(rows ...StatementRowRequest) *StatementResponse {
	var total StatementAmountsRequest
	for _, r := range rows {
		total = addAmounts(total, r.StatementAmountsRequest)
	}
	res, err := h.svc.Create(context.Background(), h.mem.tenant, "CI", CreateStatementRequest{TaxpayerProfileID: &h.profile, AccountNumber: "1234567 A",
		StatementAt: time.Date(2026, 11, 20, 9, 30, 0, 0, time.UTC), TaxLabel: "Impôt Foncier", Total: total, Rows: rows}, h.user)
	require.NoError(h.t, err)
	return res
}

func (h *stmtHarness) record(id sharedDomain.ID) *StatementResponse {
	res, err := h.svc.Record(context.Background(), h.mem.tenant, id, h.user)
	require.NoError(h.t, err)
	return res
}

func addAmounts(a, b StatementAmountsRequest) StatementAmountsRequest {
	return StatementAmountsRequest{AmountIssued: a.AmountIssued + b.AmountIssued, AmountEnforced: a.AmountEnforced + b.AmountEnforced, Penalties: a.Penalties + b.Penalties,
		Relief: a.Relief + b.Relief, Allowances: a.Allowances + b.Allowances, Transfers: a.Transfers + b.Transfers, Paid: a.Paid + b.Paid,
		PaymentInProgress: a.PaymentInProgress + b.PaymentInProgress, Remaining: a.Remaining + b.Remaining}
}

func stmtRow(year int, article string, issued, paid, remaining int64) StatementRowRequest {
	return StatementRowRequest{FiscalYear: year, ArticleNumber: article, AccountingPost: "908",
		StatementAmountsRequest: StatementAmountsRequest{AmountIssued: issued, Paid: paid, Remaining: remaining}}
}

func codes(r StatementRowResponse) []string {
	out := []string{}
	for _, d := range r.Differences {
		out = append(out, d.Code)
	}
	return out
}

func (h *stmtHarness) paidByInstalment(dossier sharedDomain.ID) []int64 {
	d, _ := h.mem.GetDossier(context.Background(), h.mem.tenant, dossier)
	var out []int64
	for _, o := range d.Obligations {
		out = append(out, o.Paid)
	}
	return out
}

// --- matching ---

func TestRecordStatement_MatchesByArticleAndWritesTheOpeningPaymentAsTheDifference(t *testing.T) {
	h := newStmtHarness(t)
	dossier := h.mem.addDossier(h.owner, h.profile, h.asset, 2024, "20240000000001", 400_000)
	h.mem.payThroughCenter(dossier, 1, 100_000) // the agency paid the first instalment from the reserve

	st := h.create(stmtRow(2024, "2024 0000 0000 01", 400_000, 250_000, 150_000))
	res := h.record(st.ID)

	row := res.Rows[0]
	assert.Equal(t, domain.MatchArticle, row.Match)
	assert.Equal(t, dossier, *row.DossierID)
	assert.Equal(t, int64(150_000), row.OpeningPayment, "the DGI shows 250 000 paid, MAAGI held 100 000: the difference only")
	assert.Empty(t, codes(row))
	assert.Equal(t, []int64{100_000, 100_000, 50_000, 0}, h.paidByInstalment(dossier), "applied to the instalments by due date")
	require.Len(t, h.mem.payments, 2)
	for _, p := range h.mem.payments {
		assert.Equal(t, domain.PaymentSourceDgiStatement, p.Source)
		assert.Equal(t, domain.ReceiptStatement, p.ReceiptStatus, "the receipt is the statement")
		assert.Equal(t, time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC), p.PaidOn, "dated at the statement")
	}
	assert.Equal(t, domain.StatementRecorded, h.mem.statements[st.ID].Status)
	assert.Equal(t, []string{"tax.account_statement.recorded"}, h.events.types())
}

func TestRecordStatement_WithoutItsFileIsRecordedAndFlaggedUntilTheFileIsAttached(t *testing.T) {
	h := newStmtHarness(t)
	h.mem.addDossier(h.owner, h.profile, h.asset, 2024, "20240000000001", 400_000)

	st := h.create(stmtRow(2024, "20240000000001", 400_000, 100_000, 300_000))
	assert.True(t, st.FileMissing)
	res := h.record(st.ID)
	assert.Equal(t, domain.StatementRecorded, res.Status, "recording does not need the file")
	assert.True(t, res.FileMissing)

	_, err := h.svc.Update(context.Background(), h.mem.tenant, st.ID, UpdateStatementRequest{Action: "attach_file"}, h.user)
	assert.Equal(t, domain.ErrCodeStatementFileRequired, fiscalCode(t, err))

	file := sharedDomain.NewID()
	res, err = h.svc.Update(context.Background(), h.mem.tenant, st.ID, UpdateStatementRequest{Action: "attach_file", FileID: &file}, h.user)
	require.NoError(t, err)
	assert.False(t, res.FileMissing)
	assert.Equal(t, file, *res.FileID)
	assert.Equal(t, domain.StatementRecorded, res.Status)
	assert.Len(t, res.Rows, 1, "the typed content is kept")
	assert.Equal(t, []string{"tax.account_statement.recorded", "tax.account_statement.file_attached"}, h.events.types())

	// A draft's file is attached without an event.
	draft := h.create(stmtRow(2025, "", 100_000, 0, 100_000))
	_, err = h.svc.Update(context.Background(), h.mem.tenant, draft.ID, UpdateStatementRequest{Action: "attach_file", FileID: &file}, h.user)
	require.NoError(t, err)
	assert.Len(t, h.events.types(), 2)
}

func TestRecordStatement_RecordsOnceAndALaterStatementWritesOnlyWhatItAdds(t *testing.T) {
	h := newStmtHarness(t)
	dossier := h.mem.addDossier(h.owner, h.profile, h.asset, 2024, "20240000000001", 400_000)

	first := h.create(stmtRow(2024, "20240000000001", 400_000, 100_000, 300_000))
	h.record(first.ID)
	_, err := h.svc.Record(context.Background(), h.mem.tenant, first.ID, h.user)
	var fe *domain.FiscalError
	require.ErrorAs(t, err, &fe)
	assert.Equal(t, domain.ErrCodeStatementAlreadyRecorded, fe.Code, "a statement records once")
	assert.Len(t, h.mem.payments, 1)

	later := h.create(stmtRow(2024, "20240000000001", 400_000, 250_000, 150_000))
	res := h.record(later.ID)
	assert.Equal(t, int64(150_000), res.Rows[0].OpeningPayment, "250 000 shown, 100 000 held from the first statement")
	assert.Equal(t, []int64{100_000, 100_000, 50_000, 0}, h.paidByInstalment(dossier), "nothing counted twice")

	same := h.create(stmtRow(2024, "20240000000001", 400_000, 250_000, 150_000))
	res = h.record(same.ID)
	assert.Zero(t, res.Rows[0].OpeningPayment)
	assert.Empty(t, codes(res.Rows[0]))
	assert.Len(t, h.mem.payments, 3, "a statement that adds nothing writes nothing")
}

func TestRecordStatement_MatchesByYearAndCadastralReference(t *testing.T) {
	h := newStmtHarness(t)
	dossier := h.mem.addDossier(h.owner, h.profile, h.asset, 2023, "20230000000009", 200_000)
	row := stmtRow(2023, "", 200_000, 0, 200_000)
	row.CadastralReference = "tf-123"
	res := h.record(h.create(row).ID)
	assert.Equal(t, domain.MatchYearAndAsset, res.Rows[0].Match)
	assert.Equal(t, dossier, *res.Rows[0].DossierID)
}

func TestRecordStatement_RefusesARowOfAnotherTaxpayer(t *testing.T) {
	h := newStmtHarness(t)
	otherOwner, otherProfile := sharedDomain.NewID(), sharedDomain.NewID()
	otherAsset := h.mem.addAsset(otherOwner, "TF 999")
	h.mem.addDossier(otherOwner, otherProfile, otherAsset, 2024, "20240000000077", 100_000)
	h.mem.addDossier(h.owner, h.profile, h.asset, 2024, "20240000000001", 400_000)

	st := h.create(stmtRow(2024, "20240000000001", 400_000, 400_000, 0), stmtRow(2024, "20240000000077", 100_000, 100_000, 0))
	_, err := h.svc.Record(context.Background(), h.mem.tenant, st.ID, h.user)
	var fe *domain.FiscalError
	require.ErrorAs(t, err, &fe)
	assert.Equal(t, domain.ErrCodeStatementOtherTaxpayer, fe.Code)
	assert.Equal(t, 2, fe.Data["position"])
	assert.Equal(t, domain.StatementDraft, h.mem.statements[st.ID].Status, "the statement stays a draft")

	// The cadastral reference of another taxpayer's asset is refused too.
	row := stmtRow(2022, "", 100_000, 0, 100_000)
	row.CadastralReference = "TF 999"
	st = h.create(row)
	_, err = h.svc.Record(context.Background(), h.mem.tenant, st.ID, h.user)
	require.ErrorAs(t, err, &fe)
	assert.Equal(t, domain.ErrCodeStatementOtherTaxpayer, fe.Code)
}

func TestRecordStatement_TotalRowMustAddUp(t *testing.T) {
	h := newStmtHarness(t)
	h.mem.addDossier(h.owner, h.profile, h.asset, 2024, "20240000000001", 400_000)
	st, err := h.svc.Create(context.Background(), h.mem.tenant, "CI", CreateStatementRequest{TaxpayerProfileID: &h.profile, StatementAt: time.Now(),
		Total: StatementAmountsRequest{AmountIssued: 400_001, Paid: 0, Remaining: 400_000},
		Rows:  []StatementRowRequest{stmtRow(2024, "20240000000001", 400_000, 0, 400_000)}}, h.user)
	require.NoError(t, err, "a draft may not add up yet")
	_, err = h.svc.Record(context.Background(), h.mem.tenant, st.ID, h.user)
	var fe *domain.FiscalError
	require.ErrorAs(t, err, &fe)
	assert.Equal(t, domain.ErrCodeStatementTotalMismatch, fe.Code)
	assert.Equal(t, []string{"amount_issued"}, fe.Data["columns"])
	assert.Empty(t, h.mem.payments)
}

func TestRecordStatement_AnUnmatchedRowIsListedAndWritesNothing(t *testing.T) {
	h := newStmtHarness(t)
	row := stmtRow(2022, "", 100_000, 40_000, 60_000)
	row.CadastralReference = "NOWHERE 1"
	res := h.record(h.create(row).ID)
	assert.Equal(t, domain.MatchUnmatched, res.Rows[0].Match)
	assert.Equal(t, []string{domain.DiffUnmatched}, codes(res.Rows[0]))
	assert.Nil(t, res.Rows[0].DossierID)
	assert.Empty(t, h.mem.payments)
}

// --- a past year without tax file ---

func TestRecordStatement_CreatesThePastYearFileWithItsNoticeAndInstalments(t *testing.T) {
	h := newStmtHarness(t)
	row := stmtRow(2019, "20190000000321", 400_000, 0, 400_000)
	row.CadastralReference = "TF 123"
	res := h.record(h.create(row).ID)

	got := res.Rows[0]
	assert.Equal(t, domain.MatchCreated, got.Match)
	assert.Empty(t, codes(got))
	d, _ := h.mem.GetDossier(context.Background(), h.mem.tenant, *got.DossierID)
	assert.Equal(t, 2019, d.FiscalYear)
	assert.Equal(t, domain.DossierOriginDgiStatement, d.Dossier.Origin)
	assert.Equal(t, h.asset, d.Dossier.TaxableAssetID)
	require.Len(t, d.Assessments, 1)
	notice := d.Assessments[0]
	assert.Equal(t, "20190000000321", notice.ArticleNumber)
	assert.Equal(t, int64(400_000), notice.Total())
	assert.True(t, notice.LinesToComplete(), "recorded by its total, lines to complete")
	assert.Equal(t, "908", notice.AccountingPost, "the post of the statement row")
	require.Len(t, d.Obligations, 4, "the instalments come from the pack calendar, moved to the year")
	assert.Equal(t, time.Date(2019, 3, 15, 0, 0, 0, 0, time.UTC), d.Obligations[0].DueDate)
	assert.Equal(t, int64(100_000), d.Obligations[0].Amount)
	assert.Equal(t, "ci-2027", h.mem.years[2019].RuleSetID, "no rule set for 2019: the nearest one the pack has")
}

func TestRecordStatement_APastYearFileWithoutTaxpayerTypeHasNoInstalments(t *testing.T) {
	h := newStmtHarness(t)
	h.svc.profiles = memProfiles{&domain.PropertyTaxAccount{OwnerID: h.owner, JurisdictionCode: "CI"}}
	h.svc.profiles.(memProfiles).p.ID = h.profile
	row := stmtRow(2019, "20190000000321", 400_000, 0, 400_000)
	row.CadastralReference = "TF 123"
	res := h.record(h.create(row).ID)
	assert.Contains(t, codes(res.Rows[0]), domain.DiffTaxpayerTypeRequired)
	d, _ := h.mem.GetDossier(context.Background(), h.mem.tenant, *res.Rows[0].DossierID)
	assert.Empty(t, d.Obligations)
}

// --- penalties and relief ---

func TestRecordStatement_PenaltyBecomesAnObligationAndReliefACredit(t *testing.T) {
	h := newStmtHarness(t)
	dossier := h.mem.addDossier(h.owner, h.profile, h.asset, 2024, "20240000000001", 400_000)
	row := stmtRow(2024, "20240000000001", 400_000, 0, 0)
	row.Penalties, row.Relief, row.Allowances, row.Transfers = 40_000, 30_000, 10_000, 5_000
	row.Remaining = 400_000 + 40_000 - 40_000
	res := h.record(h.create(row).ID)

	got := res.Rows[0]
	assert.Equal(t, int64(40_000), got.PenaltyRecorded)
	assert.Equal(t, int64(40_000), got.ReliefRecorded, "relief and allowances")
	assert.Empty(t, codes(got), "the remaining agrees with the DGI's")
	d, _ := h.mem.GetDossier(context.Background(), h.mem.tenant, dossier)
	require.Len(t, d.Obligations, 5)
	penalty := d.Obligations[4]
	assert.Equal(t, domain.InstalmentKindPenalty, penalty.Kind)
	assert.Equal(t, domain.ObligationSourceDgiStatement, penalty.Source)
	assert.Equal(t, int64(40_000), penalty.Amount)
	assert.Equal(t, time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC), penalty.DueDate, "due at the statement's date")
	require.Len(t, h.mem.credits, 1)
	assert.Equal(t, domain.TaxCreditSourceDgiRelief, h.mem.credits[0].Source)
	assert.Equal(t, int64(40_000), h.mem.credits[0].Amount)

	// A later statement with the same figures adds nothing; transfers were never written.
	again := h.record(h.create(row).ID)
	assert.Zero(t, again.Rows[0].PenaltyRecorded)
	assert.Zero(t, again.Rows[0].ReliefRecorded)
	d, _ = h.mem.GetDossier(context.Background(), h.mem.tenant, dossier)
	assert.Len(t, d.Obligations, 5)
	assert.Len(t, h.mem.credits, 1)

	// More penalties on a later statement: only the difference is added.
	more := row
	more.Penalties = 55_000
	more.Remaining = 400_000 + 55_000 - 40_000
	res = h.record(h.create(more).ID)
	assert.Equal(t, int64(15_000), res.Rows[0].PenaltyRecorded)
	// Fewer than MAAGI holds: a difference, nothing removed.
	fewer := row
	fewer.Penalties = 10_000
	res = h.record(h.create(fewer).ID)
	assert.Contains(t, codes(res.Rows[0]), domain.DiffPenaltiesLower)
}

// --- paid ---

func TestRecordStatement_WithholdingAwaitingItsProofIsAttributedFirst(t *testing.T) {
	h := newStmtHarness(t)
	dossier := h.mem.addDossier(h.owner, h.profile, h.asset, 2024, "20240000000001", 400_000)
	h.mem.awaiting = 80_000
	res := h.record(h.create(stmtRow(2024, "20240000000001", 400_000, 150_000, 250_000)).ID)
	got := res.Rows[0]
	assert.Equal(t, int64(80_000), got.WithholdingPending, "booked by the DGI, proof pending")
	assert.Equal(t, int64(70_000), got.OpeningPayment, "only the rest is an opening payment")
	assert.Equal(t, []int64{70_000, 0, 0, 0}, h.paidByInstalment(dossier))
	assert.Contains(t, codes(got), domain.DiffRemainingGap, "250 000 at the DGI, 330 000 in MAAGI until the proof credits the 80 000")
}

func TestRecordStatement_WhenMaagiHoldsMoreNothingIsWrittenAndTheRowIsADifference(t *testing.T) {
	h := newStmtHarness(t)
	dossier := h.mem.addDossier(h.owner, h.profile, h.asset, 2024, "20240000000001", 400_000)
	h.mem.payThroughCenter(dossier, 1, 100_000)
	h.mem.payThroughCenter(dossier, 2, 100_000)
	res := h.record(h.create(stmtRow(2024, "20240000000001", 400_000, 100_000, 300_000)).ID)
	got := res.Rows[0]
	assert.Zero(t, got.OpeningPayment)
	assert.Contains(t, codes(got), domain.DiffPaidInMaagiNotBooked)
	assert.Contains(t, codes(got), domain.DiffRemainingGap)
	assert.Empty(t, h.mem.payments)
	for _, d := range got.Differences {
		if d.Code == domain.DiffPaidInMaagiNotBooked {
			assert.Equal(t, int64(100_000), d.DGIAmount)
			assert.Equal(t, int64(200_000), d.MAAGIAmount)
		}
	}
}

func TestRecordStatement_AnIssuedAmountThatDiffersFromTheNoticeIsADifference(t *testing.T) {
	h := newStmtHarness(t)
	h.mem.addDossier(h.owner, h.profile, h.asset, 2024, "20240000000001", 400_000)
	res := h.record(h.create(stmtRow(2024, "20240000000001", 410_000, 0, 410_000)).ID)
	assert.Contains(t, codes(res.Rows[0]), domain.DiffIssuedMismatch)
}

func TestRecordStatement_PaymentInProgressIsNotCountedAsPaid(t *testing.T) {
	h := newStmtHarness(t)
	dossier := h.mem.addDossier(h.owner, h.profile, h.asset, 2024, "20240000000001", 400_000)
	row := stmtRow(2024, "20240000000001", 400_000, 100_000, 300_000)
	row.PaymentInProgress = 60_000
	res := h.record(h.create(row).ID)
	assert.Equal(t, []int64{100_000, 0, 0, 0}, h.paidByInstalment(dossier), "the payment in progress does not count")
	var inProgress []*interfaces.TaxPaymentRecord
	for _, p := range h.mem.payments {
		if p.Status == string(domain.PaymentStatusInProgress) {
			inProgress = append(inProgress, p)
		}
	}
	require.Len(t, inProgress, 1)
	assert.Equal(t, int64(60_000), inProgress[0].Amount)
	assert.Nil(t, inProgress[0].InstallmentID)
	assert.Empty(t, codes(res.Rows[0]))

	// A later statement that no longer shows it drops it; one that shows it paid counts it as paid.
	row.PaymentInProgress, row.Paid, row.Remaining = 0, 160_000, 240_000
	res = h.record(h.create(row).ID)
	assert.Equal(t, int64(60_000), res.Rows[0].OpeningPayment)
	assert.Equal(t, "cancelled", inProgress[0].Status)
	assert.Equal(t, []int64{100_000, 60_000, 0, 0}, h.paidByInstalment(dossier))
}

func TestRecordStatement_ARemainingThatDoesNotAgreeIsADifference(t *testing.T) {
	h := newStmtHarness(t)
	h.mem.addDossier(h.owner, h.profile, h.asset, 2024, "20240000000001", 400_000)
	res := h.record(h.create(stmtRow(2024, "20240000000001", 400_000, 100_000, 250_000)).ID)
	// The row's own figures do not agree either (400 000 issued, 100 000 paid, 250 000 remaining printed).
	require.Equal(t, []string{domain.DiffRowInconsistent, domain.DiffRemainingGap}, codes(res.Rows[0]))
	d := res.Rows[0].Differences[1]
	assert.Equal(t, int64(250_000), d.DGIAmount)
	assert.Equal(t, int64(300_000), d.MAAGIAmount)
}

func TestRecordStatement_AWholeStatementRecordsInOneGo(t *testing.T) {
	h := newStmtHarness(t)
	// Seven paid years and one with arrears, like the sample statement of twelve notices.
	a := h.mem.addDossier(h.owner, h.profile, h.asset, 2021, "20210000000001", 400_000)
	b := h.mem.addDossier(h.owner, h.profile, h.asset, 2022, "20220000000002", 400_000)
	st := h.create(stmtRow(2021, "20210000000001", 400_000, 400_000, 0), stmtRow(2022, "20220000000002", 400_000, 0, 400_000))
	res := h.record(st.ID)
	assert.Equal(t, []int64{100_000, 100_000, 100_000, 100_000}, h.paidByInstalment(a))
	assert.Equal(t, []int64{0, 0, 0, 0}, h.paidByInstalment(b))
	assert.Equal(t, int64(0), res.DifferenceCount)
	require.Len(t, h.events.events, 1)
	rows := h.events.events[0].GetPayload().(map[string]any)["rows"].([]map[string]any)
	assert.Len(t, rows, 2)
}

func TestDgiStatement_AccountNumberMustBeTheTaxpayers(t *testing.T) {
	h := newStmtHarness(t)
	p := &domain.PropertyTaxAccount{OwnerID: h.owner, JurisdictionCode: "CI", TaxpayerType: "individual", AccountNumberEncrypted: []byte("1234567A")}
	p.ID = h.profile
	h.svc.profiles = memProfiles{p}
	ctx, at := context.Background(), time.Date(2026, 11, 20, 9, 30, 0, 0, time.UTC)

	_, err := h.svc.Create(ctx, h.mem.tenant, "CI", CreateStatementRequest{TaxpayerProfileID: &h.profile, AccountNumber: "7654321 B", StatementAt: at}, h.user)
	var fe *domain.FiscalError
	require.ErrorAs(t, err, &fe)
	assert.Equal(t, domain.ErrCodeStatementAccountNumberMismatch, fe.Code)

	st, err := h.svc.Create(ctx, h.mem.tenant, "CI", CreateStatementRequest{TaxpayerProfileID: &h.profile, AccountNumber: "1234567 a", StatementAt: at}, h.user)
	require.NoError(t, err, "spaces and case are ignored")

	other := "1111111 C"
	_, err = h.svc.Update(ctx, h.mem.tenant, st.ID, UpdateStatementRequest{AccountNumber: &other}, h.user)
	require.ErrorAs(t, err, &fe)
	assert.Equal(t, domain.ErrCodeStatementAccountNumberMismatch, fe.Code)

	bare := &domain.PropertyTaxAccount{OwnerID: h.owner, JurisdictionCode: "CI", TaxpayerType: "individual"}
	bare.ID = h.profile
	h.svc.profiles = memProfiles{bare}
	_, err = h.svc.Create(ctx, h.mem.tenant, "CI", CreateStatementRequest{TaxpayerProfileID: &h.profile, AccountNumber: "anything", StatementAt: at}, h.user)
	assert.NoError(t, err, "a profile without a number has nothing to compare")
}
