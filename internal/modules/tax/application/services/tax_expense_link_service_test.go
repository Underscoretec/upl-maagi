package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// memExpenseLinks is an in-memory expense link store over memTax's payments.
type memExpenseLinks struct {
	m        *memTax
	expenses []interfaces.TaxExpense
	files    []domain.OwnerTaxFile
	props    map[sharedDomain.ID][]sharedDomain.ID
	links    map[sharedDomain.ID]*interfaces.ExpenseLink
}

func (l *memExpenseLinks) applied(link sharedDomain.ID) int64 {
	var sum int64
	for _, p := range l.m.payments {
		if p.GroupID != nil && *p.GroupID == link && p.Status == string(domain.PaymentStatusCompleted) {
			sum += p.Amount
		}
	}
	return sum
}

func (l *memExpenseLinks) TaxExpenses(_ context.Context, _ sharedDomain.ID, owner, expense *sharedDomain.ID) ([]interfaces.TaxExpense, error) {
	out := []interfaces.TaxExpense{}
	for _, e := range l.expenses {
		if (owner != nil && e.OwnerID != *owner) || (expense != nil && e.ExpenseID != *expense) {
			continue
		}
		for _, k := range l.links {
			if k.ExpenseID == e.ExpenseID && k.Status == "linked" {
				e.Link = &interfaces.ExpenseLinkView{ID: k.ID, Kind: k.Kind, DossierID: k.DossierID, Origin: k.Origin, Applied: l.applied(k.ID)}
			}
		}
		out = append(out, e)
	}
	return out, nil
}
func (l *memExpenseLinks) OwnerTaxFiles(_ context.Context, _ sharedDomain.ID, owners []sharedDomain.ID) ([]domain.OwnerTaxFile, error) {
	var out []domain.OwnerTaxFile
	for _, f := range l.files {
		for _, o := range owners {
			if f.OwnerID == o {
				out = append(out, f)
			}
		}
	}
	return out, nil
}
func (l *memExpenseLinks) OwnerProperties(context.Context, sharedDomain.ID, []sharedDomain.ID) (map[sharedDomain.ID][]sharedDomain.ID, error) {
	return l.props, nil
}
func (l *memExpenseLinks) LegacyInstalmentsWithoutFile(context.Context, sharedDomain.ID) (int64, error) { return 0, nil }
func (l *memExpenseLinks) Insert(_ context.Context, k *interfaces.ExpenseLink) (bool, error) {
	for _, x := range l.links {
		if x.ExpenseID == k.ExpenseID && x.Status == "linked" {
			return false, nil
		}
	}
	c := *k
	c.Status = "linked"
	l.links[k.ID] = &c
	return true, nil
}
func (l *memExpenseLinks) Get(_ context.Context, _, id sharedDomain.ID) (*interfaces.ExpenseLink, error) {
	return l.links[id], nil
}
func (l *memExpenseLinks) Lock(_ context.Context, _, id sharedDomain.ID) (bool, error) {
	k := l.links[id]
	return k != nil && k.Status == "linked", nil
}
func (l *memExpenseLinks) Pending(_ context.Context, _, dossier sharedDomain.ID) ([]interfaces.PendingExpenseLink, error) {
	var out []interfaces.PendingExpenseLink
	for _, k := range l.links {
		if k.DossierID == dossier && k.Status == "linked" && k.Kind == domain.ExpenseLinkTaxFile {
			out = append(out, interfaces.PendingExpenseLink{ID: k.ID, ExpenseID: k.ExpenseID, Amount: k.Amount, Currency: k.Currency, PaidOn: k.PaidOn, Applied: l.applied(k.ID)})
		}
	}
	return out, nil
}
func (l *memExpenseLinks) SetUnlinked(_ context.Context, _, id, _ sharedDomain.ID) error {
	l.links[id].Status = "unlinked"
	return nil
}

func expenseLinkHarness(t *testing.T) (*TaxExpenseLinkService, *memExpenseLinks, *stmtHarness) {
	h := newStmtHarness(t)
	links := &memExpenseLinks{m: h.mem, props: map[sharedDomain.ID][]sharedDomain.ID{}, links: map[sharedDomain.ID]*interfaces.ExpenseLink{}}
	svc := NewTaxExpenseLinkService(links, h.mem, h.mem, memLocks{m: h.mem}, passTx{})
	return svc, links, h
}

func paidExpense(owner sharedDomain.ID, amount int64, on time.Time) interfaces.TaxExpense {
	return interfaces.TaxExpense{ExpenseID: sharedDomain.NewID(), OwnerID: owner, Description: "Acompte impôt", Amount: amount, Currency: "XOF", PaidOn: on}
}

func TestExpenseLinks_SuggestedFilePaysTheInstalmentsByDueDateAndTheRestWaits(t *testing.T) {
	svc, links, h := expenseLinkHarness(t)
	ctx := context.Background()
	file := h.mem.addDossier(h.owner, h.profile, h.asset, 2026, "20260000000001", 400_000)
	links.files = []domain.OwnerTaxFile{{ID: file, OwnerID: h.owner, FiscalYear: 2026, Open: true}}
	small := paidExpense(h.owner, 150_000, time.Date(2026, 2, 5, 0, 0, 0, 0, time.UTC))
	big := paidExpense(h.owner, 500_000, time.Date(2026, 3, 9, 0, 0, 0, 0, time.UTC))
	links.expenses = []interfaces.TaxExpense{small, big}

	audit, err := svc.Audit(ctx, h.mem.tenant, nil)
	require.NoError(t, err)
	require.Len(t, audit.Expenses, 2)
	assert.Equal(t, domain.SuggestSingleFile, audit.Expenses[0].SuggestReason)
	require.NotNil(t, audit.Expenses[0].Suggested)
	assert.Equal(t, file, audit.Expenses[0].Suggested.DossierID)
	assert.Equal(t, int64(650_000), audit.UnlinkedAmount)

	assert.Equal(t, []int{2026, 2025}, audit.Expenses[0].Years)
	// The hint is never applied on its own: the agency says which tax file the expense paid.
	none, err := svc.Link(ctx, h.mem.tenant, []LinkExpenseRequest{{ExpenseID: small.ExpenseID}}, h.user)
	require.NoError(t, err)
	assert.Equal(t, domain.ErrCodeExpenseLinkFileRequired, none[0].Error)

	res, err := svc.Link(ctx, h.mem.tenant, []LinkExpenseRequest{{ExpenseID: small.ExpenseID, DossierID: &file}, {ExpenseID: big.ExpenseID, DossierID: &file}}, h.user)
	require.NoError(t, err)
	require.Len(t, res, 2)
	assert.Empty(t, res[0].Error)
	assert.Equal(t, int64(150_000), res[0].Applied)
	assert.Equal(t, int64(250_000), res[1].Applied, "what the instalments still owe")
	assert.Equal(t, int64(250_000), res[1].Pending, "the rest waits on the link")
	for _, p := range h.mem.payments {
		assert.Equal(t, domain.PaymentSourceExpense, p.Source)
		assert.Equal(t, "owner", p.PaidBy)
	}
	d, _ := h.mem.GetDossier(ctx, h.mem.tenant, file)
	assert.Equal(t, "paid", d.Obligations[0].Status)
	assert.Equal(t, "paid", d.Obligations[3].Status)

	// Linking again is refused; unlinking frees the instalments, which the waiting link then takes.
	assert.Equal(t, domain.ExpenseLinkSuggested, links.links[*res[0].LinkID].Origin, "the chosen file was the hint")
	again, err := svc.Link(ctx, h.mem.tenant, []LinkExpenseRequest{{ExpenseID: small.ExpenseID, DossierID: &file}}, h.user)
	require.NoError(t, err)
	assert.Equal(t, domain.ErrCodeExpenseLinkAlreadyLinked, again[0].Error)
	require.NoError(t, svc.Unlink(ctx, h.mem.tenant, *res[0].LinkID, h.user))
	require.NoError(t, svc.ApplyPending(ctx, h.mem.tenant, file, h.user))
	assert.Equal(t, int64(400_000), links.applied(*res[1].LinkID), "the waiting link pays what was freed")
	assert.Zero(t, links.applied(*res[0].LinkID))
	assert.Error(t, svc.Unlink(ctx, h.mem.tenant, *res[0].LinkID, h.user), "an ended link")
}

func TestExpenseLinks_ChoiceAndRefusals(t *testing.T) {
	svc, links, h := expenseLinkHarness(t)
	ctx := context.Background()
	villa := h.mem.addDossier(h.owner, h.profile, h.asset, 2026, "20260000000001", 400_000)
	flat := h.mem.addDossier(h.owner, h.profile, h.mem.addAsset(h.owner, "TF 456"), 2026, "20260000000002", 200_000)
	stranger := sharedDomain.NewID()
	otherFile := h.mem.addDossier(stranger, h.profile, h.mem.addAsset(stranger, "TF 789"), 2026, "20260000000003", 100_000)
	links.files = []domain.OwnerTaxFile{
		{ID: villa, OwnerID: h.owner, FiscalYear: 2026, Open: true}, {ID: flat, OwnerID: h.owner, FiscalYear: 2026, Open: true},
		{ID: otherFile, OwnerID: stranger, FiscalYear: 2026, Open: true},
	}
	links.props[h.owner] = []sharedDomain.ID{sharedDomain.NewID(), sharedDomain.NewID()}
	e := paidExpense(h.owner, 50_000, time.Date(2026, 4, 3, 0, 0, 0, 0, time.UTC))
	links.expenses = []interfaces.TaxExpense{e}

	audit, err := svc.Audit(ctx, h.mem.tenant, nil)
	require.NoError(t, err)
	assert.Equal(t, domain.SuggestChoose, audit.Expenses[0].SuggestReason)
	assert.Len(t, audit.Expenses[0].Choices, 2, "the owner's open tax files")

	res, err := svc.Link(ctx, h.mem.tenant, []LinkExpenseRequest{
		{ExpenseID: e.ExpenseID},
		{ExpenseID: e.ExpenseID, DossierID: &otherFile},
		{ExpenseID: sharedDomain.NewID(), DossierID: &villa},
	}, h.user)
	require.NoError(t, err)
	assert.Equal(t, domain.ErrCodeExpenseLinkFileRequired, res[0].Error)
	assert.Equal(t, domain.ErrCodeExpenseLinkInvalidFile, res[1].Error, "another owner's tax file")
	assert.Equal(t, domain.ErrCodeExpenseLinkExpenseNotFound, res[2].Error)

	res, err = svc.Link(ctx, h.mem.tenant, []LinkExpenseRequest{{ExpenseID: e.ExpenseID, DossierID: &flat}}, h.user)
	require.NoError(t, err)
	assert.Empty(t, res[0].Error)
	assert.Equal(t, domain.ExpenseLinkManual, links.links[*res[0].LinkID].Origin)
}

func TestExpenseLinks_NoInstalmentsYetAndTheYearWindow(t *testing.T) {
	svc, links, h := expenseLinkHarness(t)
	ctx := context.Background()
	file26 := h.mem.addDossier(h.owner, h.profile, h.asset, 2026, "", 0)
	file25 := h.mem.addDossier(h.owner, h.profile, h.asset, 2025, "", 0)
	file24 := h.mem.addDossier(h.owner, h.profile, h.asset, 2024, "", 0)
	links.files = []domain.OwnerTaxFile{
		{ID: file26, OwnerID: h.owner, FiscalYear: 2026, Open: true}, {ID: file25, OwnerID: h.owner, FiscalYear: 2025, Open: true},
		{ID: file24, OwnerID: h.owner, FiscalYear: 2024, Open: true},
	}
	// An instalment collected in October 2025, on a January 2026 statement.
	oct := paidExpense(h.owner, 80_000, time.Date(2026, 1, 30, 0, 0, 0, 0, time.UTC))
	old := paidExpense(h.owner, 30_000, time.Date(2026, 2, 4, 0, 0, 0, 0, time.UTC))
	links.expenses = []interfaces.TaxExpense{oct, old}

	audit, err := svc.Audit(ctx, h.mem.tenant, nil)
	require.NoError(t, err)
	assert.Len(t, audit.Expenses[0].Choices, 2, "the statement's year and the year before")

	res, err := svc.Link(ctx, h.mem.tenant, []LinkExpenseRequest{
		{ExpenseID: oct.ExpenseID, DossierID: &file24},
		{ExpenseID: oct.ExpenseID, DossierID: &file25},
		{ExpenseID: old.ExpenseID, EarlierYear: true},
	}, h.user)
	require.NoError(t, err)
	assert.Equal(t, domain.ErrCodeExpenseLinkInvalidFile, res[0].Error, "two years before the statement")
	assert.Empty(t, res[1].Error)
	assert.Equal(t, int64(80_000), res[1].Pending, "no instalment yet: the expense waits on the link")
	assert.Empty(t, res[2].Error)
	assert.Empty(t, h.mem.payments)

	audit, err = svc.Audit(ctx, h.mem.tenant, nil)
	require.NoError(t, err)
	assert.Equal(t, int64(80_000), audit.PendingAmount)
	assert.Equal(t, 1, audit.EarlierYearCount)
	assert.Equal(t, int64(30_000), audit.EarlierYearAmount)
	assert.Equal(t, domain.ExpenseLinkEarlierYear, audit.Expenses[1].Link.Kind)
	assert.Nil(t, audit.Expenses[1].Link.DossierID)
	require.NoError(t, svc.Unlink(ctx, h.mem.tenant, *res[2].LinkID, h.user), "an earlier-year entry can be undone")
}
