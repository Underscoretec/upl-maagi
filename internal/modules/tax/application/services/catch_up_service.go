package services

import (
	"context"
	"sort"
	"strings"
	"time"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// catch_up_service.go — the catch-up schedule and arrears payment plans (property tax redesign P0.4g). For each tax
// file: what the year's instalments still owe and the past years' arrears (read live from the past years' tax files),
// less the payments being prepared, spread evenly over the year's coming due dates. A payment plan agreed with the tax
// office for a taxpayer's arrears takes what it covers out of the spread (shared across the taxpayer's tax files of
// the year in a fixed order) and puts it on the plan's dates. Nothing is stored but the plans.

// CatchUpService computes catch-up schedules and manages arrears payment plans.
type CatchUpService struct {
	repo    interfaces.CatchUpRepository
	country TenantCountryResolver
	now     func() time.Time
}

// NewCatchUpService builds the service.
func NewCatchUpService(repo interfaces.CatchUpRepository, country TenantCountryResolver) *CatchUpService {
	return &CatchUpService{repo: repo, country: country, now: time.Now}
}

// CatchUpRow is a tax file's own figures: what its instalments still owe (credits applied) and what payments being
// prepared hold.
type CatchUpRow struct {
	DossierID sharedDomain.ID
	Remaining int64
	Drafts    int64
}

// CatchUpResult is a tax file's catch-up with its arrears: all of them (live) and the part an agreed plan covers.
type CatchUpResult struct {
	Schedule       domain.CatchUpSchedule
	Arrears        int64
	ArrearsCovered int64
}

// Schedules computes the catch-up of tax files of a fiscal year.
func (s *CatchUpService) Schedules(ctx context.Context, tenantID sharedDomain.ID, year int, rows []CatchUpRow) (map[sharedDomain.ID]CatchUpResult, error) {
	out := map[sharedDomain.ID]CatchUpResult{}
	if len(rows) == 0 {
		return out, nil
	}
	ids := make([]sharedDomain.ID, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.DossierID)
	}
	dues, err := s.repo.DueDates(ctx, tenantID, ids)
	if err != nil {
		return nil, err
	}
	arrears, err := s.repo.Arrears(ctx, tenantID, ids)
	if err != nil {
		return nil, err
	}
	covered, err := s.coverage(ctx, tenantID, year, arrears)
	if err != nil {
		return nil, err
	}
	today := s.now()
	for _, r := range rows {
		a := arrears[r.DossierID].Arrears
		c := covered[r.DossierID]
		sched := domain.ComputeCatchUp(domain.CatchUpInput{Today: today, Dues: dues[r.DossierID], Remaining: r.Remaining, Arrears: a - c, Drafts: r.Drafts})
		out[r.DossierID] = CatchUpResult{Schedule: sched, Arrears: a, ArrearsCovered: c}
	}
	return out, nil
}

// coverage shares what each taxpayer's active plans cover across the taxpayer's tax files of the year, in a fixed
// order (by tax file id), within each file's arrears.
func (s *CatchUpService) coverage(ctx context.Context, tenantID sharedDomain.ID, year int, known map[sharedDomain.ID]interfaces.DossierArrears) (map[sharedDomain.ID]int64, error) {
	out := map[sharedDomain.ID]int64{}
	profiles := map[sharedDomain.ID]bool{}
	for _, a := range known {
		if a.ProfileID != nil {
			profiles[*a.ProfileID] = true
		}
	}
	if len(profiles) == 0 {
		return out, nil
	}
	var pids []sharedDomain.ID
	for p := range profiles {
		pids = append(pids, p)
	}
	plans, err := s.activePlans(ctx, tenantID, pids)
	if err != nil {
		return nil, err
	}
	if len(plans) == 0 {
		return out, nil
	}
	files, err := s.repo.ProfileDossiers(ctx, tenantID, year, pids)
	if err != nil {
		return nil, err
	}
	var all []sharedDomain.ID
	for _, ds := range files {
		all = append(all, ds...)
	}
	arrears, err := s.repo.Arrears(ctx, tenantID, all)
	if err != nil {
		return nil, err
	}
	today := s.now()
	for p, ps := range plans {
		ds := append([]sharedDomain.ID(nil), files[p]...)
		sort.Slice(ds, func(i, j int) bool { return ds[i].String() < ds[j].String() })
		var owed int64
		for _, d := range ds {
			owed += arrears[d].Arrears
		}
		var cover int64
		left := owed
		for i := range ps {
			c := ps[i].Progress(left, today).Covered
			cover += c
			left -= c
		}
		for _, d := range ds {
			c := minInt64(cover, arrears[d].Arrears)
			out[d] = c
			cover -= c
		}
	}
	return out, nil
}

// activePlans returns the taxpayers' active plans, oldest agreement first (each covers what the earlier ones left).
func (s *CatchUpService) activePlans(ctx context.Context, tenantID sharedDomain.ID, profiles []sharedDomain.ID) (map[sharedDomain.ID][]domain.ArrearsPlan, error) {
	out := map[sharedDomain.ID][]domain.ArrearsPlan{}
	want := map[sharedDomain.ID]bool{}
	for _, p := range profiles {
		want[p] = true
	}
	var rows []domain.ArrearsPlan
	if len(profiles) == 1 {
		p := profiles[0]
		r, err := s.repo.ListPlans(ctx, tenantID, &p, nil)
		if err != nil {
			return nil, err
		}
		rows = r
	} else {
		r, err := s.repo.ListPlans(ctx, tenantID, nil, nil)
		if err != nil {
			return nil, err
		}
		rows = r
	}
	for _, p := range rows {
		if p.Status == domain.ArrearsPlanActive && want[p.TaxpayerProfileID] {
			out[p.TaxpayerProfileID] = append(out[p.TaxpayerProfileID], p)
		}
	}
	for k := range out {
		sort.SliceStable(out[k], func(i, j int) bool { return out[k][i].AgreedOn.Before(out[k][j].AgreedOn) })
	}
	return out, nil
}

// --- Arrears payment plans ------------------------------------------------------------------------------------------

// ArrearsPlanResponse is a plan with where it stands.
type ArrearsPlanResponse struct {
	ID                sharedDomain.ID            `json:"id"`
	TaxpayerProfileID sharedDomain.ID            `json:"taxpayer_profile_id"`
	OwnerID           sharedDomain.ID            `json:"owner_id"`
	Reference         string                     `json:"reference"`
	AgreedOn          time.Time                  `json:"agreed_on"`
	Total             int64                      `json:"total"`
	Currency          string                     `json:"currency"`
	FileID            *sharedDomain.ID           `json:"file_id,omitempty"`
	Notes             string                     `json:"notes"`
	Status            string                     `json:"status"`
	Progress          domain.ArrearsPlanProgress `json:"progress"`
	CreatedAt         time.Time                  `json:"created_at"`
}

// ArrearsPlansResponse is a taxpayer's plans and the arrears they are read against.
type ArrearsPlansResponse struct {
	FiscalYear int                   `json:"fiscal_year"`
	Arrears    int64                 `json:"arrears"`
	Plans      []ArrearsPlanResponse `json:"plans"`
}

// profileArrears is what the taxpayer owes for past years on its tax files of the year, live.
func (s *CatchUpService) profileArrears(ctx context.Context, tenantID, profileID sharedDomain.ID, year int) (int64, error) {
	files, err := s.repo.ProfileDossiers(ctx, tenantID, year, []sharedDomain.ID{profileID})
	if err != nil {
		return 0, err
	}
	arrears, err := s.repo.Arrears(ctx, tenantID, files[profileID])
	if err != nil {
		return 0, err
	}
	var sum int64
	for _, a := range arrears {
		sum += a.Arrears
	}
	return sum, nil
}

// Plans returns a taxpayer's plans, read against the arrears on its tax files of the current year.
func (s *CatchUpService) Plans(ctx context.Context, tenantID, profileID sharedDomain.ID) (*ArrearsPlansResponse, error) {
	year := s.now().UTC().Year()
	owed, err := s.profileArrears(ctx, tenantID, profileID, year)
	if err != nil {
		return nil, err
	}
	plans, err := s.repo.ListPlans(ctx, tenantID, &profileID, nil)
	if err != nil {
		return nil, err
	}
	sort.SliceStable(plans, func(i, j int) bool { return plans[i].AgreedOn.Before(plans[j].AgreedOn) })
	out := &ArrearsPlansResponse{FiscalYear: year, Arrears: owed, Plans: []ArrearsPlanResponse{}}
	left := owed
	today := s.now()
	for i := range plans {
		pr := plans[i].Progress(left, today)
		left -= pr.Covered
		out.Plans = append(out.Plans, arrearsPlanResponse(plans[i], pr))
	}
	// Newest agreement first on screen.
	sort.SliceStable(out.Plans, func(i, j int) bool { return out.Plans[i].AgreedOn.After(out.Plans[j].AgreedOn) })
	return out, nil
}

func arrearsPlanResponse(p domain.ArrearsPlan, pr domain.ArrearsPlanProgress) ArrearsPlanResponse {
	return ArrearsPlanResponse{ID: p.ID, TaxpayerProfileID: p.TaxpayerProfileID, OwnerID: p.OwnerID, Reference: p.Reference, AgreedOn: p.AgreedOn,
		Total: p.Total, Currency: p.Currency, FileID: p.FileID, Notes: p.Notes, Status: p.Status, Progress: pr, CreatedAt: p.CreatedAt}
}

// ArrearsPlanDateInput is a date and amount of a plan, in minor units.
type ArrearsPlanDateInput struct {
	DueDate time.Time `json:"due_date" validate:"required"`
	Amount  int64     `json:"amount" validate:"required,min=1"`
}

// ArrearsPlanRequest records a plan agreed with the tax office.
type ArrearsPlanRequest struct {
	TaxpayerProfileID sharedDomain.ID        `json:"taxpayer_profile_id" validate:"required"`
	Reference         string                 `json:"reference" validate:"omitempty,max=200"`
	AgreedOn          *time.Time             `json:"agreed_on" validate:"required"`
	Dates             []ArrearsPlanDateInput `json:"dates" validate:"required,min=1,max=60,dive"`
	FileID            *sharedDomain.ID       `json:"file_id"`
	Notes             string                 `json:"notes" validate:"omitempty,max=2000"`
}

// CreatePlan records a plan: its total is the sum of its dates' amounts.
func (s *CatchUpService) CreatePlan(ctx context.Context, tenantID sharedDomain.ID, req ArrearsPlanRequest, by sharedDomain.ID) (*ArrearsPlanResponse, error) {
	owner, err := s.repo.ProfileOwner(ctx, tenantID, req.TaxpayerProfileID)
	if err != nil {
		return nil, err
	}
	if owner == nil {
		return nil, domain.NewFiscalError(domain.ErrCodeDocumentsTaxpayerUnknown, "taxpayer not found")
	}
	agreed := dayPtr(req.AgreedOn)
	now := s.now().UTC()
	if agreed == nil || agreed.After(now) {
		return nil, domain.NewFiscalError(domain.ErrCodeArrearsPlanInvalid, "give the date the plan was agreed, not in the future")
	}
	seen := map[time.Time]bool{}
	p := &domain.ArrearsPlan{ID: sharedDomain.NewID(), TenantID: tenantID, TaxpayerProfileID: req.TaxpayerProfileID, OwnerID: *owner,
		Reference: strings.TrimSpace(req.Reference), AgreedOn: *agreed, Currency: tenantCurrency(ctx, s.country, tenantID), FileID: req.FileID,
		Notes: strings.TrimSpace(req.Notes), Status: domain.ArrearsPlanActive, CreatedBy: &by, CreatedAt: now, UpdatedAt: now}
	for _, d := range req.Dates {
		due := dayPtr(&d.DueDate)
		if due == nil || d.Amount <= 0 || seen[*due] {
			return nil, domain.NewFiscalError(domain.ErrCodeArrearsPlanInvalid, "one amount above zero per date")
		}
		seen[*due] = true
		p.Dates = append(p.Dates, domain.ArrearsPlanDate{ID: sharedDomain.NewID(), DueDate: *due, Amount: d.Amount})
		p.Total += d.Amount
	}
	if err := s.repo.InsertPlan(ctx, p); err != nil {
		return nil, err
	}
	owed, err := s.profileArrears(ctx, tenantID, p.TaxpayerProfileID, now.Year())
	if err != nil {
		return nil, err
	}
	res := arrearsPlanResponse(*p, p.Progress(owed, now))
	return &res, nil
}

// UpdatePlanRequest cancels a plan (the tax office ended it) or updates its reference, notes or agreement file.
type UpdatePlanRequest struct {
	Action    string           `json:"action" validate:"required,oneof=cancel update"`
	Reference *string          `json:"reference" validate:"omitempty,max=200"`
	Notes     *string          `json:"notes" validate:"omitempty,max=2000"`
	FileID    *sharedDomain.ID `json:"file_id"`
}

// UpdatePlan applies an action to a plan.
func (s *CatchUpService) UpdatePlan(ctx context.Context, tenantID, id sharedDomain.ID, req UpdatePlanRequest) (*ArrearsPlanResponse, error) {
	p, err := s.repo.GetPlan(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, domain.NewFiscalError(domain.ErrCodeArrearsPlanNotFound, "arrears plan not found")
	}
	if p.Status == domain.ArrearsPlanCancelled {
		return nil, domain.NewFiscalError(domain.ErrCodeArrearsPlanState, "the plan is cancelled")
	}
	switch req.Action {
	case "cancel":
		p.Status = domain.ArrearsPlanCancelled
	case "update":
		if req.Reference != nil {
			p.Reference = strings.TrimSpace(*req.Reference)
		}
		if req.Notes != nil {
			p.Notes = strings.TrimSpace(*req.Notes)
		}
		if req.FileID != nil {
			p.FileID = req.FileID
		}
	}
	p.UpdatedAt = s.now().UTC()
	if err := s.repo.UpdatePlan(ctx, p); err != nil {
		return nil, err
	}
	owed, err := s.profileArrears(ctx, tenantID, p.TaxpayerProfileID, p.UpdatedAt.Year())
	if err != nil {
		return nil, err
	}
	res := arrearsPlanResponse(*p, p.Progress(owed, p.UpdatedAt))
	return &res, nil
}

// SetAsideArrears is what a spread plan must also fund in a year for the owner's tax files: the arrears outside an
// agreed plan, and what the agreed plans ask for on their dates up to the end of that year.
func (s *CatchUpService) SetAsideArrears(ctx context.Context, tenantID sharedDomain.ID, year int, dossierIDs []sharedDomain.ID) (int64, error) {
	if len(dossierIDs) == 0 {
		return 0, nil
	}
	arrears, err := s.repo.Arrears(ctx, tenantID, dossierIDs)
	if err != nil {
		return 0, err
	}
	covered, err := s.coverage(ctx, tenantID, year, arrears)
	if err != nil {
		return 0, err
	}
	var uncovered int64
	profiles := map[sharedDomain.ID]bool{}
	for _, a := range arrears {
		uncovered += a.Arrears - covered[a.DossierID]
		if a.ProfileID != nil {
			profiles[*a.ProfileID] = true
		}
	}
	var pids []sharedDomain.ID
	for p := range profiles {
		pids = append(pids, p)
	}
	plans, err := s.activePlans(ctx, tenantID, pids)
	if err != nil {
		return 0, err
	}
	today := s.now()
	var planned int64
	for p, ps := range plans {
		owed, err := s.profileArrears(ctx, tenantID, p, year)
		if err != nil {
			return 0, err
		}
		left := owed
		for i := range ps {
			pr := ps[i].Progress(left, today)
			left -= pr.Covered
			planned += pr.DueInYear(year)
		}
	}
	return uncovered + planned, nil
}

func minInt64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

// ForDossiers computes the catch-up of tax files from their own figures (any fiscal years).
func (s *CatchUpService) ForDossiers(ctx context.Context, tenantID sharedDomain.ID, dossierIDs []sharedDomain.ID) (map[sharedDomain.ID]CatchUpResult, error) {
	totals, err := s.repo.Totals(ctx, tenantID, dossierIDs)
	if err != nil {
		return nil, err
	}
	byYear := map[int][]CatchUpRow{}
	for id, t := range totals {
		byYear[t.FiscalYear] = append(byYear[t.FiscalYear], CatchUpRow{DossierID: id, Remaining: t.Remaining, Drafts: t.Drafts})
	}
	out := map[sharedDomain.ID]CatchUpResult{}
	for year, rows := range byYear {
		res, err := s.Schedules(ctx, tenantID, year, rows)
		if err != nil {
			return nil, err
		}
		for k, v := range res {
			out[k] = v
		}
	}
	return out, nil
}

// CatchUpPrefill is what Pay tax pre-fills on an instalment.
type CatchUpPrefill struct {
	InstalmentID sharedDomain.ID
	Amount       int64
}

// PayableInstalment is an instalment Pay tax lists: its tax file, the taxpayer's asset, its due date and what is
// left to allocate.
type PayableInstalment struct {
	InstalmentID sharedDomain.ID
	DossierID    sharedDomain.ID
	OwnerID      sharedDomain.ID
	AssetID      sharedDomain.ID
	DueDate      time.Time
	Payable      int64
}

// Prefill shares, for each taxpayer's asset that is behind, the next catch-up amount of its latest tax file over its
// payable instalments, oldest due first (overdue and past years' instalments first). Assets on schedule get nothing:
// Pay tax keeps its usual pre-fill for them.
func (s *CatchUpService) Prefill(ctx context.Context, tenantID sharedDomain.ID, rows []PayableInstalment) (map[sharedDomain.ID]int64, error) {
	out := map[sharedDomain.ID]int64{}
	if len(rows) == 0 {
		return out, nil
	}
	seen := map[sharedDomain.ID]bool{}
	var ids []sharedDomain.ID
	for _, r := range rows {
		if !seen[r.DossierID] {
			seen[r.DossierID] = true
			ids = append(ids, r.DossierID)
		}
	}
	latest, err := s.repo.LatestForAssets(ctx, tenantID, ids, s.now().UTC().Year())
	if err != nil {
		return nil, err
	}
	var latestIDs []sharedDomain.ID
	for _, id := range latest {
		latestIDs = append(latestIDs, id)
	}
	schedules, err := s.ForDossiers(ctx, tenantID, latestIDs)
	if err != nil {
		return nil, err
	}
	groups := map[interfaces.AssetKey][]PayableInstalment{}
	for _, r := range rows {
		k := interfaces.AssetKey{OwnerID: r.OwnerID, AssetID: r.AssetID}
		groups[k] = append(groups[k], r)
	}
	for k, rs := range groups {
		id, ok := latest[k]
		if !ok {
			continue
		}
		sched := schedules[id].Schedule
		if !sched.Behind {
			continue
		}
		budget := sched.NextAmount
		sort.SliceStable(rs, func(i, j int) bool { return rs[i].DueDate.Before(rs[j].DueDate) })
		for _, r := range rs {
			take := minInt64(budget, maxInt64(0, r.Payable))
			out[r.InstalmentID] = take
			budget -= take
		}
	}
	return out, nil
}

func maxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

// SetAsideArrearsForOwner is what a spread plan must also fund in a year for the owner's tax files covering the
// properties: their arrears outside agreed plans, and what agreed plans ask for up to the end of the year.
func (s *CatchUpService) SetAsideArrearsForOwner(ctx context.Context, tenantID, ownerID sharedDomain.ID, year int, propertyIDs []sharedDomain.ID) (int64, error) {
	ids, err := s.repo.OwnerYearDossiers(ctx, tenantID, ownerID, year, propertyIDs)
	if err != nil {
		return 0, err
	}
	return s.SetAsideArrears(ctx, tenantID, year, ids)
}
