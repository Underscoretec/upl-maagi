package domain

import "time"

// TaxFee is the yearly tax management fee a tax engagement charges the owner for
// one calendar year, prorated to the part of the year the engagement covers.
type TaxFee struct {
	Year int
	// From and To are the covered days of the year (inclusive, UTC dates).
	From, To time.Time
	// Amount is in major units of the agency's currency.
	Amount float64
}

// TaxFeeFor returns the fee for year: the engagement's fixed yearly amount,
// prorated to the days from the later of 1 January and its start date to the
// earlier of 31 December and its end date. ok is false for anything that charges
// no fee: not a tax engagement, no fixed amount above zero, or no day covered.
func (e *Engagement) TaxFeeFor(year int) (TaxFee, bool) {
	if e.EngagementType != EngagementTypeTax || e.CommissionType != CommissionTypeFixed ||
		e.CommissionAmount == nil || *e.CommissionAmount <= 0 {
		return TaxFee{}, false
	}
	first := time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC)
	last := time.Date(year, time.December, 31, 0, 0, 0, 0, time.UTC)
	from, to := first, last
	if e.StartDate != nil {
		if d := utcDay(*e.StartDate); d.After(from) {
			from = d
		}
	}
	if e.EndDate != nil {
		if d := utcDay(*e.EndDate); d.Before(to) {
			to = d
		}
	}
	if to.Before(from) {
		return TaxFee{}, false
	}
	covered := int(to.Sub(from).Hours()/24) + 1
	daysInYear := int(last.Sub(first).Hours()/24) + 1
	return TaxFee{
		Year:   year,
		From:   from,
		To:     to,
		Amount: *e.CommissionAmount * float64(covered) / float64(daysInYear),
	}, true
}

func utcDay(t time.Time) time.Time {
	y, m, d := t.UTC().Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}
