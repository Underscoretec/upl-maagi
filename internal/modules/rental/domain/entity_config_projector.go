package domain

import (
	"encoding/json"
	"strconv"

	"maagi/internal/shared/customizations"
)

// entity_config_projector.go — the billing projector for the L3 (entity) layer (config consolidation
// C2). The centralized entity-config store (config.entity_configs) holds a generic override map
// (canonical key -> raw JSON); the LeaseSettingsResolver merges typed PaymentProfile structs. This maps
// a lease's override map to the sparse *PaymentProfile the resolver's 4th layer consumes — the inverse of
// the tenant repo's applyPaymentProfileKnob. Only keys present in the map are set, so absent fields
// inherit (the resolver's non-zero-wins merge), exactly matching the legacy lease.Settings.PaymentProfile.

// EntityOverridesToPaymentProfile projects a lease's L3 override map onto a sparse PaymentProfile. Returns
// nil when the map carries none of the payment-profile keys — "this layer contributes nothing", so the
// resolver skips it cleanly (identical to a nil lease override today). Pure; no I/O.
func EntityOverridesToPaymentProfile(o customizations.EntityOverrides) *PaymentProfile {
	if len(o.Overrides) == 0 {
		return nil
	}
	var p PaymentProfile
	touched := false

	if s, ok := decodeString(o, "billing.payment_schedule.billing_basis"); ok {
		p.Basis = BillingBasis(s)
		touched = true
	}
	if s, ok := decodeString(o, "billing.payment_schedule.frequency"); ok {
		p.Frequency = PaymentFrequency(s)
		touched = true
	}
	if n, ok := decodeInt(o, "billing.payment_schedule.due_day"); ok {
		p.DueDay = n
		touched = true
	}
	if s, ok := decodeString(o, "billing.payment_schedule.day_overflow_policy"); ok {
		p.DueDayOverflow = DueDayOverflow(s)
		touched = true
	}
	if n, ok := decodeIntPtr(o, "billing.payment_schedule.grace_period_days"); ok {
		p.GraceDays = n
		touched = true
	}
	if n, ok := decodeIntPtr(o, "billing.payment_schedule.lead_time_days"); ok {
		p.LeadTimeDays = n
		touched = true
	}
	if n, ok := decodeInt(o, "billing.first_payment.security_deposit_months"); ok {
		p.FirstPayment.DepositMonths = n
		touched = true
	}
	if n, ok := decodeIntPtr(o, "billing.first_payment.advance_rent_months"); ok {
		p.FirstPayment.PrepaidRentMonths = n
		touched = true
	}
	if ss, ok := decodeStringSlice(o, "billing.first_payment.additional_charge_codes"); ok {
		p.FirstPayment.FeeCodes = ss
		touched = true
	}

	if !touched {
		return nil
	}
	return &p
}

// ApplyEntityOverridesOnto overlays an override map's PRESENT keys onto base, returning the merged
// PaymentProfile. Unlike EntityOverridesToPaymentProfile (which builds from a zero profile), this keeps
// base's value for any key the map does not set — the merge the C3.3 reader uses to overlay a sparse L3
// delta on top of the column/base profile (delta model, config consolidation A). Pure; no I/O.
func ApplyEntityOverridesOnto(base PaymentProfile, o customizations.EntityOverrides) PaymentProfile {
	result := base
	if s, ok := decodeString(o, "billing.payment_schedule.billing_basis"); ok {
		result.Basis = BillingBasis(s)
	}
	if s, ok := decodeString(o, "billing.payment_schedule.frequency"); ok {
		result.Frequency = PaymentFrequency(s)
	}
	if n, ok := decodeInt(o, "billing.payment_schedule.due_day"); ok {
		result.DueDay = n
	}
	if s, ok := decodeString(o, "billing.payment_schedule.day_overflow_policy"); ok {
		result.DueDayOverflow = DueDayOverflow(s)
	}
	if n, ok := decodeIntPtr(o, "billing.payment_schedule.grace_period_days"); ok {
		result.GraceDays = n
	}
	if n, ok := decodeIntPtr(o, "billing.payment_schedule.lead_time_days"); ok {
		result.LeadTimeDays = n
	}
	if n, ok := decodeInt(o, "billing.first_payment.security_deposit_months"); ok {
		result.FirstPayment.DepositMonths = n
	}
	if n, ok := decodeIntPtr(o, "billing.first_payment.advance_rent_months"); ok {
		result.FirstPayment.PrepaidRentMonths = n
	}
	if ss, ok := decodeStringSlice(o, "billing.first_payment.additional_charge_codes"); ok {
		result.FirstPayment.FeeCodes = ss
	}
	return result
}

func decodeString(o customizations.EntityOverrides, key string) (string, bool) {
	raw, ok := o.Get(key)
	if !ok {
		return "", false
	}
	var s string
	if json.Unmarshal(raw, &s) != nil || s == "" {
		return "", false
	}
	return s, true
}

func decodeInt(o customizations.EntityOverrides, key string) (int, bool) {
	raw, ok := o.Get(key)
	if !ok {
		return 0, false
	}
	var n int
	if json.Unmarshal(raw, &n) != nil {
		return 0, false
	}
	return n, true
}

// decodeIntPtr returns a heap int for a present numeric value (explicit 0 is valid + distinct from
// "unset", matching the *int pointer semantics of grace/lead/prepaid).
func decodeIntPtr(o customizations.EntityOverrides, key string) (*int, bool) {
	raw, ok := o.Get(key)
	if !ok {
		return nil, false
	}
	var n int
	if json.Unmarshal(raw, &n) != nil {
		return nil, false
	}
	return &n, true
}

func decodeStringSlice(o customizations.EntityOverrides, key string) ([]string, bool) {
	raw, ok := o.Get(key)
	if !ok {
		return nil, false
	}
	var ss []string
	if json.Unmarshal(raw, &ss) != nil {
		return nil, false
	}
	return ss, true
}

// PaymentProfileOverrideWrites is the inverse of EntityOverridesToPaymentProfile: it projects a lease's
// sparse payment-profile override (lease.Settings.PaymentProfile) to the set of entity-store writes for the
// 9 payment-profile keys — a value for each field that is SET, and a null (clear) for each that is not.
// This "set-or-clear the whole PP family" shape means ApplyEntityOverrides reproduces the override exactly
// while leaving non-payment-profile keys (e.g. billing.renewal.*) untouched (C3 lease_crud → store sync).
// A nil profile returns a clear for every PP key (the lease has no payment-profile override). Pure.
func PaymentProfileOverrideWrites(p *PaymentProfile) []customizations.ConfigKnobWrite {
	// A present field → {key, value}; an absent one → {key} (nil Value → MergeOverrides clears it).
	set := func(key string, raw json.RawMessage, present bool) customizations.ConfigKnobWrite {
		if present {
			return customizations.ConfigKnobWrite{Key: key, Value: raw}
		}
		return customizations.ConfigKnobWrite{Key: key}
	}

	if p == nil {
		p = &PaymentProfile{} // all-zero → every key clears
	}
	jsonStr := func(s string) json.RawMessage { b, _ := json.Marshal(s); return b }
	jsonInt := func(n int) json.RawMessage { return json.RawMessage(strconv.Itoa(n)) }

	out := make([]customizations.ConfigKnobWrite, 0, 9)
	out = append(out,
		set("billing.payment_schedule.billing_basis", jsonStr(string(p.Basis)), p.Basis != ""),
		set("billing.payment_schedule.frequency", jsonStr(string(p.Frequency)), p.Frequency != ""),
		set("billing.payment_schedule.due_day", jsonInt(p.DueDay), p.DueDay != 0),
		set("billing.payment_schedule.day_overflow_policy", jsonStr(string(p.DueDayOverflow)), p.DueDayOverflow != ""),
		set("billing.payment_schedule.grace_period_days", intPtrJSON(p.GraceDays), p.GraceDays != nil),
		set("billing.payment_schedule.lead_time_days", intPtrJSON(p.LeadTimeDays), p.LeadTimeDays != nil),
		set("billing.first_payment.security_deposit_months", jsonInt(p.FirstPayment.DepositMonths), p.FirstPayment.DepositMonths != 0),
		set("billing.first_payment.advance_rent_months", intPtrJSON(p.FirstPayment.PrepaidRentMonths), p.FirstPayment.PrepaidRentMonths != nil),
		set("billing.first_payment.additional_charge_codes", strSliceJSON(p.FirstPayment.FeeCodes), len(p.FirstPayment.FeeCodes) > 0),
	)
	return out
}

// PaymentProfileDeltaWrites is the delta-aware form of PaymentProfileOverrideWrites: it compares a lease's
// effective PaymentProfile (p) against its INHERITED default (def = resolved L0→L1→L2, no entity layer) and
// emits a SET only for the fields that genuinely DIFFER, and a CLEAR for the fields that MATCH the default.
// This keeps the override store free of rows that merely duplicate the inherited default (config
// consolidation A): a lease that matches the default in every field yields all-clears, so the caller writes
// NO row; a lease that differs in one field yields a single-key row. The clears make an UPDATE drop a field
// that has reverted to the default. Pure; no I/O.
func PaymentProfileDeltaWrites(p, def PaymentProfile) []customizations.ConfigKnobWrite {
	set := func(key string, raw json.RawMessage, differs bool) customizations.ConfigKnobWrite {
		if differs {
			return customizations.ConfigKnobWrite{Key: key, Value: raw}
		}
		return customizations.ConfigKnobWrite{Key: key}
	}
	jsonStr := func(s string) json.RawMessage { b, _ := json.Marshal(s); return b }
	jsonInt := func(n int) json.RawMessage { return json.RawMessage(strconv.Itoa(n)) }

	// A field is a stored delta only when it is BOTH set (non-zero — an unset field means "inherit",
	// never an override, mirroring the resolver's non-zero-wins merge) AND different from the default.
	out := make([]customizations.ConfigKnobWrite, 0, 9)
	out = append(out,
		set("billing.payment_schedule.billing_basis", jsonStr(string(p.Basis)), p.Basis != "" && p.Basis != def.Basis),
		set("billing.payment_schedule.frequency", jsonStr(string(p.Frequency)), p.Frequency != "" && p.Frequency != def.Frequency),
		set("billing.payment_schedule.due_day", jsonInt(p.DueDay), p.DueDay != 0 && p.DueDay != def.DueDay),
		set("billing.payment_schedule.day_overflow_policy", jsonStr(string(p.DueDayOverflow)), p.DueDayOverflow != "" && p.DueDayOverflow != def.DueDayOverflow),
		set("billing.payment_schedule.grace_period_days", intPtrJSON(p.GraceDays), p.GraceDays != nil && !intPtrEq(p.GraceDays, def.GraceDays)),
		set("billing.payment_schedule.lead_time_days", intPtrJSON(p.LeadTimeDays), p.LeadTimeDays != nil && !intPtrEq(p.LeadTimeDays, def.LeadTimeDays)),
		set("billing.first_payment.security_deposit_months", jsonInt(p.FirstPayment.DepositMonths), p.FirstPayment.DepositMonths != 0 && p.FirstPayment.DepositMonths != def.FirstPayment.DepositMonths),
		set("billing.first_payment.advance_rent_months", intPtrJSON(p.FirstPayment.PrepaidRentMonths), p.FirstPayment.PrepaidRentMonths != nil && !intPtrEq(p.FirstPayment.PrepaidRentMonths, def.FirstPayment.PrepaidRentMonths)),
		set("billing.first_payment.additional_charge_codes", strSliceJSON(p.FirstPayment.FeeCodes), len(p.FirstPayment.FeeCodes) > 0 && !strSliceEq(p.FirstPayment.FeeCodes, def.FirstPayment.FeeCodes)),
	)
	return out
}

// intPtrEq reports whether two *int are equal (both nil, or both non-nil with equal values).
func intPtrEq(a, b *int) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

// strSliceEq reports whether two string slices are equal in length and order (treating nil and empty
// as equal — neither is an override of the other).
func strSliceEq(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func intPtrJSON(n *int) json.RawMessage {
	if n == nil {
		return nil
	}
	return json.RawMessage(strconv.Itoa(*n))
}

func strSliceJSON(ss []string) json.RawMessage {
	if len(ss) == 0 {
		return nil
	}
	b, _ := json.Marshal(ss)
	return b
}

// Per-lease first-payment input keys (LeaseSettings.FirstPayment) in the entity store. Lease-only (L3):
// they have no tenant default, so they are stored as-is (set when present, cleared when absent).
const (
	KeyFirstPaymentFeeQuantities = "billing.first_payment.fee_quantities"
	KeyFirstPaymentFeeAmounts    = "billing.first_payment.fee_amounts"
	KeyFirstPaymentSkip          = "billing.first_payment.skip"
)

// FirstPaymentInputsWrites projects a lease's per-lease first-payment inputs to entity-store writes:
// a value for each input that is set and a clear for each that is not, so an update reproduces the
// inputs exactly. nil inputs clear all three keys.
func FirstPaymentInputsWrites(in *FirstPaymentInputs) []customizations.ConfigKnobWrite {
	var v FirstPaymentInputs
	if in != nil {
		v = *in
	}
	write := func(key string, value any, set bool) customizations.ConfigKnobWrite {
		if !set {
			return customizations.ConfigKnobWrite{Key: key}
		}
		raw, _ := json.Marshal(value)
		return customizations.ConfigKnobWrite{Key: key, Value: raw}
	}
	return []customizations.ConfigKnobWrite{
		write(KeyFirstPaymentFeeQuantities, v.FeeQuantities, len(v.FeeQuantities) > 0),
		write(KeyFirstPaymentFeeAmounts, v.FeeAmounts, len(v.FeeAmounts) > 0),
		write(KeyFirstPaymentSkip, true, v.Skip),
	}
}

// EntityOverridesToFirstPaymentInputs is the inverse of FirstPaymentInputsWrites. It returns nil when
// the override map carries none of the first-payment input keys.
func EntityOverridesToFirstPaymentInputs(o customizations.EntityOverrides) *FirstPaymentInputs {
	var in FirstPaymentInputs
	touched := false
	if raw, ok := o.Get(KeyFirstPaymentFeeQuantities); ok {
		var m map[string]float64
		if json.Unmarshal(raw, &m) == nil && len(m) > 0 {
			in.FeeQuantities, touched = m, true
		}
	}
	if raw, ok := o.Get(KeyFirstPaymentFeeAmounts); ok {
		var m map[string]int64
		if json.Unmarshal(raw, &m) == nil && len(m) > 0 {
			in.FeeAmounts, touched = m, true
		}
	}
	if raw, ok := o.Get(KeyFirstPaymentSkip); ok {
		var b bool
		if json.Unmarshal(raw, &b) == nil && b {
			in.Skip, touched = true, true
		}
	}
	if !touched {
		return nil
	}
	return &in
}
