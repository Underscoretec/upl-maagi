package services

import (
	"context"

	"maagi/internal/shared/domain"
)

// lease_commission_override.go — the per-lease agency-commission override
// (Deliverable A): the wizard's commission field deviating from the engagement
// default is persisted as a lease-scope financial.commission_rules row after the
// lease is created, so the resolver applies it to this lease's future rent.

// LeaseCommissionOverride is the wizard's per-lease agency-commission override.
// Type is "percent" (RatePercent) or "fixed" (Amount per period).
type LeaseCommissionOverride struct {
	Type        string        `json:"type"`
	RatePercent float64       `json:"rate_percent,omitempty"`
	Amount      *domain.Money `json:"amount,omitempty"`
}

// LeaseCommissionOverrideWriter persists a per-lease commission override as a
// lease-scope commission rule. Consumer-owned port — the adapter over the
// financial CommissionRuleService lives in the bootstrap layer, so the rental
// service does not import the financial module. nil-safe at the call site.
type LeaseCommissionOverrideWriter interface {
	WriteLeaseCommissionOverride(ctx context.Context, tenantID, leaseID domain.ID, calcType string, ratePercent float64, amount *domain.Money) error
}

// WithLeaseCommissionWriter wires the port that persists a per-lease commission
// override as a lease-scope commission rule. nil-safe. Returns the receiver.
func (s *LeaseService) WithLeaseCommissionWriter(w LeaseCommissionOverrideWriter) *LeaseService {
	s.commissionWriter = w
	return s
}
