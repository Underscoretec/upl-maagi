package services

import (
	"context"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// DepositCustodyDefaultResolver resolves who holds a new lease's security deposit
// for an agency (knob leasing.deposit_custody_default: agency override, else the
// country default, else held by the agency).
type DepositCustodyDefaultResolver interface {
	DefaultDepositCustody(ctx context.Context, tenantID domain.ID) (rentalDomain.DepositCustody, error)
}

// WithDepositCustodyDefault wires the default deposit holder. Nil-safe.
func (s *LeaseService) WithDepositCustodyDefault(r DepositCustodyDefaultResolver) *LeaseService {
	s.depositCustodyDefault = r
	return s
}

// defaultDepositCustody is the custody of a new lease that does not say: none
// required without a deposit, else the agency's configured default (held by the
// agency when unset or unreadable).
func (s *LeaseService) defaultDepositCustody(ctx context.Context, tenantID domain.ID, depositMinor int64) rentalDomain.DepositCustody {
	fallback := rentalDomain.DefaultDepositCustody(depositMinor)
	if depositMinor <= 0 || s.depositCustodyDefault == nil {
		return fallback
	}
	c, err := s.depositCustodyDefault.DefaultDepositCustody(ctx, tenantID)
	if err != nil || !c.IsValid() || c == rentalDomain.DepositNoneRequired {
		return fallback
	}
	return c
}
