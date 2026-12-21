package modules

import (
	"context"

	taxDomain "maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// Agency settings holding the declaration fee policy (L2, agency level). The country's fee scale is the
// cap: the policy can only lower the fee.
const (
	declarationFeePolicyKey   = "tax.declaration_fee.policy"
	declarationFeeDiscountKey = "tax.declaration_fee.discount_percent"
)

// declarationFeePolicyAdapter reads an agency's declaration fee policy from its settings (the same
// config layer snapshot the other agency settings use). An unset or unreadable setting means the scale.
type declarationFeePolicyAdapter struct {
	// snap is resolved per call: the Tenant module registers its repository in its own startup.
	snap func() configSnapshotReader
}

func (a declarationFeePolicyAdapter) AgencyFeePolicy(ctx context.Context, tenantID sharedDomain.ID) (*taxDomain.FeePolicy, error) {
	if a.snap == nil || tenantID.IsEmpty() {
		return nil, nil
	}
	reader := a.snap()
	if reader == nil {
		return nil, nil
	}
	snap, err := reader.GetConfigLayerSnapshot(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	raw, ok := snap.Override(declarationFeePolicyKey)
	if !ok {
		return nil, nil
	}
	kind, ok := raw.(string)
	if !ok {
		return nil, nil
	}
	pct := 0
	if v, ok := snap.Override(declarationFeeDiscountKey); ok {
		switch n := v.(type) {
		case float64:
			pct = int(n)
		case int:
			pct = n
		case int64:
			pct = int(n)
		}
	}
	p, perr := taxDomain.NewFeePolicy(taxDomain.FeePolicyKind(kind), pct)
	if perr != nil {
		return nil, nil // an invalid saved value never raises the fee: it means the scale
	}
	return &p, nil
}
