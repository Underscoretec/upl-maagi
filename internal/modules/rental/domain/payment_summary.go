package domain

// LeasePaymentSummary holds aggregated payment data for a specific lease
// over a date range. It powers the agency-side inline balance card on the
// lease detail view.
type LeasePaymentSummary struct {
	Period           PaymentSummaryPeriod `json:"period"`
	TotalDue         float64              `json:"total_due"`
	TotalPaid        float64              `json:"total_paid"`
	TotalArrears     float64              `json:"total_arrears"`
	TotalPenalties   float64              `json:"total_penalties"`
	TotalOutstanding float64              `json:"total_outstanding"`
	CollectionRate   float64              `json:"collection_rate"`
	PaymentsExpected int                  `json:"payments_expected"`
	PaymentsReceived int                  `json:"payments_received"`
	PaymentsOverdue  int                  `json:"payments_overdue"`
	Currency         string               `json:"currency"`
	Breakdown        *PaymentBreakdown    `json:"breakdown,omitempty"`
}

// PaymentSummaryPeriod represents the inclusive date range of the summary.
type PaymentSummaryPeriod struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// PaymentBreakdown provides a breakdown of the monthly rent components.
type PaymentBreakdown struct {
	BaseRent         float64      `json:"base_rent"`
	RecurringCharges float64      `json:"recurring_charges"`
	TotalMonthly     float64      `json:"total_monthly"`
	Charges          []ChargeItem `json:"charges,omitempty"`
}

// ChargeItem represents a named recurring charge within the breakdown.
type ChargeItem struct {
	Name   string  `json:"name"`
	Amount float64 `json:"amount"`
}
