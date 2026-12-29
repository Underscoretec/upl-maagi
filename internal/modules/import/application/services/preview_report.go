package services

import (
	"time"

	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/shared/domain"
)

// PreviewReport is the job-level aggregate produced from per-row WouldCreate
// payloads when a job runs with DryRun=true. It is stored in job.Options under
// the "preview_report" key and surfaced by GetJobReport as a top-level "preview"
// field (omitted entirely for non-dry-run jobs).
//
// All fields carry explicit json:"snake_case" tags per CLAUDE-API-GUIDELINES.
type PreviewReport struct {
	// DryRun is always true (the field lets clients distinguish a real preview
	// from a partial response in edge-case error paths).
	DryRun bool `json:"dry_run"`

	// Row counts.
	TotalRows    int `json:"total_rows"`
	ValidRows    int `json:"valid_rows"`
	RejectedRows int `json:"rejected_rows"`

	// RejectionReasons maps a short reason string (first validation/processing
	// error message) to the number of rows that failed for that reason.
	RejectionReasons map[string]int `json:"rejection_reasons,omitempty"`

	// WouldCreate maps entity_type → count of rows where the processor determined
	// it WOULD create a new entity.
	WouldCreate map[string]int `json:"would_create"`

	// WouldUseExisting maps entity_type → count of rows where the processor
	// determined it would reuse an existing entity.
	WouldUseExisting map[string]int `json:"would_use_existing"`

	// PaymentSchedule is the aggregate over all lease rows that carry a
	// payment_schedule preview.  Nil when no lease rows exist.
	PaymentSchedule *PaymentScheduleAggregate `json:"payment_schedule,omitempty"`

	// Warnings aggregates per-row warning entries sourced from
	// result.Metadata["warning_recurring_fees"], ["warning_one_time_fees"],
	// ["warning_payment_schedule"], ["warning_renter_account"],
	// ["warning_owner_account"] and ["warning_property_title_missing"].
	Warnings []PreviewWarning `json:"warnings,omitempty"`
}

// PaymentScheduleAggregate is the rolled-up payment-schedule statistics over
// all lease rows in a dry-run job.
type PaymentScheduleAggregate struct {
	TotalPayments    int          `json:"total_payments"`
	TotalAmount      domain.Money `json:"total_amount"`
	EarliestDueDate  *time.Time   `json:"earliest_due_date,omitempty"`
	LatestDueDate    *time.Time   `json:"latest_due_date,omitempty"`
	SuppressedLeases int          `json:"suppressed_leases"`
}

// PreviewWarning captures a single per-row advisory emitted during dry-run
// processing (e.g., a recurring-fee parse failure).
type PreviewWarning struct {
	Row     int    `json:"row"`
	Type    string `json:"type"`    // e.g. "recurring_fee_parse"
	Message string `json:"message"` // human-readable description
	// Params carries the values a client needs to show a translated message for
	// the warning Type (omitted for types that have none).
	Params map[string]string `json:"params,omitempty"`
}

// buildPreviewReport iterates over the ProcessResult slice collected during a
// dry-run job and produces a job-level PreviewReport.
//
// Returns nil when dryRun is false so callers can use a nil-guard to decide
// whether to include the preview section in the API response.
//
// Row numbers are 1-based to match user-facing CSV row numbering (header = 0,
// first data row = 1).
func buildPreviewReport(results []*importDomain.ProcessResult, dryRun bool) *PreviewReport {
	if !dryRun {
		return nil
	}

	report := &PreviewReport{
		DryRun:           true,
		WouldCreate:      make(map[string]int),
		WouldUseExisting: make(map[string]int),
		RejectionReasons: make(map[string]int),
	}

	// Currency sentinel — we pick the currency from the first payment we see.
	// All subsequent payments must share the same currency (enforced by Money.Add).
	var totalAmountCurrency string
	var totalAmountMinor int64
	var hasLeaseRows bool
	var earliest, latest *time.Time

	for rowIdx, r := range results {
		rowNum := rowIdx + 1 // 1-based for user-facing messages

		report.TotalRows++

		// Determine if this row is "valid" (succeeded or at least processed
		// without a validation/processing error that caused failure).
		failed := !r.Success && r.Action != importDomain.ImportActionSkipped
		if failed {
			report.RejectedRows++

			// Collect rejection reason from first error.
			var reason string
			if len(r.ValidationErrors) > 0 {
				reason = r.ValidationErrors[0].Message
			} else if len(r.ProcessingErrors) > 0 {
				reason = r.ProcessingErrors[0].Message
			} else {
				reason = string(r.Action)
			}
			if reason != "" {
				report.RejectionReasons[reason]++
			}
		} else {
			report.ValidRows++
		}

		// Tally WouldCreate / WouldUseExisting from the per-row map.
		for entityType, v := range r.WouldCreate {
			entryMap, ok := v.(map[string]interface{})
			if !ok {
				continue
			}

			action, _ := entryMap["action"].(string)
			switch action {
			case "would_create":
				report.WouldCreate[entityType]++
			case "would_use_existing":
				report.WouldUseExisting[entityType]++
			}

			// For lease entries, aggregate the embedded payment_schedule preview.
			if entityType == "lease" {
				hasLeaseRows = true
				psRaw, hasPSRaw := entryMap["payment_schedule"]
				if !hasPSRaw || psRaw == nil {
					// Suppressed (SkipPaymentSchedule) or missing.
					// We still count it; suppressed leases are tracked below.
					if suppressed, _ := entryMap["suppressed"].(bool); suppressed {
						if report.PaymentSchedule == nil {
							report.PaymentSchedule = &PaymentScheduleAggregate{}
						}
						report.PaymentSchedule.SuppressedLeases++
					}
					continue
				}

				psMap, ok2 := psRaw.(map[string]interface{})
				if !ok2 {
					continue
				}

				suppressed, _ := psMap["suppressed"].(bool)
				if suppressed {
					if report.PaymentSchedule == nil {
						report.PaymentSchedule = &PaymentScheduleAggregate{}
					}
					report.PaymentSchedule.SuppressedLeases++
					continue
				}

				count, _ := intFromInterface(psMap["count"])

				// Currency / amount.
				if amtRaw, ok3 := psMap["total_amount_due"].(map[string]interface{}); ok3 {
					currency, _ := amtRaw["currency"].(string)
					amtMinor, _ := int64FromInterface(amtRaw["amount"])
					if totalAmountCurrency == "" {
						totalAmountCurrency = currency
					}
					if currency == totalAmountCurrency {
						totalAmountMinor += amtMinor
					}
				}

				// Dates — stored as strings in the JSON round-trip.
				if edStr, ok3 := psMap["earliest_due_date"].(string); ok3 {
					if t, err := time.Parse(time.RFC3339, edStr); err == nil {
						if earliest == nil || t.Before(*earliest) {
							tCopy := t
							earliest = &tCopy
						}
					}
				}
				if ldStr, ok3 := psMap["latest_due_date"].(string); ok3 {
					if t, err := time.Parse(time.RFC3339, ldStr); err == nil {
						if latest == nil || t.After(*latest) {
							tCopy := t
							latest = &tCopy
						}
					}
				}

				if report.PaymentSchedule == nil {
					report.PaymentSchedule = &PaymentScheduleAggregate{}
				}
				report.PaymentSchedule.TotalPayments += count
			}
		}

		// Collect per-row warnings from Metadata.
		warningKeys := []string{
			"warning_recurring_fees",
			"warning_one_time_fees",
			"warning_payment_schedule",
			"warning_renter_account",
			"warning_owner_account",
			"warning_property_title_missing",
			"warning_owner_salutation_unknown",
			"warning_owner_salutation_ignored",
			"warning_owner_manager_salutation_unknown",
			"warning_owner_manager_salutation_ignored",
			"warning_renter_salutation_unknown",
			"warning_prospect_salutation_unknown",
			"warning_legal_form_unknown",
		}
		for _, wk := range warningKeys {
			if warnMsg, ok := r.Metadata[wk].(string); ok && warnMsg != "" {
				w := PreviewWarning{Row: rowNum, Type: wk, Message: warnMsg}
				if params, ok := r.Metadata[wk+"_params"].(map[string]string); ok {
					w.Params = params
				}
				report.Warnings = append(report.Warnings, w)
			}
		}
	}

	// Finalise payment schedule aggregate.
	if hasLeaseRows && report.PaymentSchedule != nil {
		if totalAmountCurrency != "" {
			report.PaymentSchedule.TotalAmount = domain.Money{
				Amount:   totalAmountMinor,
				Currency: totalAmountCurrency,
			}
		}
		report.PaymentSchedule.EarliestDueDate = earliest
		report.PaymentSchedule.LatestDueDate = latest
	}

	// Omit empty maps to keep the JSON tidy (the json omitempty tags handle
	// nil/empty slices, but maps need explicit cleanup).
	if len(report.RejectionReasons) == 0 {
		report.RejectionReasons = nil
	}

	return report
}

// ─── Serialisation helpers ────────────────────────────────────────────────────
// These helpers convert typed structs into plain map[string]interface{} / slices
// so they can be stored cleanly in the JSONB options column (domain.JSONMap)
// without requiring custom GORM marshallers.

// previewPaymentScheduleToMap converts a PaymentScheduleAggregate pointer to a
// plain map suitable for JSONMap storage.  Returns nil when agg is nil.
func previewPaymentScheduleToMap(agg *PaymentScheduleAggregate) interface{} {
	if agg == nil {
		return nil
	}
	m := map[string]interface{}{
		"total_payments":    agg.TotalPayments,
		"suppressed_leases": agg.SuppressedLeases,
		"total_amount": map[string]interface{}{
			"amount":   agg.TotalAmount.Amount,
			"currency": agg.TotalAmount.Currency,
		},
	}
	if agg.EarliestDueDate != nil {
		m["earliest_due_date"] = agg.EarliestDueDate.UTC().Format(time.RFC3339)
	}
	if agg.LatestDueDate != nil {
		m["latest_due_date"] = agg.LatestDueDate.UTC().Format(time.RFC3339)
	}
	return m
}

// previewWarningsToSlice converts a []PreviewWarning to a []interface{} of plain
// maps so the slice can be stored in a JSONMap column.  Returns nil when empty.
func previewWarningsToSlice(warnings []PreviewWarning) interface{} {
	if len(warnings) == 0 {
		return nil
	}
	out := make([]interface{}, len(warnings))
	for i, w := range warnings {
		out[i] = map[string]interface{}{
			"row":     w.Row,
			"type":    w.Type,
			"message": w.Message,
		}
	}
	return out
}

// intFromInterface coerces JSON-decoded numeric types to int.
func intFromInterface(v interface{}) (int, bool) {
	switch n := v.(type) {
	case int:
		return n, true
	case int64:
		return int(n), true
	case float64:
		return int(n), true
	}
	return 0, false
}

// int64FromInterface coerces JSON-decoded numeric types to int64.
func int64FromInterface(v interface{}) (int64, bool) {
	switch n := v.(type) {
	case int:
		return int64(n), true
	case int64:
		return n, true
	case float64:
		return int64(n), true
	}
	return 0, false
}
