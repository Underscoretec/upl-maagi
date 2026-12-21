package domain

import (
	"fmt"
	"sort"
	"time"
)

// rule_calendar.go — the declaration calendar of a rule set. The statutory calendar (what the law and the
// tax authority fix) repeats every year, so the country pack keeps a template (month-day plus a year
// offset relative to the fiscal year) and every yearly rule set holds a snapshot with concrete ISO dates.
// The internal calendar (the agency's working targets and reminders) is kept apart and is never a legal
// deadline: nothing is "legally overdue" because of an internal target.

const isoDate = "2006-01-02"

// DeclarationWindow is the period in which a taxpayer category files its declaration, as concrete ISO
// dates. A single-date deadline has Start == End. AnnualRequired is false when an unchanged property
// needs only an annual review, not a filing.
type DeclarationWindow struct {
	TaxpayerCategory string `json:"taxpayer_category"`
	Start            string `json:"start"`
	End              string `json:"end"`
	AnnualRequired   bool   `json:"annual_required"`
}

// InstalmentSplit is how a taxpayer category's tax is split into instalments. Percentages sum to 100;
// Dates (one per instalment) are "MM-DD" in the template and ISO dates in a snapshot.
type InstalmentSplit struct {
	TaxpayerCategory string   `json:"taxpayer_category"`
	Percentages      []int    `json:"percentages"`
	Dates            []string `json:"dates,omitempty"`
}

// SupplementaryRule is the statutory position on the deadline of a supplementary declaration. Article 177
// sets no rolling number of days: StatutoryDays stays nil. StatutoryRule names the working hypothesis
// (next_ordinary_campaign) and is NOT to be used to label a task "legally overdue" until confirmed.
type SupplementaryRule struct {
	StatutoryDays          *int   `json:"statutory_days"`
	StatutoryRule          string `json:"statutory_rule,omitempty"`
	StatutoryRuleConfirmed bool   `json:"statutory_rule_confirmed"`
}

// RuleCalendar is the statutory calendar of one fiscal year: declaration windows and instalments with
// concrete dates, the supplementary declaration rule and the withholding remittance day.
type RuleCalendar struct {
	DeclarationWindows []DeclarationWindow `json:"declaration_windows"`
	InstalmentSplits   []InstalmentSplit   `json:"instalment_splits"`
	Supplementary      SupplementaryRule   `json:"supplementary"`
	// WithholdingRemittanceDayOfMonth is the day of the FOLLOWING month by which collected withholding
	// is remitted.
	WithholdingRemittanceDayOfMonth int    `json:"withholding_remittance_day_of_month"`
	Source                          string `json:"source,omitempty"`
}

// Internal target steps.
const (
	StepReview      = "review"
	StepPreparation = "preparation"
	StepApproval    = "approval"
	StepFiling      = "filing"
)

// InternalTarget is one agency working target of the declaration cycle. Date is concrete; YearOffset and
// DaysBeforeDeadline say how it was derived so an agency override can be recomputed (a target is either
// a fixed month-day of YearOffset, or a number of days before the category's statutory deadline).
type InternalTarget struct {
	TaxpayerCategory   string `json:"taxpayer_category"`
	Step               string `json:"step"`
	Date               string `json:"date"`
	YearOffset         int    `json:"year_offset"`
	DaysBeforeDeadline *int   `json:"days_before_deadline,omitempty"`
}

// InternalCalendar is the agency's own calendar: reminder lead times and working targets. It is kept
// apart from the statutory calendar and never makes anything legally overdue.
type InternalCalendar struct {
	ReminderDays             []int            `json:"reminder_days"`
	SupplementaryInternalDay int              `json:"supplementary_internal_days"`
	Targets                  []InternalTarget `json:"targets"`
}

// Validate checks every window has readable ISO dates in order, every split sums to 100 with matching
// ISO dates, and every internal-date is readable.
func (c RuleCalendar) Validate() error {
	for _, w := range c.DeclarationWindows {
		start, err := time.Parse(isoDate, w.Start)
		if err != nil {
			return NewFiscalError(ErrCodeInvalidCalendar, "declaration window start must be YYYY-MM-DD")
		}
		end, err := time.Parse(isoDate, w.End)
		if err != nil {
			return NewFiscalError(ErrCodeInvalidCalendar, "declaration window end must be YYYY-MM-DD")
		}
		if end.Before(start) {
			return NewFiscalError(ErrCodeInvalidCalendar, "declaration window ends before it starts")
		}
	}
	for _, sp := range c.InstalmentSplits {
		sum := 0
		for _, p := range sp.Percentages {
			sum += p
		}
		if sum != 100 {
			return NewFiscalError(ErrCodeInvalidCalendar, "instalment percentages must sum to 100")
		}
		if len(sp.Dates) != 0 && len(sp.Dates) != len(sp.Percentages) {
			return NewFiscalError(ErrCodeInvalidCalendar, "an instalment needs one date each")
		}
		for _, d := range sp.Dates {
			if _, err := time.Parse(isoDate, d); err != nil {
				return NewFiscalError(ErrCodeInvalidCalendar, "instalment date must be YYYY-MM-DD")
			}
		}
	}
	if d := c.WithholdingRemittanceDayOfMonth; d < 0 || d > 28 {
		return NewFiscalError(ErrCodeInvalidCalendar, "withholding remittance day must be between 1 and 28")
	}
	return nil
}

// Validate checks the internal calendar dates and lead times.
func (c InternalCalendar) Validate() error {
	for _, d := range c.ReminderDays {
		if d < 0 || d > 365 {
			return NewFiscalError(ErrCodeInvalidCalendar, "reminder days must be between 0 and 365")
		}
	}
	for _, t := range c.Targets {
		if _, err := time.Parse(isoDate, t.Date); err != nil {
			return NewFiscalError(ErrCodeInvalidCalendar, "internal target date must be YYYY-MM-DD")
		}
	}
	return nil
}

// TemplateWindow is a declaration window in the calendar template. Start and End are "MM-DD". YearOffset
// places the window relative to the fiscal year (-1 = the year before); EndYearOffset places the end
// when it falls in another year than the start (defaults to YearOffset).
type TemplateWindow struct {
	TaxpayerCategory string `json:"taxpayer_category"`
	Start            string `json:"start"`
	End              string `json:"end"`
	YearOffset       int    `json:"year_offset"`
	EndYearOffset    *int   `json:"end_year_offset,omitempty"`
	AnnualRequired   bool   `json:"annual_required"`
}

// TemplateTarget is an internal target in the template: a fixed "MM-DD" of YearOffset, or
// DaysBeforeDeadline before the category's statutory deadline (its window's end).
type TemplateTarget struct {
	TaxpayerCategory   string `json:"taxpayer_category"`
	Step               string `json:"step"`
	MonthDay           string `json:"month_day,omitempty"`
	YearOffset         int    `json:"year_offset"`
	DaysBeforeDeadline *int   `json:"days_before_deadline,omitempty"`
}

// InternalDefaults are the pack's defaults for the agency settings tax.declaration.reminder_days and
// tax.supplementary_declaration.internal_days.
type InternalDefaults struct {
	ReminderDays             []int `json:"reminder_days"`
	SupplementaryInternalDay int   `json:"supplementary_internal_days"`
}

// CalendarTemplate is the yearly-repeating calendar kept in the country pack.
type CalendarTemplate struct {
	DeclarationWindows              []TemplateWindow  `json:"declaration_windows"`
	InstalmentSplits                []InstalmentSplit `json:"instalment_splits"`
	Supplementary                   SupplementaryRule `json:"supplementary"`
	WithholdingRemittanceDayOfMonth int               `json:"withholding_remittance_day_of_month"`
	InternalTargets                 []TemplateTarget  `json:"internal_targets"`
	InternalDefaults                InternalDefaults  `json:"internal_defaults"`
	Source                          string            `json:"source,omitempty"`
}

// monthDay turns "MM-DD" into a date of the given year, refusing days the month does not have in that
// year (29 February in a common year).
func monthDay(year int, md string) (time.Time, error) {
	parsed, err := time.Parse(isoDate, fmt.Sprintf("2000-%s", md)) // 2000 is a leap year
	if err != nil {
		return time.Time{}, NewFiscalError(ErrCodeInvalidCalendar, "template date must be MM-DD")
	}
	d := time.Date(year, parsed.Month(), parsed.Day(), 0, 0, 0, 0, time.UTC)
	if d.Month() != parsed.Month() {
		return time.Time{}, NewFiscalError(ErrCodeInvalidCalendar, fmt.Sprintf("%s does not exist in %d", md, year))
	}
	return d, nil
}

// Snapshot resolves the template's statutory calendar for a fiscal year into concrete dates. The same
// template yields the snapshot of any year, so next year's rule set can be generated from it. Instalment
// dates fall in the fiscal year itself.
func (t CalendarTemplate) Snapshot(fiscalYear int) (RuleCalendar, error) {
	if fiscalYear <= 0 {
		return RuleCalendar{}, NewFiscalError(ErrCodeInvalidCalendar, "fiscal year is required")
	}
	out := RuleCalendar{
		DeclarationWindows:              make([]DeclarationWindow, 0, len(t.DeclarationWindows)),
		InstalmentSplits:                make([]InstalmentSplit, 0, len(t.InstalmentSplits)),
		Supplementary:                   t.Supplementary,
		WithholdingRemittanceDayOfMonth: t.WithholdingRemittanceDayOfMonth,
		Source:                          t.Source,
	}
	for _, w := range t.DeclarationWindows {
		start, err := monthDay(fiscalYear+w.YearOffset, w.Start)
		if err != nil {
			return RuleCalendar{}, err
		}
		endOffset := w.YearOffset
		if w.EndYearOffset != nil {
			endOffset = *w.EndYearOffset
		}
		end, err := monthDay(fiscalYear+endOffset, w.End)
		if err != nil {
			return RuleCalendar{}, err
		}
		out.DeclarationWindows = append(out.DeclarationWindows, DeclarationWindow{
			TaxpayerCategory: w.TaxpayerCategory,
			Start:            start.Format(isoDate),
			End:              end.Format(isoDate),
			AnnualRequired:   w.AnnualRequired,
		})
	}
	for _, sp := range t.InstalmentSplits {
		snap := InstalmentSplit{TaxpayerCategory: sp.TaxpayerCategory, Percentages: append([]int(nil), sp.Percentages...)}
		for _, md := range sp.Dates {
			d, err := monthDay(fiscalYear, md)
			if err != nil {
				return RuleCalendar{}, err
			}
			snap.Dates = append(snap.Dates, d.Format(isoDate))
		}
		out.InstalmentSplits = append(out.InstalmentSplits, snap)
	}
	if err := out.Validate(); err != nil {
		return RuleCalendar{}, err
	}
	return out, nil
}

// InternalSnapshot resolves the template's internal targets for a fiscal year, using the statutory
// snapshot for targets expressed as days before a deadline.
func (t CalendarTemplate) InternalSnapshot(fiscalYear int) (InternalCalendar, error) {
	statutory, err := t.Snapshot(fiscalYear)
	if err != nil {
		return InternalCalendar{}, err
	}
	out := InternalCalendar{
		ReminderDays:             append([]int(nil), t.InternalDefaults.ReminderDays...),
		SupplementaryInternalDay: t.InternalDefaults.SupplementaryInternalDay,
		Targets:                  make([]InternalTarget, 0, len(t.InternalTargets)),
	}
	for _, tt := range t.InternalTargets {
		target, err := resolveTarget(fiscalYear, tt.TaxpayerCategory, tt.Step, tt.MonthDay, tt.YearOffset, tt.DaysBeforeDeadline, statutory)
		if err != nil {
			return InternalCalendar{}, err
		}
		out.Targets = append(out.Targets, target)
	}
	return out, out.Validate()
}

func resolveTarget(fiscalYear int, category, step, md string, yearOffset int, days *int, statutory RuleCalendar) (InternalTarget, error) {
	t := InternalTarget{TaxpayerCategory: category, Step: step, YearOffset: yearOffset, DaysBeforeDeadline: days}
	if days != nil {
		w, ok := statutory.DeclarationWindowFor(category)
		if !ok {
			return InternalTarget{}, NewFiscalError(ErrCodeInvalidCalendar, "no statutory deadline for "+category)
		}
		end, err := time.Parse(isoDate, w.End)
		if err != nil {
			return InternalTarget{}, NewFiscalError(ErrCodeInvalidCalendar, "statutory deadline is not a date")
		}
		t.Date = end.AddDate(0, 0, -*days).Format(isoDate)
		return t, nil
	}
	d, err := monthDay(fiscalYear+yearOffset, md)
	if err != nil {
		return InternalTarget{}, err
	}
	t.Date = d.Format(isoDate)
	return t, nil
}

// InternalOverride is an agency's replacement of one internal target: a fixed "MM-DD" of the target's
// year offset, or a number of days before the statutory deadline.
type InternalOverride struct {
	MonthDay           string
	DaysBeforeDeadline *int
}

// InternalOverrides holds the agency's overrides by "category.step" (for example "individual.review"),
// its reminder days and its supplementary internal target; nil/zero values keep the pack defaults.
type InternalOverrides struct {
	Targets                  map[string]InternalOverride
	ReminderDays             []int
	SupplementaryInternalDay int
}

// WithOverrides returns the internal calendar with the agency's choices applied. A target override that
// cannot be resolved keeps the pack's date. statutory supplies the deadlines for days-before targets.
func (c InternalCalendar) WithOverrides(fiscalYear int, statutory RuleCalendar, o InternalOverrides) InternalCalendar {
	out := InternalCalendar{
		ReminderDays:             append([]int(nil), c.ReminderDays...),
		SupplementaryInternalDay: c.SupplementaryInternalDay,
		Targets:                  append([]InternalTarget(nil), c.Targets...),
	}
	if len(o.ReminderDays) > 0 {
		days := append([]int(nil), o.ReminderDays...)
		sort.Sort(sort.Reverse(sort.IntSlice(days)))
		out.ReminderDays = days
	}
	if o.SupplementaryInternalDay > 0 {
		out.SupplementaryInternalDay = o.SupplementaryInternalDay
	}
	for i, t := range out.Targets {
		ov, ok := o.Targets[t.TaxpayerCategory+"."+t.Step]
		if !ok {
			continue
		}
		if resolved, err := resolveTarget(fiscalYear, t.TaxpayerCategory, t.Step, ov.MonthDay, t.YearOffset, ov.DaysBeforeDeadline, statutory); err == nil {
			out.Targets[i] = resolved
		}
	}
	return out
}

// DeclarationWindowFor returns the window of a taxpayer category.
func (c RuleCalendar) DeclarationWindowFor(category string) (DeclarationWindow, bool) {
	for _, w := range c.DeclarationWindows {
		if w.TaxpayerCategory == category {
			return w, true
		}
	}
	return DeclarationWindow{}, false
}

// InstalmentSplitFor returns the instalment split of a taxpayer category.
func (c RuleCalendar) InstalmentSplitFor(category string) (InstalmentSplit, bool) {
	for _, s := range c.InstalmentSplits {
		if s.TaxpayerCategory == category {
			return s, true
		}
	}
	return InstalmentSplit{}, false
}
