package domain

import (
	"sort"
	"time"

	"maagi/internal/shared/domain"
)

// catch_up.go — the catch-up schedule (property tax redesign P0.4g, product owner 2026-12-22). When an instalment is
// missed, the agency still has to pay what is owed: the year's instalments not paid and the past years' arrears. The
// DGI's instalments do not change (a missed one stays overdue at the DGI); the catch-up is MAAGI's schedule on top of
// them: what is owed, less the payments being prepared, spread evenly over the year's coming due dates (N3). After the
// last due date everything owed is due at once. Arrears covered by a payment plan agreed with the tax office leave the
// spread and follow the plan's dates. Computed on every read, never stored.

// CatchUpDue is an instalment's due date and what it still owes.
type CatchUpDue struct {
	Date        time.Time
	Outstanding int64
}

// CatchUpInput is what a tax file's catch-up is computed from.
type CatchUpInput struct {
	Today time.Time
	// Dues are the year's instalments (not cancelled or waived).
	Dues []CatchUpDue
	// Remaining is what the year's instalments still owe, credits applied.
	Remaining int64
	// Arrears are the past years' arrears not covered by an agreed payment plan.
	Arrears int64
	// Drafts is held by payments to the tax authority being prepared (not sent yet).
	Drafts int64
}

// CatchUpDate is one coming due date: what the DGI's instalments still owe on it and what to pay to catch up.
type CatchUpDate struct {
	Date       time.Time `json:"date"`
	Instalment int64     `json:"instalment"`
	CatchUp    int64     `json:"catch_up"`
}

// CatchUpSchedule is a tax file's catch-up.
type CatchUpSchedule struct {
	// Owed is what is still to pay: the year's remaining and the arrears outside a plan, less the drafts.
	Owed      int64 `json:"owed"`
	Overdue   int64 `json:"overdue"`
	Arrears   int64 `json:"arrears"`
	Drafts    int64 `json:"drafts"`
	Remaining int64 `json:"remaining"`
	// Coming are the coming due dates of the year with the catch-up of each.
	Coming []CatchUpDate `json:"coming"`
	// DueNow is everything owed once the year's last due date has passed.
	DueNow int64 `json:"due_now"`
	// NextDate and NextAmount are the next catch-up payment (DueNow with today's date after the last due date).
	NextDate   *time.Time `json:"next_date,omitempty"`
	NextAmount int64      `json:"next_amount"`
	// Behind is true when the catch-up differs from the DGI's instalments: something was missed or arrears are owed.
	Behind bool `json:"behind"`
}

func dayOf(t time.Time) time.Time {
	t = t.UTC()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// ComputeCatchUp spreads what is owed evenly over the coming due dates (dates from today on). The remainder of an
// uneven split goes to the earliest dates, one minor unit each.
func ComputeCatchUp(in CatchUpInput) CatchUpSchedule {
	today := dayOf(in.Today)
	out := CatchUpSchedule{Arrears: maxI64(0, in.Arrears), Drafts: maxI64(0, in.Drafts), Remaining: maxI64(0, in.Remaining), Coming: []CatchUpDate{}}
	out.Owed = maxI64(0, out.Remaining+out.Arrears-out.Drafts)
	byDate := map[time.Time]int64{}
	var dates []time.Time
	for _, d := range in.Dues {
		day := dayOf(d.Date)
		if day.Before(today) {
			out.Overdue += maxI64(0, d.Outstanding)
			continue
		}
		if _, ok := byDate[day]; !ok {
			dates = append(dates, day)
		}
		byDate[day] += maxI64(0, d.Outstanding)
	}
	sort.Slice(dates, func(i, j int) bool { return dates[i].Before(dates[j]) })
	if len(dates) == 0 {
		out.DueNow = out.Owed
		if out.Owed > 0 {
			out.NextDate, out.NextAmount, out.Behind = &today, out.Owed, true
		}
		return out
	}
	n := int64(len(dates))
	base, rest := out.Owed/n, out.Owed%n
	for i, day := range dates {
		amount := base
		if int64(i) < rest {
			amount++
		}
		out.Coming = append(out.Coming, CatchUpDate{Date: day, Instalment: byDate[day], CatchUp: amount})
		if amount != byDate[day] {
			out.Behind = true
		}
	}
	first := out.Coming[0]
	if first.CatchUp > 0 {
		d := first.Date
		out.NextDate, out.NextAmount = &d, first.CatchUp
	}
	return out
}

func maxI64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

// --- Arrears payment plans ------------------------------------------------------------------------------------------

// Arrears plan statuses.
const (
	ArrearsPlanActive    = "active"
	ArrearsPlanCancelled = "cancelled"
)

// Error codes of arrears payment plans.
const (
	ErrCodeArrearsPlanNotFound = "tax.arrears_plan.not_found"
	ErrCodeArrearsPlanInvalid  = "tax.arrears_plan.invalid"
	ErrCodeArrearsPlanState    = "tax.arrears_plan.cancelled"
)

// ArrearsPlanDate is a date and amount agreed with the tax office.
type ArrearsPlanDate struct {
	ID      domain.ID
	DueDate time.Time
	Amount  int64
}

// ArrearsPlan is a payment plan agreed with the tax office for a taxpayer's past years' arrears.
type ArrearsPlan struct {
	ID                domain.ID
	TenantID          domain.ID
	TaxpayerProfileID domain.ID
	OwnerID           domain.ID
	Reference         string
	AgreedOn          time.Time
	Total             int64
	Currency          string
	FileID            *domain.ID
	Notes             string
	Status            string
	Dates             []ArrearsPlanDate
	CreatedBy         *domain.ID
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// ArrearsPlanDateStatus is a plan date with what is left of it.
type ArrearsPlanDateStatus struct {
	Date      time.Time `json:"date"`
	Amount    int64     `json:"amount"`
	Remaining int64     `json:"remaining"`
	Overdue   bool      `json:"overdue"`
}

// ArrearsPlanProgress is where a plan stands.
type ArrearsPlanProgress struct {
	// Covered is the arrears the plan takes out of the catch-up: what is left of the plan, within the arrears owed.
	Covered int64 `json:"covered"`
	// Paid is what was paid towards the arrears since the agreement (the plan's total less what it still covers).
	Paid    int64                   `json:"paid"`
	Overdue int64                   `json:"overdue"`
	Dates   []ArrearsPlanDateStatus `json:"dates"`
	// NextDate and NextAmount are the next date with something left to pay.
	NextDate   *time.Time `json:"next_date,omitempty"`
	NextAmount int64      `json:"next_amount"`
}

// Progress reads a plan against the taxpayer's arrears owed today: the plan covers what is left of it within those
// arrears, what it no longer covers was paid, and a date is overdue when what was paid falls short of what was due by
// then. A cancelled plan covers nothing.
func (p *ArrearsPlan) Progress(arrearsOwed int64, today time.Time) ArrearsPlanProgress {
	out := ArrearsPlanProgress{Dates: []ArrearsPlanDateStatus{}}
	if p == nil || p.Status != ArrearsPlanActive {
		return out
	}
	day := dayOf(today)
	out.Covered = minI64(p.Total, maxI64(0, arrearsOwed))
	out.Paid = p.Total - out.Covered
	dates := append([]ArrearsPlanDate(nil), p.Dates...)
	sort.Slice(dates, func(i, j int) bool { return dates[i].DueDate.Before(dates[j].DueDate) })
	var cumulative int64
	for _, d := range dates {
		cumulative += d.Amount
		left := minI64(d.Amount, maxI64(0, cumulative-out.Paid))
		st := ArrearsPlanDateStatus{Date: dayOf(d.DueDate), Amount: d.Amount, Remaining: left}
		if left > 0 && st.Date.Before(day) {
			st.Overdue = true
			out.Overdue += left
		}
		if left > 0 && out.NextDate == nil {
			nd := st.Date
			out.NextDate, out.NextAmount = &nd, left
		}
		out.Dates = append(out.Dates, st)
	}
	return out
}

// DueInYear is what the plan still asks for on its dates of a calendar year (what the set-aside must fund that year).
func (pr ArrearsPlanProgress) DueInYear(year int) int64 {
	var sum int64
	for _, d := range pr.Dates {
		if d.Date.Year() <= year {
			sum += d.Remaining
		}
	}
	return sum
}

func minI64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}
