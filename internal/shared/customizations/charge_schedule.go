// Package customizations — charge_schedule.go
//
// ChargeSchedule is the configurable "barème" — a schedule of standard charges
// (key/badge replacement, standard cleaning, …) that pre-fills the amount of a
// move-out settlement restoration line. A settlement line references an item by
// its Code (SettlementLine.BaremeRef); the agency can still override the amount
// per case.
//
// Resolution ladder (L0 → L1 → L2), mirrored by
// tenant/application/resolvers.ChargeScheduleResolver:
//
//	L0 — Code default: DefaultChargeSchedule() (empty — markets differ).
//	L1 — Country pack: config.defaults.charge_schedule (e.g. CI standard charges).
//	L2 — Tenant override: tenant.organizations.settings.charge_schedule.
//
// Merge is BY CODE (MergeChargeScheduleByCode): a later layer's item with the same
// code replaces it; a new code is appended — so a tenant ADDS items on top of the
// country pack (decision §0.6 of the move-out proposal), unlike the inspection
// template's section-replacement.
package customizations

import "maagi/internal/shared/domain"

// ChargeScheduleItem is one standard charge.
type ChargeScheduleItem struct {
	Code          string       `json:"code"`
	Label         string       `json:"label"`
	DefaultAmount domain.Money `json:"default_amount"`
}

// ChargeSchedule is the resolved list of standard charges.
type ChargeSchedule []ChargeScheduleItem

// DefaultChargeSchedule is the L0 platform floor — empty (standard charges are
// market-specific; they come from the country pack / tenant).
func DefaultChargeSchedule() ChargeSchedule { return ChargeSchedule{} }

// MergeChargeScheduleByCode merges an override onto a base by item Code: an
// override item with an existing code REPLACES it; a new code is APPENDED; base
// items absent from the override are preserved (order preserved).
func MergeChargeScheduleByCode(base, override ChargeSchedule) ChargeSchedule {
	if len(override) == 0 {
		return cloneChargeSchedule(base)
	}
	idx := make(map[string]int, len(base))
	result := cloneChargeSchedule(base)
	for i, it := range result {
		idx[it.Code] = i
	}
	for _, ov := range override {
		if i, found := idx[ov.Code]; found {
			result[i] = ov
			continue
		}
		idx[ov.Code] = len(result)
		result = append(result, ov)
	}
	return result
}

func cloneChargeSchedule(in ChargeSchedule) ChargeSchedule {
	if len(in) == 0 {
		return ChargeSchedule{}
	}
	out := make(ChargeSchedule, len(in))
	copy(out, in)
	return out
}
