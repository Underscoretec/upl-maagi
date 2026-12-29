package domain

import (
	"time"

	"maagi/internal/shared/domain"
)

// lease_rent_withholding.go — renter withholding at source on a lease (property tax redesign §6.2). Some
// renters keep part of the rent as an instalment of the owner's tax and pay it to the tax authority
// themselves. The lease records from which date (and optionally until which date) the renter withholds;
// which renters and lease types may do so is country pack data, checked by the lease service.

// Error codes of renter withholding (the frontend localizes them).
const (
	ErrCodeRentWithholdingNotAllowed  = "rental.lease.withholding_not_allowed"
	ErrCodeRentWithholdingInvalidDate = "rental.lease.withholding_dates_invalid"
	// ErrCodeRentWithholdingNeedsTaxNumber: the country requires the renter's tax number before the
	// renter withholds.
	ErrCodeRentWithholdingNeedsTaxNumber = "rental.lease.withholding_needs_tax_number"
)

// RentWithholding is the period during which the renter withholds. To is optional (open-ended).
type RentWithholding struct {
	From time.Time  `json:"from"`
	To   *time.Time `json:"to,omitempty"`
}

// RentWithholdingInput sets or clears a lease's withholding: a nil From clears it.
type RentWithholdingInput struct {
	From *time.Time `json:"from"`
	To   *time.Time `json:"to,omitempty"`
}

// SetRentWithholding sets (or, with a nil From, clears) the withholding period. Dates are kept as calendar
// days. The end may not be before the start, and the start may not be after the lease's end.
func (l *Lease) SetRentWithholding(in RentWithholdingInput) error {
	if in.From == nil {
		if in.To != nil {
			return domain.NewDomainError(ErrCodeRentWithholdingInvalidDate, "an end date needs a start date")
		}
		l.RentWithholding = nil
		return nil
	}
	from := calendarDay(*in.From)
	var to *time.Time
	if in.To != nil {
		d := calendarDay(*in.To)
		if d.Before(from) {
			return domain.NewDomainError(ErrCodeRentWithholdingInvalidDate, "the withholding ends before it starts")
		}
		to = &d
	}
	if !l.EndDate.IsZero() && from.After(calendarDay(l.EndDate)) {
		return domain.NewDomainError(ErrCodeRentWithholdingInvalidDate, "the withholding starts after the lease ends")
	}
	l.RentWithholding = &RentWithholding{From: from, To: to}
	return nil
}

// WithholdsOn reports whether the renter withholds on a day.
func (l *Lease) WithholdsOn(day time.Time) bool {
	w := l.RentWithholding
	if w == nil {
		return false
	}
	d := calendarDay(day)
	return !d.Before(w.From) && (w.To == nil || !d.After(*w.To))
}

func calendarDay(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}
