package domain

import (
	"database/sql/driver"
	"fmt"
)

// ProspectEngagementType is the kind of engagement a prospect is being funneled
// toward. Historically prospects were implicitly rental-only; this generalizes the
// pipeline so the same funnel can serve sales and tax engagements later (per the
// home-and-leasing consolidation proposal §9).
//
// The vocabulary mirrors engagement.EngagementType (rental|sales|tax) but is
// declared locally in the rental domain on purpose: importing the engagement
// module's /domain into rental's /domain would add a cross-module coupling the
// architecture ratchet forbids. The two must be kept in sync (both are stable,
// small enums); the shared adapter layer already bridges the modules where a real
// engagement is involved.
type ProspectEngagementType string

const (
	// ProspectEngagementRental — the default; the prospect is pursuing a rental lease.
	ProspectEngagementRental ProspectEngagementType = "rental"
	// ProspectEngagementSales — the prospect is pursuing a property purchase.
	ProspectEngagementSales ProspectEngagementType = "sales"
	// ProspectEngagementTax — the prospect is pursuing a tax-management engagement.
	ProspectEngagementTax ProspectEngagementType = "tax"
)

// IsValid reports whether the engagement type is a known value.
func (e ProspectEngagementType) IsValid() bool {
	switch e {
	case ProspectEngagementRental, ProspectEngagementSales, ProspectEngagementTax:
		return true
	default:
		return false
	}
}

// String returns the string representation.
func (e ProspectEngagementType) String() string { return string(e) }

// NormalizeProspectEngagementType returns a valid engagement type, defaulting an
// empty/unknown value to rental (the historical implicit behaviour).
func NormalizeProspectEngagementType(v ProspectEngagementType) ProspectEngagementType {
	if v.IsValid() {
		return v
	}
	return ProspectEngagementRental
}

// Scan implements sql.Scanner; NULL/empty defaults to rental.
func (e *ProspectEngagementType) Scan(value interface{}) error {
	if value == nil {
		*e = ProspectEngagementRental
		return nil
	}
	switch s := value.(type) {
	case string:
		*e = ProspectEngagementType(s)
	case []byte:
		*e = ProspectEngagementType(s)
	default:
		return fmt.Errorf("cannot scan %T into ProspectEngagementType", value)
	}
	if *e == "" {
		*e = ProspectEngagementRental
		return nil
	}
	if !e.IsValid() {
		return fmt.Errorf("invalid prospect engagement type: %s", *e)
	}
	return nil
}

// Value implements driver.Valuer.
func (e ProspectEngagementType) Value() (driver.Value, error) {
	if e == "" {
		return string(ProspectEngagementRental), nil
	}
	if !e.IsValid() {
		return nil, fmt.Errorf("invalid prospect engagement type: %s", e)
	}
	return string(e), nil
}
