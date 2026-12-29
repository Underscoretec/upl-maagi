package services

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"time"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	"maagi/internal/shared/application/persistence"
	sharedDomain "maagi/internal/shared/domain"
)

// tax_expense_link_service.go — property tax redesign P0.4e, retiring the old instalment → expense path. Property tax
// the agency paid through an owner expense (imported from the owners' statements, or entered by hand) is linked to
// the owner's tax file: the expense becomes the file's payment (source expense), spread over its instalments in due
// date order, and what they do not take waits on the link until instalments are created (the notice is recorded) or
// have room. The expense already charged the owner, so nothing posts to the ledger and the tax reserve is untouched.
// The imported expense carries only the date of the statement it was paid on, so it may have paid that year or the
// year before (product owner, 2026-12-26: "Acompte Impôt Oct 25" was collected in October 2025 and sits on a 2026
// statement). The agency therefore confirms each expense: a tax file of either year, or an earlier year already
// covered by the DGI account statement (no payment written). The audit shows, as a hint only, the tax file the
// statement's year would give: the owner's only open tax file of that year, else the file of the owner's single property.

// TaxExpenseLinkService links property tax expenses to tax files.
type TaxExpenseLinkService struct {
	links    interfaces.ExpenseLinkRepository
	records  interfaces.TaxPaymentRecordRepository
	dossiers interfaces.DossierRepository
	locks    interfaces.TaxPaymentAllocationRepository
	tx       persistence.TxManager
}

// NewTaxExpenseLinkService builds the service.
func NewTaxExpenseLinkService(links interfaces.ExpenseLinkRepository, records interfaces.TaxPaymentRecordRepository,
	dossiers interfaces.DossierRepository, locks interfaces.TaxPaymentAllocationRepository, tx persistence.TxManager) *TaxExpenseLinkService {
	return &TaxExpenseLinkService{links: links, records: records, dossiers: dossiers, locks: locks, tx: tx}
}

// ExpenseTaxFileResponse is a tax file an expense can be linked to.
type ExpenseTaxFileResponse struct {
	DossierID  sharedDomain.ID `json:"dossier_id"`
	FiscalYear int             `json:"fiscal_year"`
	AssetLabel string          `json:"asset_label"`
}

// ExpenseLinkResponse is an expense's active link: the tax file, what was applied to its instalments and what waits.
type ExpenseLinkResponse struct {
	ID sharedDomain.ID `json:"id"`
	// Kind is tax_file, or earlier_year (an earlier year covered by the DGI account statement: no tax file, nothing applied).
	Kind       string           `json:"kind"`
	DossierID  *sharedDomain.ID `json:"dossier_id,omitempty"`
	FiscalYear int              `json:"fiscal_year"`
	AssetLabel string           `json:"asset_label"`
	Origin     string           `json:"origin"`
	Applied    int64            `json:"applied"`
	Pending    int64            `json:"pending"`
}

// TaxExpenseResponse is a property tax expense in the audit.
type TaxExpenseResponse struct {
	ExpenseID       sharedDomain.ID `json:"expense_id"`
	OwnerID         sharedDomain.ID `json:"owner_id"`
	OwnerName       string          `json:"owner_name"`
	OwnerSalutation string          `json:"owner_salutation"`
	Description     string          `json:"description"`
	Amount          int64           `json:"amount"`
	Currency        string          `json:"currency"`
	PaidOn          time.Time       `json:"paid_on"`
	// PaidWithAdvance: an advance to the owner funded the payment; the advance is recovered from rent on its own.
	PaidWithAdvance bool                 `json:"paid_with_advance"`
	Link            *ExpenseLinkResponse `json:"link,omitempty"`
	// Suggested is a hint for an expense not linked: the tax file the statement's year would give, with the reason
	// (single_file, single_property); SuggestReason is no_tax_file or choose when none is. Never linked without the
	// agency's choice.
	Suggested     *ExpenseTaxFileResponse `json:"suggested,omitempty"`
	SuggestReason string                  `json:"suggest_reason,omitempty"`
	// Years are the fiscal years the expense can pay (the statement's year and the year before); Choices the owner's
	// open tax files of those years.
	Years   []int                    `json:"years"`
	Choices []ExpenseTaxFileResponse `json:"choices"`
}

// TaxExpenseAuditResponse is the audit of property tax paid through owner expenses.
type TaxExpenseAuditResponse struct {
	Expenses []TaxExpenseResponse `json:"expenses"`
	// Totals in minor units: linked to a tax file (applied plus pending), not linked, pending (linked, waiting for
	// instalments), and set aside as an earlier year covered by the DGI account statement.
	Count             int    `json:"count"`
	EarlierYearCount  int    `json:"earlier_year_count"`
	EarlierYearAmount int64  `json:"earlier_year_amount"`
	UnlinkedCount     int    `json:"unlinked_count"`
	UnlinkedAmount    int64  `json:"unlinked_amount"`
	LinkedAmount      int64  `json:"linked_amount"`
	PendingAmount     int64  `json:"pending_amount"`
	Currency          string `json:"currency"`
	// LegacyInstalmentsWithoutFile counts open instalments of the old model that have no tax file (the old path's
	// population; it must be zero before that path is switched off).
	LegacyInstalmentsWithoutFile int64 `json:"legacy_instalments_without_file"`
}

// Audit lists the agency's paid property tax expenses borne by owners, optionally of one owner.
func (s *TaxExpenseLinkService) Audit(ctx context.Context, tenantID sharedDomain.ID, ownerID *sharedDomain.ID) (*TaxExpenseAuditResponse, error) {
	expenses, err := s.links.TaxExpenses(ctx, tenantID, ownerID, nil)
	if err != nil {
		return nil, err
	}
	files, props, err := s.ownerContext(ctx, tenantID, expenses)
	if err != nil {
		return nil, err
	}
	legacy, err := s.links.LegacyInstalmentsWithoutFile(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	out := &TaxExpenseAuditResponse{Expenses: make([]TaxExpenseResponse, 0, len(expenses)), LegacyInstalmentsWithoutFile: legacy}
	for _, e := range expenses {
		r := TaxExpenseResponse{ExpenseID: e.ExpenseID, OwnerID: e.OwnerID, OwnerName: e.OwnerName, OwnerSalutation: e.OwnerSalutation,
			Description: e.Description, Amount: e.Amount, Currency: e.Currency, PaidOn: e.PaidOn, PaidWithAdvance: e.PaidWithAdvance,
			Years: domain.ExpenseYears(e.PaidOn), Choices: []ExpenseTaxFileResponse{}}
		for _, f := range files[e.OwnerID] {
			if f.Open && expenseCanPay(e.PaidOn, f.FiscalYear) {
				r.Choices = append(r.Choices, ExpenseTaxFileResponse{DossierID: f.ID, FiscalYear: f.FiscalYear, AssetLabel: f.AssetLabel})
			}
		}
		if out.Currency == "" {
			out.Currency = e.Currency
		}
		out.Count++
		if e.Link != nil && e.Link.Kind == domain.ExpenseLinkEarlierYear {
			r.Link = &ExpenseLinkResponse{ID: e.Link.ID, Kind: e.Link.Kind, Origin: e.Link.Origin}
			out.EarlierYearCount++
			out.EarlierYearAmount += e.Amount
		} else if e.Link != nil {
			pending := maxInt64(0, e.Amount-e.Link.Applied)
			dossier := e.Link.DossierID
			r.Link = &ExpenseLinkResponse{ID: e.Link.ID, Kind: domain.ExpenseLinkTaxFile, DossierID: &dossier, FiscalYear: e.Link.FiscalYear,
				AssetLabel: e.Link.AssetLabel, Origin: e.Link.Origin, Applied: e.Link.Applied, Pending: pending}
			out.LinkedAmount += e.Amount
			out.PendingAmount += pending
		} else {
			out.UnlinkedCount++
			out.UnlinkedAmount += e.Amount
			f, reason := domain.SuggestTaxFile(domain.ExpenseYear(e.PaidOn), files[e.OwnerID], props[e.OwnerID])
			r.SuggestReason = reason
			if f != nil {
				r.Suggested = &ExpenseTaxFileResponse{DossierID: f.ID, FiscalYear: f.FiscalYear, AssetLabel: f.AssetLabel}
			}
		}
		out.Expenses = append(out.Expenses, r)
	}
	return out, nil
}

// ownerContext reads the tax files and properties of the expenses' owners.
func (s *TaxExpenseLinkService) ownerContext(ctx context.Context, tenantID sharedDomain.ID, expenses []interfaces.TaxExpense) (map[sharedDomain.ID][]domain.OwnerTaxFile, map[sharedDomain.ID][]sharedDomain.ID, error) {
	seen := map[sharedDomain.ID]bool{}
	var owners []sharedDomain.ID
	for _, e := range expenses {
		if !seen[e.OwnerID] {
			seen[e.OwnerID] = true
			owners = append(owners, e.OwnerID)
		}
	}
	list, err := s.links.OwnerTaxFiles(ctx, tenantID, owners)
	if err != nil {
		return nil, nil, err
	}
	files := map[sharedDomain.ID][]domain.OwnerTaxFile{}
	for _, f := range list {
		files[f.OwnerID] = append(files[f.OwnerID], f)
	}
	props, err := s.links.OwnerProperties(ctx, tenantID, owners)
	if err != nil {
		return nil, nil, err
	}
	return files, props, nil
}

// expenseCanPay reports whether an expense paid on a statement of paidOn can pay a tax file of year: the
// statement's year or the year before.
func expenseCanPay(paidOn time.Time, year int) bool {
	for _, y := range domain.ExpenseYears(paidOn) {
		if y == year {
			return true
		}
	}
	return false
}

// LinkExpenseRequest says what an expense paid: a tax file (DossierID, of the statement's year or the year before),
// or an earlier year already covered by the DGI account statement (EarlierYear).
type LinkExpenseRequest struct {
	ExpenseID   sharedDomain.ID  `json:"expense_id" validate:"required"`
	DossierID   *sharedDomain.ID `json:"dossier_id,omitempty"`
	EarlierYear bool             `json:"earlier_year,omitempty"`
}

// LinkExpenseResult is what linking one expense did: the link, or the error code when it was not linked.
type LinkExpenseResult struct {
	ExpenseID sharedDomain.ID  `json:"expense_id"`
	LinkID    *sharedDomain.ID `json:"link_id,omitempty"`
	DossierID *sharedDomain.ID `json:"dossier_id,omitempty"`
	Applied   int64            `json:"applied"`
	Pending   int64            `json:"pending"`
	Error     string           `json:"error,omitempty"`
}

// Link records what each expense paid, each in its own transaction; one that cannot be linked carries its error code
// and does not stop the others. The origin is suggested when the chosen tax file is the hint, manual otherwise.
func (s *TaxExpenseLinkService) Link(ctx context.Context, tenantID sharedDomain.ID, reqs []LinkExpenseRequest, userID sharedDomain.ID) ([]LinkExpenseResult, error) {
	out := make([]LinkExpenseResult, 0, len(reqs))
	for _, req := range reqs {
		res := LinkExpenseResult{ExpenseID: req.ExpenseID}
		err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(ctx context.Context) error {
			return s.linkOne(ctx, tenantID, req, userID, &res)
		})
		if err != nil {
			code, ok := fiscalCodeOf(err)
			if !ok {
				return nil, err
			}
			res = LinkExpenseResult{ExpenseID: req.ExpenseID, Error: code}
		}
		out = append(out, res)
	}
	return out, nil
}

func fiscalCodeOf(err error) (string, bool) {
	if fe, ok := err.(*domain.FiscalError); ok {
		return fe.Code, true
	}
	return "", false
}

func (s *TaxExpenseLinkService) linkOne(ctx context.Context, tenantID sharedDomain.ID, req LinkExpenseRequest, userID sharedDomain.ID, res *LinkExpenseResult) error {
	found, err := s.links.TaxExpenses(ctx, tenantID, nil, &req.ExpenseID)
	if err != nil {
		return err
	}
	if len(found) == 0 {
		return domain.NewFiscalError(domain.ErrCodeExpenseLinkExpenseNotFound, "no paid property tax expense of an owner with this id")
	}
	e := found[0]
	if e.Link != nil {
		return domain.NewFiscalError(domain.ErrCodeExpenseLinkAlreadyLinked, "the expense is already linked")
	}
	if req.EarlierYear {
		if req.DossierID != nil {
			return domain.NewFiscalError(domain.ErrCodeExpenseLinkInvalidFile, "an earlier year has no tax file")
		}
		link := &interfaces.ExpenseLink{ID: sharedDomain.NewID(), TenantID: tenantID, ExpenseID: e.ExpenseID, Kind: domain.ExpenseLinkEarlierYear,
			OwnerID: e.OwnerID, Amount: e.Amount, Currency: e.Currency, PaidOn: e.PaidOn, Origin: domain.ExpenseLinkManual, CreatedBy: userID}
		ok, err := s.links.Insert(ctx, link)
		if err != nil {
			return err
		}
		if !ok {
			return domain.NewFiscalError(domain.ErrCodeExpenseLinkAlreadyLinked, "the expense is already linked")
		}
		res.LinkID = &link.ID
		return nil
	}
	if req.DossierID == nil {
		return domain.NewFiscalError(domain.ErrCodeExpenseLinkFileRequired, "choose the tax file the expense paid, or an earlier year")
	}
	files, props, err := s.ownerContext(ctx, tenantID, found)
	if err != nil {
		return err
	}
	var target *domain.OwnerTaxFile
	for _, f := range files[e.OwnerID] {
		if f.ID == *req.DossierID && f.Open && expenseCanPay(e.PaidOn, f.FiscalYear) {
			f := f
			target = &f
		}
	}
	if target == nil {
		return domain.NewFiscalError(domain.ErrCodeExpenseLinkInvalidFile, "not an open tax file of the expense's owner for the statement's year or the year before")
	}
	origin := domain.ExpenseLinkManual
	if hint, _ := domain.SuggestTaxFile(domain.ExpenseYear(e.PaidOn), files[e.OwnerID], props[e.OwnerID]); hint != nil && hint.ID == target.ID {
		origin = domain.ExpenseLinkSuggested
	}
	d, err := s.dossiers.GetDossier(ctx, tenantID, target.ID)
	if err != nil {
		return err
	}
	if d == nil {
		return domain.NewFiscalError(domain.ErrCodeExpenseLinkInvalidFile, "tax file not found")
	}
	if d.Dossier.Currency != "" && e.Currency != "" && d.Dossier.Currency != e.Currency {
		return domain.NewFiscalError(domain.ErrCodeExpenseLinkInvalidFile, "the expense is not in the tax file's currency")
	}
	link := &interfaces.ExpenseLink{ID: sharedDomain.NewID(), TenantID: tenantID, ExpenseID: e.ExpenseID, Kind: domain.ExpenseLinkTaxFile, DossierID: target.ID, OwnerID: e.OwnerID,
		Amount: e.Amount, Currency: e.Currency, PaidOn: e.PaidOn, Origin: origin, CreatedBy: userID}
	ok, err := s.links.Insert(ctx, link)
	if err != nil {
		return err
	}
	if !ok {
		return domain.NewFiscalError(domain.ErrCodeExpenseLinkAlreadyLinked, "the expense is already linked to a tax file")
	}
	applied, err := s.applyPendingTx(ctx, tenantID, target.ID, userID)
	if err != nil {
		return err
	}
	res.LinkID, res.DossierID = &link.ID, &target.ID
	res.Applied = applied[link.ID]
	res.Pending = maxInt64(0, link.Amount-res.Applied)
	return nil
}

// Unlink ends a link: its payments are cancelled and the instalments recomputed. The expense can then be linked again.
func (s *TaxExpenseLinkService) Unlink(ctx context.Context, tenantID, linkID, userID sharedDomain.ID) error {
	return s.tx.WithinTenantTx(ctx, tenantID.String(), func(ctx context.Context) error {
		ok, err := s.links.Lock(ctx, tenantID, linkID)
		if err != nil {
			return err
		}
		if !ok {
			return domain.NewFiscalError(domain.ErrCodeExpenseLinkNotFound, "no active link with this id")
		}
		rows, err := s.records.ListGroup(ctx, tenantID, linkID)
		if err != nil {
			return err
		}
		ids := make([]sharedDomain.ID, 0, len(rows))
		for _, r := range rows {
			if r.Status != "cancelled" {
				ids = append(ids, r.ID)
			}
		}
		if len(ids) > 0 {
			insts, err := s.records.Cancel(ctx, tenantID, ids, userID)
			if err != nil {
				return err
			}
			if err := s.records.RecomputeInstallments(ctx, tenantID, insts); err != nil {
				return err
			}
		}
		return s.links.SetUnlinked(ctx, tenantID, linkID, userID)
	})
}

// ApplyPending applies what the tax file's links still wait with to its instalments, oldest payment first: called
// when instalments are created (a notice recorded, its terms corrected).
func (s *TaxExpenseLinkService) ApplyPending(ctx context.Context, tenantID, dossierID, userID sharedDomain.ID) error {
	return s.tx.WithinTenantTx(ctx, tenantID.String(), func(ctx context.Context) error {
		_, err := s.applyPendingTx(ctx, tenantID, dossierID, userID)
		return err
	})
}

// applyPendingTx returns what it applied per link (this call only).
func (s *TaxExpenseLinkService) applyPendingTx(ctx context.Context, tenantID, dossierID, userID sharedDomain.ID) (map[sharedDomain.ID]int64, error) {
	applied := map[sharedDomain.ID]int64{}
	pending, err := s.links.Pending(ctx, tenantID, dossierID)
	if err != nil {
		return nil, err
	}
	var waiting []interfaces.PendingExpenseLink
	for _, p := range pending {
		if p.Amount > p.Applied {
			waiting = append(waiting, p)
		}
	}
	if len(waiting) == 0 {
		return applied, nil
	}
	d, err := s.dossiers.GetDossier(ctx, tenantID, dossierID)
	if err != nil {
		return nil, err
	}
	if d == nil || d.Dossier.TaxpayerProfileID == nil {
		// No taxpayer account yet: the payments wait on the link.
		return applied, nil
	}
	var instIDs []sharedDomain.ID
	for _, o := range d.Obligations {
		if notVoid(o.Status) {
			instIDs = append(instIDs, o.ID)
		}
	}
	if len(instIDs) == 0 {
		return applied, nil
	}
	sort.Slice(instIDs, func(i, j int) bool { return instIDs[i].String() < instIDs[j].String() })
	locked, err := s.locks.LockInstallmentsForAllocation(ctx, tenantID, instIDs)
	if err != nil {
		return nil, err
	}
	rooms := make([]domain.InstalmentRoom, 0, len(locked))
	quarters := map[sharedDomain.ID]*int{}
	for _, inst := range locked {
		if inst.Status == "paid" || inst.Status == "cancelled" || inst.Status == "waived" || inst.Amount <= inst.Paid {
			continue
		}
		rooms = append(rooms, domain.InstalmentRoom{ID: inst.ID, DueDate: inst.DueDate, Number: inst.Number, Room: inst.Amount - inst.Paid})
		quarters[inst.ID] = quarterOf(inst.DueDate)
	}
	var records []*interfaces.TaxPaymentRecord
	touched := map[sharedDomain.ID]bool{}
	for _, p := range waiting {
		apps, _ := domain.ApplyByDueDate(rooms, p.Amount-p.Applied)
		for i, a := range apps {
			id := a.InstallmentID
			records = append(records, &interfaces.TaxPaymentRecord{
				ID:       sharedDomain.IDFromName(fmt.Sprintf("tax_expense_payment:%s:%s:%s:%d", tenantID, p.ID, id, p.Applied)),
				TenantID: tenantID, ProfileID: *d.Dossier.TaxpayerProfileID, DossierID: dossierID, InstallmentID: &id, GroupID: &p.ID,
				Source: domain.PaymentSourceExpense, Status: string(domain.PaymentStatusCompleted),
				Number: "EXP-" + shortID(p.ExpenseID) + "-" + strconv.Itoa(i+1), Amount: a.Amount, Currency: p.Currency,
				PaidOn: p.PaidOn, PaidBy: "owner", TaxYear: d.FiscalYear, Quarter: quarters[id], CreatedBy: userID,
			})
			applied[p.ID] += a.Amount
			touched[id] = true
			for k := range rooms {
				if rooms[k].ID == id {
					rooms[k].Room -= a.Amount
				}
			}
		}
	}
	if len(records) == 0 {
		return applied, nil
	}
	if _, err := s.records.Insert(ctx, records); err != nil {
		return nil, err
	}
	ids := make([]sharedDomain.ID, 0, len(touched))
	for id := range touched {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i].String() < ids[j].String() })
	return applied, s.records.RecomputeInstallments(ctx, tenantID, ids)
}
