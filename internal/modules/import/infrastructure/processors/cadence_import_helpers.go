// Package processors — cadence_import_helpers.go
//
// Phase 2 of the lease-payment-cadence + first-payment plan: shared helpers
// for the three lease import processors (LeaseImportProcessor,
// LeaseOnboardingImportProcessor, LegacyComboImportProcessor) so each
// processor doesn't replicate template fields, validation, and CSV→domain
// parsing for the same 6 new columns.
//
// New CSV columns:
//   payment_basis                 — "advance" | "arrears"
//   payment_frequency             — "monthly" | "bimonthly" | "quarterly" |
//                                   "quadrimonthly" | "semi_annually" | "annually"
//   payment_due_day               — 1..31
//   payment_due_day_overflow      — "clamp" | "next_month"
//   first_payment_prepaid_months  — 0..12
//   first_payment_fee_codes       — comma-separated list of tenant fee codes
//
// All 6 are optional; every omitted (or blank) field means "inherit tenant
// default". When ALL fields are empty, ParseCadenceOverride returns
// (nil, nil) — the resulting CreateLeaseRequest.Settings stays nil and the
// resolver walks platform → tenant → lease (no lease tier) at read time.
//
// Note: there is no `first_payment_deposit_months` column. The security
// deposit is captured by the existing `security_deposit` column (carrying a
// Money amount). When that column is blank, the LeaseService auto-resolves
// `lease.SecurityDeposit` from the tenant policy's `deposit_months ×
// monthly_rent` at creation time. This avoids the dual source-of-truth that
// an earlier draft had between `deposit_months` and `security_deposit`.
//
// Fee-code existence is NOT validated here (the processors don't have the
// tenant catalog at hand at validation time); UNKNOWN_FEE_CODE surfaces
// later via the LeaseService → snapshot resolution path. Format validation
// (regex) IS done here to catch typos early.
package processors

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	importDomain "maagi/internal/modules/import/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
)

// Allowed values, mirrored from rental.PaymentFrequency / BillingBasis /
// DueDayOverflow. Hard-coded here to avoid forcing an import → rental
// transitive dep beyond what already exists.
var (
	cadenceAllowedBases       = []string{"advance", "arrears"}
	cadenceAllowedFrequencies = []string{"monthly", "bimonthly", "quarterly", "quadrimonthly", "semi_annually", "annually"}
	cadenceAllowedOverflows   = []string{"clamp", "next_month"}

	// Same regex as tenant.catalogFeeCodeRegexp — keep in sync if that one moves.
	cadenceFeeCodeRegexp = regexp.MustCompile(`^[a-z][a-z0-9_]{2,40}$`)
)

// CadenceTemplateFields returns the 6 template entries every lease import
// processor should append to its Fields slice. Stable order — keeps the
// generated CSV column order consistent across the three processors.
func CadenceTemplateFields() []importDomain.TemplateField {
	intPtr := func(v int) *float64 { f := float64(v); return &f }
	mkAllowed := func(values []string) *importDomain.FieldValidation {
		return &importDomain.FieldValidation{AllowedValues: append([]string(nil), values...)}
	}
	return []importDomain.TemplateField{
		{
			Name:        "payment_basis",
			DisplayName: "Payment Basis",
			Required:    false,
			DataType:    "string",
			Description: "Override tenant default: bill at the start (advance) or end (arrears) of the consumption window. Blank inherits the tenant lease default.",
			Example:     "advance",
			Validation:  mkAllowed(cadenceAllowedBases),
		},
		{
			Name:        "payment_frequency",
			DisplayName: "Payment Frequency",
			Required:    false,
			DataType:    "string",
			Description: "Override tenant default: monthly | bimonthly | quarterly | quadrimonthly | semi_annually | annually. Blank inherits.",
			Example:     "quarterly",
			Validation:  mkAllowed(cadenceAllowedFrequencies),
		},
		{
			Name:        "payment_due_day",
			DisplayName: "Payment Due Day",
			Required:    false,
			DataType:    "number",
			Description: "Override tenant default: day of the month rent is due (1..31). Use payment_due_day_overflow to control behaviour when the day doesn't exist in a given month.",
			Example:     "15",
			Validation:  &importDomain.FieldValidation{MinValue: intPtr(1), MaxValue: intPtr(31)},
		},
		{
			Name:        "payment_due_day_overflow",
			DisplayName: "Payment Due Day Overflow",
			Required:    false,
			DataType:    "string",
			Description: "Override tenant default: clamp (use last day of month for Feb 31) or next_month (roll forward to day 1).",
			Example:     "clamp",
			Validation:  mkAllowed(cadenceAllowedOverflows),
		},
		{
			Name:        "first_payment_prepaid_months",
			DisplayName: "First Payment Prepaid Months",
			Required:    false,
			DataType:    "number",
			Description: "Override tenant default: number of months of rent prepaid at lease creation (0..12). The recurring schedule starts after these months elapse. Blank inherits the tenant default (which itself defaults to the cadence period length).",
			Example:     "2",
			Validation:  &importDomain.FieldValidation{MinValue: intPtr(0), MaxValue: intPtr(12)},
		},
		{
			Name:        "first_payment_fee_codes",
			DisplayName: "First Payment Fee Codes",
			Required:    false,
			DataType:    "string",
			Description: "Override tenant default: comma-separated list of fee codes (from the tenant fee catalog) to bill on the first payment. Each code must match ^[a-z][a-z0-9_]{2,40}$ and exist in the catalog (UNKNOWN_FEE_CODE error otherwise).",
			Example:     "agency_fee,registration_fee",
		},
	}
}

// ValidateCadenceFields runs format + range checks on the 6 cadence columns
// in `record`. Returns one ValidationError per malformed field. Empty/blank
// fields are silently skipped (treated as "inherit"). Does NOT verify fee
// codes against the tenant catalog — that resolution happens later in the
// snapshot builder and surfaces as UNKNOWN_FEE_CODE.
//
// Pass `row` so the returned errors carry the source CSV row number; pass
// `recordCurrency` only if you want the helper to skip currency-specific
// checks (currently a no-op — included for symmetry with sibling helpers).
func ValidateCadenceFields(row int, record map[string]string) []importDomain.ValidationError {
	var errs []importDomain.ValidationError

	check := func(field, val string, allowed []string) {
		if val == "" {
			return
		}
		for _, ok := range allowed {
			if val == ok {
				return
			}
		}
		errs = append(errs, importDomain.ValidationError{
			Row:     row,
			Column:  field,
			Value:   val,
			Message: fmt.Sprintf("%s must be one of: %s", field, strings.Join(allowed, ", ")),
		})
	}

	rangedInt := func(field, val string, min, max int) (int, bool) {
		if val == "" {
			return 0, false
		}
		n, err := strconv.Atoi(strings.TrimSpace(val))
		if err != nil {
			errs = append(errs, importDomain.ValidationError{
				Row: row, Column: field, Value: val,
				Message: fmt.Sprintf("%s must be a whole number", field),
			})
			return 0, false
		}
		if n < min || n > max {
			errs = append(errs, importDomain.ValidationError{
				Row: row, Column: field, Value: val,
				Message: fmt.Sprintf("%s must be between %d and %d", field, min, max),
			})
			return 0, false
		}
		return n, true
	}

	check("payment_basis", strings.TrimSpace(record["payment_basis"]), cadenceAllowedBases)
	check("payment_frequency", strings.TrimSpace(record["payment_frequency"]), cadenceAllowedFrequencies)
	check("payment_due_day_overflow", strings.TrimSpace(record["payment_due_day_overflow"]), cadenceAllowedOverflows)
	rangedInt("payment_due_day", strings.TrimSpace(record["payment_due_day"]), 1, 31)
	rangedInt("first_payment_prepaid_months", strings.TrimSpace(record["first_payment_prepaid_months"]), 0, 12)

	if codes := strings.TrimSpace(record["first_payment_fee_codes"]); codes != "" {
		for _, c := range strings.Split(codes, ",") {
			c = strings.TrimSpace(c)
			if c == "" {
				continue
			}
			if !cadenceFeeCodeRegexp.MatchString(c) {
				errs = append(errs, importDomain.ValidationError{
					Row: row, Column: "first_payment_fee_codes", Value: c,
					Message: fmt.Sprintf("fee code %q is malformed (must match ^[a-z][a-z0-9_]{2,40}$)", c),
				})
			}
		}
	}

	return errs
}

// ParseCadenceOverride converts the 6 CSV cadence columns into a sparse
// *rentalDomain.LeaseSettings suitable for CreateLeaseRequest.Settings.
// Returns (nil, nil) when every column is empty — the caller assigns nil
// directly and the resolver walks platform → tenant at lease-creation time.
//
// Caller must validate first via ValidateCadenceFields; this function only
// parses (it does NOT re-check format or range). On a malformed value it
// silently skips the field rather than returning an error, matching the
// "import drift gracefully" pattern used by sibling processors.
func ParseCadenceOverride(record map[string]string) *rentalDomain.LeaseSettings {
	profile := &rentalDomain.PaymentProfile{}
	touched := false

	if v := strings.TrimSpace(record["payment_basis"]); v != "" {
		profile.Basis = rentalDomain.BillingBasis(v)
		touched = true
	}
	if v := strings.TrimSpace(record["payment_frequency"]); v != "" {
		profile.Frequency = rentalDomain.PaymentFrequency(v)
		touched = true
	}
	if v := strings.TrimSpace(record["payment_due_day"]); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 1 && n <= 31 {
			profile.DueDay = n
			touched = true
		}
	}
	if v := strings.TrimSpace(record["payment_due_day_overflow"]); v != "" {
		profile.DueDayOverflow = rentalDomain.DueDayOverflow(v)
		touched = true
	}

	fp := rentalDomain.FirstPaymentConfig{}
	fpTouched := false
	if v := strings.TrimSpace(record["first_payment_prepaid_months"]); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 && n <= 12 {
			pm := n
			fp.PrepaidRentMonths = &pm
			fpTouched = true
		}
	}
	if v := strings.TrimSpace(record["first_payment_fee_codes"]); v != "" {
		codes := []string{}
		for _, c := range strings.Split(v, ",") {
			c = strings.TrimSpace(c)
			if c != "" {
				codes = append(codes, c)
			}
		}
		if len(codes) > 0 {
			fp.FeeCodes = codes
			fpTouched = true
		}
	}
	if fpTouched {
		profile.FirstPayment = fp
		touched = true
	}

	if !touched {
		return nil
	}
	return &rentalDomain.LeaseSettings{PaymentProfile: profile}
}
