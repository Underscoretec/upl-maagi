// Package scheduling holds engine-neutral value objects for generation-timing
// configuration — when the platform generates renter invoices/statements and
// owner statements. Keeping these types in a leaf package (no dependency on any
// module) lets the tenant settings store them, the customizations resolvers
// resolve them, and the River jobs consume them without import cycles.
//
// Config reorg axis F — see
// docs/proposals/customizations/generation-scheduling-unification.md.
package scheduling

import "fmt"

// GenerationScheduleMode selects how a generation fire-date is computed.
type GenerationScheduleMode string

const (
	// GenerationModeAbsolute fires on a fixed day-of-month (AbsoluteDay) of the
	// target period — e.g. "generate on the 25th".
	GenerationModeAbsolute GenerationScheduleMode = "absolute"
	// GenerationModeRelative fires LeadDays calendar days before the period's
	// due date — the legacy renter-invoice behaviour (lead_time_days).
	GenerationModeRelative GenerationScheduleMode = "relative"
)

// GenerationSchedule is a cohesive generation-timing value (resolved as a whole,
// later-layer-wins). Used by the two separate knobs renter_generation_schedule
// and owner_generation_schedule.
type GenerationSchedule struct {
	Mode GenerationScheduleMode `json:"mode"`
	// AbsoluteDay is the day-of-month (1..28, month-safe) for absolute mode.
	AbsoluteDay int `json:"absolute_day,omitempty"`
	// LeadDays is the days-before-due (0..90) for relative mode.
	LeadDays int `json:"lead_days,omitempty"`
}

// maxAbsoluteDay is capped at 28 so every month has the day (matches the legacy
// statement_day_of_month validation).
const maxAbsoluteDay = 28

// maxLeadDays matches the legacy lead_time_days validation bound.
const maxLeadDays = 90

// IsZero reports whether the schedule is unset (no mode chosen) — used by
// resolver L2 layers to mean "no opinion, fall through to the L0 default".
func (s GenerationSchedule) IsZero() bool { return s.Mode == "" }

// Valid validates the schedule against its mode.
func (s GenerationSchedule) Valid() error {
	switch s.Mode {
	case GenerationModeAbsolute:
		if s.AbsoluteDay < 1 || s.AbsoluteDay > maxAbsoluteDay {
			return fmt.Errorf("generation schedule: absolute_day must be 1..%d, got %d", maxAbsoluteDay, s.AbsoluteDay)
		}
	case GenerationModeRelative:
		if s.LeadDays < 0 || s.LeadDays > maxLeadDays {
			return fmt.Errorf("generation schedule: lead_days must be 0..%d, got %d", maxLeadDays, s.LeadDays)
		}
	default:
		return fmt.Errorf("generation schedule: mode must be %q or %q, got %q", GenerationModeAbsolute, GenerationModeRelative, s.Mode)
	}
	return nil
}

// ToCron renders the schedule as a 5-field cron expression firing at 08:00 on the
// configured day-of-month, for use seeding a universal-scheduler tenant schedule
// (config reorg axis F / G2). Only absolute mode maps to a fixed calendar cron;
// relative mode has no fixed day, so ok=false and the caller should fall back to
// the schedule definition's default cron.
func (s GenerationSchedule) ToCron() (expr string, ok bool) {
	if s.Mode == GenerationModeAbsolute && s.AbsoluteDay >= 1 && s.AbsoluteDay <= maxAbsoluteDay {
		return fmt.Sprintf("0 8 %d * *", s.AbsoluteDay), true
	}
	return "", false
}

// DefaultRenterGenerationSchedule is the L0 platform default for renter invoice +
// statement generation: absolute, day 25 (config reorg axis F, decision D4 —
// flipped from the legacy relative lead_time_days of 14 days before due).
func DefaultRenterGenerationSchedule() GenerationSchedule {
	return GenerationSchedule{Mode: GenerationModeAbsolute, AbsoluteDay: 25}
}

// DefaultOwnerGenerationSchedule is the L0 platform default for owner-statement
// generation: absolute, day 28 / month-end (config reorg axis F, decision D2 —
// changed from the legacy statement_day_of_month of 5).
func DefaultOwnerGenerationSchedule() GenerationSchedule {
	return GenerationSchedule{Mode: GenerationModeAbsolute, AbsoluteDay: 28}
}
